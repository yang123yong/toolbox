package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	stdRuntime "runtime"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/applog"
)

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
	if err := cmd.Start(); err != nil {
		applog.Error("启动独立工具窗口失败", "target", id, "err", err.Error())
		return err
	}
	return nil
}

// RelaunchAsAdmin 自动触发 Windows UAC 弹窗以管理员身份重新拉起自身
func (a *App) RelaunchAsAdmin() error {
	err := relaunchElevated(a.startupTool)
	if err != nil {
		applog.Warn("以管理员身份重启失败", "err", err.Error())
	}
	return err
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
