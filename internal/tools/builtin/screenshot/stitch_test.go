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

func TestScrollStitcherSparseChatWithoutScrollbar(t *testing.T) {
	// 模拟无滚动条、大面积纯灰留白的 QQ/微信风格聊天窗口（约 85% 面积为纯 #F5F5F5，仅局部存在小气泡）
	w, totalH := 640, 960
	bg := color.NRGBA{R: 245, G: 245, B: 245, A: 255}
	page := image.NewNRGBA(image.Rect(0, 0, w, totalH))
	for y := 0; y < totalH; y++ {
		for x := 0; x < w; x++ {
			page.SetNRGBA(x, y, bg)
		}
	}

	// 每隔 130px 放一个窄聊天气泡（无右侧滚动条）
	drawBubble := func(x0, y0, bw, bh int, c color.NRGBA, seed int) {
		for y := y0; y < y0+bh && y < totalH; y++ {
			for x := x0; x < x0+bw && x < w; x++ {
				if (x+y*3+seed)%5 == 0 {
					page.SetNRGBA(x, y, color.NRGBA{R: 30, G: 30, B: 30, A: 255})
				} else {
					page.SetNRGBA(x, y, c)
				}
			}
		}
	}
	for i := 0; i < 7; i++ {
		by := 24 + i*130
		if i%2 == 0 {
			drawBubble(28, by, 130, 44, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, i*17)
		} else {
			drawBubble(w-170, by, 140, 44, color.NRGBA{R: 149, G: 236, B: 105, A: 255}, i*29)
		}
	}

	vh := 380
	st := newScrollStitcher(w, vh)
	offsets := []int{0, 140, 290, 440, 580}
	for i, off := range offsets {
		frame := cropNRGBA(page, image.Rect(0, off, w, off+vh))
		added, unchanged, _, err := st.AddFrame(frame)
		if err != nil {
			t.Fatalf("chat frame %d failed: %v", i, err)
		}
		if unchanged || added <= 0 {
			t.Fatalf("sparse chat frame %d was skipped: added=%d unchanged=%v", i, added, unchanged)
		}
	}

	res := st.Result()
	if res.Bounds().Dx() != w || res.Bounds().Dy() != totalH {
		t.Fatalf("expected sparse chat stitched height %d, got %d", totalH, res.Bounds().Dy())
	}

	// 核对最后一条气泡像素准确对齐
	lastBubbleY := 24 + 6*130 + 12
	got := res.NRGBAAt(w-100, lastBubbleY)
	want := page.NRGBAAt(w-100, lastBubbleY)
	if got != want {
		t.Fatalf("sparse chat pixel mismatch at y=%d: got=%+v want=%+v", lastBubbleY, got, want)
	}
}

func TestScrollStitcherUpwardAndBidirectional(t *testing.T) {
	// 模拟从聊天窗口底部开始向上逆向滚动历史消息（含吸顶标题与吸底输入框），中途轻微来回回滚不应产生重复拼接
	w := 260
	body := makeSyntheticLongPage(w, 520)
	stickyTopH := 34
	stickyBotH := 26
	vh := 240
	bodyWinH := vh - stickyTopH - stickyBotH // 180

	makeViewFrame := func(scrollY int) *image.NRGBA {
		frame := image.NewNRGBA(image.Rect(0, 0, w, vh))
		for y := 0; y < stickyTopH; y++ {
			for x := 0; x < w; x++ {
				frame.SetNRGBA(x, y, color.NRGBA{R: 25, G: uint8(70 + (x*4)%120), B: uint8(190 + y), A: 255})
			}
		}
		for y := 0; y < bodyWinH; y++ {
			for x := 0; x < w; x++ {
				frame.SetNRGBA(x, stickyTopH+y, body.NRGBAAt(x, scrollY+y))
			}
		}
		for y := 0; y < stickyBotH; y++ {
			for x := 0; x < w; x++ {
				frame.SetNRGBA(x, vh-stickyBotH+y, color.NRGBA{R: uint8(50 + (x*5)%110), G: 45, B: 70, A: 255})
			}
		}
		return frame
	}

	st := newScrollStitcher(w, vh)
	// 从最底部 scrollY=340 开始逆向向上滚：340 -> 240 -> 270(轻微回滚30px) -> 160 -> 80 -> 0
	scrollSeq := []int{340, 240, 270, 160, 80, 0}
	for i, sy := range scrollSeq {
		added, unchanged, _, err := st.AddFrame(makeViewFrame(sy))
		if err != nil || unchanged {
			t.Fatalf("upward frame %d (scrollY=%d) failed: added=%d unchanged=%v err=%v", i, sy, added, unchanged, err)
		}
		if i == 2 && added != 0 {
			t.Fatalf("expected backtracking frame (240->270) to add 0 rows, got %d", added)
		}
	}

	res := st.Result()
	expectedH := stickyTopH + 520 + stickyBotH // 580
	if res.Bounds().Dy() != expectedH {
		t.Fatalf("expected bidirectional stitched height %d, got %d (stickyTop=%d stickyBot=%d)",
			expectedH, res.Bounds().Dy(), st.stickyTop, st.stickyBottom)
	}

	// 核对最顶部最早消息与最底部最新消息像素都精确无重影
	for _, sampleY := range []int{12, 195, 355, 505} {
		got := res.NRGBAAt(70, stickyTopH+sampleY)
		want := body.NRGBAAt(70, sampleY)
		if got != want {
			t.Fatalf("upward body mismatch at %d: got=%+v want=%+v", sampleY, got, want)
		}
	}
}

func TestScrollStitcherDarkModeHighSpeedSmallSteps(t *testing.T) {
	// 模拟暗黑模式 QQ 聊天窗口（#111111 背景 + #242424 气泡 + 表情大图）连续微步快速滚屏不丢帧
	w, totalH := 520, 1400
	bg := color.NRGBA{R: 17, G: 17, B: 17, A: 255}
	page := image.NewNRGBA(image.Rect(0, 0, w, totalH))
	for y := 0; y < totalH; y++ {
		for x := 0; x < w; x++ {
			page.SetNRGBA(x, y, bg)
		}
	}
	for i := 0; i < 10; i++ {
		by := 20 + i*135
		bh := 64
		if i%3 == 1 {
			bh = 104
		}
		for y := by; y < by+bh && y < totalH; y++ {
			for x := 36; x < 290; x++ {
				r := uint8(36 + ((x*3 + y*5 + i*19) % 180))
				g := uint8(36 + ((x*2 + y*7 + i*11) % 150))
				b := uint8(38 + ((x*5 + y*3 + i*23) % 190))
				page.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: 255})
			}
		}
	}

	vh := 520
	st := newScrollStitcher(w, vh)
	// 从底部 scrollY=880 以小步+中步混合连续向上翻页至 0，校验全部像素 100% 连续无丢帧
	for sy := 880; sy >= 0; sy -= 88 {
		frame := cropNRGBA(page, image.Rect(0, sy, w, sy+vh))
		added, unchanged, _, err := st.AddFrame(frame)
		if err != nil || unchanged || (sy < 880 && added <= 0) {
			t.Fatalf("dark-mode step scrollY=%d failed: added=%d unchanged=%v err=%v", sy, added, unchanged, err)
		}
	}

	res := st.Result()
	if res.Bounds().Dy() != totalH {
		t.Fatalf("expected dark-mode full stitched height %d, got %d", totalH, res.Bounds().Dy())
	}
	for y := 40; y < totalH-40; y += 31 {
		got := res.NRGBAAt(120, y)
		want := page.NRGBAAt(120, y)
		if got != want {
			t.Fatalf("dark-mode seam mismatch at y=%d: got=%+v want=%+v", y, got, want)
		}
	}
}

func TestScrollStitcherAnimatedStickerInliers(t *testing.T) {
	// 模拟聊天窗内有动态 GIF 表情包在连续变化，其余区域正常滚动，内点比例匹配应仍能精准拼接不卡死
	w, totalH := 480, 960
	page := makeSyntheticLongPage(w, totalH)
	vh := 480

	st := newScrollStitcher(w, vh)
	offsets := []int{0, 160, 320, 480}
	for i, off := range offsets {
		frame := cropNRGBA(page, image.Rect(0, off, w, off+vh))
		// 在视口左侧画一个每帧剧烈闪烁变色的动态贴纸块 (~22% 宽, ~85px 高)
		for y := 150; y < 235; y++ {
			for x := 30; x < 135; x++ {
				frame.SetNRGBA(x, y, color.NRGBA{
					R: uint8((i*73 + x) % 255),
					G: uint8((i*137 + y) % 255),
					B: uint8((i*41 + x + y) % 255),
					A: 255,
				})
			}
		}
		added, unchanged, _, err := st.AddFrame(frame)
		if err != nil || unchanged || (i > 0 && added <= 0) {
			t.Fatalf("animated sticker frame %d failed: added=%d unchanged=%v err=%v", i, added, unchanged, err)
		}
	}
	if st.Result().Bounds().Dy() != totalH {
		t.Fatalf("expected stitched height %d despite animated sticker, got %d", totalH, st.Result().Bounds().Dy())
	}
}

func TestScrollStitcherResyncAfterFullJump(t *testing.T) {
	// 模拟瞬间跨过整屏、0% 物理重合时连续输入新视口后应自动重同步，绝不永久锁死帧计数
	w, vh := 240, 200
	pageA := makeSyntheticLongPage(w, 200)
	pageB := makeSyntheticLongPage(w, 600)
	// 用截然不同位移后的全新区块模拟 0 重合跳跃
	for y := 0; y < 600; y++ {
		for x := 0; x < w; x++ {
			pageB.SetNRGBA(x, y, color.NRGBA{R: uint8((y*13 + 90) % 220), G: uint8((x*7 + y*5) % 220), B: 180, A: 255})
		}
	}

	st := newScrollStitcher(w, vh)
	if _, _, _, err := st.AddFrame(pageA); err != nil {
		t.Fatalf("init frame failed: %v", err)
	}

	resyncTriggered := false
	for tick := 0; tick < 18; tick++ {
		// 稍微改变一行像素模拟不同新视口稳定帧
		f := cropNRGBA(pageB, image.Rect(0, 0, w, vh))
		f.SetNRGBA(10, tick*3, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
		// 确保至少 12 个采样点变化以跳过 framesNearlyEqual
		for k := 0; k < 20; k++ {
			f.SetNRGBA(20+k*8, 40+(tick%5)*2, color.NRGBA{R: 255, G: uint8(tick * 12), B: 10, A: 255})
		}
		added, unchanged, _, err := st.AddFrame(f)
		if err != nil {
			t.Fatalf("resync tick %d error: %v", tick, err)
		}
		if !unchanged && added > 0 {
			resyncTriggered = true
			break
		}
	}
	if !resyncTriggered || st.frameCount < 2 {
		t.Fatalf("expected stitcher to resync after zero-overlap jump, got frameCount=%d", st.frameCount)
	}
}

func TestScrollStitcherPreviewAndZeroCopyChain(t *testing.T) {
	w, totalH := 300, 1000
	page := makeSyntheticLongPage(w, totalH)
	vh := 260

	st := newScrollStitcher(w, vh)
	// 先向下拼接至 480，验证底部预览；再逐步逆向滚回 60，覆盖 tailStrips + 回滚去重 + headStrips 混合链路
	for _, off := range []int{200, 340, 480} {
		_, _, _, err := st.AddFrame(cropNRGBA(page, image.Rect(0, off, w, off+vh)))
		if err != nil {
			t.Fatalf("AddFrame(off=%d) failed: %v", off, err)
		}
	}
	_, _, _, _, pinTopDown := st.RenderPreviewBGRA(132, 220)
	if pinTopDown {
		t.Fatal("expected pinTop=false after downward scroll")
	}

	for _, off := range []int{340, 200, 60} {
		_, _, _, err := st.AddFrame(cropNRGBA(page, image.Rect(0, off, w, off+vh)))
		if err != nil {
			t.Fatalf("AddFrame(off=%d) failed: %v", off, err)
		}
	}

	bgra, pw, ph, fullH, pinTop := st.RenderPreviewBGRA(132, 220)
	if pw != 132 || ph != 220 || len(bgra) != pw*ph*4 {
		t.Fatalf("unexpected preview buffer pw=%d ph=%d len=%d", pw, ph, len(bgra))
	}
	if fullH <= ph || !pinTop {
		t.Fatalf("expected overflow preview pinned to top after upward frame, got fullH=%d ph=%d pinTop=%v", fullH, ph, pinTop)
	}
	// 首行左上像素 BGRA 应当与 Result() 顶部第 0 行像素对齐
	res := st.Result()
	topWant := res.NRGBAAt(0, 0)
	if bgra[0] != topWant.B || bgra[1] != topWant.G || bgra[2] != topWant.R || bgra[3] != 255 {
		t.Fatalf("preview top-left BGRA mismatch: got=%v want={B:%d G:%d R:%d A:255}", bgra[:4], topWant.B, topWant.G, topWant.R)
	}
}
