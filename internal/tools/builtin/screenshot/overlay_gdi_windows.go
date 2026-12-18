//go:build windows

package screenshot

import (
	"fmt"
	"syscall"
	"unsafe"
)

func (s *overlaySession) initGDI() error {
	s.screenDC, _, _ = procGetDC.Call(0)
	if s.screenDC == 0 {
		return fmt.Errorf("无法获取屏幕 DC")
	}

	var err error
	s.brightDC, s.brightBmp, _, err = createDIBWithBits(s.screenDC, s.vw, s.vh, s.bgra)
	if err != nil {
		return err
	}

	dimmed := make([]byte, len(s.bgra))
	for i := 0; i < len(s.bgra); i += 4 {
		dimmed[i+0] = uint8(int(s.bgra[i+0]) * 48 / 100)
		dimmed[i+1] = uint8(int(s.bgra[i+1]) * 48 / 100)
		dimmed[i+2] = uint8(int(s.bgra[i+2]) * 48 / 100)
		dimmed[i+3] = 255
	}
	s.dimDC, s.dimBmp, _, err = createDIBWithBits(s.screenDC, s.vw, s.vh, dimmed)
	if err != nil {
		return err
	}

	s.backDC, s.backBmp, s.backBits, err = createDIBWithBits(s.screenDC, s.vw, s.vh, nil)
	if err != nil {
		return err
	}

	s.penBorder, _, _ = procCreatePen.Call(psSolid, 2, 0x00F8BD38)
	s.penAccent, _, _ = procCreatePen.Call(psSolid, 1, 0x00FFFFFF)
	fontName, _ := syscall.UTF16PtrFromString("Segoe UI")
	s.fontUI, _, _ = procCreateFontW.Call(
		uintptr(^uint32(15)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(fontName)),
	)
	s.hCursor, _, _ = procLoadCursorW.Call(0, idcCross)
	return nil
}

func (s *overlaySession) cleanupGDI() {
	s.destroyTextEditorWnd()
	for _, obj := range []uintptr{s.penBorder, s.penAccent, s.fontUI, s.brightBmp, s.dimBmp, s.backBmp} {
		if obj != 0 {
			procDeleteObject.Call(obj)
		}
	}
	for _, dc := range []uintptr{s.brightDC, s.dimDC, s.backDC} {
		if dc != 0 {
			procDeleteDC.Call(dc)
		}
	}
	if s.screenDC != 0 {
		procReleaseDC.Call(0, s.screenDC)
		s.screenDC = 0
	}
	s.backBits = nil
}

func createDIBWithPixels(refDC uintptr, w, h int, pixels []byte) (uintptr, uintptr, error) {
	dc, bmp, _, err := createDIBWithBits(refDC, w, h, pixels)
	return dc, bmp, err
}

func createDIBWithBits(refDC uintptr, w, h int, pixels []byte) (uintptr, uintptr, unsafe.Pointer, error) {
	dc, _, _ := procCreateCompatibleDC.Call(refDC)
	if dc == 0 {
		return 0, 0, nil, fmt.Errorf("CreateCompatibleDC 失败")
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
	bmp, _, err := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), dibRGB, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		procDeleteDC.Call(dc)
		return 0, 0, nil, fmt.Errorf("CreateDIBSection 失败: %w", err)
	}
	procSelectObject.Call(dc, bmp)
	if len(pixels) > 0 {
		dst := unsafe.Slice((*byte)(bits), len(pixels))
		copy(dst, pixels)
	}
	return dc, bmp, bits, nil
}
