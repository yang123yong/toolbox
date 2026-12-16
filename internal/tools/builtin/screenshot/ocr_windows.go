//go:build windows

package screenshot

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	combase                       = syscall.NewLazyDLL("combase.dll")
	procRoInitialize              = combase.NewProc("RoInitialize")
	procRoUninitialize            = combase.NewProc("RoUninitialize")
	procRoGetActivationFactory    = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString       = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString       = combase.NewProc("WindowsDeleteString")
	procWindowsGetStringRawBuffer = combase.NewProc("WindowsGetStringRawBuffer")
)

const (
	roInitMultiThreaded = 1
	bitmapPixelBgra8    = 87
	asyncStatusStarted  = 0
	asyncStatusComplete = 1
)

type winGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	iidIOcrEngineStatics = winGUID{0x5bffa85a, 0x3384, 0x3540, [8]byte{0x99, 0x40, 0x69, 0x91, 0x20, 0xd4, 0x28, 0xa8}}
	iidIOcrEngine        = winGUID{0x5a14bc41, 0x5b76, 0x3140, [8]byte{0xb6, 0x80, 0x88, 0x25, 0x56, 0x26, 0x83, 0xac}}
	iidISoftwareBmpStats = winGUID{0xdf0385db, 0x672f, 0x4a9d, [8]byte{0x80, 0x6e, 0xc2, 0x44, 0x2f, 0x34, 0x3e, 0x86}}
	iidIBufferFactory    = winGUID{0x71af914d, 0xc10f, 0x484b, [8]byte{0xbc, 0x50, 0x14, 0xbc, 0x62, 0x3b, 0x3a, 0x27}}
	iidIBufferByteAccess = winGUID{0x905a0fef, 0xbc53, 0x11df, [8]byte{0x8c, 0x49, 0x00, 0x1e, 0x4f, 0xc6, 0x86, 0xda}}
	iidIAsyncInfo        = winGUID{0x00000036, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

type comObj struct {
	vtbl *[64]uintptr
}

func comRelease(ptr uintptr) {
	if ptr == 0 {
		return
	}
	obj := (*comObj)(unsafe.Pointer(ptr))
	_, _, _ = syscall.SyscallN(obj.vtbl[2], ptr)
}

func comQueryInterface(ptr uintptr, iid *winGUID) (uintptr, error) {
	if ptr == 0 {
		return 0, errors.New("空 COM 接口指针")
	}
	obj := (*comObj)(unsafe.Pointer(ptr))
	var out uintptr
	hr, _, _ := syscall.SyscallN(obj.vtbl[0], ptr, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if int32(hr) < 0 {
		return 0, fmt.Errorf("QueryInterface 失败: 0x%08X", uint32(hr))
	}
	return out, nil
}

func makeHString(s string) (uintptr, error) {
	u16, err := syscall.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var hs uintptr
	// UTF16FromString 末尾带 '\0'，length 不含结尾空字符
	hr, _, _ := procWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&hs)),
	)
	if int32(hr) < 0 {
		return 0, fmt.Errorf("WindowsCreateString 失败: 0x%08X", uint32(hr))
	}
	return hs, nil
}

func freeHString(hs uintptr) {
	if hs != 0 {
		_, _, _ = procWindowsDeleteString.Call(hs)
	}
}

func readHString(hs uintptr) string {
	if hs == 0 {
		return ""
	}
	var length uint32
	rawPtr, _, _ := procWindowsGetStringRawBuffer.Call(hs, uintptr(unsafe.Pointer(&length)))
	if rawPtr == 0 || length == 0 {
		return ""
	}
	buf := unsafe.Slice((*uint16)(unsafe.Pointer(rawPtr)), length)
	return syscall.UTF16ToString(buf)
}

func getActivationFactory(className string, iid *winGUID) (uintptr, error) {
	hs, err := makeHString(className)
	if err != nil {
		return 0, err
	}
	defer freeHString(hs)

	var factory uintptr
	hr, _, _ := procRoGetActivationFactory.Call(hs, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&factory)))
	if int32(hr) < 0 {
		return 0, fmt.Errorf("RoGetActivationFactory(%s) 失败: 0x%08X", className, uint32(hr))
	}
	return factory, nil
}

func waitWinRTAsyncOp(asyncOp uintptr, outResult *uintptr) error {
	infoPtr, err := comQueryInterface(asyncOp, &iidIAsyncInfo)
	if err != nil {
		return err
	}
	defer comRelease(infoPtr)

	infoObj := (*comObj)(unsafe.Pointer(infoPtr))
	deadline := time.Now().Add(15 * time.Second)
	for {
		var status uint32
		// IAsyncInfo::get_Status 位于槽位 7
		hr, _, _ := syscall.SyscallN(infoObj.vtbl[7], infoPtr, uintptr(unsafe.Pointer(&status)))
		if int32(hr) < 0 {
			return fmt.Errorf("IAsyncInfo.Status 失败: 0x%08X", uint32(hr))
		}
		if status != asyncStatusStarted {
			if status != asyncStatusComplete {
				var errCode int32
				_, _, _ = syscall.SyscallN(infoObj.vtbl[8], infoPtr, uintptr(unsafe.Pointer(&errCode)))
				return fmt.Errorf("WinRT 异步任务未正常完成 (status=%d, err=0x%08X)", status, uint32(errCode))
			}
			break
		}
		if time.Now().After(deadline) {
			return errors.New("Windows 本地 OCR 识别超时")
		}
		time.Sleep(2 * time.Millisecond)
	}

	opObj := (*comObj)(unsafe.Pointer(asyncOp))
	// IAsyncOperation<T>::GetResults 位于槽位 8
	hr, _, _ := syscall.SyscallN(opObj.vtbl[8], asyncOp, uintptr(unsafe.Pointer(outResult)))
	if int32(hr) < 0 {
		return fmt.Errorf("IAsyncOperation.GetResults 失败: 0x%08X", uint32(hr))
	}
	return nil
}

// recognizeNativeOCR 在独立 MTA 线程上直调 Windows.Media.Ocr.OcrEngine 执行纯离线文字识别，
// 并提取每行的包围盒坐标以支持多列表格按行还原。
func recognizeNativeOCR(img *image.NRGBA) ([]ocrTextLine, string, error) {
	if img == nil {
		return nil, "", errors.New("OCR 输入图像不能为空")
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return nil, "", errors.New("OCR 输入图像尺寸无效")
	}

	type ocrWorkerRes struct {
		lines []ocrTextLine
		err   error
	}
	ch := make(chan ocrWorkerRes, 1)

	type winRect struct {
		X, Y, Width, Height float32
	}

	// 使用独立锁线程的 MTA 协程初始化 WinRT，避免干扰 Wails 主窗口 STA 线程模型
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hrInit, _, _ := procRoInitialize.Call(uintptr(roInitMultiThreaded))
		if int32(hrInit) >= 0 {
			defer procRoUninitialize.Call()
		} else if uint32(hrInit) != 0x80010106 { // RPC_E_CHANGED_MODE 可继续使用已有单元
			ch <- ocrWorkerRes{err: fmt.Errorf("WinRT 初始化失败: 0x%08X", uint32(hrInit))}
			return
		}

		// 1. 获取 OcrEngine 静态工厂并创建用户语言识别引擎
		ocrStatics, err := getActivationFactory("Windows.Media.Ocr.OcrEngine", &iidIOcrEngineStatics)
		if err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		defer comRelease(ocrStatics)

		ocrStaticsObj := (*comObj)(unsafe.Pointer(ocrStatics))
		var ocrEngine uintptr
		// IOcrEngineStatics::TryCreateFromUserProfileLanguages 位于槽位 10
		hr, _, _ := syscall.SyscallN(ocrStaticsObj.vtbl[10], ocrStatics, uintptr(unsafe.Pointer(&ocrEngine)))
		if int32(hr) < 0 || ocrEngine == 0 {
			ch <- ocrWorkerRes{err: errors.New("系统未安装可用的 Windows OCR 语言包，请在系统「设置 → 时间和语言」中添加中文或英文语言包")}
			return
		}
		defer comRelease(ocrEngine)

		// 2. 创建 Windows.Storage.Streams.Buffer 并填充 BGRA 像素
		bufBytes := w * h * 4
		bufFactory, err := getActivationFactory("Windows.Storage.Streams.Buffer", &iidIBufferFactory)
		if err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		defer comRelease(bufFactory)

		bufFactoryObj := (*comObj)(unsafe.Pointer(bufFactory))
		var iBuffer uintptr
		// IBufferFactory::Create(capacity, out IBuffer) 位于槽位 6
		hr, _, _ = syscall.SyscallN(bufFactoryObj.vtbl[6], bufFactory, uintptr(uint32(bufBytes)), uintptr(unsafe.Pointer(&iBuffer)))
		if int32(hr) < 0 || iBuffer == 0 {
			ch <- ocrWorkerRes{err: fmt.Errorf("创建 WinRT Buffer 失败: 0x%08X", uint32(hr))}
			return
		}
		defer comRelease(iBuffer)

		byteAccess, err := comQueryInterface(iBuffer, &iidIBufferByteAccess)
		if err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		defer comRelease(byteAccess)

		byteAccessObj := (*comObj)(unsafe.Pointer(byteAccess))
		var rawBufPtr uintptr
		// IBufferByteAccess::Buffer(out *byte) 位于槽位 3（继承自 IUnknown）
		hr, _, _ = syscall.SyscallN(byteAccessObj.vtbl[3], byteAccess, uintptr(unsafe.Pointer(&rawBufPtr)))
		if int32(hr) < 0 || rawBufPtr == 0 {
			ch <- ocrWorkerRes{err: fmt.Errorf("获取 WinRT Buffer 指针失败: 0x%08X", uint32(hr))}
			return
		}

		dstPix := unsafe.Slice((*byte)(unsafe.Pointer(rawBufPtr)), bufBytes)
		for y := 0; y < h; y++ {
			srcRow := img.Pix[y*img.Stride:]
			dstRow := dstPix[y*w*4:]
			for x := 0; x < w; x++ {
				off := x * 4
				dstRow[off+0] = srcRow[off+2] // B
				dstRow[off+1] = srcRow[off+1] // G
				dstRow[off+2] = srcRow[off+0] // R
				dstRow[off+3] = 255
			}
		}

		iBufferObj := (*comObj)(unsafe.Pointer(iBuffer))
		// IBuffer::put_Length(uint32) 位于槽位 8
		_, _, _ = syscall.SyscallN(iBufferObj.vtbl[8], iBuffer, uintptr(uint32(bufBytes)))

		// 3. 通过 SoftwareBitmap.CreateCopyFromBuffer 构建 WinRT 位图
		sbStatics, err := getActivationFactory("Windows.Graphics.Imaging.SoftwareBitmap", &iidISoftwareBmpStats)
		if err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		defer comRelease(sbStatics)

		sbStaticsObj := (*comObj)(unsafe.Pointer(sbStatics))
		var softwareBmp uintptr
		// ISoftwareBitmapStatics::CreateCopyFromBuffer(buffer, format, width, height, out) 位于槽位 9
		hr, _, _ = syscall.SyscallN(
			sbStaticsObj.vtbl[9],
			sbStatics,
			iBuffer,
			uintptr(int32(bitmapPixelBgra8)),
			uintptr(int32(w)),
			uintptr(int32(h)),
			uintptr(unsafe.Pointer(&softwareBmp)),
		)
		if int32(hr) < 0 || softwareBmp == 0 {
			ch <- ocrWorkerRes{err: fmt.Errorf("构建 WinRT SoftwareBitmap 失败: 0x%08X", uint32(hr))}
			return
		}
		defer comRelease(softwareBmp)

		// 4. 调用 IOcrEngine::RecognizeAsync 识别文本
		enginePtr := ocrEngine
		// 保险起见确保接口指针为 IOcrEngine
		if qiEngine, qErr := comQueryInterface(ocrEngine, &iidIOcrEngine); qErr == nil && qiEngine != 0 {
			enginePtr = qiEngine
			defer comRelease(qiEngine)
		}
		engineObj := (*comObj)(unsafe.Pointer(enginePtr))
		var asyncOp uintptr
		// IOcrEngine::RecognizeAsync(bitmap, out IAsyncOperation<OcrResult>) 位于槽位 6
		hr, _, _ = syscall.SyscallN(engineObj.vtbl[6], enginePtr, softwareBmp, uintptr(unsafe.Pointer(&asyncOp)))
		if int32(hr) < 0 || asyncOp == 0 {
			ch <- ocrWorkerRes{err: fmt.Errorf("调用 OcrEngine.RecognizeAsync 失败: 0x%08X", uint32(hr))}
			return
		}
		defer comRelease(asyncOp)

		var ocrResult uintptr
		if err := waitWinRTAsyncOp(asyncOp, &ocrResult); err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		if ocrResult == 0 {
			ch <- ocrWorkerRes{lines: nil}
			return
		}
		defer comRelease(ocrResult)

		// 5. 提取逐行结果 IOcrResult::get_Lines() -> IVectorView<OcrLine>
		resObj := (*comObj)(unsafe.Pointer(ocrResult))
		var linesView uintptr
		// IOcrResult::get_Lines 位于槽位 6
		hr, _, _ = syscall.SyscallN(resObj.vtbl[6], ocrResult, uintptr(unsafe.Pointer(&linesView)))
		if int32(hr) < 0 || linesView == 0 {
			// 回退读取 IOcrResult::get_Text (槽位 8)
			var hsText uintptr
			hrText, _, _ := syscall.SyscallN(resObj.vtbl[8], ocrResult, uintptr(unsafe.Pointer(&hsText)))
			if int32(hrText) >= 0 && hsText != 0 {
				txt := readHString(hsText)
				freeHString(hsText)
				if txt != "" {
					ch <- ocrWorkerRes{lines: []ocrTextLine{{text: txt}}}
					return
				}
			}
			ch <- ocrWorkerRes{lines: nil}
			return
		}
		defer comRelease(linesView)

		vecObj := (*comObj)(unsafe.Pointer(linesView))
		var lineCount uint32
		// IVectorView<T>::get_Size 位于槽位 7
		hr, _, _ = syscall.SyscallN(vecObj.vtbl[7], linesView, uintptr(unsafe.Pointer(&lineCount)))
		if int32(hr) < 0 {
			ch <- ocrWorkerRes{err: fmt.Errorf("读取 OCR 行数失败: 0x%08X", uint32(hr))}
			return
		}

		lines := make([]ocrTextLine, 0, lineCount)
		for i := uint32(0); i < lineCount; i++ {
			var linePtr uintptr
			// IVectorView<T>::GetAt(index, out item) 位于槽位 6
			hr, _, _ = syscall.SyscallN(vecObj.vtbl[6], linesView, uintptr(i), uintptr(unsafe.Pointer(&linePtr)))
			if int32(hr) < 0 || linePtr == 0 {
				continue
			}
			lineObj := (*comObj)(unsafe.Pointer(linePtr))
			var lineText string
			var hsLine uintptr
			// IOcrLine::get_Text 位于槽位 7
			hrLine, _, _ := syscall.SyscallN(lineObj.vtbl[7], linePtr, uintptr(unsafe.Pointer(&hsLine)))
			if int32(hrLine) >= 0 && hsLine != 0 {
				lineText = readHString(hsLine)
				freeHString(hsLine)
			}

			// 从 IOcrLine::get_Words (槽位 6) 计算整行外接矩形，用于多列表格同行合并
			var minX, minY, maxX, maxY float32
			hasRect := false
			var wordsView uintptr
			hrWords, _, _ := syscall.SyscallN(lineObj.vtbl[6], linePtr, uintptr(unsafe.Pointer(&wordsView)))
			if int32(hrWords) >= 0 && wordsView != 0 {
				wVecObj := (*comObj)(unsafe.Pointer(wordsView))
				var wordCount uint32
				hrWC, _, _ := syscall.SyscallN(wVecObj.vtbl[7], wordsView, uintptr(unsafe.Pointer(&wordCount)))
				if int32(hrWC) >= 0 {
					for wi := uint32(0); wi < wordCount; wi++ {
						var wordPtr uintptr
						hrW, _, _ := syscall.SyscallN(wVecObj.vtbl[6], wordsView, uintptr(wi), uintptr(unsafe.Pointer(&wordPtr)))
						if int32(hrW) >= 0 && wordPtr != 0 {
							wordObj := (*comObj)(unsafe.Pointer(wordPtr))
							var rc winRect
							// IOcrWord::get_BoundingRect 位于槽位 6 (Win64 ABI 16 字节结构体通过隐藏指针返回)
							hrRc, _, _ := syscall.SyscallN(wordObj.vtbl[6], wordPtr, uintptr(unsafe.Pointer(&rc)))
							if int32(hrRc) >= 0 && rc.Width > 0 && rc.Height > 0 {
								if !hasRect {
									minX, minY = rc.X, rc.Y
									maxX, maxY = rc.X+rc.Width, rc.Y+rc.Height
									hasRect = true
								} else {
									if rc.X < minX {
										minX = rc.X
									}
									if rc.Y < minY {
										minY = rc.Y
									}
									if rc.X+rc.Width > maxX {
										maxX = rc.X + rc.Width
									}
									if rc.Y+rc.Height > maxY {
										maxY = rc.Y + rc.Height
									}
								}
							}
							comRelease(wordPtr)
						}
					}
				}
				comRelease(wordsView)
			}

			comRelease(linePtr)
			if lineText != "" {
				item := ocrTextLine{text: lineText}
				if hasRect {
					item.x = minX
					item.y = minY
					item.width = maxX - minX
					item.height = maxY - minY
				}
				lines = append(lines, item)
			}
		}

		ch <- ocrWorkerRes{lines: lines}
	}()

	res := <-ch
	if res.err != nil {
		return nil, "", res.err
	}
	return res.lines, "Windows.Media.Ocr (离线)", nil
}
