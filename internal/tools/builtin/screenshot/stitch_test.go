package screenshot

import (
	"image"
	"image/color"
	"testing"
)

// makeSyntheticLongPage 构造一张 240x800 的合成长文档图像（每行带独特高频纹理颜色，模拟网页文字与卡片）
func makeSyntheticLongPage(w, totalH int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, totalH))
	for y := 0; y < totalH; y++ {
		for x := 0; x < w; x++ {
			// 带行特征和列特征，避免大面积同色假匹配
			r := uint8((y*7 + x*3) % 230 + 15)
			g := uint8((y*11 + x*5 + (y/17)*37) % 230 + 15)
			b := uint8((y*13 + x*2 + (x/23)*41) % 230 + 15)
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return img
}

func TestScrollStitcherBasicOverlap(t *testing.T) {
	w := 240
	full := makeSyntheticLongPage(w, 600)
	vh := 220

	st := newScrollStitcher(w, vh)
	// 依次按 0, 120, 240, 360, 380(触底) 截取视口
	offsets := []int{0, 120, 240, 360, 380}
	for i, off := range offsets {
		frame := cropNRGBA(full, image.Rect(0, off, w, off+vh))
		added, unchanged, limit, err := st.AddFrame(frame)
		if err != nil {
			t.Fatalf("frame %d failed: %v", i, err)
		}
		if unchanged || limit {
			t.Fatalf("frame %d unexpected state: unchanged=%v limit=%v", i, unchanged, limit)
		}
		if i > 0 && added <= 0 {
			t.Fatalf("frame %d expected positive added rows, got %d", i, added)
		}
	}

	// 再次传入相同末帧应当判定 unchanged
	last := cropNRGBA(full, image.Rect(0, 380, w, 380+vh))
	added, unchanged, _, err := st.AddFrame(last)
	if err != nil || !unchanged || added != 0 {
		t.Fatalf("expected unchanged frame, got added=%d unchanged=%v err=%v", added, unchanged, err)
	}

	res := st.Result()
	if res.Bounds().Dx() != w || res.Bounds().Dy() != 600 {
		t.Fatalf("expected stitched size %dx600, got %dx%d", w, res.Bounds().Dx(), res.Bounds().Dy())
	}

	// 逐像素核对拼接结果与原始长图完全一致
	for y := 0; y < 600; y += 7 {
		for x := 0; x < w-20; x += 11 {
			got := res.NRGBAAt(x, y)
			want := full.NRGBAAt(x, y)
			if got != want {
				t.Fatalf("pixel mismatch at (%d,%d): got=%+v want=%+v", x, y, got, want)
			}
		}
	}
}

func TestScrollStitcherWithStickyHeaderAndFooter(t *testing.T) {
	w := 260
	body := makeSyntheticLongPage(w, 500)
	stickyTopH := 36
	stickyBotH := 28
	vh := 240
	bodyWinH := vh - stickyTopH - stickyBotH // 176

	makeViewFrame := func(scrollY int) *image.NRGBA {
		frame := image.NewNRGBA(image.Rect(0, 0, w, vh))
		// 吸顶栏（带丰富纹理）
		for y := 0; y < stickyTopH; y++ {
			for x := 0; x < w; x++ {
				frame.SetNRGBA(x, y, color.NRGBA{R: 30, G: uint8(60 + (x*3)%140), B: uint8(180 + y), A: 255})
			}
		}
		// 滚动正文
		for y := 0; y < bodyWinH; y++ {
			for x := 0; x < w; x++ {
				frame.SetNRGBA(x, stickyTopH+y, body.NRGBAAt(x, scrollY+y))
			}
		}
		// 吸底栏
		for y := 0; y < stickyBotH; y++ {
			for x := 0; x < w; x++ {
				frame.SetNRGBA(x, vh-stickyBotH+y, color.NRGBA{R: uint8(40 + (x*5)%120), G: 40, B: 60, A: 255})
			}
		}
		return frame
	}

	st := newScrollStitcher(w, vh)
	scrollSteps := []int{0, 90, 180, 270, 324} // 324 + 176 = 500
	for i, sy := range scrollSteps {
		_, unchanged, _, err := st.AddFrame(makeViewFrame(sy))
		if err != nil || unchanged {
			t.Fatalf("sticky frame %d (scrollY=%d) failed: unchanged=%v err=%v", i, sy, unchanged, err)
		}
	}

	res := st.Result()
	expectedTotalH := stickyTopH + 500 + stickyBotH // 564
	if res.Bounds().Dy() != expectedTotalH {
		t.Fatalf("expected stitched height %d with single sticky header/footer, got %d (stickyTop=%d stickyBot=%d)",
			expectedTotalH, res.Bounds().Dy(), st.stickyTop, st.stickyBottom)
	}

	// 验证正文中部像素没有因为吸顶/吸底栏而错位或重复
	sampleBodyY := 310
	got := res.NRGBAAt(50, stickyTopH+sampleBodyY)
	want := body.NRGBAAt(50, sampleBodyY)
	if got != want {
		t.Fatalf("body pixel mismatch at %d: got=%+v want=%+v", sampleBodyY, got, want)
	}
}
