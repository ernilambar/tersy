package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	defaultWindowWidth  = 1100
	defaultWindowHeight = 760
	minWindowWidth      = 720
	minWindowHeight     = 560
	windowSizeSaveDelay = 500 * time.Millisecond
)

type WindowState struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func windowStatePath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "window.json"), nil
}

func readWindowState() WindowState {
	path, err := windowStatePath()
	if err != nil {
		return WindowState{}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return WindowState{}
	}
	var state WindowState
	if err := json.Unmarshal(raw, &state); err != nil {
		return WindowState{}
	}
	return state
}

func writeWindowState(state WindowState) error {
	path, err := windowStatePath()
	if err != nil {
		return err
	}
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return errors.New("Could not create config directory: " + err.Error())
	}
	if err := os.Chmod(parent, 0o700); err != nil {
		return errors.New("Could not secure config directory: " + err.Error())
	}

	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return errors.New("Could not encode window state: " + err.Error())
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		return errors.New("Could not write window state: " + err.Error())
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return errors.New("Could not secure window state file: " + err.Error())
	}
	return nil
}

// windowDimensions returns the size to open with, falling back to the defaults
// for missing values and clamping to the minimum window size.
func windowDimensions(state WindowState) (int, int) {
	width, height := state.Width, state.Height
	if width <= 0 {
		width = defaultWindowWidth
	} else if width < minWindowWidth {
		width = minWindowWidth
	}
	if height <= 0 {
		height = defaultWindowHeight
	} else if height < minWindowHeight {
		height = minWindowHeight
	}
	return width, height
}

// windowSizeTracker debounces window size writes and keeps the last normal
// (non-maximised, non-fullscreen) size for the final flush on shutdown.
type windowSizeTracker struct {
	mu     sync.Mutex
	width  int
	height int
	timer  *time.Timer
}

func (t *windowSizeTracker) record(width, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.width, t.height = width, height
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(windowSizeSaveDelay, t.flush)
}

func (t *windowSizeTracker) flush() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
	if t.width <= 0 || t.height <= 0 {
		return
	}
	_ = writeWindowState(WindowState{Width: t.width, Height: t.height})
}
