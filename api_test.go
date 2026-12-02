package main

import (
	"net/http"
	"strings"
	"testing"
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
