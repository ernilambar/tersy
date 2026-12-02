package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// eventOpenFile carries a user-selected text file to the frontend. Menu
// actions stay events so the frontend remains the single owner of UI state.
const eventOpenFile = "app:open-file"

// maxOpenFileBytes bounds what the backend reads. The frontend enforces the
// real 20,000-character input limit, so this only stops pathological files.
const maxOpenFileBytes = 1 << 20

type OpenFileResult struct {
	OK      bool   `json:"ok"`
	Content string `json:"content,omitempty"`
	Message string `json:"message,omitempty"`
}

// promptOpenTextFile shows the native open panel and emits the file contents.
// A cancelled dialog emits nothing so the current task stays untouched.
func promptOpenTextFile(app *application.App) {
	dialog := app.Dialog.OpenFile().
		SetTitle("Open Text File").
		AddFilter("Text and Markdown", "*.txt;*.text;*.md;*.markdown").
		AllowsOtherFileTypes(true)
	if window := app.Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}

	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		app.Event.Emit(eventOpenFile, OpenFileResult{Message: "Could not open the file chooser."})
		return
	}
	if path == "" {
		return
	}

	content, err := readTextFile(path)
	if err != nil {
		app.Event.Emit(eventOpenFile, OpenFileResult{Message: err.Error()})
		return
	}
	app.Event.Emit(eventOpenFile, OpenFileResult{
		OK:      true,
		Content: content,
	})
}

// readTextFile loads a UTF-8 text file for the input pane. It rejects binary
// and oversized files instead of letting them fill the editor with garbage.
func readTextFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", errors.New("Could not read the file.")
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxOpenFileBytes+1))
	if err != nil {
		return "", errors.New("Could not read the file.")
	}
	if len(data) > maxOpenFileBytes {
		return "", errors.New("File is too large to open.")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", errors.New("File does not look like text.")
	}
	if !utf8.Valid(data) {
		return "", errors.New("File is not valid UTF-8 text.")
	}

	text := strings.TrimPrefix(string(data), "\uFEFF")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if strings.TrimSpace(text) == "" {
		return "", errors.New("File is empty.")
	}
	return text, nil
}
