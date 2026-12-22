//go:build windows

package screenshot

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"strings"
	"testing"
	"time"
	"unsafe"
)

// waitWinRTTearDown 在 OCR 测试结束前短暂等待：WinRT OCR 异步任务完成后若进程立即退出，
// 偶发在线程/DLL 卸载阶段触发访问冲突（测试进程退出时才会出现），等待片刻可规避。
func waitWinRTTearDown(t *testing.T) {
	t.Helper()
	t.Cleanup(func() { time.Sleep(200 * time.Millisecond) })
}

func TestRecognizeImageOCREndToEndWindows(t *testing.T) {
	waitWinRTTearDown(t)
	w, h := 680, 140
	bg := make([]byte, w*h*4)
	// 构造暗色背景卡片 (#1E242E)，同步验证暗色反色预处理 + GDI+ 真实字体渲染 + WinRT OCR 全链路
	for i := 0; i < len(bg); i += 4 {
		bg[i+0] = 46  // B
		bg[i+1] = 36  // G
		bg[i+2] = 30  // R
		bg[i+3] = 255 // A
	}

	dc, bmp, bits, err := createDIBWithBits(0, w, h, bg)
	if err != nil {
		t.Fatalf("createDIBWithBits failed: %v", err)
	}
	defer func() {
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(dc)
	}()

	drawTextGdip(dc, "Toolbox 工具箱 2026 状态正常", "Microsoft YaHei", 28, false, overlayColor{R: 245, G: 247, B: 250, A: 255}, 28, 42, nil)
	rawBGRA := unsafe.Slice((*byte)(bits), w*h*4)
	nrgba := bgraToNRGBA(rawBGRA, w, h)

	var buf bytes.Buffer
	if err := png.Encode(&buf, nrgba); err != nil {
		t.Fatalf("png encode failed: %v", err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	tool := New()
	payload, _ := json.Marshal(Payload{Action: ActionRecognizeOCR, DataURL: dataURL})
	rawRes, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		if strings.Contains(err.Error(), "未安装可用的 Windows OCR 语言包") {
			t.Skipf("no OCR language pack installed: %v", err)
		}
		t.Fatalf("ActionRecognizeOCR failed: %v", err)
	}

	res, ok := rawRes.(*OCRResult)
	if !ok {
		t.Fatalf("unexpected result type: %T", rawRes)
	}
	if !strings.Contains(res.Text, "工具箱") || !strings.Contains(res.Text, "2026") || !strings.Contains(res.Text, "状态正常") {
		t.Fatalf("unexpected OCR result %q (lines=%v engine=%s)", res.Text, res.Lines, res.Engine)
	}
	t.Logf("Recognized %q in %dms via %s", res.Text, res.DurationMs, res.Engine)
}

func TestRecognizeSmallUITableWindows(t *testing.T) {
	waitWinRTTearDown(t)
	// 模拟 892x486 资源管理器白底 13px 小字多列表格，验证 2x 灰度放大与同行表格合并效果
	w, h := 892, 486
	bg := make([]byte, w*h*4)
	for i := 0; i < len(bg); i += 4 {
		bg[i+0] = 255
		bg[i+1] = 255
		bg[i+2] = 255
		bg[i+3] = 255
	}
	dc, bmp, bits, err := createDIBWithBits(0, w, h, bg)
	if err != nil {
		t.Fatalf("createDIBWithBits failed: %v", err)
	}
	defer func() {
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(dc)
	}()

	black := overlayColor{R: 32, G: 32, B: 32, A: 255}
	drawTextGdip(dc, "名称", "Microsoft YaHei", 13, false, black, 140, 24, nil)
	drawTextGdip(dc, "修改日期", "Microsoft YaHei", 13, false, black, 360, 24, nil)
	drawTextGdip(dc, "类型", "Microsoft YaHei", 13, false, black, 540, 24, nil)
	drawTextGdip(dc, "大小", "Microsoft YaHei", 13, false, black, 690, 24, nil)

	drawTextGdip(dc, "toolbox.exe", "Microsoft YaHei", 13, false, black, 140, 118, nil)
	drawTextGdip(dc, "2026/12/16 9:43", "Microsoft YaHei", 13, false, black, 360, 118, nil)
	drawTextGdip(dc, "应用程序", "Microsoft YaHei", 13, false, black, 540, 118, nil)
	drawTextGdip(dc, "11,150 KB", "Microsoft YaHei", 13, false, black, 690, 118, nil)

	rawBGRA := unsafe.Slice((*byte)(bits), w*h*4)
	nrgba := bgraToNRGBA(rawBGRA, w, h)
	var buf bytes.Buffer
	if err := png.Encode(&buf, nrgba); err != nil {
		t.Fatalf("png encode failed: %v", err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	res, err := RecognizeImageOCR(dataURL)
	if err != nil {
		if strings.Contains(err.Error(), "未安装可用的 Windows OCR 语言包") {
			t.Skipf("no OCR language pack installed: %v", err)
		}
		t.Fatalf("RecognizeImageOCR failed: %v", err)
	}
	t.Logf("Small table OCR (%dms):\n%s", res.DurationMs, res.Text)
	if !strings.Contains(res.Text, "类型") || !strings.Contains(res.Text, "toolbox.exe") ||
		!strings.Contains(res.Text, "2026/12/16 9:43") || !strings.Contains(res.Text, "应用程序") ||
		!strings.Contains(res.Text, "11,150 KB") {
		t.Fatalf("expected small table text '类型', 'toolbox.exe', '2026/12/16 9:43', '应用程序' and '11,150 KB', got:\n%s", res.Text)
	}
}

func TestRecognizeLongScreenshotTilingWindows(t *testing.T) {
	waitWinRTTearDown(t)
	// 模拟滚动长截图（760x3200），验证纵向分块识别、坐标还原与重叠去重
	w, h := 760, 3200
	bg := make([]byte, w*h*4)
	for i := 0; i < len(bg); i += 4 {
		bg[i+0] = 255
		bg[i+1] = 255
		bg[i+2] = 255
		bg[i+3] = 255
	}
	dc, bmp, bits, err := createDIBWithBits(0, w, h, bg)
	if err != nil {
		t.Fatalf("createDIBWithBits failed: %v", err)
	}
	defer func() {
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(dc)
	}()

	black := overlayColor{R: 30, G: 30, B: 30, A: 255}
	markers := []string{"第一行内容", "第二行内容", "第三行内容", "第四行内容", "第五行内容"}
	yPositions := []int{80, 760, 1500, 2300, 3080}
	for i, text := range markers {
		drawTextGdip(dc, text, "Microsoft YaHei", 18, false, black, 60, yPositions[i], nil)
	}

	rawBGRA := unsafe.Slice((*byte)(bits), w*h*4)
	nrgba := bgraToNRGBA(rawBGRA, w, h)
	var buf bytes.Buffer
	if err := png.Encode(&buf, nrgba); err != nil {
		t.Fatalf("png encode failed: %v", err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	res, err := RecognizeImageOCR(dataURL)
	if err != nil {
		if strings.Contains(err.Error(), "未安装可用的 Windows OCR 语言包") {
			t.Skipf("no OCR language pack installed: %v", err)
		}
		t.Fatalf("RecognizeImageOCR failed: %v", err)
	}
	t.Logf("Long screenshot OCR (%dms):\n%s", res.DurationMs, res.Text)
	for _, marker := range markers {
		if strings.Count(res.Text, marker) != 1 {
			t.Fatalf("expected marker %q once, got %d times in:\n%s", marker, strings.Count(res.Text, marker), res.Text)
		}
	}
}
