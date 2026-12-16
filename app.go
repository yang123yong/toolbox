package main

import (
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	stdRuntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/ai"
	"toolbox/internal/ipc"
	"toolbox/internal/license"
	"toolbox/internal/pet"
	"toolbox/internal/tools"
	"toolbox/internal/tools/builtin"
	"toolbox/internal/userstore"
)

//go:embed all:docs
var embeddedDocs embed.FS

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
	a.ctx = ctx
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
	if a.screenshotHotkey != nil {
		a.screenshotHotkey.Close()
		a.screenshotHotkey = nil
	}
	if a.registry != nil {
		a.registry.CloseAll()
	}
	_ = userstore.CloseDB()
}

// GetStartupTool 返回启动时指定的工具ID，若为空字符串则表示默认主窗口
func (a *App) GetStartupTool() string {
	return a.startupTool
}

// GetStartupFile 返回通过命令行或右键菜单传入的待打开文件路径（单次消费）
func (a *App) GetStartupFile() string {
	f := a.startupFile
	a.startupFile = ""
	return f
}

// GetStartupAction 返回通过命令行传入的启动动作（如 compress, extract, open）（单次消费）
func (a *App) GetStartupAction() string {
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

func filterEnv(environ []string, dropKeys ...string) []string {
	drop := make(map[string]struct{}, len(dropKeys))
	for _, k := range dropKeys {
		drop[k] = struct{}{}
	}
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		k, _, _ := strings.Cut(kv, "=")
		if _, skip := drop[k]; !skip {
			out = append(out, kv)
		}
	}
	return out
}

// OpenToolInNewWindow 启动自身的一个独立进程，以独立窗口模式打开指定工具。
// 若 id 为空或 "home"，则打开常规主窗口；其他则通过 --tool=id 打开。
func (a *App) OpenToolInNewWindow(id string) error {
	// 需求3：若请求打开主菜单/主工具箱，且主窗口已在运行，直接唤醒置顶，绝不重复打开多个工具箱
	if id == "" || id == "home" {
		if ActivateWindowByTitle("Toolbox 工具箱") {
			return nil
		}
	}

	// 需求1 & 2：若请求打开桌宠，且桌宠已在运行，直接唤醒置顶
	if id == "pet" {
		if ActivateWindowByTitle("Desktop Pet") {
			return nil
		}
	}

	exe, err := os.Executable()
	if err != nil || strings.Contains(exe, "go-build") {
		if abs, absErr := filepath.Abs("toolbox.exe"); absErr == nil {
			if _, statErr := os.Stat(abs); statErr == nil {
				exe = abs
			}
		}
	}
	if absExe, absErr := filepath.Abs(exe); absErr == nil {
		exe = absExe
	}

	var cmd *exec.Cmd
	if id == "" || id == "home" {
		cmd = exec.Command(exe)
	} else if id == "pet" {
		cmd = exec.Command(exe, "--pet")
		if stdRuntime.GOOS != "windows" {
			// 1. 过滤掉可能冲突的旧环境变量，注入纯净的软渲染与 X11 环境变量
			cleanEnv := filterEnv(os.Environ(),
				"WEBKIT_DISABLE_COMPOSITING_MODE",
				"WEBKIT_DISABLE_DMABUF_RENDERER",
				"WEBKIT_DMABUF_RENDERER_FORCE_SHM",
				"GDK_BACKEND",
			)
			cmd.Env = append(cleanEnv,
				"WEBKIT_DISABLE_COMPOSITING_MODE=1",
				"WEBKIT_DISABLE_DMABUF_RENDERER=1",
				"GDK_BACKEND=x11",
			)
			// 2. 脱离父进程组/会话，使其运行上下文与终端直接启动完全一致
			detachPetProcess(cmd)
		}
	} else {
		cmd = exec.Command(exe, "--tool="+id)
	}
	cmd.Dir = filepath.Dir(exe)
	return cmd.Start()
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
func (a *App) RunTool(id string, payload string) (any, error) {
	status := license.Default().GetStatus()
	if !status.CanUse {
		return nil, fmt.Errorf("软件许可证已过期或未激活: %s", status.Message)
	}
	return a.registry.Run(a.ctx, id, payload)
}

// GetLicenseStatus 返回当前软件许可证状态（激活状态、试用剩余天数、机器码等）
func (a *App) GetLicenseStatus() license.LicenseStatus {
	return license.Default().GetStatus()
}

// ImportLicense 导入并验证 .lic 许可证文件内容
func (a *App) ImportLicense(content string) (license.LicenseStatus, error) {
	return license.Default().ImportLicense(content)
}

// RemoveLicense 清除当前已安装的许可证（重置为试用或未激活）
func (a *App) RemoveLicense() license.LicenseStatus {
	return license.Default().RemoveLicense()
}

// RelaunchAsAdmin 自动触发 Windows UAC 弹窗以管理员身份重新拉起自身
func (a *App) RelaunchAsAdmin() error {
	return relaunchElevated(a.startupTool)
}

// ReadDoc 读取指定相对路径的使用说明文档内容（限定在 docs 目录下，防止路径逃逸）。
// 优先尝试从本地磁盘读取（方便开发热调），如不存在则从嵌入二进制的 docs 读取（生产打包保证可用）。
func (a *App) ReadDoc(docPath string) (string, error) {
	cleanPath := filepath.ToSlash(filepath.Clean(docPath))
	if cleanPath == "." || strings.HasPrefix(cleanPath, "../") || cleanPath == ".." || !strings.HasPrefix(cleanPath, "docs/") {
		return "", fmt.Errorf("非法文档路径: %s", docPath)
	}

	// 1. 本地磁盘读取
	if data, err := os.ReadFile(cleanPath); err == nil {
		return string(data), nil
	}

	// 2. 嵌入式文件系统读取
	if data, err := embeddedDocs.ReadFile(cleanPath); err == nil {
		return string(data), nil
	}

	return "", fmt.Errorf("未找到文档: %s", docPath)
}

// OpenDocFile 使用系统默认程序在外部打开指定文档
func (a *App) OpenDocFile(docPath string) error {
	cleanPath := filepath.ToSlash(filepath.Clean(docPath))
	if cleanPath == "." || strings.HasPrefix(cleanPath, "../") || cleanPath == ".." || !strings.HasPrefix(cleanPath, "docs/") {
		return fmt.Errorf("非法文档路径: %s", docPath)
	}

	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return err
	}
	return openExternalPath(absPath, false)
}

// GetAIConfig 获取大模型全局配置
func (a *App) GetAIConfig() *ai.Config {
	return a.aiService.GetConfig()
}

// SaveAIConfig 保存大模型全局配置到磁盘
func (a *App) SaveAIConfig(cfg *ai.Config) error {
	return a.aiService.SaveConfig(cfg)
}

// TestAIConnection 测试当前或新配置的连通性
func (a *App) TestAIConnection(cfg *ai.Config) (string, error) {
	return a.aiService.TestConnection(cfg)
}

// AskAI 发送用户提示词与可选的 Base64 图片，获取大模型智能回复与情绪联动
func (a *App) AskAI(prompt string, imageBase64 string) (*ai.Response, error) {
	return a.aiService.Chat(prompt, imageBase64)
}

// AskPetAI attaches actual pet state to the companion conversation.
func (a *App) AskPetAI(prompt, imageBase64, petContext string) (*ai.Response, error) {
	return a.aiService.ChatWithContext(prompt, imageBase64, petContext)
}

// RecognizeScreenshotWithAI 调用已配置的多模态大模型对截图做高精度文字提取（不写入桌宠记忆）。
func (a *App) RecognizeScreenshotWithAI(imageBase64 string) (string, error) {
	return a.aiService.ExtractTextFromImage(imageBase64)
}

func (a *App) GetPetMemory() (*ai.PetMemory, error)       { return a.aiService.GetPetMemory() }
func (a *App) SavePetProfile(profile ai.PetProfile) error { return a.aiService.SavePetProfile(profile) }
func (a *App) ClearPetMemory(forgetProfile bool) error {
	return a.aiService.ClearPetMemory(forgetProfile)
}

// GetPetAttributes reads the shared pet save used by every window.
func (a *App) GetPetAttributes() (*pet.Snapshot, error) {
	return a.aiService.GetPetAttributes()
}

func (a *App) InteractWithPet(action string) (*pet.Interaction, error) {
	return a.aiService.InteractWithPet(action)
}

func (a *App) ClaimPetNeed() (*pet.NeedNotice, error) {
	return a.aiService.ClaimPetNeed()
}

func (a *App) UpdatePetReminders(prefs pet.ReminderPreferences) (*pet.Snapshot, error) {
	return a.aiService.UpdatePetReminders(prefs)
}

func (a *App) ClaimPetLifeEvent() (*pet.LifeClaim, error) {
	return a.aiService.ClaimPetLifeEvent()
}

func (a *App) RespondPetLifeEvent(id, choice string) (*pet.Interaction, error) {
	return a.aiService.RespondPetLifeEvent(id, choice)
}

func (a *App) SetPetLifeEventsEnabled(enabled bool) (*pet.Snapshot, error) {
	return a.aiService.SetPetLifeEventsEnabled(enabled)
}

// SelectImageDialog 打开系统原生文件选取对话框，安全选取本地图片并返回 Base64 Data URL
func (a *App) SelectImageDialog() (string, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择图片或截图",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "图片文件 (*.png;*.jpg;*.jpeg;*.webp;*.gif;*.bmp)",
				Pattern:     "*.png;*.jpg;*.jpeg;*.webp;*.gif;*.bmp",
			},
		},
	})
	if err != nil {
		return "", err
	}
	if file == "" {
		return "", nil
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("读取图片文件失败: %w", err)
	}

	if len(data) > 10*1024*1024 {
		return "", fmt.Errorf("图片过大，请选择 10MB 以内的图片")
	}

	ext := strings.ToLower(filepath.Ext(file))
	mimeType := "image/png"
	switch ext {
	case ".jpg", ".jpeg":
		mimeType = "image/jpeg"
	case ".webp":
		mimeType = "image/webp"
	case ".gif":
		mimeType = "image/gif"
	case ".bmp":
		mimeType = "image/bmp"
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return fmt.Sprintf("data:%s;base64,%s", mimeType, b64), nil
}

// DecidePetBehavior 根据当前系统与桌面情境，调用大模型决策下发桌宠的自主自言自语与动作
func (a *App) DecidePetBehavior(triggerReason string, extraContext string) *ai.PetBehaviorIntent {
	return a.aiService.DecidePetBehavior(triggerReason, extraContext)
}
