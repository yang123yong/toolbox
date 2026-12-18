//go:build windows

package screenshot

import (
	"context"
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

func (sc *scrollCtrlSession) runScrollCaptureWorker(ctx context.Context, stitcher *scrollStitcher) {
	// 等待控制浮窗创建完毕
	for i := 0; i < 30; i++ {
		if atomic.LoadUintptr(&sc.ctrlHwnd) != 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	r := sc.absRect
	cx := r.Min.X + r.Dx()/2
	cy := r.Min.Y + r.Dy()/2

	// 自动模式先将光标置于选区中心
	sc.mu.Lock()
	initAuto := sc.autoMode
	sc.mu.Unlock()
	if initAuto {
		procSetCursorPos.Call(uintptr(cx), uintptr(cy))
	}

	wheelNotches := 3
	if r.Dy() < 340 {
		wheelNotches = 2
	} else if r.Dy() > 860 {
		wheelNotches = 4
	}

	staleAutoCount := 0
	var prevAutoTick time.Time
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()

	// 手动模式独立高频采集生产者（~55 FPS 复用单块 DIBSection）+ 即时唤醒通道，零阻塞抓帧
	// 仅缓存少量最新帧（4 帧）：每帧为整块选区原始像素，过大的缓冲会在快速滚动时放大内存峰值
	manualFrameCh := make(chan []byte, 4)
	manualNotifyCh := make(chan struct{}, 1)
	manualStop := make(chan struct{})
	defer close(manualStop)

	go func() {
		capturer, capErr := newPersistentScreenCapturer(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		if capErr != nil || capturer == nil {
			return
		}
		defer capturer.Close()

		var lastRaw []byte
		capTicker := time.NewTicker(18 * time.Millisecond)
		defer capTicker.Stop()

		for {
			select {
			case <-sc.stopCh:
				return
			case <-manualStop:
				return
			case <-ctx.Done():
				return
			case <-capTicker.C:
			}

			sc.mu.Lock()
			isAuto := sc.autoMode
			isDone := sc.finished || sc.cancelled
			sc.mu.Unlock()
			if isDone {
				return
			}
			if isAuto {
				lastRaw = nil
				continue
			}

			bitsView, err := capturer.CaptureBitsView()
			if err != nil || len(bitsView) == 0 {
				continue
			}
			if len(lastRaw) == len(bitsView) && bgrasNearlyEqual(lastRaw, bitsView, r.Dx(), r.Dy()) {
				continue
			}
			snap := make([]byte, len(bitsView))
			copy(snap, bitsView)
			lastRaw = snap

			select {
			case manualFrameCh <- snap:
			default:
				select {
				case <-manualFrameCh:
				default:
				}
				select {
				case manualFrameCh <- snap:
				default:
				}
			}
			select {
			case manualNotifyCh <- struct{}{}:
			default:
			}
		}
	}()

	var lastPreviewAt time.Time
	drainManualFrames := func() (hitLimit bool) {
		anyAdded := false
		for {
			select {
			case snap := <-manualFrameCh:
				frame := bgraToNRGBA(snap, r.Dx(), r.Dy())
				added, unchanged, limit, err := stitcher.AddFrame(frame)
				if err == nil && !unchanged {
					if added > 0 {
						anyAdded = true
					} else {
						sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "区域已覆盖")
					}
				}
				if limit {
					sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "达高度上限")
					sc.updatePreviewSnapshot(stitcher)
					return true
				}
			default:
				if anyAdded {
					sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "手动滚轮")
					if time.Since(lastPreviewAt) >= 45*time.Millisecond {
						sc.updatePreviewSnapshot(stitcher)
						lastPreviewAt = time.Now()
					}
				}
				return false
			}
		}
	}

	for {
		select {
		case <-sc.stopCh:
			return
		case <-ctx.Done():
			sc.signalCancel()
			return
		case <-manualNotifyCh:
		case <-ticker.C:
		}

		// 检查全局 Esc 键（不抢焦点也能随时中止）
		escState, _, _ := procGetAsyncKeyState.Call(vkEscape)
		if (uint16(escState) & 0x8000) != 0 {
			sc.signalCancel()
			return
		}

		sc.mu.Lock()
		isAuto := sc.autoMode
		isDone := sc.finished || sc.cancelled
		sc.mu.Unlock()
		if isDone {
			return
		}

		if isAuto {
			if !prevAutoTick.IsZero() && time.Since(prevAutoTick) < 220*time.Millisecond {
				continue
			}

			// 若光标此刻停留在控制浮窗上，暂停注入滚轮，避免影响用户点击 [完成]/[暂停]/[取消]
			var gp winPoint
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&gp)))
			if gp.X >= int32(sc.ctrlRect.Min.X-6) && gp.X <= int32(sc.ctrlRect.Max.X+6) &&
				gp.Y >= int32(sc.ctrlRect.Min.Y-6) && gp.Y <= int32(sc.ctrlRect.Max.Y+6) {
				continue
			}

			// 若光标偏离选区，温柔归位一次；若仍在选区内则尊重当前指向的可滚动子区域
			if gp.X < int32(r.Min.X) || gp.X > int32(r.Max.X) || gp.Y < int32(r.Min.Y) || gp.Y > int32(r.Max.Y) {
				procSetCursorPos.Call(uintptr(cx), uintptr(cy))
				time.Sleep(25 * time.Millisecond)
			}

			sendMouseWheel(wheelNotches, stitcher.lastDirection)
			prevAutoTick = time.Now()

			// 等待滚动动画及窗口重绘稳定
			frame := captureSettledFrame(r, sc.stopCh)
			if frame == nil {
				return
			}

			added, unchanged, limit, err := stitcher.AddFrame(frame)
			if err != nil {
				continue
			}
			if unchanged || added == 0 {
				staleAutoCount++
				if staleAutoCount >= 3 {
					// 连续 3 次滚轮无变化，判定已滚至底部自动完成
					sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "已触底完成")
					time.Sleep(180 * time.Millisecond)
					sc.signalFinish()
					return
				}
			} else {
				staleAutoCount = 0
				sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "自动滚动")
				sc.updatePreviewSnapshot(stitcher)
			}

			if limit {
				sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "达高度上限")
				time.Sleep(150 * time.Millisecond)
				sc.signalFinish()
				return
			}
		} else {
			if drainManualFrames() {
				sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "达高度上限")
				time.Sleep(150 * time.Millisecond)
				sc.signalFinish()
				return
			}
		}
	}
}

func (sc *scrollCtrlSession) runControlLoop(ctx context.Context, setCancel func(func())) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	borderBrush, _, _ := procCreateSolidBrush.Call(0x00F8BD38) // #38BDF8 天蓝高亮边框
	if borderBrush != 0 {
		defer procDeleteObject.Call(borderBrush)
	}

	borderCls, _ := syscall.UTF16PtrFromString("ToolboxScrollBorderWnd")
	bwc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   procDefWindowProcW.Addr(),
		HInstance:     hInst,
		HbrBackground: borderBrush,
		LpszClassName: borderCls,
	}
	bAtom, _, bRegErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&bwc)))
	if bAtom == 0 && bRegErr != syscall.Errno(1410) {
		return fmt.Errorf("注册长截屏边框窗口类失败: %w", bRegErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(borderCls)), hInst)

	ctrlCls, _ := syscall.UTF16PtrFromString("ToolboxScrollCtrlWnd")
	cwc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csOwnDC,
		LpfnWndProc:   scrollCtrlProc,
		HInstance:     hInst,
		LpszClassName: ctrlCls,
	}
	cAtom, _, cRegErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&cwc)))
	if cAtom == 0 && cRegErr != syscall.Errno(1410) {
		return fmt.Errorf("注册长截屏控制栏窗口类失败: %w", cRegErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(ctrlCls)), hInst)

	previewCls, _ := syscall.UTF16PtrFromString("ToolboxScrollPreviewWnd")
	pwc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csOwnDC,
		LpfnWndProc:   scrollPreviewProc,
		HInstance:     hInst,
		LpszClassName: previewCls,
	}
	pAtom, _, pRegErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&pwc)))
	if pAtom == 0 && pRegErr != syscall.Errno(1410) {
		return fmt.Errorf("注册长截屏预览窗口类失败: %w", pRegErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(previewCls)), hInst)

	fontName, _ := syscall.UTF16PtrFromString("Segoe UI")
	sc.fontUI, _, _ = procCreateFontW.Call(
		uintptr(^uint32(13)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(fontName)),
	)
	if sc.fontUI != 0 {
		defer procDeleteObject.Call(sc.fontUI)
	}
	sc.penBorder, _, _ = procCreatePen.Call(psSolid, 1, 0x00F8BD38)
	if sc.penBorder != 0 {
		defer procDeleteObject.Call(sc.penBorder)
	}

	activeScrollMu.Lock()
	activeScroll = sc
	activeScrollMu.Unlock()
	defer func() {
		activeScrollMu.Lock()
		if activeScroll == sc {
			activeScroll = nil
		}
		activeScrollMu.Unlock()
	}()

	// 创建 4 条紧贴选区外侧的 2px 高亮边框（绝不遮挡截图内容也不拦截鼠标滚轮）
	const bw = 2
	r := sc.absRect
	borderSpecs := [4][4]int{
		{r.Min.X - bw, r.Min.Y - bw, r.Dx() + bw*2, bw}, // Top
		{r.Min.X - bw, r.Max.Y, r.Dx() + bw*2, bw},      // Bottom
		{r.Min.X - bw, r.Min.Y, bw, r.Dy()},             // Left
		{r.Max.X, r.Min.Y, bw, r.Dy()},                  // Right
	}
	emptyTitle, _ := syscall.UTF16PtrFromString("")
	for i, sp := range borderSpecs {
		bh, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate|wsExTransparent,
			uintptr(unsafe.Pointer(borderCls)),
			uintptr(unsafe.Pointer(emptyTitle)),
			wsPopup|wsVisible,
			uintptr(int32(sp[0])), uintptr(int32(sp[1])),
			uintptr(int32(sp[2])), uintptr(int32(sp[3])),
			0, 0, hInst, 0,
		)
		sc.borders[i] = bh
		if bh != 0 {
			procShowWindow.Call(bh, swShowNoAct)
		}
	}
	defer func() {
		for _, bh := range sc.borders {
			if bh != 0 {
				procDestroyWindow.Call(bh)
			}
		}
	}()

	ctrlTitle, _ := syscall.UTF16PtrFromString("Toolbox Scroll Control")
	hwnd, _, err := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(ctrlCls)),
		uintptr(unsafe.Pointer(ctrlTitle)),
		wsPopup|wsVisible,
		uintptr(int32(sc.ctrlRect.Min.X)),
		uintptr(int32(sc.ctrlRect.Min.Y)),
		uintptr(int32(scrollCtrlW)),
		uintptr(int32(scrollCtrlH)),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		sc.signalCancel()
		return fmt.Errorf("创建长截屏控制栏失败: %w", err)
	}
	atomic.StoreUintptr(&sc.ctrlHwnd, hwnd)

	if procSetWindowDisplayAffinity.Find() == nil {
		procSetWindowDisplayAffinity.Call(hwnd, wdaExcludeFromCapture)
	}

	procShowWindow.Call(hwnd, swShowNoAct)
	procUpdateWindow.Call(hwnd)

	// 创建实时预览缩略条窗口（WS_EX_TRANSPARENT|WS_EX_NOACTIVATE 且 WDA_EXCLUDEFROMCAPTURE 防入镜）
	sc.previewMu.Lock()
	initPreviewImgH := sc.previewImgH
	sc.previewMu.Unlock()
	if initPreviewImgH <= 0 {
		initPreviewImgH = 120
	}
	initCardH := scrollPreviewHdrH + initPreviewImgH + scrollPreviewPad
	if !sc.previewRect.Empty() {
		previewTitle, _ := syscall.UTF16PtrFromString("Toolbox Scroll Preview")
		phwnd, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate|wsExTransparent,
			uintptr(unsafe.Pointer(previewCls)),
			uintptr(unsafe.Pointer(previewTitle)),
			wsPopup|wsVisible,
			uintptr(int32(sc.previewRect.Min.X)),
			uintptr(int32(sc.previewRect.Min.Y)),
			uintptr(int32(scrollPreviewW)),
			uintptr(int32(initCardH)),
			0, 0, hInst, 0,
		)
		if phwnd != 0 {
			atomic.StoreUintptr(&sc.previewHwnd, phwnd)
			if procSetWindowDisplayAffinity.Find() == nil {
				procSetWindowDisplayAffinity.Call(phwnd, wdaExcludeFromCapture)
			}
			procShowWindow.Call(phwnd, swShowNoAct)
			procUpdateWindow.Call(phwnd)
			defer func() {
				if p := atomic.SwapUintptr(&sc.previewHwnd, 0); p != 0 {
					procDestroyWindow.Call(p)
				}
			}()
		}
	}

	if setCancel != nil {
		setCancel(func() {
			sc.signalCancel()
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
		})
	}
	stopWatch := make(chan struct{})
	defer close(stopWatch)
	if ctx != nil {
		go func() {
			select {
			case <-ctx.Done():
				sc.signalCancel()
				procPostMessageW.Call(hwnd, wmClose, 0, 0)
			case <-stopWatch:
			}
		}()
	}

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	return nil
}
