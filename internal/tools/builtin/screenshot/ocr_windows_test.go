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
	"unsafe"
)

func TestRecognizeImageOCREndToEndWindows(t *testing.T) {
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
