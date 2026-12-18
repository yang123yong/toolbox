package screenshot

import (
	"image"
	"math"
)

type scrollMatchResult struct {
	signedDy    int
	stickyTop   int
	stickyBot   int
	activeMask  uint16
	movedMask   uint16
	partialCols bool
	staticBand  []bool
	ok          bool
}

func matchScrollShift(prev, curr *image.NRGBA, knownTop, knownBot int) (bestSignedDy, stickyTop, stickyBot int, ok bool) {
	res := matchScrollShiftDetailed(prev, curr, knownTop, knownBot, 0)
	return res.signedDy, res.stickyTop, res.stickyBot, res.ok
}

func matchScrollShiftDetailed(prev, curr *image.NRGBA, knownTop, knownBot int, priorMovingMask uint16) scrollMatchResult {
	var zeroRes scrollMatchResult
	w, h := prev.Bounds().Dx(), prev.Bounds().Dy()
	stepX := sampleStepX(w)

	if h < 24 {
		return zeroRes
	}

	region := detectMovingRegion(prev, curr, knownTop, knownBot, stepX, priorMovingMask)
	evalLo, evalHi := region.evalLo, region.evalHi
	evalH := evalHi - evalLo
	if evalH < 24 {
		evalLo = knownTop
		evalHi = h - knownBot
		evalH = evalHi - evalLo
		if evalH < 24 {
			evalLo = 0
			evalHi = h
			evalH = h
		}
	}

	stripH := evalH / 6
	if stripH < 16 {
		stripH = 16
	}
	if stripH > 52 {
		stripH = 52
	}
	if stripH > evalH/2 {
		stripH = maxInt(8, evalH/3)
	}

	type rowInfo struct {
		energy  float64
		actMask uint16
		sig     [matchChunks * 3]uint8
	}
	rowsMeta := make([]rowInfo, h)
	rowEnergies := make([]float64, h)
	informativeTotal := 0
	// 使用 y-1 与 y-4 的纵向差分过滤连续竖向边框/滚动条轨迹，同时保留文字笔画、横分隔线与图标；
	// 当识别出局部滚动列区时，活跃能量优先聚焦真正变化过的列分片 movedMask。
	energyColMask := region.activeMask
	if region.partialCols && region.movedMask != 0 {
		energyColMask = region.movedMask
	}
	for y := 0; y < h; y++ {
		pix := prev.Pix[y*prev.Stride:]
		var prevRow1, prevRow4 []byte
		if y >= 1 {
			prevRow1 = prev.Pix[(y-1)*prev.Stride:]
		}
		if y >= 4 {
			prevRow4 = prev.Pix[(y-4)*prev.Stride:]
		}
		var cSum [matchChunks * 3]int
		var cCnt [matchChunks]int
		var hSum [matchChunks]int
		var vSum1 [matchChunks]int
		var vSum4 [matchChunks]int
		prevOff := 0
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			off := x * 4
			cSum[ci*3+0] += int(pix[off])
			cSum[ci*3+1] += int(pix[off+1])
			cSum[ci*3+2] += int(pix[off+2])
			if x > 0 {
				hSum[ci] += absInt(int(pix[off]) - int(pix[prevOff]))
				hSum[ci] += absInt(int(pix[off+1]) - int(pix[prevOff+1]))
				hSum[ci] += absInt(int(pix[off+2]) - int(pix[prevOff+2]))
			}
			if prevRow1 != nil {
				vSum1[ci] += absInt(int(pix[off]) - int(prevRow1[off]))
				vSum1[ci] += absInt(int(pix[off+1]) - int(prevRow1[off+1]))
				vSum1[ci] += absInt(int(pix[off+2]) - int(prevRow1[off+2]))
			}
			if prevRow4 != nil {
				vSum4[ci] += absInt(int(pix[off]) - int(prevRow4[off]))
				vSum4[ci] += absInt(int(pix[off+1]) - int(prevRow4[off+1]))
				vSum4[ci] += absInt(int(pix[off+2]) - int(prevRow4[off+2]))
			}
			cCnt[ci]++
			prevOff = off
		}
		var peakActive float64
		var mask uint16
		for ci := 0; ci < matchChunks; ci++ {
			cnt := cCnt[ci]
			if cnt == 0 {
				continue
			}
			rowsMeta[y].sig[ci*3+0] = uint8(cSum[ci*3+0] / cnt)
			rowsMeta[y].sig[ci*3+1] = uint8(cSum[ci*3+1] / cnt)
			rowsMeta[y].sig[ci*3+2] = uint8(cSum[ci*3+2] / cnt)
			he := float64(hSum[ci]) / float64(cnt*3)
			ve1 := float64(vSum1[ci]) / float64(cnt*3)
			ve4 := float64(vSum4[ci]) / float64(cnt*3)
			ve := ve1
			if ve4*0.85 > ve {
				ve = ve4 * 0.85
			}
			// 若该分片仅有恒定竖线特征而几乎无纵向变化（ve < 0.6），不计入有效信息行，防止空卡内竖边框伪装高信息行。
			e := ve
			if ve >= 0.6 && he > e {
				e = he
			} else if ve1*0.9 > e {
				e = ve1 * 0.9
			}
			if e >= 1.8 {
				mask |= 1 << ci
			}
			if energyColMask&(1<<ci) != 0 && e > peakActive {
				peakActive = e
			}
		}
		rowsMeta[y].energy = peakActive
		rowsMeta[y].actMask = mask
		rowEnergies[y] = peakActive
		if y >= evalLo && y < evalHi && peakActive >= 2.0 {
			informativeTotal++
		}
	}

	currSig := make([][matchChunks * 3]uint8, h)
	for y := 0; y < h; y++ {
		pix := curr.Pix[y*curr.Stride:]
		var cSum [matchChunks * 3]int
		var cCnt [matchChunks]int
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			off := x * 4
			cSum[ci*3+0] += int(pix[off])
			cSum[ci*3+1] += int(pix[off+1])
			cSum[ci*3+2] += int(pix[off+2])
			cCnt[ci]++
		}
		for ci := 0; ci < matchChunks; ci++ {
			if cnt := cCnt[ci]; cnt > 0 {
				currSig[y][ci*3+0] = uint8(cSum[ci*3+0] / cnt)
				currSig[y][ci*3+1] = uint8(cSum[ci*3+1] / cnt)
				currSig[y][ci*3+2] = uint8(cSum[ci*3+2] / cnt)
			}
		}
	}

	sigRowDiff := func(py, cy int) int {
		a := &rowsMeta[py].sig
		b := &currSig[cy]
		// 仅比对当前允许的滚动列内具有实际文字/线框纹理的分片，彻底隔离静止侧栏或大面积同色底噪
		effMask := rowsMeta[py].actMask & region.activeMask
		if effMask != 0 && effMask != region.activeMask {
			var sum, cnt int
			for ci := 0; ci < matchChunks; ci++ {
				if effMask&(1<<ci) == 0 {
					continue
				}
				d := absInt(int(a[ci*3+0])-int(b[ci*3+0])) +
					absInt(int(a[ci*3+1])-int(b[ci*3+1])) +
					absInt(int(a[ci*3+2])-int(b[ci*3+2]))
				sum += d
				cnt += 3
			}
			if cnt > 0 {
				return sum / cnt
			}
		}
		var sum, cnt, max1, max2 int
		for ci := 0; ci < matchChunks; ci++ {
			if region.activeMask&(1<<ci) == 0 {
				continue
			}
			d := absInt(int(a[ci*3+0])-int(b[ci*3+0])) +
				absInt(int(a[ci*3+1])-int(b[ci*3+1])) +
				absInt(int(a[ci*3+2])-int(b[ci*3+2]))
			sum += d
			cnt++
			if d >= max1 {
				max2 = max1
				max1 = d
			} else if d > max2 {
				max2 = d
			}
		}
		if cnt == 0 {
			return 0
		}
		if cnt >= 6 {
			return (sum - max1 - max2) / ((cnt - 2) * 3)
		}
		if cnt >= 4 {
			return (sum - max1) / ((cnt - 1) * 3)
		}
		return sum / (cnt * 3)
	}

	searchLo := evalLo + 2
	searchHi := evalHi - stripH - 2
	if searchHi <= searchLo {
		searchLo = maxInt(2, evalLo)
		searchHi = maxInt(searchLo, evalHi-stripH-2)
	}

	type anchor struct {
		y      int
		energy float64
	}
	var anchors []anchor
	stepYAnchor := maxInt(8, stripH/3)
	for y := searchHi; y >= searchLo; y -= stepYAnchor {
		var peakE float64
		var actRows int
		for r := 0; r < stripH; r += 2 {
			e := rowEnergies[y+r]
			if e > peakE {
				peakE = e
			}
			if e >= 2.0 {
				actRows++
			}
		}
		if actRows >= 3 || peakE >= 3.0 {
			anchors = append(anchors, anchor{y: y, energy: peakE})
		}
	}
	if len(anchors) > 10 {
		picked := make([]anchor, 0, 10)
		for i := 0; i < 10; i++ {
			idx := (i * (len(anchors) - 1)) / 9
			picked = append(picked, anchors[idx])
		}
		anchors = picked
	}
	if len(anchors) == 0 {
		for _, frac := range []float64{0.78, 0.62, 0.45, 0.28, 0.14} {
			ay := clampInt(evalLo+int(float64(evalH)*frac)-stripH/2, maxInt(2, evalLo), maxInt(2, evalHi-stripH-2))
			anchors = append(anchors, anchor{y: ay, energy: 1})
		}
	}

	minOverlap := clampInt(evalH/8, 28, 64)
	if evalH < 160 {
		minOverlap = maxInt(16, evalH/4)
	}
	maxShift := evalH - minOverlap
	if maxShift < 4 {
		maxShift = evalH - 10
	}
	if maxShift < 2 {
		return zeroRes
	}

	type candScore struct {
		dy       int
		score    int
		hits     int
		localMin bool
	}
	posTotSum := make([]int, maxShift+1)
	posTotCnt := make([]int, maxShift+1)
	posHits := make([]int, maxShift+1)
	negTotSum := make([]int, maxShift+1)
	negTotCnt := make([]int, maxShift+1)
	negHits := make([]int, maxShift+1)

	// 1px 全精度块指纹粗筛：累计同一位移在所有有效锚点下的总平均误差
	for _, anc := range anchors {
		maxPosDy := minInt(maxShift, anc.y-evalLo)
		for dy := 2; dy <= maxPosDy; dy++ {
			currY := anc.y - dy
			var sigSum, samples int
			for r := 0; r < stripH; r += 3 {
				sigSum += sigRowDiff(anc.y+r, currY+r)
				samples++
			}
			if samples > 0 {
				posTotSum[dy] += sigSum
				posTotCnt[dy] += samples
				if sigSum/samples <= 26 {
					posHits[dy]++
				}
			}
		}

		maxNegShift := minInt(maxShift, evalHi-stripH-anc.y)
		for shift := 2; shift <= maxNegShift; shift++ {
			currY := anc.y + shift
			var sigSum, samples int
			for r := 0; r < stripH; r += 3 {
				sigSum += sigRowDiff(anc.y+r, currY+r)
				samples++
			}
			if samples > 0 {
				negTotSum[shift] += sigSum
				negTotCnt[shift] += samples
				if sigSum/samples <= 26 {
					negHits[shift]++
				}
			}
		}
	}

	// 非极大抑制 + 局部极小值优先选取候选位移：
	// 防止暗色空背景高原（如 dy=2..17 全部 low score）塞满 Top-K 挤掉真实的大幅位移谷底。
	pickTopK := func(sumArr, cntArr, hitsArr []int, sign, maxKeep int) []int {
		meanAt := make([]int, maxShift+1)
		valid := make([]bool, maxShift+1)
		for s := 2; s <= maxShift; s++ {
			if hitsArr[s] > 0 && cntArr[s] > 0 {
				m := sumArr[s] / cntArr[s]
				if m <= 28 {
					meanAt[s] = m
					valid[s] = true
				}
			}
		}
		var list []candScore
		for s := 2; s <= maxShift; s++ {
			if !valid[s] {
				continue
			}
			isMin := true
			if s > 2 && valid[s-1] && meanAt[s-1] < meanAt[s] {
				isMin = false
			}
			if s < maxShift && valid[s+1] && meanAt[s+1] < meanAt[s] {
				isMin = false
			}
			// 若相邻若干整数位移处于同误差平坦谷底（如周期性网格/斑马纹导致均值指纹打平），将谷底中心点排序提前，
			// 以便后续 +-4px 邻域细搜能稳定覆盖真实亚行位移而不卡在平台边缘。
			midBonus := 0
			if isMin {
				left := s
				for left > 2 && valid[left-1] && meanAt[left-1] == meanAt[s] {
					left--
				}
				right := s
				for right < maxShift && valid[right+1] && meanAt[right+1] == meanAt[s] {
					right++
				}
				center := (left + right) / 2
				midBonus = absInt(s - center)
			}
			list = append(list, candScore{
				dy:       s * sign,
				score:    meanAt[s]*100 + midBonus,
				hits:     hitsArr[s],
				localMin: isMin,
			})
		}
		if len(list) == 0 {
			return nil
		}
		for i := 0; i < len(list); i++ {
			bestIdx := i
			for j := i + 1; j < len(list); j++ {
				if list[j].localMin != list[bestIdx].localMin {
					if list[j].localMin {
						bestIdx = j
					}
					continue
				}
				if list[j].score < list[bestIdx].score ||
					(list[j].score == list[bestIdx].score && list[j].hits > list[bestIdx].hits) {
					bestIdx = j
				}
			}
			list[i], list[bestIdx] = list[bestIdx], list[i]
		}

		out := make([]int, 0, maxKeep)
		used := make(map[int]bool, maxKeep)
		// 先取彼此间隔 >= 6px 的独立谷底，确保覆盖所有大跨度可能位移
		var seeds []int
		for _, c := range list {
			if len(seeds) >= maxKeep/2 {
				break
			}
			tooClose := false
			for _, ex := range seeds {
				if absInt(c.dy-ex) < 6 {
					tooClose = true
					break
				}
			}
			if !tooClose {
				seeds = append(seeds, c.dy)
				out = append(out, c.dy)
				used[c.dy] = true
			}
		}
		// 对排名前 4 的独立谷底中心补齐 +-4px 细像素邻域，消除行平均指纹在重复纹理/暗色卡片内的偏移盲区。
		topSeedCount := minInt(4, len(seeds))
		for i := 0; i < topSeedCount && len(out) < maxKeep; i++ {
			base := seeds[i]
			for dist := 1; dist <= 4; dist++ {
				for _, delta := range []int{-dist, dist} {
					cand := base + delta
					if absInt(cand) >= 2 && absInt(cand) <= maxShift && !used[cand] && len(out) < maxKeep {
						out = append(out, cand)
						used[cand] = true
					}
				}
			}
		}
		for _, c := range list {
			if len(out) >= maxKeep {
				break
			}
			if !used[c.dy] {
				out = append(out, c.dy)
				used[c.dy] = true
			}
		}
		return out
	}

	topPos := pickTopK(posTotSum, posTotCnt, posHits, 1, 36)
	topNeg := pickTopK(negTotSum, negTotCnt, negHits, -1, 36)

	// 计算 dy=0 静止基准误差：防止帧间仅有微弱动画/时间跳字/局部抖动时误切出 2..15px 假薄条纹。
	evalStaticBaseline := func(ovStart, ovEnd int) (allRatio, allMean, actRatio, actMean float64, actRows int) {
		var allSum, actSum float64
		var allRows, inlierAll, inlierAct int
		stepY := 2
		if ovEnd-ovStart > 320 {
			stepY = 3
		}
		for py := ovStart; py < ovEnd; py += stepY {
			d := rowColMaskMeanAbsDiff(prev, py, curr, py, w, stepX, region.activeMask, !region.partialCols)
			allRows++
			if d <= 15.0 {
				allSum += d
				inlierAll++
			}
			if rowEnergies[py] >= 2.0 {
				effMask := region.activeMask
				if am := rowsMeta[py].actMask & region.activeMask; am != 0 {
					effMask = am
				}
				dAct := rowColMaskMeanAbsDiff(prev, py, curr, py, w, stepX, effMask, false)
				actRows++
				if dAct <= 18.0 {
					actSum += dAct
					inlierAct++
				}
			}
		}
		allRatio = float64(inlierAll) / float64(maxInt(1, allRows))
		if inlierAll > 0 {
			allMean = allSum / float64(inlierAll)
		} else {
			allMean = 255
		}
		actRatio = float64(inlierAct) / float64(maxInt(1, actRows))
		if inlierAct > 0 {
			actMean = actSum / float64(inlierAct)
		} else {
			actMean = 255
		}
		return
	}

	baseAllRatio, baseAllMean, baseActRatio, baseActMean, baseActRows := evalStaticBaseline(evalLo, evalHi)

	bestScore := math.MaxFloat64
	bestSignedDy := 0

	evalCandidate := func(signedDy int) {
		var ovStart, ovEnd int
		if signedDy > 0 {
			ovStart = evalLo + signedDy
			ovEnd = evalHi
		} else {
			shift := -signedDy
			ovStart = evalLo
			ovEnd = evalHi - shift
		}
		if ovEnd-ovStart < minOverlap {
			return
		}

		var inlierAllSum, inlierActSum float64
		var allRows, inlierAllRows, activeRows, inlierActRows int
		stepY := 2
		if ovEnd-ovStart > 320 {
			stepY = 3
		}
		for py := ovStart; py < ovEnd; py += stepY {
			cy := py - signedDy
			d := rowColMaskMeanAbsDiff(prev, py, curr, cy, w, stepX, region.activeMask, !region.partialCols)
			allRows++
			if d <= 15.0 {
				inlierAllSum += d
				inlierAllRows++
			}
			if rowEnergies[py] >= 2.0 {
				effMask := region.activeMask
				if am := rowsMeta[py].actMask & region.activeMask; am != 0 {
					effMask = am
				}
				dAct := rowColMaskMeanAbsDiff(prev, py, curr, cy, w, stepX, effMask, false)
				activeRows++
				if dAct <= 18.0 {
					inlierActSum += dAct
					inlierActRows++
				}
			}
		}
		inlierAllRatio := float64(inlierAllRows) / float64(maxInt(1, allRows))
		if allRows == 0 || inlierAllRatio < 0.50 {
			return
		}

		inlierAllMean := inlierAllSum / float64(maxInt(1, inlierAllRows))
		score := inlierAllMean + (1.0-inlierAllRatio)*8.0

		if informativeTotal >= 8 {
			minNeededActive := minInt(8, maxInt(3, informativeTotal/6))
			inlierActRatio := float64(inlierActRows) / float64(maxInt(1, activeRows))
			if activeRows < minNeededActive || inlierActRatio < 0.52 {
				return
			}
			inlierActMean := inlierActSum / float64(maxInt(1, inlierActRows))
			if inlierActMean > 13.5 || inlierAllMean > 11.0 {
				return
			}

			// 若静止基准已能高比例精准对齐绝大多数有效行且候选位移并未显著超越它，拒绝静止微颤假匹配。
			if baseActRows >= minNeededActive && baseActRatio >= 0.85 && baseActMean <= 2.5 {
				if inlierActRatio <= baseActRatio+0.05 && inlierActMean >= baseActMean*0.75 {
					return
				}
			}
			// 极小位移（< 10px）在暗色大卡片内极易陷入假匹配，要求更严格的内点比例与相对静止基线的显著误差改善。
			if absInt(signedDy) < 10 {
				if inlierAllRatio < 0.62 || inlierAllMean > 7.5 || inlierActRatio < 0.68 || inlierActMean > 8.5 {
					return
				}
				if baseActRows >= minNeededActive && baseActMean <= inlierActMean+3.5 {
					return
				}
			}

			coverageBonus := float64(minInt(inlierActRows, 100)) * 0.005
			score = inlierActMean*0.75 + inlierAllMean*0.25 + (1.0-inlierActRatio)*12.0 + (1.0-inlierAllRatio)*6.0 - coverageBonus
		} else {
			if inlierAllMean > 7.5 {
				return
			}
			if baseAllRatio >= 0.92 && baseAllMean <= 1.2 {
				return
			}
			if absInt(signedDy) < 8 && baseAllMean <= inlierAllMean+3.0 {
				return
			}
		}

		if score < bestScore {
			bestScore = score
			bestSignedDy = signedDy
		}
	}

	for _, dy := range topPos {
		evalCandidate(dy)
	}
	for _, dy := range topNeg {
		evalCandidate(dy)
	}

	if bestSignedDy == 0 {
		return zeroRes
	}

	stickyTop, stickyBot := estimateStickyForRegion(prev, curr, bestSignedDy, w, stepX, knownTop, knownBot, rowEnergies, region)
	return scrollMatchResult{
		signedDy:    bestSignedDy,
		stickyTop:   stickyTop,
		stickyBot:   stickyBot,
		activeMask:  region.activeMask,
		movedMask:   region.movedMask,
		partialCols: region.partialCols,
		staticBand:  region.staticBand,
		ok:          true,
	}
}
