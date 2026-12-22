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
	iidILanguageFactory  = winGUID{0x9b0252ac, 0x0c27, 0x44f8, [8]byte{0xb7, 0x92, 0x97, 0x93, 0xfb, 0x66, 0xc6, 0x3e}}
)

// comObj 是 COM 接口指针的头部（vtable 指针）。
// 接口指针统一用 unsafe.Pointer 保存：syscall 返回/写入的指针不再经过
// uintptr -> unsafe.Pointer 转换，符合 go vet 的 unsafeptr 规则。
type comObj struct {
	vtbl *[64]uintptr
}

func comRelease(ptr unsafe.Pointer) {
	if ptr == nil {
		return
	}
	obj := (*comObj)(ptr)
	_, _, _ = syscall.SyscallN(obj.vtbl[2], uintptr(ptr))
}

func comQueryInterface(ptr unsafe.Pointer, iid *winGUID) (unsafe.Pointer, error) {
	if ptr == nil {
		return nil, errors.New("空 COM 接口指针")
	}
	obj := (*comObj)(ptr)
	var out unsafe.Pointer
	hr, _, _ := syscall.SyscallN(obj.vtbl[0], uintptr(ptr), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if int32(hr) < 0 {
		return nil, fmt.Errorf("QueryInterface 失败: 0x%08X", uint32(hr))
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
	// WindowsGetStringRawBuffer 通过返回值返回 PCWSTR，syscall 只能拿到 uintptr；
	// 用 RtlMoveMemory 拷贝到 Go 缓冲区，避免 uintptr -> unsafe.Pointer 转换。
	buf := make([]uint16, length)
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), rawPtr, uintptr(length)*2)
	return syscall.UTF16ToString(buf)
}

func getActivationFactory(className string, iid *winGUID) (unsafe.Pointer, error) {
	hs, err := makeHString(className)
	if err != nil {
		return nil, err
	}
	defer freeHString(hs)

	var factory unsafe.Pointer
	hr, _, _ := procRoGetActivationFactory.Call(hs, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&factory)))
	if int32(hr) < 0 {
		return nil, fmt.Errorf("RoGetActivationFactory(%s) 失败: 0x%08X", className, uint32(hr))
	}
	return factory, nil
}

func waitWinRTAsyncOp(asyncOp unsafe.Pointer, outResult *unsafe.Pointer) error {
	infoPtr, err := comQueryInterface(asyncOp, &iidIAsyncInfo)
	if err != nil {
		return err
	}
	defer comRelease(infoPtr)

	infoObj := (*comObj)(infoPtr)
	deadline := time.Now().Add(15 * time.Second)
	for {
		var status uint32
		// IAsyncInfo::get_Status 位于槽位 7
		hr, _, _ := syscall.SyscallN(infoObj.vtbl[7], uintptr(infoPtr), uintptr(unsafe.Pointer(&status)))
		if int32(hr) < 0 {
			return fmt.Errorf("IAsyncInfo.Status 失败: 0x%08X", uint32(hr))
		}
		if status != asyncStatusStarted {
			if status != asyncStatusComplete {
				var errCode int32
				_, _, _ = syscall.SyscallN(infoObj.vtbl[8], uintptr(infoPtr), uintptr(unsafe.Pointer(&errCode)))
				return fmt.Errorf("WinRT 异步任务未正常完成 (status=%d, err=0x%08X)", status, uint32(errCode))
			}
			break
		}
		if time.Now().After(deadline) {
			return errors.New("Windows 本地 OCR 识别超时")
		}
		time.Sleep(2 * time.Millisecond)
	}

	opObj := (*comObj)(asyncOp)
	// IAsyncOperation<T>::GetResults 位于槽位 8
	hr, _, _ := syscall.SyscallN(opObj.vtbl[8], uintptr(asyncOp), uintptr(unsafe.Pointer(outResult)))
	if int32(hr) < 0 {
		return fmt.Errorf("IAsyncOperation.GetResults 失败: 0x%08X", uint32(hr))
	}
	return nil
}

// createOCREngine 优先使用简体中文 OCR 引擎（zh-Hans 引擎同时支持中英文混排），
// 其次回退到用户语言配置，最后尝试英文引擎，避免用户配置语言与已安装语言包不一致时无法识别。
func createOCREngine(ocrStatics unsafe.Pointer) unsafe.Pointer {
	staticsObj := (*comObj)(ocrStatics)

	langFactory, _ := getActivationFactory("Windows.Globalization.Language", &iidILanguageFactory)
	if langFactory != nil {
		defer comRelease(langFactory)
	}

	tryLanguage := func(tag string) unsafe.Pointer {
		if langFactory == nil {
			return nil
		}
		hs, err := makeHString(tag)
		if err != nil {
			return nil
		}
		defer freeHString(hs)

		factoryObj := (*comObj)(langFactory)
		var lang unsafe.Pointer
		// ILanguageFactory::CreateLanguage(HSTRING, out ILanguage*) 位于槽位 6
		hr, _, _ := syscall.SyscallN(factoryObj.vtbl[6], uintptr(langFactory), hs, uintptr(unsafe.Pointer(&lang)))
		if int32(hr) < 0 || lang == nil {
			return nil
		}
		defer comRelease(lang)

		var engine unsafe.Pointer
		// IOcrEngineStatics::TryCreateFromLanguage(language, out engine) 位于槽位 9
		hr, _, _ = syscall.SyscallN(staticsObj.vtbl[9], uintptr(ocrStatics), uintptr(lang), uintptr(unsafe.Pointer(&engine)))
		if int32(hr) < 0 || engine == nil {
			return nil
		}
		return engine
	}

	for _, tag := range []string{"zh-Hans-CN", "zh-Hans", "zh-Hant-TW", "zh-Hant"} {
		if engine := tryLanguage(tag); engine != nil {
			return engine
		}
	}

	var profileEngine unsafe.Pointer
	// IOcrEngineStatics::TryCreateFromUserProfileLanguages(out engine) 位于槽位 10
	hr, _, _ := syscall.SyscallN(staticsObj.vtbl[10], uintptr(ocrStatics), uintptr(unsafe.Pointer(&profileEngine)))
	if int32(hr) >= 0 && profileEngine != nil {
		return profileEngine
	}

	for _, tag := range []string{"en-US", "en-GB"} {
		if engine := tryLanguage(tag); engine != nil {
			return engine
		}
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

		// 1. 获取 OcrEngine 静态工厂并创建识别引擎
		ocrStatics, err := getActivationFactory("Windows.Media.Ocr.OcrEngine", &iidIOcrEngineStatics)
		if err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		defer comRelease(ocrStatics)

		ocrEngine := createOCREngine(ocrStatics)
		if ocrEngine == nil {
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

		bufFactoryObj := (*comObj)(bufFactory)
		var iBuffer unsafe.Pointer
		// IBufferFactory::Create(capacity, out IBuffer) 位于槽位 6
		hr, _, _ := syscall.SyscallN(bufFactoryObj.vtbl[6], uintptr(bufFactory), uintptr(uint32(bufBytes)), uintptr(unsafe.Pointer(&iBuffer)))
		if int32(hr) < 0 || iBuffer == nil {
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

		byteAccessObj := (*comObj)(byteAccess)
		var rawBufPtr unsafe.Pointer
		// IBufferByteAccess::Buffer(out *byte) 位于槽位 3（继承自 IUnknown）
		hr, _, _ = syscall.SyscallN(byteAccessObj.vtbl[3], uintptr(byteAccess), uintptr(unsafe.Pointer(&rawBufPtr)))
		if int32(hr) < 0 || rawBufPtr == nil {
			ch <- ocrWorkerRes{err: fmt.Errorf("获取 WinRT Buffer 指针失败: 0x%08X", uint32(hr))}
			return
		}

		dstPix := unsafe.Slice((*byte)(rawBufPtr), bufBytes)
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

		iBufferObj := (*comObj)(iBuffer)
		// IBuffer::put_Length(uint32) 位于槽位 8
		_, _, _ = syscall.SyscallN(iBufferObj.vtbl[8], uintptr(iBuffer), uintptr(uint32(bufBytes)))

		// 3. 通过 SoftwareBitmap.CreateCopyFromBuffer 构建 WinRT 位图
		sbStatics, err := getActivationFactory("Windows.Graphics.Imaging.SoftwareBitmap", &iidISoftwareBmpStats)
		if err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		defer comRelease(sbStatics)

		sbStaticsObj := (*comObj)(sbStatics)
		var softwareBmp unsafe.Pointer
		// ISoftwareBitmapStatics::CreateCopyFromBuffer(buffer, format, width, height, out) 位于槽位 9
		hr, _, _ = syscall.SyscallN(
			sbStaticsObj.vtbl[9],
			uintptr(sbStatics),
			uintptr(iBuffer),
			uintptr(int32(bitmapPixelBgra8)),
			uintptr(int32(w)),
			uintptr(int32(h)),
			uintptr(unsafe.Pointer(&softwareBmp)),
		)
		if int32(hr) < 0 || softwareBmp == nil {
			ch <- ocrWorkerRes{err: fmt.Errorf("构建 WinRT SoftwareBitmap 失败: 0x%08X", uint32(hr))}
			return
		}
		defer comRelease(softwareBmp)

		// 4. 调用 IOcrEngine::RecognizeAsync 识别文本
		enginePtr := ocrEngine
		// 保险起见确保接口指针为 IOcrEngine
		if qiEngine, qErr := comQueryInterface(ocrEngine, &iidIOcrEngine); qErr == nil && qiEngine != nil {
			enginePtr = qiEngine
			defer comRelease(qiEngine)
		}
		engineObj := (*comObj)(enginePtr)
		var asyncOp unsafe.Pointer
		// IOcrEngine::RecognizeAsync(bitmap, out IAsyncOperation<OcrResult>) 位于槽位 6
		hr, _, _ = syscall.SyscallN(engineObj.vtbl[6], uintptr(enginePtr), uintptr(softwareBmp), uintptr(unsafe.Pointer(&asyncOp)))
		if int32(hr) < 0 || asyncOp == nil {
			ch <- ocrWorkerRes{err: fmt.Errorf("调用 OcrEngine.RecognizeAsync 失败: 0x%08X", uint32(hr))}
			return
		}
		defer comRelease(asyncOp)

		var ocrResult unsafe.Pointer
		if err := waitWinRTAsyncOp(asyncOp, &ocrResult); err != nil {
			ch <- ocrWorkerRes{err: err}
			return
		}
		if ocrResult == nil {
			ch <- ocrWorkerRes{lines: nil}
			return
		}
		defer comRelease(ocrResult)

		// 5. 提取逐行结果 IOcrResult::get_Lines() -> IVectorView<OcrLine>
		resObj := (*comObj)(ocrResult)
		var linesView unsafe.Pointer
		// IOcrResult::get_Lines 位于槽位 6
		hr, _, _ = syscall.SyscallN(resObj.vtbl[6], uintptr(ocrResult), uintptr(unsafe.Pointer(&linesView)))
		if int32(hr) < 0 || linesView == nil {
			// 回退读取 IOcrResult::get_Text (槽位 8)
			var hsText uintptr
			hrText, _, _ := syscall.SyscallN(resObj.vtbl[8], uintptr(ocrResult), uintptr(unsafe.Pointer(&hsText)))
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

		vecObj := (*comObj)(linesView)
		var lineCount uint32
		// IVectorView<T>::get_Size 位于槽位 7
		hr, _, _ = syscall.SyscallN(vecObj.vtbl[7], uintptr(linesView), uintptr(unsafe.Pointer(&lineCount)))
		if int32(hr) < 0 {
			ch <- ocrWorkerRes{err: fmt.Errorf("读取 OCR 行数失败: 0x%08X", uint32(hr))}
			return
		}

		lines := make([]ocrTextLine, 0, lineCount)
		for i := uint32(0); i < lineCount; i++ {
			var linePtr unsafe.Pointer
			// IVectorView<T>::GetAt(index, out item) 位于槽位 6
			hr, _, _ = syscall.SyscallN(vecObj.vtbl[6], uintptr(linesView), uintptr(i), uintptr(unsafe.Pointer(&linePtr)))
			if int32(hr) < 0 || linePtr == nil {
				continue
			}
			lineObj := (*comObj)(linePtr)
			var lineText string
			var hsLine uintptr
			// IOcrLine::get_Text 位于槽位 7
			hrLine, _, _ := syscall.SyscallN(lineObj.vtbl[7], uintptr(linePtr), uintptr(unsafe.Pointer(&hsLine)))
			if int32(hrLine) >= 0 && hsLine != 0 {
				lineText = readHString(hsLine)
				freeHString(hsLine)
			}

			// 从 IOcrLine::get_Words (槽位 6) 计算整行外接矩形，用于多列表格同行合并
			var minX, minY, maxX, maxY float32
			hasRect := false
			var wordsView unsafe.Pointer
			hrWords, _, _ := syscall.SyscallN(lineObj.vtbl[6], uintptr(linePtr), uintptr(unsafe.Pointer(&wordsView)))
			if int32(hrWords) >= 0 && wordsView != nil {
				wVecObj := (*comObj)(wordsView)
				var wordCount uint32
				hrWC, _, _ := syscall.SyscallN(wVecObj.vtbl[7], uintptr(wordsView), uintptr(unsafe.Pointer(&wordCount)))
				if int32(hrWC) >= 0 {
					for wi := uint32(0); wi < wordCount; wi++ {
						var wordPtr unsafe.Pointer
						hrW, _, _ := syscall.SyscallN(wVecObj.vtbl[6], uintptr(wordsView), uintptr(wi), uintptr(unsafe.Pointer(&wordPtr)))
						if int32(hrW) >= 0 && wordPtr != nil {
							wordObj := (*comObj)(wordPtr)
							var rc winRect
							// IOcrWord::get_BoundingRect 位于槽位 6 (Win64 ABI 16 字节结构体通过隐藏指针返回)
							hrRc, _, _ := syscall.SyscallN(wordObj.vtbl[6], uintptr(wordPtr), uintptr(unsafe.Pointer(&rc)))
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
