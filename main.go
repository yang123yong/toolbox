package main

import (
	"embed"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	var startupTool string
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "--tool=") {
			startupTool = strings.TrimPrefix(arg, "--tool=")
			break
		}
	}

	// Create an instance of the app structure
	app := NewApp(startupTool)

	title := "Toolbox 工具箱"
	width := 1280
	height := 800
	minWidth := 1024
	minHeight := 680

	if startupTool != "" {
		width = 1120
		height = 760
		minWidth = 720
		minHeight = 520
	}

	// Create application with options
	err := wails.Run(&options.App{
		Title:     title,
		Width:     width,
		Height:    height,
		MinWidth:  minWidth,
		MinHeight: minHeight,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			Theme:                windows.Dark,
			CustomTheme: &windows.ThemeSettings{
				DarkModeTitleBar:  windows.RGB(27, 38, 54),
				DarkModeTitleText: windows.RGB(234, 240, 247),
				DarkModeBorder:    windows.RGB(42, 58, 83),
			},
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
