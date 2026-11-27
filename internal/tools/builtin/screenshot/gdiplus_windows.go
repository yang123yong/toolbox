//go:build windows

package screenshot

import (
	"fmt"
	"image"
	"sync"
	"syscall"
	"unsafe"
)

var (
	modGdiplus = syscall.NewLazyDLL("gdiplus.dll")

	procGdiplusStartup          = modGdiplus.NewProc("GdiplusStartup")
	procGdiplusShutdown         = modGdiplus.NewProc("GdiplusShutdown")
	procGdipCreateFromHDC       = modGdiplus.NewProc("GdipCreateFromHDC")
	procGdipDeleteGraphics      = modGdiplus.NewProc("GdipDeleteGraphics")
	procGdipSetSmoothingMode    = modGdiplus.NewProc("GdipSetSmoothingMode")
	procGdipSetTextRenderHint   = modGdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipSetClipRectI        = modGdiplus.NewProc("GdipSetClipRectI")
	procGdipResetClip           = modGdiplus.NewProc("GdipResetClip")
	procGdipCreateSolidFill     = modGdiplus.NewProc("GdipCreateSolidFill")
	procGdipDeleteBrush         = modGdiplus.NewProc("GdipDeleteBrush")
	procGdipCreateFontFromLFW   = modGdiplus.NewProc("GdipCreateFontFromLogfontW")
	procGdipDeleteFont          = modGdiplus.NewProc("GdipDeleteFont")
	procGdipCreateStringFormat  = modGdiplus.NewProc("GdipCreateStringFormat")
	procGdipDeleteStringFormat  = modGdiplus.NewProc("GdipDeleteStringFormat")
	procGdipDrawString          = modGdiplus.NewProc("GdipDrawString")
	procGdipMeasureString       = modGdiplus.NewProc("GdipMeasureString")
	procSetWindowLongPtrW       = modUser32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW         = modUser32.NewProc("CallWindowProcW")
	procGetKeyState             = modUser32.NewProc("GetKeyState")
	procSetWindowTextW          = modUser32.NewProc("SetWindowTextW")
	procGetWindowTextLengthW    = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW          = modUser32.NewProc("GetWindowTextW")
	procMoveWindow              = modUser32.NewProc("MoveWindow")
	procSendMessageW            = modUser32.NewProc("SendMessageW")
	procGetFocus                = modUser32.NewProc("GetFocus")
)

const (
	gdipSmoothingAntiAlias   = 4
	gdipTextHintAntiAlias    = 4
	gdipCombineModeReplace   = 0
	gdipFmtMeasureTrailSpace = 0x00000800
)

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type gdipRectF struct {
	X, Y, Width, Height float32
}

type winLogFontW struct {
	LfHeight         int32
	LfWidth          int32
	LfEscapement     int32
	LfOrientation    int32
	LfWeight         int32
	LfItalic         byte
	LfUnderline      byte
	LfStrikeOut      byte
	LfCharSet        byte
	LfOutPrecision   byte
	LfClipPrecision  byte
	LfQuality        byte
	LfPitchAndFamily byte
	LfFaceName       [32]uint16
}

var (
	gdipInitOnce sync.Once
	gdipToken    uintptr
	gdipInitErr  error
)

func ensureGdiplusStarted() error {
	gdipInitOnce.Do(func() {
		input := gdiplusStartupInput{GdiplusVersion: 1}
		ret, _, err := procGdiplusStartup.Call(
			uintptr(unsafe.Pointer(&gdipToken)),
			uintptr(unsafe.Pointer(&input)),
			0,
		)
		if ret != 0 {
			gdipInitErr = fmt.Errorf("GdiplusStartup 失败 (status=%d): %w", ret, err)
		}
	})
	return gdipInitErr
}

func makeLogFontW(family string, pixelHeight int, bold bool) winLogFontW {
	weight := int32(400)
	if bold {
		weight = 700
	}
	lf := winLogFontW{
		LfHeight:  -int32(pixelHeight),
		LfWeight:  weight,
		LfCharSet: 1, // DEFAULT_CHARSET
		LfQuality: 4, // ANTIALIASED_QUALITY
	}
	if u16, err := syscall.UTF16FromString(family); err == nil {
		n := len(u16)
		if n > len(lf.LfFaceName) {
			n = len(lf.LfFaceName)
		}
		copy(lf.LfFaceName[:], u16[:n])
	}
	return lf
}

func argbFromColor(c overlayColor) uint32 {
	return (uint32(c.A) << 24) | (uint32(c.R) << 16) | (uint32(c.G) << 8) | uint32(c.B)
}

// measureTextGdip 使用 GDI+ 精确测量多行 UTF-16 文本渲染宽高（零 float32 传值参数，Win64 ABI 安全）
func measureTextGdip(hdc uintptr, text, family string, pixelHeight int, bold bool) (int, int) {
	if text == "" {
		return 16, pixelHeight + 6
	}
	if err := ensureGdiplusStarted(); err != nil {
		return len([]rune(text))*pixelHeight/2 + 12, pixelHeight + 6
	}

	var graphics uintptr
	if ret, _, _ := procGdipCreateFromHDC.Call(hdc, uintptr(unsafe.Pointer(&graphics))); ret != 0 || graphics == 0 {
		return len([]rune(text))*pixelHeight/2 + 12, pixelHeight + 6
	}
	defer procGdipDeleteGraphics.Call(graphics)

	procGdipSetTextRenderHint.Call(graphics, gdipTextHintAntiAlias)

	lf := makeLogFontW(family, pixelHeight, bold)
	var font uintptr
	if ret, _, _ := procGdipCreateFontFromLFW.Call(hdc, uintptr(unsafe.Pointer(&lf)), uintptr(unsafe.Pointer(&font))); ret != 0 || font == 0 {
		return len([]rune(text))*pixelHeight/2 + 12, pixelHeight + 6
	}
	defer procGdipDeleteFont.Call(font)

	var strFmt uintptr
	procGdipCreateStringFormat.Call(gdipFmtMeasureTrailSpace, 0, uintptr(unsafe.Pointer(&strFmt)))
	if strFmt != 0 {
		defer procGdipDeleteStringFormat.Call(strFmt)
	}

	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return 16, pixelHeight + 6
	}

	layout := gdipRectF{X: 0, Y: 0, Width: 4096, Height: 4096}
	var bbox gdipRectF
	ret, _, _ := procGdipMeasureString.Call(
		graphics,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(int32(len(u16)-1)),
		font,
		uintptr(unsafe.Pointer(&layout)),
		strFmt,
		uintptr(unsafe.Pointer(&bbox)),
		0,
		0,
	)
	if ret != 0 {
		return len([]rune(text))*pixelHeight/2 + 12, pixelHeight + 6
	}
	w := int(bbox.Width + 2.5)
	h := int(bbox.Height + 2.5)
	if w < 12 {
		w = 12
	}
	if h < pixelHeight+4 {
		h = pixelHeight + 4
	}
	return w, h
}

// drawTextGdip 在目标 HDC 上用 GDI+ 抗锯齿绘制单行/多行文本，支持裁剪矩形
func drawTextGdip(hdc uintptr, text, family string, pixelHeight int, bold bool, c overlayColor, x, y int, clip *image.Rectangle) {
	if text == "" {
		return
	}
	if err := ensureGdiplusStarted(); err != nil {
		return
	}

	var graphics uintptr
	if ret, _, _ := procGdipCreateFromHDC.Call(hdc, uintptr(unsafe.Pointer(&graphics))); ret != 0 || graphics == 0 {
		return
	}
	defer procGdipDeleteGraphics.Call(graphics)

	procGdipSetSmoothingMode.Call(graphics, gdipSmoothingAntiAlias)
	procGdipSetTextRenderHint.Call(graphics, gdipTextHintAntiAlias)

	if clip != nil && !clip.Empty() {
		procGdipSetClipRectI.Call(
			graphics,
			uintptr(int32(clip.Min.X)),
			uintptr(int32(clip.Min.Y)),
			uintptr(int32(clip.Dx())),
			uintptr(int32(clip.Dy())),
			gdipCombineModeReplace,
		)
	}

	lf := makeLogFontW(family, pixelHeight, bold)
	var font uintptr
	if ret, _, _ := procGdipCreateFontFromLFW.Call(hdc, uintptr(unsafe.Pointer(&lf)), uintptr(unsafe.Pointer(&font))); ret != 0 || font == 0 {
		return
	}
	defer procGdipDeleteFont.Call(font)

	var strFmt uintptr
	procGdipCreateStringFormat.Call(gdipFmtMeasureTrailSpace, 0, uintptr(unsafe.Pointer(&strFmt)))
	if strFmt != 0 {
		defer procGdipDeleteStringFormat.Call(strFmt)
	}

	var brush uintptr
	if ret, _, _ := procGdipCreateSolidFill.Call(uintptr(argbFromColor(c)), uintptr(unsafe.Pointer(&brush))); ret != 0 || brush == 0 {
		return
	}
	defer procGdipDeleteBrush.Call(brush)

	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return
	}
	layout := gdipRectF{X: float32(x), Y: float32(y), Width: 4096, Height: 4096}
	procGdipDrawString.Call(
		graphics,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(int32(len(u16)-1)),
		font,
		uintptr(unsafe.Pointer(&layout)),
		strFmt,
		brush,
	)
}
