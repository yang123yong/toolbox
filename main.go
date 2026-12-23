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

	"toolbox/internal/applog"
	"toolbox/internal/ipc"
	"toolbox/internal/userstore"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	if runtime.GOOS != "windows" {
		for _, arg := range os.Args {
			trimmed := strings.Trim(strings.TrimSpace(arg), `"`)
			if trimmed == "--pet" || trimmed == "-pet" || trimmed == "--tool=pet" {
				// 1. 彻底禁用 WebKit 硬件加速合成层（Ubuntu 22.04 WebKitGTK 4.0 消除 FBO 脏帧残留核心）
				os.Setenv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
				// 2. 兼容 2.42+ 版本禁用 DMABuf 渲染器
				os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
				// 3. 强制走 X11/XWayland，确保 AlwaysOnTop、无边框与透明窗口位置控制稳定
				os.Setenv("GDK_BACKEND", "x11")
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

	// 文件日志初始化（失败不影响启动，仅退化到无文件日志）
	initAppLog()
	applog.Info("应用启动",
		"tool", startupTool,
		"action", startupAction,
		"petMode", isPetMode,
		"hasFile", startupFile != "",
	)

	// 单实例校验与跨进程多选文件转发：
	// 需求2：桌宠单实例，若桌宠已在运行，唤醒已有桌宠并直接退出
	if isPetMode {
		SetPetAppIdentity()
		if ActivateWindowByTitle("Desktop Pet") {
			applog.Info("桌宠已在运行，唤醒已有实例")
			_ = applog.Close()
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
			applog.Info("文件已转发给已有实例", "tool", startupTool, "action", startupAction)
			_ = applog.Close()
			return
		}
		if ipcInst != nil {
			defer ipcInst.Close()
		}
	} else if startupTool == "" {
		// 需求3：主工具箱单实例，若主窗口已在运行，激活置顶并不再重复打开
		if ActivateWindowByTitle("Toolbox 工具箱") {
			applog.Info("主窗口已在运行，唤醒已有实例")
			_ = applog.Close()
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
	windowStartState := options.Normal
	bgColour := &options.RGBA{R: 27, G: 38, B: 54, A: 255}
	webviewTransparent := false
	linuxGpuPolicy := linux.WebviewGpuPolicyOnDemand
	programName := "toolbox"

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
		// 关键修复：桌宠小窗口强制禁用 GPU 加速合成，回退到纯 Cairo 软渲染，彻底根治 FBO/ToDesk 脏矩形残影
		linuxGpuPolicy = linux.WebviewGpuPolicyNever
		// 与主工具箱进程隔离 ProgramName，避免被 Mutter 归为同一应用实例或争抢 WebKit 显卡上下文
		programName = "toolbox-pet"
		if runtime.GOOS != "windows" {
			os.Setenv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
			os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
			os.Setenv("GDK_BACKEND", "x11")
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

		if baseToolID == "tcp-debugger" && subMode != "" {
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
	} else {
		width, height, windowStartState = loadMainWindowBounds(width, height, minWidth, minHeight)
	}

	// Create application with options
	err := wails.Run(&options.App{
		Title:            title,
		Width:            width,
		Height:           height,
		Frameless:        true,
		MinWidth:         minWidth,
		MinHeight:        minHeight,
		WindowStartState: windowStartState,
		AlwaysOnTop:      alwaysOnTop,
		// 启用 Wails 文件拖放：WebView2 的 HTML5 drop 拿不到文件绝对路径，需由 Wails 转发
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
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
			} else {
				SetMainWindowIcon()
			}
		},
		OnBeforeClose: func(ctx context.Context) bool {
			if !isPetMode && startupTool == "" && app != nil {
				_ = app.SaveMainWindowBounds()
			}
			return false
		},
		OnShutdown: app.shutdown,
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
			ProgramName:         programName,
		},
	})

	if err != nil {
		applog.Error("wails.Run 异常退出", "err", err.Error())
		println("Error:", err.Error())
	}
	applog.Info("应用主循环结束")
	_ = applog.Close()
}

// initAppLog 初始化文件日志目录，优先使用用户数据目录（支持 TOOLBOX_DATA_DIR 覆盖），
// 获取失败时回退到系统配置目录，再不行退回临时目录，确保不阻断应用启动。
func initAppLog() {
	dir, err := userstore.Dir()
	if err != nil || dir == "" {
		if base, cfgErr := os.UserConfigDir(); cfgErr == nil {
			dir = filepath.Join(base, "Toolbox")
		} else {
			dir = os.TempDir()
		}
	}
	if initErr := applog.Init(filepath.Join(dir, "logs")); initErr != nil {
		println("init app log failed:", initErr.Error())
	}
}
