package screenshot

import (
	"image"
)

// scrollEvalContext 聚合候选位移精细评估所需的帧数据与基线统计
type scrollEvalContext struct {
	prev             *image.NRGBA
	curr             *image.NRGBA
	w                int
	stepX            int
	region           regionDetectResult
	rowsMeta         []scrollRowMeta
	rowEnergies      []float64
	evalLo           int
	evalHi           int
	minOverlap       int
	informativeTotal int
	baseAllRatio     float64
	baseAllMean      float64
	baseActRatio     float64
	baseActMean      float64
	baseActRows      int
}

// pickScrollCandidates 对粗筛位移分数做非极大抑制并选取局部极小值候选
// 防止暗色空背景高原（如 dy=2..17 全部 low score）塞满 Top-K 挤掉真实的大幅位移谷底。
func pickScrollCandidates(sumArr, cntArr, hitsArr []int, sign, maxKeep, maxShift int) []int {
	type candScore struct {
		dy       int
		score    int
		hits     int
		localMin bool
	}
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

// evalScrollStaticBaseline 计算 dy=0 静止基准误差：防止帧间仅有微弱动画/时间跳字/局部抖动时误切出 2..15px 假薄条纹。
func evalScrollStaticBaseline(prev, curr *image.NRGBA, w, stepX int, region regionDetectResult, rowsMeta []scrollRowMeta, rowEnergies []float64, ovStart, ovEnd int) (allRatio, allMean, actRatio, actMean float64, actRows int) {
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

// evalScrollCandidate 对单个候选位移做精细重叠区误差评估，返回评分与是否通过门槛
func evalScrollCandidate(ctx *scrollEvalContext, signedDy int) (float64, bool) {
	var ovStart, ovEnd int
	if signedDy > 0 {
		ovStart = ctx.evalLo + signedDy
		ovEnd = ctx.evalHi
	} else {
		shift := -signedDy
		ovStart = ctx.evalLo
		ovEnd = ctx.evalHi - shift
	}
	if ovEnd-ovStart < ctx.minOverlap {
		return 0, false
	}

	var inlierAllSum, inlierActSum float64
	var allRows, inlierAllRows, activeRows, inlierActRows int
	stepY := 2
	if ovEnd-ovStart > 320 {
		stepY = 3
	}
	for py := ovStart; py < ovEnd; py += stepY {
		cy := py - signedDy
		d := rowColMaskMeanAbsDiff(ctx.prev, py, ctx.curr, cy, ctx.w, ctx.stepX, ctx.region.activeMask, !ctx.region.partialCols)
		allRows++
		if d <= 15.0 {
			inlierAllSum += d
			inlierAllRows++
		}
		if ctx.rowEnergies[py] >= 2.0 {
			effMask := ctx.region.activeMask
			if am := ctx.rowsMeta[py].actMask & ctx.region.activeMask; am != 0 {
				effMask = am
			}
			dAct := rowColMaskMeanAbsDiff(ctx.prev, py, ctx.curr, cy, ctx.w, ctx.stepX, effMask, false)
			activeRows++
			if dAct <= 18.0 {
				inlierActSum += dAct
				inlierActRows++
			}
		}
	}
	inlierAllRatio := float64(inlierAllRows) / float64(maxInt(1, allRows))
	if allRows == 0 || inlierAllRatio < 0.50 {
		return 0, false
	}

	inlierAllMean := inlierAllSum / float64(maxInt(1, inlierAllRows))
	score := inlierAllMean + (1.0-inlierAllRatio)*8.0

	if ctx.informativeTotal >= 8 {
		minNeededActive := minInt(8, maxInt(3, ctx.informativeTotal/6))
		inlierActRatio := float64(inlierActRows) / float64(maxInt(1, activeRows))
		if activeRows < minNeededActive || inlierActRatio < 0.52 {
			return 0, false
		}
		inlierActMean := inlierActSum / float64(maxInt(1, inlierActRows))
		if inlierActMean > 13.5 || inlierAllMean > 11.0 {
			return 0, false
		}

		// 若静止基准已能高比例精准对齐绝大多数有效行且候选位移并未显著超越它，拒绝静止微颤假匹配。
		if ctx.baseActRows >= minNeededActive && ctx.baseActRatio >= 0.85 && ctx.baseActMean <= 2.5 {
			if inlierActRatio <= ctx.baseActRatio+0.05 && inlierActMean >= ctx.baseActMean*0.75 {
				return 0, false
			}
		}
		// 极小位移（< 10px）在暗色大卡片内极易陷入假匹配，要求更严格的内点比例与相对静止基线的显著误差改善。
		if absInt(signedDy) < 10 {
			if inlierAllRatio < 0.62 || inlierAllMean > 7.5 || inlierActRatio < 0.68 || inlierActMean > 8.5 {
				return 0, false
			}
			if ctx.baseActRows >= minNeededActive && ctx.baseActMean <= inlierActMean+3.5 {
				return 0, false
			}
		}

		coverageBonus := float64(minInt(inlierActRows, 100)) * 0.005
		score = inlierActMean*0.75 + inlierAllMean*0.25 + (1.0-inlierActRatio)*12.0 + (1.0-inlierAllRatio)*6.0 - coverageBonus
	} else {
		if inlierAllMean > 7.5 {
			return 0, false
		}
		if ctx.baseAllRatio >= 0.92 && ctx.baseAllMean <= 1.2 {
			return 0, false
		}
		if absInt(signedDy) < 8 && ctx.baseAllMean <= inlierAllMean+3.0 {
			return 0, false
		}
	}

	return score, true
}
