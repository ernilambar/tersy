package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeOpenTestFile(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	return path
}

func TestReadTextFile(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		want    string
		wantErr string
	}{
		{name: "plain", data: []byte("hello\nworld"), want: "hello\nworld"},
		{name: "strips byte order mark", data: []byte("\uFEFFhello"), want: "hello"},
		{name: "normalizes line endings", data: []byte("a\r\nb\rc"), want: "a\nb\nc"},
		{name: "rejects binary", data: []byte("a\x00b"), wantErr: "File does not look like text."},
		{name: "rejects invalid UTF-8", data: []byte{0xff, 0xfe}, wantErr: "File is not valid UTF-8 text."},
		{name: "rejects empty", data: []byte{}, wantErr: "File is empty."},
		{name: "rejects whitespace", data: []byte(" \n\t"), wantErr: "File is empty."},
		{
			name:    "rejects oversized",
			data:    bytes.Repeat([]byte("a"), maxOpenFileBytes+1),
			wantErr: "File is too large to open.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readTextFile(writeOpenTestFile(t, tt.data))
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("readTextFile() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("readTextFile() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("readTextFile() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadTextFileMissing(t *testing.T) {
	if _, err := readTextFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("readTextFile() = nil error for a missing file")
	}
}
