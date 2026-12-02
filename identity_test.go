package main

import (
	"os"
	"strings"
	"testing"
)

// configInfo returns a scalar from the info block in build/config.yml. The
// build file is parsed without a YAML dependency; only simple key/value lines
// are needed here.
func configInfo(t *testing.T, key string) string {
	t.Helper()
	raw, err := os.ReadFile("build/config.yml")
	if err != nil {
		t.Fatalf("read build/config.yml: %v", err)
	}
	inInfo := false
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if line == trimmed {
			inInfo = trimmed == "info:"
			continue
		}
		if !inInfo {
			continue
		}
		name, value, ok := strings.Cut(trimmed, ":")
		if !ok || strings.TrimSpace(name) != key {
			continue
		}
		return strings.Trim(strings.TrimSpace(value), `"`)
	}
	t.Fatalf("build/config.yml has no info.%s", key)
	return ""
}

func TestIdentityMatchesBuildConfig(t *testing.T) {
	if got := configInfo(t, "productName"); got != appName {
		t.Errorf("appName = %q, build/config.yml productName = %q", appName, got)
	}
	if got := configInfo(t, "productIdentifier"); got != appIdentifier {
		t.Errorf("appIdentifier = %q, build/config.yml productIdentifier = %q", appIdentifier, got)
	}
}
