package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	rt "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	// ── Menu Bar ────────────────────────────────────────────────

	AppMenu := menu.NewMenu()

	// if goruntime.GOOS == "darwin" {
	// 	AppMenu.Append(menu.AppMenu())
	// }

	// File menu
	FileMenu := AppMenu.AddSubmenu("File")
	FileMenu.AddText("Minimize", keys.CmdOrCtrl("m"), func(_ *menu.CallbackData) {
		rt.WindowMinimise(app.ctx)
	})
	FileMenu.AddText("Maximize", nil, func(_ *menu.CallbackData) {
		rt.WindowToggleMaximise(app.ctx)
	})
	FileMenu.AddText("Restart", keys.Combo("r", keys.CmdOrCtrlKey, keys.ShiftKey), func(_ *menu.CallbackData) {
		rt.EventsEmit(app.ctx, "app:restart")
	})
	FileMenu.AddSeparator()
	FileMenu.AddText("Quit", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		rt.Quit(app.ctx)
	})

	// Terminal menu
	TerminalMenu := AppMenu.AddSubmenu("Terminal")
	TerminalMenu.AddText("Terminal Info", nil, func(_ *menu.CallbackData) {
		rt.EventsEmit(app.ctx, "show:terminal-info")
	})
	TerminalMenu.AddSeparator()
	TerminalMenu.AddText("Reset Terminal", nil, func(_ *menu.CallbackData) {
		app.ResetTerminal()
	})

	// Server menu
	ServerMenu := AppMenu.AddSubmenu("Server")
	ServerMenu.AddText("Rediscover", keys.CmdOrCtrl("d"), func(_ *menu.CallbackData) {
		app.Rediscover()
	})
	ServerMenu.AddText("Connect Manually...", keys.CmdOrCtrl("l"), func(_ *menu.CallbackData) {
		app.ShowManualConnect()
	})
	ServerMenu.AddSeparator()
	ServerMenu.AddText("Copy Server URL", keys.Combo("c", keys.CmdOrCtrlKey, keys.ShiftKey), func(_ *menu.CallbackData) {
		app.CopyServerURL()
	})
	ServerMenu.AddText("Forget Saved Server", nil, func(_ *menu.CallbackData) {
		app.ForgetServer()
	})

	// View menu
	ViewMenu := AppMenu.AddSubmenu("View")
	ViewMenu.AddText("Toggle Fullscreen", keys.Key("F11"), func(_ *menu.CallbackData) {
		app.ToggleFullscreen()
	})
	ViewMenu.AddText("Reload", keys.CmdOrCtrl("F5"), func(_ *menu.CallbackData) {
		app.ReloadPage()
	})
	ViewMenu.AddSeparator()
	ViewMenu.AddText("Zoom In", keys.CmdOrCtrl("="), func(_ *menu.CallbackData) {
		rt.EventsEmit(app.ctx, "view:zoom-in")
	})
	ViewMenu.AddText("Zoom Out", keys.CmdOrCtrl("-"), func(_ *menu.CallbackData) {
		rt.EventsEmit(app.ctx, "view:zoom-out")
	})
	ViewMenu.AddText("Reset Zoom", keys.CmdOrCtrl("0"), func(_ *menu.CallbackData) {
		rt.EventsEmit(app.ctx, "view:zoom-reset")
	})

	// ── Application ─────────────────────────────────────────────

	err := wails.Run(&options.App{
		Title:      "MATSware POS",
		Width:      1280,
		Height:     800,
		Fullscreen: false,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
		Menu: AppMenu,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 15, G: 17, B: 23, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
