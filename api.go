package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// generateTimeout is the total budget for one chat completion. Streaming is
	// not used, so it covers connect, headers, and the whole response body.
	generateTimeout = 180 * time.Second
	// probeTimeout bounds the short calls that only verify connectivity.
	probeTimeout = 15 * time.Second
	// responseHeaderTimeout fails fast when a provider accepts the connection
	// but never starts responding. This is the most common way a request hangs.
	responseHeaderTimeout = 45 * time.Second
	tlsHandshakeTimeout   = 10 * time.Second
	// maxResponseBytes caps how much of a response body is read, so a broken or
	// hostile endpoint cannot exhaust memory.
	maxResponseBytes = 8 << 20
)

var errResponseTooLarge = errors.New("The provider response was too large.")

var httpClient = newHTTPClient()

// newHTTPClient clones the default transport so HTTP/2, proxying, and idle
// connection defaults are preserved, then adds the deadlines the default client
// does not have: without them a stalled connection blocks the call forever.
func newHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = responseHeaderTimeout
	transport.TLSHandshakeTimeout = tlsHandshakeTimeout
	return &http.Client{Transport: transport}
}

func chatCompletionsURL(endpoint string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if strings.HasSuffix(trimmed, "/chat/completions") {
		return trimmed
	}
	return trimmed + "/chat/completions"
}

func modelsURL(endpoint string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if strings.HasSuffix(trimmed, "/models") {
		return trimmed
	}
	return trimmed + "/models"
}

func endpointHost(endpoint string) string {
	trimmed := strings.TrimSpace(endpoint)
	if trimmed == "" {
		return ""
	}
	withoutScheme := trimmed
	if parts := strings.SplitN(trimmed, "://", 2); len(parts) == 2 {
		withoutScheme = parts[1]
	}
	host, _, _ := strings.Cut(withoutScheme, "/")
	return strings.TrimSpace(host)
}

// requiresSessionHeader reports whether target belongs to the provider that
// requires the x-opencode-session conversation identifier.
func requiresSessionHeader(target string) bool {
	host := strings.ToLower(endpointHost(target))
	if hostOnly, _, err := net.SplitHostPort(host); err == nil {
		host = hostOnly
	}
	return host == "opencode.ai" || strings.HasSuffix(host, ".opencode.ai")
}

var (
	requestSessionOnce  sync.Once
	requestSessionValue string
)

// requestSessionID returns a stable identifier for this app session. Verdy does
// not keep conversation history, so every request shares one identifier.
func requestSessionID() string {
	requestSessionOnce.Do(func() {
		var raw [16]byte
		if _, err := rand.Read(raw[:]); err != nil {
			requestSessionValue = strconv.FormatInt(time.Now().UnixNano(), 36)
			return
		}
		raw[6] = (raw[6] & 0x0f) | 0x40
		raw[8] = (raw[8] & 0x3f) | 0x80
		requestSessionValue = fmt.Sprintf("%x-%x-%x-%x-%x",
			raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16])
	})
	return requestSessionValue
}

func valueAt(value any, keys ...string) any {
	current := value
	for _, key := range keys {
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[key]
			if !ok {
				return nil
			}
			current = value
		case []any:
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(node) {
				return nil
			}
			current = node[index]
		default:
			return nil
		}
	}
	return current
}

func asString(value any) (string, bool) {
	text, ok := value.(string)
	return text, ok
}

func apiErrorMessage(body any, fallback string) string {
	paths := [][]string{
		{"error", "message"},
		{"message"},
		{"code"},
		{"error", "code"},
	}
	for _, path := range paths {
		if message, ok := asString(valueAt(body, path...)); ok {
			return message
		}
	}
	return fallback
}

func extractModelIDs(body any) []string {
	lists := make([][]any, 0, 3)
	if object, ok := body.(map[string]any); ok {
		if list, ok := object["data"].([]any); ok {
			lists = append(lists, list)
		}
		if list, ok := object["models"].([]any); ok {
			lists = append(lists, list)
		}
	}
	if list, ok := body.([]any); ok {
		lists = append(lists, list)
	}

	for _, list := range lists {
		ids := make([]string, 0, len(list))
		for _, item := range list {
			var id string
			var ok bool
			switch value := item.(type) {
			case map[string]any:
				id, ok = asString(value["id"])
				if !ok {
					id, ok = asString(value["name"])
				}
			case string:
				id, ok = value, true
			}
			id = strings.TrimSpace(id)
			if ok && id != "" {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			sort.Strings(ids)
			return slices.Compact(ids)
		}
	}

	return nil
}

func buildMeta(body any, settings Settings) map[string]any {
	meta := map[string]any{}

	model := strings.TrimSpace(settings.Model)
	if value, ok := asString(valueAt(body, "model")); ok {
		model = value
	}
	meta["model"] = map[string]any{"id": model}

	if host := endpointHost(settings.Endpoint); host != "" {
		meta["provider"] = map[string]any{"name": host}
	}

	if usage, ok := valueAt(body, "usage").(map[string]any); ok {
		tokens := map[string]any{}
		addToken := func(target, source string) {
			if number, ok := usage[source].(float64); ok {
				tokens[target] = int64(number)
			}
		}
		addToken("promptTokens", "prompt_tokens")
		addToken("completionTokens", "completion_tokens")
		addToken("totalTokens", "total_tokens")
		if len(tokens) > 0 {
			meta["token_usage"] = tokens
		}
	}

	return meta
}

func setRequestHeaders(request *http.Request, apiKey string, payload any) {
	if requiresSessionHeader(request.URL.String()) {
		request.Header.Set("x-opencode-session", requestSessionID())
	}
	if key := strings.TrimSpace(apiKey); key != "" {
		request.Header.Set("Authorization", "Bearer "+key)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
}

func doJSON(ctx context.Context, method, target, apiKey string, payload any) (bool, any, error) {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return false, nil, err
		}
		body = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return false, nil, err
	}
	setRequestHeaders(request, apiKey, payload)

	response, err := httpClient.Do(request)
	if err != nil {
		return false, nil, err
	}
	defer response.Body.Close()

	// Read one byte past the cap so an oversized body is detected instead of
	// silently truncated.
	raw, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return false, nil, err
	}
	if len(raw) > maxResponseBytes {
		return false, nil, errResponseTooLarge
	}

	var decoded any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &decoded)
	}

	return response.StatusCode >= 200 && response.StatusCode < 300, decoded, nil
}

// requestError turns a transport failure into a message the UI can show. A
// cancelled call and an expired deadline need different handling from a real
// network error, and the two are indistinguishable from err alone. budget is
// the deadline the caller applied and is used only to phrase the message.
func requestError(ctx context.Context, err error, budget time.Duration) error {
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return errors.New("Request cancelled.")
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("Request timed out after %s. The provider did not respond in time.", humanDuration(budget))
	}
	if errors.Is(err, errResponseTooLarge) {
		return err
	}
	return networkError(err)
}

func humanDuration(d time.Duration) string {
	if d >= time.Minute && d%time.Minute == 0 {
		minutes := int(d / time.Minute)
		if minutes == 1 {
			return "1 minute"
		}
		return fmt.Sprintf("%d minutes", minutes)
	}
	return d.String()
}

func networkError(err error) error {
	return errors.New("Network error: " + err.Error())
}
