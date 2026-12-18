package screenshot

import "image"

func estimateStickyForRegion(prev, curr *image.NRGBA, signedDy, w, stepX, knownTop, knownBot int, rowEnergies []float64, region regionDetectResult) (top, bot int) {
	if knownTop > 0 || knownBot > 0 {
		return knownTop, knownBot
	}
	h := prev.Bounds().Dy()
	shift := absInt(signedDy)

	minBody := maxInt(64, h/6)
	maxTop := minInt(160, h/4)
	maxBot := minInt(140, h/5)
	maxBlankRun := 24
	if region.partialCols || region.evalLo >= maxInt(124, h/5) {
		maxTop = minInt(h-minBody, maxInt(160, region.evalLo+32))
		maxBot = minInt(h-minBody, maxInt(120, h-region.evalHi+32))
		maxBlankRun = 48
	}

	top = 0
	blankRun := 0
	for y := 0; y < maxTop && y+shift < h; y++ {
		staticErr := rowColMaskMeanAbsDiff(prev, y, curr, y, w, stepX, region.activeMask, !region.partialCols)
		if rowEnergies[y] < 3.0 {
			blankRun++
			if staticErr <= 1.5 && blankRun <= maxBlankRun {
				continue
			}
			break
		}
		blankRun = 0
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowColMaskMeanAbsDiff(prev, y+shift, curr, y, w, stepX, region.activeMask, !region.partialCols)
		} else {
			shiftErr = rowColMaskMeanAbsDiff(prev, y, curr, y+shift, w, stepX, region.activeMask, !region.partialCols)
		}
		if staticErr <= 1.8 && staticErr+10.0 < shiftErr {
			top = y + 1
		} else {
			break
		}
	}

	bot = 0
	blankRun = 0
	for y := h - 1; y >= h-maxBot && y-shift >= 0; y-- {
		staticErr := rowColMaskMeanAbsDiff(prev, y, curr, y, w, stepX, region.activeMask, !region.partialCols)
		if rowEnergies[y] < 3.0 {
			blankRun++
			if staticErr <= 1.5 && blankRun <= maxBlankRun {
				continue
			}
			break
		}
		blankRun = 0
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowColMaskMeanAbsDiff(prev, y, curr, y-shift, w, stepX, region.activeMask, !region.partialCols)
		} else {
			shiftErr = rowColMaskMeanAbsDiff(prev, y-shift, curr, y, w, stepX, region.activeMask, !region.partialCols)
		}
		if staticErr <= 1.8 && staticErr+10.0 < shiftErr {
			bot = h - y
		} else {
			break
		}
	}

	if top+bot >= h-minBody {
		// 若仅部分列滚动且识别到明确的嵌套容器起点/终点，优先保留合理的纵向边界；否则安全归零。
		if region.partialCols && region.evalHi-region.evalLo >= minBody {
			return region.evalLo, h - region.evalHi
		}
		return 0, 0
	}
	return top, bot
}
