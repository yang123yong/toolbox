package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/ai"
	"toolbox/internal/applog"
	"toolbox/internal/ipc"
	"toolbox/internal/license"
	"toolbox/internal/tools"
	"toolbox/internal/tools/builtin"
	"toolbox/internal/userstore"
)

// App struct
type App struct {
	ctx              context.Context
	registry         *tools.Registry
	startupTool      string
	startupFile      string
	startupAction    string
	startupFiles     []string
	aiService        *ai.Service
	screenshotHotkey *globalHotkeyListener
	mu               sync.Mutex
}

// NewApp creates a new App application struct
func NewApp(startupTool, startupFile, startupAction string) *App {
	// 初始化工具模块注册中心，并注册全部内置工具模块
	registry := tools.NewRegistry()
	builtin.RegisterAll(registry)

	var files []string
	if startupFile != "" {
		files = append(files, startupFile)
	}

	return &App{
		registry:      registry,
		startupTool:   startupTool,
		startupFile:   startupFile,
		startupAction: startupAction,
		startupFiles:  files,
		aiService:     ai.NewService(),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()
	applog.Info("应用初始化完成", "tool", a.startupTool, "tools", len(a.registry.List()))

	if a.startupTool == "pet" {
		go func() {
			for i := 0; i < 15; i++ {
				time.Sleep(100 * time.Millisecond)
				if SetPetWindowIcon() {
					break
				}
			}
		}()
		return
	}
	// 主窗口及各独立工具窗口在首帧显现后补设显式 ICON_BIG/GCLP_HICON，防止任务栏显示空白白板图标
	go func() {
		for i := 0; i < 20; i++ {
			time.Sleep(100 * time.Millisecond)
			if SetMainWindowIcon() {
				break
			}
		}
	}()
	if a.startupTool == "" || a.startupTool == "screenshot" {
		a.screenshotHotkey = startGlobalScreenshotHotkey(func() {
			a.TriggerScreenshotHotkey()
		})
	}
}

// TriggerScreenshotHotkey 由全局快捷键 Alt+Q 或前端快捷键触发，广播至前端开启框选截屏
func (a *App) TriggerScreenshotHotkey() {
	if a.registry != nil {
		if t, ok := a.registry.Get("screenshot"); ok {
			if capChecker, ok := t.(interface{ IsCapturing() bool }); ok && capChecker.IsCapturing() {
				return
			}
		}
	}
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		runtime.EventsEmit(ctx, "toolbox:hotkey-screenshot", map[string]any{
			"mode":     "region",
			"shortcut": "Alt+Q",
		})
	}
}

// GetScreenshotHotkeyStatus 返回全局截屏快捷键 Alt+Q 的注册状态
func (a *App) GetScreenshotHotkeyStatus() map[string]any {
	return a.screenshotHotkey.Status()
}

// shutdown flushes and closes active tools and the local SQLite configuration store gracefully.
func (a *App) shutdown(ctx context.Context) {
	applog.Info("应用开始退出", "tool", a.startupTool)
	if a.screenshotHotkey != nil {
		a.screenshotHotkey.Close()
		a.screenshotHotkey = nil
	}
	if a.registry != nil {
		a.registry.CloseAll()
	}
	_ = userstore.CloseDB()
	applog.Info("应用退出完成")
}

// GetStartupTool 返回启动时指定的工具ID，若为空字符串则表示默认主窗口
func (a *App) GetStartupTool() string {
	return a.startupTool
}

// GetStartupFile 返回通过命令行或右键菜单传入的待打开文件路径（单次消费）
func (a *App) GetStartupFile() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.startupFile
	a.startupFile = ""
	return f
}

// GetStartupAction 返回通过命令行传入的启动动作（如 compress, extract, open）（单次消费）
func (a *App) GetStartupAction() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	act := a.startupAction
	a.startupAction = ""
	return act
}

// GetStartupFiles 返回多选启动或 IPC 转发的文件列表（单次消费）
func (a *App) GetStartupFiles() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	res := make([]string, len(a.startupFiles))
	copy(res, a.startupFiles)
	a.startupFiles = nil
	return res
}

// GetStartupParams 返回完整的启动参数字典并重置，供专用工具初始化消费
func (a *App) GetStartupParams() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()

	files := make([]string, len(a.startupFiles))
	copy(files, a.startupFiles)

	params := map[string]any{
		"tool":   a.startupTool,
		"file":   a.startupFile,
		"action": a.startupAction,
		"files":  files,
	}
	a.startupFile = ""
	a.startupAction = ""
	a.startupFiles = nil
	return params
}

// OnIncomingPayload 由 IPC 监听协程调用，接收由外部实例转发过来的新文件
func (a *App) OnIncomingPayload(p ipc.ForwardPayload) {
	a.mu.Lock()
	if p.File != "" {
		a.startupFiles = append(a.startupFiles, p.File)
	}
	ctx := a.ctx
	a.mu.Unlock()

	applog.Info("收到跨进程转发载荷", "tool", p.Tool, "action", p.Action)

	// 激活置顶对应工具窗口
	if p.Tool == "archiver" {
		ActivateWindowByTitle("压缩与解压 - Toolbox")
	} else if p.Tool == "code-editor" {
		ActivateWindowByTitle("代码与文件编辑器 - Toolbox")
	} else {
		ActivateWindowByTitle("Toolbox 工具箱")
	}

	// 触发前端实时事件通知
	if ctx != nil {
		runtime.EventsEmit(ctx, "toolbox:incoming-file", map[string]any{
			"tool":   p.Tool,
			"action": p.Action,
			"file":   p.File,
		})
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// ListTools 返回全部已注册工具模块的元信息，前端据此渲染侧边栏导航。
func (a *App) ListTools() []tools.Info {
	return a.registry.List()
}

// ListCategories 返回工具分类注册表，前端据此渲染侧边栏导航骨架。
// 分类 key 只在 Go 侧定义一次，避免前端写错 key 导致工具从导航中消失。
func (a *App) ListCategories() []tools.CategoryMeta {
	return a.registry.ListCategories()
}

// RunTool 执行指定工具模块。
// id 为工具唯一标识（见 tools.Info.ID），payload 为 JSON 字符串形式的参数。
// 日志只记录工具 ID、耗时与错误文本，不记录 payload（可能包含连接密码等敏感信息）。
func (a *App) RunTool(id string, payload string) (any, error) {
	status := license.Default().GetStatus()
	if !status.CanUse {
		return nil, fmt.Errorf("软件许可证已过期或未激活: %s", status.Message)
	}

	start := time.Now()
	result, err := a.registry.Run(a.ctx, id, payload)
	elapsed := time.Since(start)
	if err != nil {
		applog.Error("工具执行失败", "tool", id, "durationMs", elapsed.Milliseconds(), "err", err.Error())
		return nil, err
	}
	if elapsed >= 2*time.Second {
		applog.Warn("工具执行耗时较长", "tool", id, "durationMs", elapsed.Milliseconds())
	}
	return result, nil
}
