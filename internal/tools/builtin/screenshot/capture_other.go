//go:build !windows

package screenshot

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func listDisplaysNative() ([]DisplayInfo, error) {
	return []DisplayInfo{{
		Index:     0,
		Name:      "主显示器",
		X:         0,
		Y:         0,
		Width:     0,
		Height:    0,
		IsPrimary: true,
	}}, nil
}

func captureRegionWithOverlay(ctx context.Context, setCancel func(func()), autoConfirm bool) (*CaptureResult, error) {
	_ = setCancel
	_ = autoConfirm
	return runExternalCapture(ctx, true)
}

func captureRegionWithPayload(ctx context.Context, setCancel func(func()), p *Payload) (*CaptureResult, bool, bool, error) {
	_ = p
	res, err := captureRegionWithOverlay(ctx, setCancel, false)
	return res, false, false, err
}

func captureScreenRect(displayIndex int) (*CaptureResult, error) {
	_ = displayIndex
	return runExternalCapture(context.Background(), false)
}

func captureScrollWithOverlay(ctx context.Context, setCancel func(func()), scrollMode string) (*CaptureResult, error) {
	_ = ctx
	_ = setCancel
	_ = scrollMode
	return nil, errors.New("滚动长截屏目前仅支持 Windows 桌面环境")
}

func runExternalCapture(ctx context.Context, region bool) (*CaptureResult, error) {
	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("toolbox_shot_%d.png", os.Getpid()))
	defer os.Remove(tmpFile)

	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		args := []string{"-x", tmpFile}
		if region {
			args = []string{"-i", "-x", tmpFile}
		}
		cmd = exec.CommandContext(ctx, "screencapture", args...)
	} else {
		if region {
			if lp, err := exec.LookPath("gnome-screenshot"); err == nil {
				cmd = exec.CommandContext(ctx, lp, "-a", "-f", tmpFile)
			} else if lp, err := exec.LookPath("import"); err == nil {
				cmd = exec.CommandContext(ctx, lp, tmpFile)
			}
		} else {
			if lp, err := exec.LookPath("gnome-screenshot"); err == nil {
				cmd = exec.CommandContext(ctx, lp, "-f", tmpFile)
			} else if lp, err := exec.LookPath("import"); err == nil {
				cmd = exec.CommandContext(ctx, lp, "-window", "root", tmpFile)
			}
		}
	}
	if cmd == nil {
		return nil, errors.New("当前系统缺少可用截图命令行工具（gnome-screenshot / import）")
	}
	if err := cmd.Run(); err != nil {
		if _, statErr := os.Stat(tmpFile); os.IsNotExist(statErr) {
			return &CaptureResult{Cancelled: true}, nil
		}
		return nil, fmt.Errorf("截屏失败: %w", err)
	}
	f, err := os.Open(tmpFile)
	if err != nil {
		return &CaptureResult{Cancelled: true}, nil
	}
	defer f.Close()
	decoded, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("读取截图文件失败: %w", err)
	}
	b := decoded.Bounds()
	nrgba := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			nrgba.Set(x, y, decoded.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	dataURL, err := encodeNRGBAToDataURL(nrgba)
	if err != nil {
		return nil, err
	}
	return &CaptureResult{
		Cancelled: false,
		DataURL:   dataURL,
		Width:     b.Dx(),
		Height:    b.Dy(),
	}, nil
}

func writeImageToClipboardNative(img image.Image) error {
	if runtime.GOOS != "darwin" {
		return errors.New("当前平台暂不支持原生写入图像到剪贴板，请使用「保存图片」或「转 Base64」")
	}
	if img == nil || img.Bounds().Empty() {
		return errors.New("剪贴板图片不能为空")
	}
	tmpFile, err := os.CreateTemp("", "toolbox_clip_*.png")
	if err != nil {
		return fmt.Errorf("创建临时剪贴板文件失败: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if err := png.Encode(tmpFile, img); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("PNG 编码失败: %w", err)
	}
	_ = tmpFile.Close()

	script := fmt.Sprintf(`set the clipboard to (read (POSIX file %q) as «class PNGf»)`, tmpPath)
	if out, err := exec.Command("osascript", "-e", script).CombinedOutput(); err != nil {
		return fmt.Errorf("写入 macOS 剪贴板失败: %s (%w)", string(out), err)
	}
	return nil
}

func pinImageNative(img image.Image, x, y int) error {
	_, _, _ = img, x, y
	return errors.New("桌面置顶贴图目前仅支持 Windows 桌面环境")
}

func closeAllPinWindows() {}

func snapshotProcessWindowState() (uintptr, bool) { return 0, false }

func restoreWindowMinimizedQuietly(hwnd uintptr) { _ = hwnd }
