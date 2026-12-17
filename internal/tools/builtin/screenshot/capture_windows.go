//go:build windows

package screenshot

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"syscall"
	"unsafe"
)

var (
	modUser32                     = syscall.NewLazyDLL("user32.dll")
	procGetSystemMetrics          = modUser32.NewProc("GetSystemMetrics")
	procGetDC                     = modUser32.NewProc("GetDC")
	procReleaseDC                 = modUser32.NewProc("ReleaseDC")
	procEnumDisplayMonitors       = modUser32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW           = modUser32.NewProc("GetMonitorInfoW")
	procOpenClipboard             = modUser32.NewProc("OpenClipboard")
	procCloseClipboard            = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard            = modUser32.NewProc("EmptyClipboard")
	procSetClipboardData          = modUser32.NewProc("SetClipboardData")
	procSetProcessDpiAwareContext = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetCursorPos              = modUser32.NewProc("SetCursorPos")
	procSendInput                 = modUser32.NewProc("SendInput")
	procGetAsyncKeyState          = modUser32.NewProc("GetAsyncKeyState")
	procSetWindowPos              = modUser32.NewProc("SetWindowPos")
	procGetWindowRect             = modUser32.NewProc("GetWindowRect")
	procSetWindowDisplayAffinity  = modUser32.NewProc("SetWindowDisplayAffinity")
	procEnumWindows               = modUser32.NewProc("EnumWindows")
	procGetWindowThreadProcID     = modUser32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible           = modUser32.NewProc("IsWindowVisible")
	procIsIconic                  = modUser32.NewProc("IsIconic")
	procGetWindow                 = modUser32.NewProc("GetWindow")
	procGetWindowTextLenW         = modUser32.NewProc("GetWindowTextLengthW")

	modGdi32                   = syscall.NewLazyDLL("gdi32.dll")
	procCreateCompatibleDC     = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	procDeleteDC               = modGdi32.NewProc("DeleteDC")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
	procBitBlt                 = modGdi32.NewProc("BitBlt")
	procCreateDIBSection       = modGdi32.NewProc("CreateDIBSection")
	procCreatePen              = modGdi32.NewProc("CreatePen")
	procGetStockObject         = modGdi32.NewProc("GetStockObject")
	procRectangle              = modGdi32.NewProc("Rectangle")
	procCreateFontW            = modGdi32.NewProc("CreateFontW")
	procSetBkMode              = modGdi32.NewProc("SetBkMode")
	procSetBkColor             = modGdi32.NewProc("SetBkColor")
	procSetTextColor           = modGdi32.NewProc("SetTextColor")
	procCreateSolidBrush       = modGdi32.NewProc("CreateSolidBrush")
	procFillRect               = modUser32.NewProc("FillRect")
	procStretchBlt             = modGdi32.NewProc("StretchBlt")
	procMoveToEx               = modGdi32.NewProc("MoveToEx")
	procLineTo                 = modGdi32.NewProc("LineTo")
	procDrawTextW              = modUser32.NewProc("DrawTextW")

	modKernel32       = syscall.NewLazyDLL("kernel32.dll")
	procGlobalAlloc   = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock    = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock  = modKernel32.NewProc("GlobalUnlock")
	procGlobalFree    = modKernel32.NewProc("GlobalFree")
	procGetCurrentPID = modKernel32.NewProc("GetCurrentProcessId")
	procRtlMoveMemory = modKernel32.NewProc("RtlMoveMemory")
)

const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79

	srccopy    = 0x00CC0020
	captureblt = 0x40000000
	biRGB      = 0
	dibRGB     = 0
	cfDIB      = 8
	gmemMove   = 0x0002

	monitorInfoPrimary = 1
)

type winRect struct {
	Left, Top, Right, Bottom int32
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type monitorInfoExW struct {
	CbSize    uint32
	RcMonitor winRect
	RcWork    winRect
	DwFlags   uint32
	SzDevice  [32]uint16
}

func ensurePerMonitorDPIAwareness() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
	const dpiCtxPerMonitorV2 = ^uintptr(3)
	_, _, _ = procSetProcessDpiAwareContext.Call(dpiCtxPerMonitorV2)
}

func getVirtualScreenBounds() (x, y, w, h int) {
	ensurePerMonitorDPIAwareness()
	vx, _, _ := procGetSystemMetrics.Call(smXVirtualScreen)
	vy, _, _ := procGetSystemMetrics.Call(smYVirtualScreen)
	vw, _, _ := procGetSystemMetrics.Call(smCXVirtualScreen)
	vh, _, _ := procGetSystemMetrics.Call(smCYVirtualScreen)
	return int(int32(vx)), int(int32(vy)), int(int32(vw)), int(int32(vh))
}

func listDisplaysNative() ([]DisplayInfo, error) {
	ensurePerMonitorDPIAwareness()
	var displays []DisplayInfo
	cb := syscall.NewCallback(func(hMon, hdcMon, lprc, lparam uintptr) uintptr {
		var mi monitorInfoExW
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		ret, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
		if ret != 0 {
			name := syscall.UTF16ToString(mi.SzDevice[:])
			if name == "" {
				name = fmt.Sprintf("显示器 %d", len(displays)+1)
			}
			displays = append(displays, DisplayInfo{
				Index:     len(displays),
				Name:      name,
				X:         int(mi.RcMonitor.Left),
				Y:         int(mi.RcMonitor.Top),
				Width:     int(mi.RcMonitor.Right - mi.RcMonitor.Left),
				Height:    int(mi.RcMonitor.Bottom - mi.RcMonitor.Top),
				IsPrimary: (mi.DwFlags & monitorInfoPrimary) != 0,
			})
		}
		return 1
	})
	ret, _, err := procEnumDisplayMonitors.Call(0, 0, cb, 0)
	if ret == 0 || len(displays) == 0 {
		vx, vy, vw, vh := getVirtualScreenBounds()
		if vw > 0 && vh > 0 {
			return []DisplayInfo{{
				Index:     0,
				Name:      "主显示器",
				X:         vx,
				Y:         vy,
				Width:     vw,
				Height:    vh,
				IsPrimary: true,
			}}, nil
		}
		return nil, fmt.Errorf("枚举显示器失败: %w", err)
	}
	return displays, nil
}

// captureRectRawBGRA 仅截取虚拟桌面指定矩形的 32bpp BGRA 原始像素，避免静止帧探测时无意义转码开销
func captureRectRawBGRA(x, y, w, h int) ([]byte, error) {
	if w <= 0 || h <= 0 {
		return nil, errors.New("截图宽高必须大于 0")
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return nil, errors.New("无法获取桌面设备上下文 (GetDC)")
	}
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return nil, errors.New("无法创建兼容内存 DC")
	}
	defer procDeleteDC.Call(memDC)

	bi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:       int32(w),
			BiHeight:      -int32(h), // 负高度表示 Top-Down DIB，第一行即屏幕最上方
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: biRGB,
		},
	}

	var bits unsafe.Pointer
	hBitmap, _, err := procCreateDIBSection.Call(
		memDC,
		uintptr(unsafe.Pointer(&bi)),
		dibRGB,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if hBitmap == 0 || bits == nil {
		return nil, fmt.Errorf("创建 DIBSection 失败: %w", err)
	}
	defer procDeleteObject.Call(hBitmap)

	oldObj, _, _ := procSelectObject.Call(memDC, hBitmap)
	if oldObj != 0 {
		defer procSelectObject.Call(memDC, oldObj)
	}

	ret, _, bitErr := procBitBlt.Call(
		memDC,
		0, 0, uintptr(w), uintptr(h),
		screenDC,
		uintptr(x), uintptr(y),
		srccopy|captureblt,
	)
	if ret == 0 {
		return nil, fmt.Errorf("桌面屏幕像素捕获失败 (BitBlt): %w", bitErr)
	}

	totalBytes := w * h * 4
	bgra := make([]byte, totalBytes)
	srcSlice := unsafe.Slice((*byte)(bits), totalBytes)
	copy(bgra, srcSlice)
	return bgra, nil
}

// persistentScreenCapturer 复用单个屏幕 DC、兼容 DC 与 32bpp DIBSection，支撑 40~50 FPS 高频无泄漏抓帧
type persistentScreenCapturer struct {
	x, y, w, h int
	totalBytes int
	screenDC   uintptr
	memDC      uintptr
	hBitmap    uintptr
	oldObj     uintptr
	bits       unsafe.Pointer
}

func newPersistentScreenCapturer(x, y, w, h int) (*persistentScreenCapturer, error) {
	if w <= 0 || h <= 0 {
		return nil, errors.New("截图宽高必须大于 0")
	}
	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return nil, errors.New("无法获取桌面设备上下文 (GetDC)")
	}
	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		procReleaseDC.Call(0, screenDC)
		return nil, errors.New("无法创建兼容内存 DC")
	}
	bi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:       int32(w),
			BiHeight:      -int32(h),
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: biRGB,
		},
	}
	var bits unsafe.Pointer
	hBitmap, _, err := procCreateDIBSection.Call(
		memDC,
		uintptr(unsafe.Pointer(&bi)),
		dibRGB,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if hBitmap == 0 || bits == nil {
		procDeleteDC.Call(memDC)
		procReleaseDC.Call(0, screenDC)
		return nil, fmt.Errorf("创建复用 DIBSection 失败: %w", err)
	}
	oldObj, _, _ := procSelectObject.Call(memDC, hBitmap)
	return &persistentScreenCapturer{
		x:          x,
		y:          y,
		w:          w,
		h:          h,
		totalBytes: w * h * 4,
		screenDC:   screenDC,
		memDC:      memDC,
		hBitmap:    hBitmap,
		oldObj:     oldObj,
		bits:       bits,
	}, nil
}

func (c *persistentScreenCapturer) CaptureBitsView() ([]byte, error) {
	ret, _, bitErr := procBitBlt.Call(
		c.memDC,
		0, 0, uintptr(c.w), uintptr(c.h),
		c.screenDC,
		uintptr(c.x), uintptr(c.y),
		srccopy|captureblt,
	)
	if ret == 0 {
		return nil, fmt.Errorf("桌面屏幕像素捕获失败 (BitBlt): %w", bitErr)
	}
	return unsafe.Slice((*byte)(c.bits), c.totalBytes), nil
}

func (c *persistentScreenCapturer) Close() {
	if c.oldObj != 0 && c.memDC != 0 {
		procSelectObject.Call(c.memDC, c.oldObj)
		c.oldObj = 0
	}
	if c.hBitmap != 0 {
		procDeleteObject.Call(c.hBitmap)
		c.hBitmap = 0
	}
	if c.memDC != 0 {
		procDeleteDC.Call(c.memDC)
		c.memDC = 0
	}
	if c.screenDC != 0 {
		procReleaseDC.Call(0, c.screenDC)
		c.screenDC = 0
	}
	c.bits = nil
}

// captureRectBGRA 使用 GDI BitBlt + 32bpp Top-Down DIBSection 截取指定虚拟桌面矩形
func captureRectBGRA(x, y, w, h int) ([]byte, *image.NRGBA, error) {
	bgra, err := captureRectRawBGRA(x, y, w, h)
	if err != nil {
		return nil, nil, err
	}
	return bgra, bgraToNRGBA(bgra, w, h), nil
}

func bgraToNRGBA(bgra []byte, w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	pix := img.Pix
	for i := 0; i < len(bgra); i += 4 {
		pix[i+0] = bgra[i+2] // R
		pix[i+1] = bgra[i+1] // G
		pix[i+2] = bgra[i+0] // B
		pix[i+3] = 255       // 桌面截图不透明
	}
	return img
}

func captureScreenRect(displayIndex int) (*CaptureResult, error) {
	vx, vy, vw, vh := getVirtualScreenBounds()
	tx, ty, tw, th := vx, vy, vw, vh

	if displayIndex >= 0 {
		displays, err := listDisplaysNative()
		if err == nil && displayIndex < len(displays) {
			d := displays[displayIndex]
			tx, ty, tw, th = d.X, d.Y, d.Width, d.Height
		}
	}

	_, img, err := captureRectBGRA(tx, ty, tw, th)
	if err != nil {
		return nil, err
	}
	dataURL, err := encodeNRGBAToDataURL(img)
	if err != nil {
		return nil, err
	}
	return &CaptureResult{
		Cancelled: false,
		DataURL:   dataURL,
		Width:     tw,
		Height:    th,
		X:         tx,
		Y:         ty,
	}, nil
}

// buildClipboardDIB 将 image.Image 编码为 Windows CF_DIB (32bpp bottom-up BGRA) 内存块
func buildClipboardDIB(img image.Image) ([]byte, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("剪贴板图片尺寸无效")
	}

	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)

	const headerSize = 40
	pixelSize := w * h * 4
	buf := make([]byte, headerSize+pixelSize)

	binary.LittleEndian.PutUint32(buf[0:4], headerSize)
	binary.LittleEndian.PutUint32(buf[4:8], uint32(int32(w)))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(int32(h))) // 正高度 bottom-up，兼容所有旧/新 Windows 程序
	binary.LittleEndian.PutUint16(buf[12:14], 1)
	binary.LittleEndian.PutUint16(buf[14:16], 32)
	binary.LittleEndian.PutUint32(buf[16:20], biRGB)
	binary.LittleEndian.PutUint32(buf[20:24], uint32(pixelSize))

	// bottom-up 写入并转为 BGRA
	for y := 0; y < h; y++ {
		srcY := h - 1 - y
		srcRow := rgba.Pix[srcY*rgba.Stride : srcY*rgba.Stride+w*4]
		dstRow := buf[headerSize+y*w*4 : headerSize+(y+1)*w*4]
		for x := 0; x < w; x++ {
			si := x * 4
			dstRow[si+0] = srcRow[si+2] // B
			dstRow[si+1] = srcRow[si+1] // G
			dstRow[si+2] = srcRow[si+0] // R
			dstRow[si+3] = srcRow[si+3] // A
		}
	}
	return buf, nil
}

func writeImageToClipboardNative(img image.Image) error {
	dibBytes, err := buildClipboardDIB(img)
	if err != nil {
		return err
	}

	hMem, _, allocErr := procGlobalAlloc.Call(gmemMove, uintptr(len(dibBytes)))
	if hMem == 0 {
		return fmt.Errorf("分配剪贴板内存失败: %w", allocErr)
	}
	ptr, _, lockErr := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("锁定剪贴板内存失败: %w", lockErr)
	}
	// GlobalLock 返回的地址经 syscall 只能以 uintptr 传出；直接调用 RtlMoveMemory 拷贝，
	// 避免 uintptr -> unsafe.Pointer 转换（go vet unsafeptr），也无需把原生内存伪装成 Go 切片。
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&dibBytes[0])), uintptr(len(dibBytes)))
	procGlobalUnlock.Call(hMem)

	opened, _, openErr := procOpenClipboard.Call(0)
	if opened == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("打开系统剪贴板失败: %w", openErr)
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()
	setRet, _, setErr := procSetClipboardData.Call(cfDIB, hMem)
	if setRet == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("写入剪贴板图像失败: %w", setErr)
	}
	// 写入成功后 hMem 所有权归系统剪贴板管理，禁止 GlobalFree
	return nil
}

// snapshotProcessWindowState 查找当前进程的主顶级窗口及其隐藏前是否处于最小化状态
func snapshotProcessWindowState() (uintptr, bool) {
	curPID, _, _ := procGetCurrentPID.Call()
	if curPID == 0 {
		return 0, false
	}
	var found uintptr
	cb := syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if uintptr(pid) != curPID {
			return 1
		}
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		owner, _, _ := procGetWindow.Call(hwnd, 4) // GW_OWNER
		if owner != 0 {
			return 1
		}
		tLen, _, _ := procGetWindowTextLenW.Call(hwnd)
		if tLen == 0 {
			return 1
		}
		found = hwnd
		return 0
	})
	procEnumWindows.Call(cb, 0)
	if found == 0 {
		return 0, false
	}
	iconic, _, _ := procIsIconic.Call(found)
	return found, iconic != 0
}

// restoreWindowMinimizedQuietly 将先前隐藏的主窗口以最小化形式静默恢复到任务栏，绝不弹出或抢占当前焦点
func restoreWindowMinimizedQuietly(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	const swShowMinNoActive = 7
	procShowWindow.Call(hwnd, swShowMinNoActive)
}
