package main

import (
	"context"
	"embed"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"toolbox/internal/ipc"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	if runtime.GOOS != "windows" {
		for _, arg := range os.Args {
			trimmed := strings.Trim(strings.TrimSpace(arg), `"`)
			if trimmed == "--pet" || trimmed == "-pet" || trimmed == "--tool=pet" {
				// 彻底禁用 DMABuf 渲染器，避免透明窗口的 GPU 共享显存残影叠加问题。
				// DISABLE 比 FORCE_SHM 更彻底：直接回退到软件渲染路径，
				// 不受父进程 WebKit GPU 进程共享状态的影响。
				os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
				// 保留 SHM 兼容标志，部分旧版 WebKit 只认此变量
				os.Setenv("WEBKIT_DMABUF_RENDERER_FORCE_SHM", "1")
				break
			}
		}
	}
}

func main() {
	var startupTool string
	var startupFile string
	var startupAction string
	isPetMode := false

	archiveExts := map[string]bool{
		".zip": true, ".tar": true, ".gz": true, ".tgz": true, ".bz2": true, ".tbz2": true,
	}

	for _, arg := range os.Args[1:] {
		trimmed := strings.Trim(strings.TrimSpace(arg), `"`)
		if trimmed == "" {
			continue
		}
		if trimmed == "--pet" || trimmed == "-pet" {
			isPetMode = true
			startupTool = "pet"
			continue
		}
		if strings.HasPrefix(trimmed, "--tool=") {
			startupTool = strings.TrimPrefix(trimmed, "--tool=")
			if startupTool == "pet" {
				isPetMode = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "--action=") {
			startupAction = strings.TrimPrefix(trimmed, "--action=")
			continue
		}
		// 如果参数是一个普通参数且是指向已存在文件或文件夹的路径（如右键菜单 "%1" 传入）
		if !strings.HasPrefix(trimmed, "-") {
			if absPath, err := filepath.Abs(trimmed); err == nil {
				startupFile = absPath
			} else {
				startupFile = trimmed
			}
		}
	}

	// 智能推断与补充 startupTool 和 startupAction
	if startupFile != "" {
		lowerExt := strings.ToLower(filepath.Ext(startupFile))
		isArchive := archiveExts[lowerExt]
		if info, err := os.Stat(startupFile); err == nil {
			if info.IsDir() {
				if startupTool == "" {
					startupTool = "archiver"
				}
				if startupAction == "" {
					startupAction = "compress"
				}
			} else {
				if startupTool == "" {
					if isArchive {
						startupTool = "archiver"
						if startupAction == "" {
							startupAction = "open"
						}
					} else {
						startupTool = "code-editor"
					}
				}
			}
		} else {
			if startupTool == "" {
				if isArchive {
					startupTool = "archiver"
					if startupAction == "" {
						startupAction = "open"
					}
				} else {
					startupTool = "code-editor"
				}
			}
		}
	}

	if startupTool == "archiver" && startupAction == "" && startupFile != "" {
		lowerExt := strings.ToLower(filepath.Ext(startupFile))
		if archiveExts[lowerExt] {
			startupAction = "open"
		} else {
			startupAction = "compress"
		}
	}

	var app *App

	// 单实例校验与跨进程多选文件转发：
	// 需求2：桌宠单实例，若桌宠已在运行，唤醒已有桌宠并直接退出
	if isPetMode {
		SetPetAppIdentity()
		if ActivateWindowByTitle("Desktop Pet") {
			return
		}
	} else if startupTool == "archiver" || startupTool == "code-editor" {
		// 针对压缩与解压 / 代码编辑器，当在资源管理器多选右键时，系统会并发拉起多个进程。
		// 通过 IPC 将文件转发给已有/首个实例，避免弹出十几个重复窗口。
		ipcInst, forwarded, err := ipc.TryForwardOrListen(startupTool, startupAction, startupFile, func(p ipc.ForwardPayload) {
			if app != nil {
				app.OnIncomingPayload(p)
			}
		})
		if err == nil && forwarded {
			// 文件已成功转发给已存在的主窗口，当前辅助进程退出
			return
		}
		if ipcInst != nil {
			defer ipcInst.Close()
		}
	} else if startupTool == "" {
		// 需求3：主工具箱单实例，若主窗口已在运行，激活置顶并不再重复打开
		if ActivateWindowByTitle("Toolbox 工具箱") {
			return
		}
	}

	// Create an instance of the app structure
	app = NewApp(startupTool, startupFile, startupAction)

	title := "Toolbox 工具箱"
	width := 1280
	height := 800
	minWidth := 1024
	minHeight := 680
	alwaysOnTop := false
	bgColour := &options.RGBA{R: 27, G: 38, B: 54, A: 255}
	webviewTransparent := false
	linuxGpuPolicy := linux.WebviewGpuPolicyOnDemand

	if isPetMode {
		startupTool = "pet"
		title = "Desktop Pet"
		width = 200
		height = 240
		minWidth = 160
		minHeight = 180
		alwaysOnTop = true
		bgColour = &options.RGBA{R: 0, G: 0, B: 0, A: 0}
		webviewTransparent = true
		linuxGpuPolicy = linux.WebviewGpuPolicyAlways
		if runtime.GOOS != "windows" {
			// 彻底禁用 DMABuf，避免与父进程 WebKit GPU 进程共享状态时的透明残影
			os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
			os.Setenv("WEBKIT_DMABUF_RENDERER_FORCE_SHM", "1")
		}
	} else if startupTool != "" {
		baseToolID := startupTool
		subMode := ""
		if strings.Contains(startupTool, ":") {
			parts := strings.SplitN(startupTool, ":", 2)
			baseToolID = parts[0]
			subMode = parts[1]
		}

		if t, ok := app.registry.Get(baseToolID); ok {
			title = t.Info().Name + " - Toolbox"
		}

		// 定制特定子模式窗口标题与窗口尺寸
		if baseToolID == "tcp-debugger" {
			if subMode == "client" {
				title = "TCP 客户端 - Toolbox"
			} else if subMode == "server" {
				title = "TCP 服务端 - Toolbox"
			}
		}

		if startupTool == "web-browser" {
			// 内嵌网页浏览器专属小窗口：默认手机精致比例，并允许极窄/小尺寸自由拖动缩放
			width = 460
			height = 780
			minWidth = 240
			minHeight = 160
		} else if baseToolID == "tcp-debugger" && subMode != "" {
			// 单独客户端/服务端窗口：优雅比例，适合左右分屏联动调试
			width = 1060
			height = 740
			minWidth = 520
			minHeight = 420
		} else {
			width = 1120
			height = 760
			minWidth = 480
			minHeight = 360
		}
	}

	// Create application with options
	err := wails.Run(&options.App{
		Title:       title,
		Width:       width,
		Height:      height,
		Frameless:   true,
		MinWidth:    minWidth,
		MinHeight:   minHeight,
		AlwaysOnTop: alwaysOnTop,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: bgColour,
		OnStartup: func(ctx context.Context) {
			app.startup(ctx)
			if isPetMode {
				setupLinuxPetTransparency()
			}
		},
		OnDomReady: func(ctx context.Context) {
			if isPetMode {
				setupLinuxPetTransparency()
			}
		},
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              webviewTransparent,
			WindowIsTranslucent:               isPetMode,
			DisableFramelessWindowDecorations: isPetMode,
			BackdropType:                      windows.None,
		},
		Linux: &linux.Options{
			WindowIsTranslucent: isPetMode,
			WebviewGpuPolicy:    linuxGpuPolicy,
			ProgramName:         "toolbox",
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
