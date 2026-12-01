package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	width, height := windowDimensions(readWindowState())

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

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     "Nota",
		Width:     width,
		Height:    height,
		MinWidth:  minWindowWidth,
		MinHeight: minWindowHeight,
		URL:       "/",
	})

	tracker := &windowSizeTracker{}
	window.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		if window.IsMaximised() || window.IsFullscreen() {
			return
		}
		tracker.record(window.Size())
	})
	window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		tracker.flush()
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
