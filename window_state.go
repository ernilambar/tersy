package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	defaultWindowWidth   = 1100
	defaultWindowHeight  = 760
	minWindowWidth       = 720
	minWindowHeight      = 560
	windowStateSaveDelay = 500 * time.Millisecond
	// windowVisibleMargin is how much of the title bar must land on a work area
	// for a restored position to count as reachable.
	windowVisibleMargin = 100
)

type WindowState struct {
	Width       int  `json:"width"`
	Height      int  `json:"height"`
	X           int  `json:"x"`
	Y           int  `json:"y"`
	HasPosition bool `json:"hasPosition"`
	Maximised   bool `json:"maximised"`
	Fullscreen  bool `json:"fullscreen"`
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

// ensureWindowOnScreen centers the window when its restored position is no
// longer reachable, e.g. the display it was saved on is disconnected. Wails
// caches the screen list in a listener that races ApplicationStarted, so wait
// briefly for it.
func ensureWindowOnScreen(app *application.App, window *application.WebviewWindow) {
	screens := app.Screen.GetAll()
	for i := 0; i < 50 && len(screens) == 0; i++ {
		time.Sleep(20 * time.Millisecond)
		screens = app.Screen.GetAll()
	}
	if len(screens) == 0 {
		return
	}
	bounds := window.Bounds()
	for _, screen := range screens {
		if titleBarVisible(bounds, screen.WorkArea) {
			return
		}
	}
	window.Center()
}

// titleBarVisible reports whether the window's top edge sits inside the work
// area with at least windowVisibleMargin points of horizontal overlap.
func titleBarVisible(window, area application.Rect) bool {
	if window.Y < area.Y || window.Y > area.Y+area.Height-windowVisibleMargin {
		return false
	}
	overlap := min(window.X+window.Width, area.X+area.Width) - max(window.X, area.X)
	return overlap >= windowVisibleMargin
}

// windowStateTracker debounces window state writes. Bounds are sampled once
// events settle, not per event, so frames from zoom animations never land on
// disk. Zoomed and fullscreen samples only update the mode flags so the last
// normal bounds survive as the restore size; the sampler rejects minimised
// states outright.
type windowStateTracker struct {
	mu     sync.Mutex
	state  WindowState
	sample func() (WindowState, bool)
	timer  *time.Timer
}

func newWindowStateTracker(state WindowState, sample func() (WindowState, bool)) *windowStateTracker {
	return &windowStateTracker{state: state, sample: sample}
}

// schedule restarts the settle timer; call it on every move or resize.
func (t *windowStateTracker) schedule() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(windowStateSaveDelay, t.settle)
}

// settle samples the current state, keeps normal bounds or just the mode
// flags for zoomed/fullscreen windows, and writes the result.
func (t *windowStateTracker) settle() {
	// Sample outside the lock: it dispatches to the main thread.
	state, ok := t.sample()
	t.mu.Lock()
	if ok {
		if state.Maximised || state.Fullscreen {
			t.state.Maximised, t.state.Fullscreen = state.Maximised, state.Fullscreen
		} else if state.Width > 0 && state.Height > 0 {
			t.state = state
		}
	}
	t.mu.Unlock()
	t.flush()
}

// flush writes the last normal bounds without touching the window, so it is
// safe during shutdown.
func (t *windowStateTracker) flush() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
	if t.state.Width <= 0 || t.state.Height <= 0 {
		return
	}
	_ = writeWindowState(t.state)
}
