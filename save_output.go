package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// eventSaveOutput asks the frontend to hand its current output to SaveOutput.
// The text lives in the frontend, so the menu cannot write the file directly.
const eventSaveOutput = "app:save-output"

// SaveOutput shows the native save panel and writes the output as plain text.
// It returns the saved path, or an empty string when the user cancels.
func (s *VerdyService) SaveOutput(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", errors.New("Nothing to save.")
	}

	app := application.Get()
	dialog := app.Dialog.SaveFile().
		SetFilename("untitled.txt").
		SetButtonText("Save")
	if window := app.Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}

	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", errors.New("Could not open the save dialog.")
	}
	if path == "" {
		return "", nil
	}

	// The macOS save panel does not enforce the dialog filter, so a name typed
	// without an extension would otherwise produce an extension-less file.
	path = textFilePath(path)
	if err := writeTextFile(path, text); err != nil {
		return "", errors.New("Could not save the file.")
	}
	return path, nil
}

func textFilePath(path string) string {
	if filepath.Ext(path) == "" {
		return path + ".txt"
	}
	return path
}

func writeTextFile(path, text string) error {
	return os.WriteFile(path, []byte(text), 0o644)
}
