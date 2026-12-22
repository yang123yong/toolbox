package screenshot

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestCleanOCRLineText(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"T001box 工 具 箱 2026", "T001box 工具箱 2026"},
		{"PH3 0.45ppm 状 态 ： 正 常 OK", "PH3 0.45ppm 状态：正常 OK"},
		{"  Hello   World  ", "Hello World"},
		{"全 角 测 试 （ 已 完 成 ）", "全角测试（已完成）"},
		{"   ", ""},
	}
	for _, tc := range cases {
		got := cleanOCRLineText(tc.in)
		if got != tc.want {
			t.Fatalf("cleanOCRLineText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPreprocessOCRImage(t *testing.T) {
	// 暗色小图（200x80）应被反色为亮底、灰度化并触发 2x 放大与 16px 白边
	dark := image.NewNRGBA(image.Rect(0, 0, 200, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 200; x++ {
			dark.SetNRGBA(x, y, color.NRGBA{R: 20, G: 24, B: 30, A: 255})
		}
	}
	pre := preprocessOCRImage(dark)
	wantW := 200*2 + 32
	wantH := 80*2 + 32
	if pre.Bounds().Dx() != wantW || pre.Bounds().Dy() != wantH {
		t.Fatalf("expected preprocessed size %dx%d, got %dx%d", wantW, wantH, pre.Bounds().Dx(), pre.Bounds().Dy())
	}
	edge := pre.NRGBAAt(4, 4)
	if edge.R != 255 || edge.G != 255 || edge.B != 255 {
		t.Fatalf("expected white padding border, got %+v", edge)
	}
	center := pre.NRGBAAt(wantW/2, wantH/2)
	if center.R < 200 || center.G < 200 || center.B < 200 {
		t.Fatalf("expected dark image to be inverted to light background, got %+v", center)
	}
}

func TestMergeAndCleanOCRLinesTable(t *testing.T) {
	raw := []ocrTextLine{
		{text: "名 称", x: 60, y: 20, width: 40, height: 18},
		{text: "修 改 日 期", x: 240, y: 21, width: 90, height: 18},
		{text: "大 小", x: 460, y: 20, width: 40, height: 18},
		{text: "toolbox.exe", x: 60, y: 56, width: 110, height: 18},
		{text: "2026/12/16 9:43", x: 240, y: 57, width: 140, height: 18},
		{text: "11,150 KB", x: 460, y: 56, width: 90, height: 18},
	}
	got := mergeAndCleanOCRLines(raw)
	if len(got) != 2 {
		t.Fatalf("expected 2 merged table rows, got %d (%v)", len(got), got)
	}
	if !strings.Contains(got[0], "名称") || !strings.Contains(got[0], "修改日期") || !strings.Contains(got[0], "大小") {
		t.Fatalf("unexpected header row: %q", got[0])
	}
	if !strings.Contains(got[1], "toolbox.exe") || !strings.Contains(got[1], "11,150 KB") {
		t.Fatalf("unexpected data row: %q", got[1])
	}
}

func TestCleanOCRLineTextNormalization(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"11 ， 150 KB", "11,150 KB"},
		{"2026 / 12 / 16 9 ： 43", "2026/12/16 9:43"},
		{"状 态 ： 正 常", "状态：正常"},
		{"２０２６ 年 １ 月", "2026 年 1 月"},
		{"50 %", "50%"},
		{"\u200B工\uFEFF具\u200D箱", "工具箱"},
		{"Hello , World", "Hello, World"},
		{"A , B", "A, B"},
	}
	for _, tc := range cases {
		if got := cleanOCRLineText(tc.in); got != tc.want {
			t.Fatalf("cleanOCRLineText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestChooseOCRScale(t *testing.T) {
	cases := []struct {
		width int
		want  float64
	}{
		{200, 2},
		{892, 2},
		{1366, 2},
		{1600, 2},
		{1920, 2},
		{2400, 2},
		{2560, 1.5},
		{3200, 1.5},
		{3840, 1},
	}
	for _, tc := range cases {
		if got := chooseOCRScale(tc.width); got != tc.want {
			t.Fatalf("chooseOCRScale(%d) = %v, want %v", tc.width, got, tc.want)
		}
	}
}

func TestPreprocessOCRImageFullScreenUpscale(t *testing.T) {
	// 1920x1080 全屏白底截图应放大 2 倍（此前超过 1800 直接不放大，小字识别率低）
	img := image.NewNRGBA(image.Rect(0, 0, 1920, 1080))
	for y := 0; y < 1080; y++ {
		for x := 0; x < 1920; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 250, G: 250, B: 250, A: 255})
		}
	}
	pre := preprocessOCRImage(img)
	if gotW, gotH := pre.Bounds().Dx(), pre.Bounds().Dy(); gotW != 1920*2+32 || gotH != 1080*2+32 {
		t.Fatalf("expected 1920x1080 preprocessed to %dx%d, got %dx%d", 1920*2+32, 1080*2+32, gotW, gotH)
	}
}

func TestNormalizeOCRContrastStretch(t *testing.T) {
	// 低对比度图（文字 120 / 背景 180）应被拉伸到接近全量程
	img := image.NewNRGBA(image.Rect(0, 0, 100, 50))
	for y := 0; y < 50; y++ {
		for x := 0; x < 100; x++ {
			v := uint8(180)
			if y >= 25 {
				v = 120
			}
			img.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	norm, inverted := normalizeOCRSource(img, ocrInvertAuto)
	if inverted {
		t.Fatalf("light image should not be inverted")
	}
	top := norm.NRGBAAt(10, 10)
	bottom := norm.NRGBAAt(10, 40)
	if top.R < 245 || bottom.R > 10 {
		t.Fatalf("expected contrast stretch to ~255/~0, got top=%d bottom=%d", top.R, bottom.R)
	}
}

func TestCleanOCRIconNoise(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"0 开始(Alt+Q)", "开始(Alt+Q)"},
		{"0    原生框选截屏", "原生框选截屏"},
		{"A 全局呼出框选", "全局呼出框选"},
		{"0 捕获全屏", "捕获全屏"},
		{"冚", ""},
		{"冂囗", ""},
		{"囗隐", "囗隐"},
		{"艹", ""},
		{"0", "0"},
		{"11,150 KB", "11,150 KB"},
		{"v1.0.0", "v1.0.0"},
	}
	for _, tc := range cases {
		if got := cleanOCRIconNoise(tc.in); got != tc.want {
			t.Fatalf("cleanOCRIconNoise(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUpscaleBicubicNRGBA(t *testing.T) {
	// 4x2 灰度图放大 2 倍：尺寸正确、边缘保持锐利（暗侧不被插值拉亮到中间值）
	src := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			v := uint8(0)
			if x >= 2 {
				v = 255
			}
			src.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	dst := upscaleBicubicNRGBA(src, 8, 4)
	if dst.Bounds().Dx() != 8 || dst.Bounds().Dy() != 4 {
		t.Fatalf("expected 8x4, got %dx%d", dst.Bounds().Dx(), dst.Bounds().Dy())
	}
	if got := dst.NRGBAAt(1, 1).R; got > 16 {
		t.Fatalf("expected dark side stay dark, got %d", got)
	}
	if got := dst.NRGBAAt(6, 1).R; got < 239 {
		t.Fatalf("expected bright side stay bright, got %d", got)
	}
	if a := dst.NRGBAAt(4, 2).A; a != 255 {
		t.Fatalf("expected opaque output, got alpha %d", a)
	}
}

func TestMergeAndCleanOCRLinesDedupeAndSort(t *testing.T) {
	raw := []ocrTextLine{
		// 分块重叠产生的重复片段
		{text: "第二行", x: 20, y: 60, width: 60, height: 20},
		{text: "第二行", x: 21, y: 61, width: 60, height: 20},
		// 同一行不同字号（垂直重叠）应归入同一行
		{text: "大 标 题", x: 20, y: 10, width: 120, height: 32},
		{text: "小字", x: 160, y: 20, width: 40, height: 16},
	}
	got := mergeAndCleanOCRLines(raw)
	if len(got) != 2 {
		t.Fatalf("expected 2 rows, got %d (%v)", len(got), got)
	}
	if got[0] != "大标题 小字" {
		t.Fatalf("unexpected first row: %q", got[0])
	}
	if got[1] != "第二行" {
		t.Fatalf("expected duplicate fragment removed, got %q", got[1])
	}
}
