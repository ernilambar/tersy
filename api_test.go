package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRequiresSessionHeader(t *testing.T) {
	tests := []struct {
		target string
		want   bool
	}{
		{"https://opencode.ai/zen/go/v1/chat/completions", true},
		{"https://opencode.ai/inference/go/v1/chat/completions", true},
		{"https://api.opencode.ai/zen/go/v1/models", true},
		{"https://OpenCode.AI/zen/go/v1/models", true},
		{"https://opencode.ai:443/zen/go/v1/models", true},
		{"https://opencode.ai.evil.test/zen/go/v1/models", false},
		{"https://notopencode.ai/zen/go/v1/models", false},
		{"https://example.com/v1/chat/completions", false},
		{"http://localhost:8080/v1/chat/completions", false},
		{"", false},
	}

	for _, test := range tests {
		if got := requiresSessionHeader(test.target); got != test.want {
			t.Errorf("requiresSessionHeader(%q) = %v, want %v", test.target, got, test.want)
		}
	}
}

func TestSetRequestHeadersSessionID(t *testing.T) {
	request, err := http.NewRequest(http.MethodPost, "https://opencode.ai/zen/go/v1/chat/completions", nil)
	if err != nil {
		t.Fatal(err)
	}
	setRequestHeaders(request, "secret", map[string]any{})

	session := request.Header.Get("x-opencode-session")
	if session == "" {
		t.Fatal("missing x-opencode-session header for session endpoint")
	}
	if len(session) != 36 || strings.Count(session, "-") != 4 {
		t.Errorf("x-opencode-session = %q, want a UUID", session)
	}
	if again := requestSessionID(); again != session {
		t.Errorf("session identifier changed: %q then %q", session, again)
	}
	if got := request.Header.Get("Authorization"); got != "Bearer secret" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer secret")
	}

	other, err := http.NewRequest(http.MethodPost, "https://example.com/v1/chat/completions", nil)
	if err != nil {
		t.Fatal(err)
	}
	setRequestHeaders(other, "secret", map[string]any{})
	if got := other.Header.Get("x-opencode-session"); got != "" {
		t.Errorf("x-opencode-session sent to endpoint that does not require it: %q", got)
	}
}

func TestHTTPClientDeadlines(t *testing.T) {
	transport, ok := httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("httpClient.Transport = %T, want *http.Transport", httpClient.Transport)
	}
	// Without a header deadline a provider that accepts the connection and then
	// stays silent hangs the call forever.
	if transport.ResponseHeaderTimeout != 45*time.Second {
		t.Errorf("ResponseHeaderTimeout = %v, want %v", transport.ResponseHeaderTimeout, 45*time.Second)
	}
	if transport.TLSHandshakeTimeout != 10*time.Second {
		t.Errorf("TLSHandshakeTimeout = %v, want %v", transport.TLSHandshakeTimeout, 10*time.Second)
	}
}

func TestRequestErrorClassification(t *testing.T) {
	tests := []struct {
		name   string
		ctx    func() context.Context
		err    error
		budget time.Duration
		want   string
	}{
		{
			name:   "canceled",
			ctx:    context.Background,
			err:    context.Canceled,
			budget: generateTimeout,
			want:   "Request cancelled.",
		},
		{
			name: "deadline exceeded",
			ctx: func() context.Context {
				ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
				time.Sleep(time.Millisecond)
				t.Cleanup(cancel)
				return ctx
			},
			err:    context.DeadlineExceeded,
			budget: generateTimeout,
			want:   "Request timed out after 3 minutes. The provider did not respond in time.",
		},
		{
			name:   "too large",
			ctx:    context.Background,
			err:    errResponseTooLarge,
			budget: generateTimeout,
			want:   "The provider response was too large.",
		},
		{
			name:   "network",
			ctx:    context.Background,
			err:    errors.New("dial tcp: refused"),
			budget: generateTimeout,
			want:   "Network error: dial tcp: refused",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := requestError(test.ctx(), test.err, test.budget).Error(); got != test.want {
				t.Errorf("requestError = %q, want %q", got, test.want)
			}
		})
	}
}

func TestHumanDuration(t *testing.T) {
	tests := []struct {
		in   time.Duration
		want string
	}{
		{180 * time.Second, "3 minutes"},
		{60 * time.Second, "1 minute"},
		{15 * time.Second, "15s"},
		{90 * time.Second, "1m30s"},
	}
	for _, test := range tests {
		if got := humanDuration(test.in); got != test.want {
			t.Errorf("humanDuration(%v) = %q, want %q", test.in, got, test.want)
		}
	}
}

// blockingServer never answers until the request is cancelled, which is the
// stall the response header deadline exists to catch.
func blockingServer(t *testing.T) *httptest.Server {
	t.Helper()
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})
	return server
}

func withShortHeaderTimeout(t *testing.T, timeout time.Duration) {
	t.Helper()
	previous := httpClient
	client := *httpClient
	transport := client.Transport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = timeout
	client.Transport = transport
	httpClient = &client
	t.Cleanup(func() { httpClient = previous })
}

func TestDoJSONResponseHeaderTimeout(t *testing.T) {
	withShortHeaderTimeout(t, 50*time.Millisecond)
	server := blockingServer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	_, _, err := doJSON(ctx, http.MethodPost, server.URL, "", map[string]any{"ping": true})
	if err == nil {
		t.Fatal("doJSON returned no error for a provider that never responds")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("doJSON took %v, want the header deadline to fire in ~50ms", elapsed)
	}
	if got := requestError(ctx, err, generateTimeout).Error(); !strings.Contains(got, "timed out") {
		t.Errorf("requestError = %q, want a timeout message", got)
	}
}

func TestDoJSONCancellation(t *testing.T) {
	server := blockingServer(t)

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)

	done := make(chan error, 1)
	go func() {
		_, _, err := doJSON(ctx, http.MethodPost, server.URL, "", map[string]any{"ping": true})
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("doJSON returned no error after cancellation")
		}
		if got := requestError(ctx, err, generateTimeout).Error(); got != "Request cancelled." {
			t.Errorf("requestError = %q, want %q", got, "Request cancelled.")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("doJSON did not return after cancellation")
	}
}

func TestDoJSONResponseBodyLimit(t *testing.T) {
	oversized := bytes.Repeat([]byte("a"), maxResponseBytes+1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(oversized)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), generateTimeout)
	defer cancel()

	_, _, err := doJSON(ctx, http.MethodGet, server.URL, "", nil)
	if !errors.Is(err, errResponseTooLarge) {
		t.Fatalf("err = %v, want %v", err, errResponseTooLarge)
	}
}
