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
		if startupTool == "web-browser" {
			// 内嵌网页浏览器专属小窗口：默认手机精致比例，并允许极窄/小尺寸自由拖动缩放
			width = 460
			height = 780
			minWidth = 240
			minHeight = 160
		} else {
			width = 1120
			height = 760
			minWidth = 480
			minHeight = 360
		}
	}

	// Create application with options
	err := wails.Run(&options.App{
		Title:     title,
		Width:     width,
		Height:    height,
		Frameless: true,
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
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableFramelessWindowDecorations: false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
