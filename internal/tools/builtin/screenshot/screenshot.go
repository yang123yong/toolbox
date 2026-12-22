package screenshot

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/tools"
)

type Tool struct {
	mu          sync.Mutex
	activeCtx   context.Context
	activeClose func()
}

func New() *Tool {
	return &Tool{}
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "屏幕截图",
		Description: "原生框选/长截屏、离线 OCR 文字识别与图像标注工具：支持桌面冻结框选、滚动长截屏拼接、局部放大镜、离线取词、贴图及一键复制剪贴板",
		Category:    tools.CatSystem,
		Tags:        []string{"截图", "截屏", "长截图", "滚动截屏", "框选", "标注", "马赛克", "OCR", "文字识别", "剪贴板", "screenshot", "capture"},
		Keywords:    []string{"截图", "截屏", "长图", "长截屏", "滚动", "框选", "屏幕", "取色", "标注", "打码", "马赛克", "OCR", "识别", "提取文字", "screenshot", "capture", "snip"},
		Icon:        "crop",
		Order:       20,
		Runtime:     tools.RuntimeBackend,
		Stage:       tools.StageStable,
		Version:     "1.0.0",
		DocPath:     "docs/截图工具使用说明.md",
		Degraded:    "纯本地系统桌面采集与 Canvas 标注，离线可完全正常使用",
	}
}

// Close 在应用退出时中止可能仍在等待的截屏遮罩窗口与桌面贴图
func (t *Tool) Close() error {
	t.mu.Lock()
	fn := t.activeClose
	t.mu.Unlock()
	if fn != nil {
		fn()
	}
	closeAllPinWindows()
	return nil
}

func (t *Tool) setCancelHook(fn func()) {
	t.mu.Lock()
	t.activeClose = fn
	t.mu.Unlock()
}

// IsCapturing 返回当前是否正处于桌面框选或长截屏捕获流程中，供全局热键防重入校验
func (t *Tool) IsCapturing() bool {
	t.mu.Lock()
	busy := t.activeClose != nil
	t.mu.Unlock()
	return busy
}

func (t *Tool) Run(ctx context.Context, payloadStr string) (any, error) {
	if strings.TrimSpace(payloadStr) == "" {
		return nil, errors.New("参数不能为空")
	}
	var p Payload
	if err := json.Unmarshal([]byte(payloadStr), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionListDisplays:
		displays, err := listDisplaysNative()
		if err != nil {
			return nil, err
		}
		return map[string]any{"displays": displays}, nil

	case ActionCaptureRegion:
		return t.handleCapture(ctx, &p, "region")

	case ActionCaptureFullscreen:
		return t.handleCapture(ctx, &p, "fullscreen")

	case ActionCaptureScroll:
		return t.handleCapture(ctx, &p, "scroll")

	case ActionCopyImage:
		return handleCopyImage(p.DataURL)

	case ActionSaveImage:
		return handleSaveImage(ctx, &p)

	case ActionPinImage:
		return handlePinImage(p.DataURL)

	case ActionRecognizeOCR:
		return RecognizeImageOCR(p.DataURL)

	case ActionLoadCapture:
		dataURL, err := loadCaptureFromCache(p.CacheID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"cacheId": p.CacheID, "dataUrl": dataURL}, nil

	case ActionReleaseCapture:
		if err := releaseCaptureFromCache(p.CacheID); err != nil {
			return nil, err
		}
		return map[string]any{"released": true}, nil

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

func (t *Tool) handleCapture(ctx context.Context, p *Payload, mode string) (*CaptureResult, error) {
	if p.DelayMs < 0 || p.DelayMs > 30000 {
		return nil, errors.New("延迟时间必须在 0 到 30000 毫秒之间")
	}

	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	hidWindow := false
	var targetHwnd uintptr
	var wasMinimized bool
	keepHiddenQuiet := false
	if p.HideWindow && ctx != nil {
		// 检查是否为 Wails 运行时上下文再调用 WindowHide/Show（单测无前端运行时跳过）
		if hasWailsWindow(ctx) {
			targetHwnd, wasMinimized = snapshotProcessWindowState()
			wailsRuntime.WindowHide(ctx)
			hidWindow = true
			defer func() {
				if keepHiddenQuiet && targetHwnd != 0 {
					restoreWindowMinimizedQuietly(targetHwnd)
				} else {
					wailsRuntime.WindowShow(ctx)
				}
			}()
		}
	}

	waitMs := p.DelayMs
	if hidWindow && !wasMinimized && waitMs < 240 {
		waitMs = 240
	}
	if waitMs > 0 {
		timer := time.NewTimer(time.Duration(waitMs) * time.Millisecond)
		defer timer.Stop()
		if ctx != nil {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-timer.C:
			}
		} else {
			<-timer.C
		}
	}

	start := time.Now()
	var res *CaptureResult
	var forceCopy, saveAfter bool
	var err error
	switch mode {
	case "region":
		res, forceCopy, saveAfter, err = captureRegionWithPayload(ctx, t.setCancelHook, p)
	case "scroll":
		res, err = captureScrollWithOverlay(ctx, t.setCancelHook, p.ScrollMode)
	default:
		res, err = captureScreenRect(p.DisplayIndex)
	}
	t.setCancelHook(nil)
	if err != nil {
		return nil, err
	}
	if res.Cancelled {
		if wasMinimized {
			keepHiddenQuiet = true
		}
		res.DurationMs = time.Since(start).Milliseconds()
		return res, nil
	}

	if res.SkipHistory {
		keepHiddenQuiet = true
	}

	if (p.AutoCopy || forceCopy) && res.DataURL != "" {
		if copyRes, copyErr := handleCopyImage(res.DataURL); copyErr == nil {
			if m, ok := copyRes.(map[string]any); ok {
				if copied, ok := m["copied"].(bool); ok {
					res.ClipboardCopied = copied
				}
			}
		}
	}

	if saveAfter && res.DataURL != "" {
		if hidWindow {
			wailsRuntime.WindowShow(ctx)
			hidWindow = false
		}
		if saveRes, saveErr := handleSaveImage(ctx, &Payload{
			DataURL: res.DataURL,
			Format:  p.Format,
		}); saveErr == nil {
			if m, ok := saveRes.(map[string]any); ok {
				if cancelled, _ := m["cancelled"].(bool); !cancelled {
					if fn, ok := m["fileName"].(string); ok {
						res.SavedFileName = fn
					}
					if sp, ok := m["path"].(string); ok {
						res.SavedPath = sp
					}
				}
			}
		}
	}

	res.DurationMs = time.Since(start).Milliseconds()
	if res.DataURL != "" && !res.SkipHistory && !res.Cancelled {
		// 历史截图落盘缓存，前端仅保留缩略图并按需回读全分辨率原图，失败时降级为前端内存持有
		if cacheID, cacheErr := saveCaptureToCache(res.DataURL); cacheErr == nil {
			res.CacheID = cacheID
		}
	}
	return res, nil
}

func hasWailsWindow(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	// Wails v2 runtime context 含有内部 "frontend" bridge；单测无前端运行时跳过 WindowHide/Show
	return ctx.Value("frontend") != nil
}

func handleCopyImage(dataURL string) (any, error) {
	img, err := decodeDataURLImage(dataURL)
	if err != nil {
		return nil, err
	}
	if err := writeImageToClipboardNative(img); err != nil {
		return nil, err
	}
	return map[string]any{"copied": true}, nil
}

func handlePinImage(dataURL string) (any, error) {
	decoded, err := decodeDataURLImage(dataURL)
	if err != nil {
		return nil, err
	}
	b := decoded.Bounds()
	nrgba, ok := decoded.(*image.NRGBA)
	if !ok {
		nrgba = image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				nrgba.Set(x, y, decoded.At(b.Min.X+x, b.Min.Y+y))
			}
		}
	}
	if err := pinImageNative(nrgba, 0, 0); err != nil {
		return nil, err
	}
	return map[string]any{"pinned": true}, nil
}

func handleSaveImage(ctx context.Context, p *Payload) (any, error) {
	img, err := decodeDataURLImage(p.DataURL)
	if err != nil {
		return nil, err
	}

	format := strings.ToLower(strings.TrimSpace(p.Format))
	if format != "jpeg" && format != "jpg" {
		format = "png"
	} else {
		format = "jpeg"
	}

	ext := "png"
	filterPattern := "*.png"
	filterName := "PNG 无损图片 (*.png)"
	if format == "jpeg" {
		ext = "jpg"
		filterPattern = "*.jpg;*.jpeg"
		filterName = "JPEG 图片 (*.jpg)"
	}

	defaultName := strings.TrimSpace(p.FileName)
	if defaultName == "" {
		defaultName = fmt.Sprintf("screenshot_%s.%s", time.Now().Format("20060102_150405"), ext)
	}

	var encoded []byte
	var buf bytes.Buffer
	if format == "jpeg" {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92})
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		return nil, fmt.Errorf("编码图片失败: %w", err)
	}
	encoded = buf.Bytes()

	var savePath string
	if ctx != nil {
		savePath, err = wailsRuntime.SaveFileDialog(ctx, wailsRuntime.SaveDialogOptions{
			DefaultFilename: defaultName,
			Title:           "保存截图文件",
			Filters: []wailsRuntime.FileFilter{
				{DisplayName: filterName, Pattern: filterPattern},
				{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("打开保存对话框失败: %w", err)
		}
	}

	if savePath == "" {
		return map[string]any{"cancelled": true}, nil
	}
	if err := os.WriteFile(savePath, encoded, 0644); err != nil {
		return nil, fmt.Errorf("保存截图失败: %w", err)
	}
	return map[string]any{
		"cancelled": false,
		"path":      savePath,
		"fileName":  filepath.Base(savePath),
		"size":      len(encoded),
	}, nil
}

func encodeNRGBAToDataURL(img *image.NRGBA) (string, error) {
	if img == nil || img.Bounds().Empty() {
		return "", errors.New("截图图像区域为空")
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("PNG 编码失败: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func decodeDataURLImage(dataURL string) (image.Image, error) {
	raw, err := extractDataURLBytes(dataURL)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("解析图片格式失败: %w", err)
	}
	return img, nil
}
