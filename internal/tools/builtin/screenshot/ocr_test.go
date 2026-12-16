package screenshot

import (
	"image"
	"image/color"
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
	// 暗色小图应被反色为亮底，且尺寸放大 2 倍并加 16px 白边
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
