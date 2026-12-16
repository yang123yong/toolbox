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
	// 暗色小图（200x80）应被反色为亮底、灰度化并触发 3x 放大与 16px 白边
	dark := image.NewNRGBA(image.Rect(0, 0, 200, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 200; x++ {
			dark.SetNRGBA(x, y, color.NRGBA{R: 20, G: 24, B: 30, A: 255})
		}
	}
	pre := preprocessOCRImage(dark)
	wantW := 200*3 + 32
	wantH := 80*3 + 32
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
