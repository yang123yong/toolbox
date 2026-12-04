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

func TestScrollStitcherDarkDashboardSubPanel(t *testing.T) {
	// 复现暗色大屏监控看板场景：上方 KPI 与左侧趋势图/时间线完全静止，仅右下角约 32% 宽度、37% 高度的报警列表独立向下滚动。
	w, vh := 1280, 720
	canvasBg := color.NRGBA{R: 30, G: 36, B: 46, A: 255}
	cardBg := color.NRGBA{R: 37, G: 42, B: 52, A: 255}
	borderC := color.NRGBA{R: 54, G: 62, B: 78, A: 255}
	yellowC := color.NRGBA{R: 235, G: 190, B: 40, A: 255}

	fillRect := func(img *image.NRGBA, x0, y0, x1, y1 int, c color.NRGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.SetNRGBA(x, y, c)
			}
		}
	}
	drawBox := func(img *image.NRGBA, x0, y0, x1, y1 int) {
		fillRect(img, x0, y0, x1, y1, cardBg)
		for x := x0; x < x1; x++ {
			img.SetNRGBA(x, y0, borderC)
			img.SetNRGBA(x, y1-1, borderC)
		}
		for y := y0; y < y1; y++ {
			img.SetNRGBA(x0, y, borderC)
			img.SetNRGBA(x1-1, y, borderC)
		}
	}

	// 构造右下方独立报警长列表内容（总高 620px，包含 7 张各具独立颜色标识和细文字纹路的报警卡片）
	listW := 392 // x = 868..1260
	listTotalH := 620
	alarmList := image.NewNRGBA(image.Rect(0, 0, listW, listTotalH))
	fillRect(alarmList, 0, 0, listW, listTotalH, cardBg)
	for i := 0; i < 7; i++ {
		cy0 := 6 + i*86
		cy1 := cy0 + 78
		if cy1 >= listTotalH {
			cy1 = listTotalH - 2
		}
		// 卡片框与细横分隔线
		for x := 6; x < listW-6; x++ {
			alarmList.SetNRGBA(x, cy0, borderC)
			alarmList.SetNRGBA(x, cy1, borderC)
		}
		for y := cy0; y <= cy1; y++ {
			alarmList.SetNRGBA(6, y, borderC)
			alarmList.SetNRGBA(listW-7, y, borderC)
		}
		// 卡片标题行与状态标签（每张卡独特 RGB 模式以便严格对齐验证）
		for y := cy0 + 12; y < cy0+26 && y < cy1; y++ {
			for x := 20; x < 170; x++ {
				if (x+y*2+i*7)%3 == 0 {
					alarmList.SetNRGBA(x, y, color.NRGBA{R: uint8(160 + (i*19)%80), G: 180, B: 205, A: 255})
				}
			}
		}
		// 状态角标
		badgeC := color.NRGBA{R: 52, G: 168, B: 112, A: 255}
		if i == 0 {
			badgeC = color.NRGBA{R: 220, G: 78, B: 78, A: 255}
		}
		fillRect(alarmList, listW-76, cy0+12, listW-18, cy0+28, badgeC)
		// 详情双行细文字纹理
		for line := 0; line < 2; line++ {
			ly := cy0 + 38 + line*16
			for x := 20; x < listW-24; x++ {
				if (x*5+ly*3+i*29+line*13)%7 == 0 {
					alarmList.SetNRGBA(x, ly, color.NRGBA{R: uint8(130 + (i*17+x)%90), G: 145, B: 165, A: 255})
				}
			}
		}
	}

	makeDashboardFrame := func(listScrollY int, tickNoise bool) *image.NRGBA {
		frame := image.NewNRGBA(image.Rect(0, 0, w, vh))
		fillRect(frame, 0, 0, w, vh, canvasBg)

		// 顶部 KPI 行与中部卡片行（y = 14..372，完全静止）
		for k := 0; k < 5; k++ {
			drawBox(frame, 16+k*252, 14, 16+k*252+240, 96)
			for x := 32 + k*252; x < 140+k*252; x += 2 {
				for y := 34; y < 74; y += 3 {
					frame.SetNRGBA(x, y, color.NRGBA{R: 185, G: 195, B: 210, A: 255})
				}
			}
		}
		drawBox(frame, 16, 110, 420, 372)
		drawBox(frame, 434, 110, 846, 372)
		drawBox(frame, 860, 110, 1264, 372)
		for y := 140; y < 350; y += 22 {
			for x := 36; x < 1230; x += 3 {
				if x > 410 && x < 444 || x > 836 && x < 870 {
					continue
				}
				if (x+y)%4 == 0 {
					frame.SetNRGBA(x, y, color.NRGBA{R: 150, G: 165, B: 185, A: 255})
				}
			}
		}
		if tickNoise {
			// 模拟顶部时钟秒数轻微跳动（约 20px 宽的局部变化），不应误判为全屏滚动
			fillRect(frame, 1180, 142, 1220, 154, color.NRGBA{R: 220, G: 230, B: 245, A: 255})
		}

		// 下左：检测阶段气体趋势卡（y = 386..704，底部带亮黄色折线与 x 轴刻度，必须全程静止不重复切条）
		drawBox(frame, 16, 386, 420, 704)
		for x := 48; x < 388; x++ {
			cy := 648 - ((x - 48) % 24)
			if x%3 != 0 {
				cy = 642 + (x%7)/3
			}
			frame.SetNRGBA(x, cy, yellowC)
			frame.SetNRGBA(x, cy+1, yellowC)
		}
		// x 轴时间文本纹理（y = 668..678）
		for y := 668; y < 678; y++ {
			for x := 60; x < 370; x += 4 {
				if (x/40)%2 == 0 {
					frame.SetNRGBA(x, y, color.NRGBA{R: 145, G: 155, B: 170, A: 255})
				}
			}
		}

		// 下中：实时作业空白暗色卡片（y = 386..704，内部大面积暗灰+底边框）
		drawBox(frame, 434, 386, 846, 704)

		// 下右：安全报警中心（头部 y=386..436 静止，列表 y=436..694 随 listScrollY 滚动）
		drawBox(frame, 860, 386, 1264, 704)
		fillRect(frame, 880, 404, 1020, 416, color.NRGBA{R: 190, G: 200, B: 215, A: 255})
		fillRect(frame, 880, 422, 1140, 428, color.NRGBA{R: 220, G: 110, B: 80, A: 255})
		viewH := 258 // 436..694
		for y := 0; y < viewH; y++ {
			srcY := listScrollY + y
			if srcY >= listTotalH {
				break
			}
			for x := 0; x < listW; x++ {
				frame.SetNRGBA(864+x, 436+y, alarmList.NRGBAAt(x, srcY))
			}
		}
		return frame
	}

	st := newScrollStitcher(w, vh)
	scrollSteps := []int{0, 82, 168, 254, 340}
	for i, sy := range scrollSteps {
		added, unchanged, _, err := st.AddFrame(makeDashboardFrame(sy, false))
		if err != nil {
			t.Fatalf("dashboard frame %d failed: %v", i, err)
		}
		if unchanged || added <= 0 {
			t.Fatalf("dashboard frame %d (scrollY=%d) expected stitch progress, got added=%d unchanged=%v", i, sy, added, unchanged)
		}
	}

	// 停止滚动后，顶部时钟跳变一帧（dy=0）必须被拒接，绝不可误切出额外条带
	addedNoise, unchangedNoise, _, err := st.AddFrame(makeDashboardFrame(340, true))
	if err != nil || !unchangedNoise || addedNoise != 0 {
		t.Fatalf("expected static clock tick to be ignored, got added=%d unchanged=%v err=%v", addedNoise, unchangedNoise, err)
	}

	res := st.Result()
	expectedH := vh + 340 // 720 + 340 = 1060
	if res.Bounds().Dy() != expectedH {
		t.Fatalf("expected stitched dashboard height %d, got %d (stickyTop=%d stickyBot=%d)",
			expectedH, res.Bounds().Dy(), st.stickyTop, st.stickyBottom)
	}

	// 校验左侧趋势图在扩展区域（y = 706..expectedH-30）绝无任何重复切出的黄色曲线像素
	yellowRepeats := 0
	for y := 706; y < expectedH-30; y += 2 {
		for x := 48; x < 388; x += 4 {
			c := res.NRGBAAt(x, y)
			if int(c.R)-int(c.B) > 100 && c.G > 140 {
				yellowRepeats++
			}
		}
	}
	if yellowRepeats > 0 {
		t.Fatalf("found %d repeated yellow chart pixels below left static card", yellowRepeats)
	}

	// 校验右下方第 6 张滚动卡片（索引 5）的徽章在最终长图中像素位置精准无切痕
	targetCardSrcY := 6 + 5*86 + 18
	targetDstY := 436 + targetCardSrcY
	gotBadge := res.NRGBAAt(864+listW-40, targetDstY)
	wantBadge := alarmList.NRGBAAt(listW-40, targetCardSrcY)
	if gotBadge != wantBadge {
		t.Fatalf("right alarm card #6 badge mismatch at y=%d: got=%+v want=%+v", targetDstY, gotBadge, wantBadge)
	}
}

func TestScrollStitcherDarkLowContrastNoMicroSlice(t *testing.T) {
	// 验证暗色低对比细边框页面：12px 小步长真实滚动可精准对齐，而仅有悬停边框微变的静止帧不会被误判成 2..9px 假位移。
	w, totalH, vh := 960, 1200, 560
	bg := color.NRGBA{R: 28, G: 33, B: 40, A: 255}
	cardBg := color.NRGBA{R: 37, G: 43, B: 54, A: 255}
	divC := color.NRGBA{R: 54, G: 63, B: 78, A: 255}

	page := image.NewNRGBA(image.Rect(0, 0, w, totalH))
	for y := 0; y < totalH; y++ {
		for x := 0; x < w; x++ {
			page.SetNRGBA(x, y, bg)
		}
	}
	for i := 0; i < 12; i++ {
		y0 := 20 + i*96
		y1 := y0 + 82
		for y := y0; y < y1 && y < totalH; y++ {
			for x := 32; x < w-32; x++ {
				c := cardBg
				if y == y0 || y == y1-1 {
					c = divC
				} else if y > y0+14 && y < y0+68 && (x*3+y*7+i*31)%11 == 0 {
					c = color.NRGBA{R: 138, G: 148, B: 162, A: 255}
				}
				page.SetNRGBA(x, y, c)
			}
		}
	}

	st := newScrollStitcher(w, vh)
	for _, off := range []int{0, 72, 148, 160} {
		added, unchanged, _, err := st.AddFrame(cropNRGBA(page, image.Rect(0, off, w, off+vh)))
		if err != nil || unchanged || (off > 0 && added <= 0) {
			t.Fatalf("low-contrast off=%d failed: added=%d unchanged=%v err=%v", off, added, unchanged, err)
		}
	}
	if st.Result().Bounds().Dy() != vh+160 {
		t.Fatalf("expected stitched height %d after 12px small step, got %d", vh+160, st.Result().Bounds().Dy())
	}

	// 在停稳末帧上叠一小块悬停微亮高亮框（dy=0），必须判定为静止而非切出微条带
	hoverFrame := cropNRGBA(page, image.Rect(0, 160, w, 160+vh))
	for x := 80; x < 240; x++ {
		hoverFrame.SetNRGBA(x, 120, color.NRGBA{R: 72, G: 120, B: 180, A: 255})
		hoverFrame.SetNRGBA(x, 156, color.NRGBA{R: 72, G: 120, B: 180, A: 255})
	}
	added, unchanged, _, err := st.AddFrame(hoverFrame)
	if err != nil || !unchanged || added != 0 {
		t.Fatalf("expected static hover highlight frame to be rejected, got added=%d unchanged=%v err=%v", added, unchanged, err)
	}
}
