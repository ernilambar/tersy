package main

import (
	"embed"
	"log"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	state := readWindowState()
	width, height := windowDimensions(state)

	app := application.New(application.Options{
		Name:        "Nota",
		Description: "Proofread and rewrite text via an OpenAI-compatible API",
		Services: []application.Service{
			application.NewService(&NotaService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Menu.Set(buildMenu(app))

	windowOptions := application.WebviewWindowOptions{
		Name:      "main",
		Title:     "Nota",
		Width:     width,
		Height:    height,
		MinWidth:  minWindowWidth,
		MinHeight: minWindowHeight,
		URL:       "/",
	}
	if state.HasPosition {
		windowOptions.InitialPosition = application.WindowXY
		windowOptions.X = state.X
		windowOptions.Y = state.Y
	}
	window := app.Window.NewWithOptions(windowOptions)
	// StartState zooms before the window is on screen and the initial
	// position then undoes it, so restore the mode once the window is shown.
	if state.Fullscreen || state.Maximised {
		var restoreMode sync.Once
		window.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
			restoreMode.Do(func() {
				if state.Fullscreen {
					window.Fullscreen()
				} else {
					window.Maximise()
				}
			})
		})
	}
	if state.HasPosition {
		app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
			ensureWindowOnScreen(app, window)
		})
	}

	// macOS animates fullscreen for longer than the save delay, so ignore
	// bounds for the whole transition rather than trusting IsFullscreen.
	var inFullscreen atomic.Bool
	window.OnWindowEvent(events.Mac.WindowWillEnterFullScreen, func(*application.WindowEvent) {
		inFullscreen.Store(true)
	})
	window.OnWindowEvent(events.Mac.WindowDidExitFullScreen, func(*application.WindowEvent) {
		inFullscreen.Store(false)
	})

	tracker := newWindowStateTracker(state, func() (WindowState, bool) {
		if window.IsMinimised() {
			return WindowState{}, false
		}
		if inFullscreen.Load() || window.IsFullscreen() {
			return WindowState{Fullscreen: true}, true
		}
		if window.IsMaximised() {
			return WindowState{Maximised: true}, true
		}
		bounds := window.Bounds()
		return WindowState{
			Width:       bounds.Width,
			Height:      bounds.Height,
			X:           bounds.X,
			Y:           bounds.Y,
			HasPosition: true,
		}, true
	})
	window.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		tracker.schedule()
	})
	window.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		tracker.schedule()
	})
	window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		tracker.settle()
	})
	app.OnShutdown(tracker.flush)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// buildMenu replaces the default Wails menu with the app's own commands. Menu
// actions cross the process boundary as events so the frontend stays the single
// owner of UI state.
func buildMenu(app *application.App) *application.Menu {
	menu := app.Menu.New()

	appMenu := menu.AddSubmenu("Nota")
	appMenu.AddRole(application.About)
	appMenu.AddSeparator()
	appMenu.Add("Settings…").
		SetAccelerator("CmdOrCtrl+,").
		OnClick(func(*application.Context) { app.Event.Emit("app:settings") })
	appMenu.AddSeparator()
	appMenu.AddRole(application.ServicesMenu)
	appMenu.AddSeparator()
	appMenu.AddRole(application.Hide)
	appMenu.AddRole(application.HideOthers)
	appMenu.AddRole(application.UnHide)
	appMenu.AddSeparator()
	appMenu.AddRole(application.Quit)

	fileMenu := menu.AddSubmenu("File")
	fileMenu.Add("Open…").
		SetAccelerator("CmdOrCtrl+O").
		OnClick(func(*application.Context) { promptOpenTextFile(app) })
	fileMenu.Add("New").
		SetAccelerator("CmdOrCtrl+N").
		OnClick(func(*application.Context) { app.Event.Emit("app:new") })
	fileMenu.AddSeparator()
	fileMenu.AddRole(application.CloseWindow)

	editMenu := menu.AddSubmenu("Edit")
	editMenu.AddRole(application.Undo)
	editMenu.AddRole(application.Redo)
	editMenu.AddSeparator()
	editMenu.AddRole(application.Cut)
	editMenu.AddRole(application.Copy)
	editMenu.AddRole(application.Paste)
	editMenu.AddRole(application.PasteAndMatchStyle)
	editMenu.AddRole(application.Delete)
	editMenu.AddRole(application.SelectAll)
	editMenu.AddSeparator()
	editMenu.AddRole(application.SpeechMenu)

	actionsMenu := menu.AddSubmenu("Actions")
	actionsMenu.Add("Generate").
		SetAccelerator("CmdOrCtrl+Return").
		OnClick(func(*application.Context) { app.Event.Emit("app:generate") })
	actionsMenu.Add("Copy Output").
		SetAccelerator("CmdOrCtrl+Shift+C").
		OnClick(func(*application.Context) { app.Event.Emit("app:copy-output") })

	windowMenu := menu.AddSubmenu("Window")
	windowMenu.AddRole(application.Minimise)
	windowMenu.AddRole(application.Zoom)
	windowMenu.AddSeparator()
	windowMenu.AddRole(application.Front)

	return menu
}
