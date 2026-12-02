package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTextFilePath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "adds extension", path: "/tmp/output", want: "/tmp/output.txt"},
		{name: "keeps text extension", path: "/tmp/output.txt", want: "/tmp/output.txt"},
		{name: "keeps other extension", path: "/tmp/notes.md", want: "/tmp/notes.md"},
		{name: "keeps compound extension", path: "/tmp/archive.tar.gz", want: "/tmp/archive.tar.gz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := textFilePath(tt.path); got != tt.want {
				t.Fatalf("textFilePath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestWriteTextFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	text := "First line\nSecond line\n"

	if err := writeTextFile(path, text); err != nil {
		t.Fatalf("writeTextFile() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(data) != text {
		t.Fatalf("saved file = %q, want %q", data, text)
	}
}

func TestWriteTextFileMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "output.txt")
	if err := writeTextFile(path, "text"); err == nil {
		t.Fatal("writeTextFile() = nil error for a missing directory")
	}
}
