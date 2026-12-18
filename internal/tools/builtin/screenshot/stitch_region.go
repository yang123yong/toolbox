package screenshot

import (
	"image"
	"math/bits"
)

type regionDetectResult struct {
	activeMask  uint16
	movedMask   uint16
	partialCols bool
	staticBand  []bool
	evalLo      int
	evalHi      int
}

// detectMovingRegion 分析 prev 与 curr 在各列及纵坐标范围上的真实变化分布：
// - 在正常整页/聊天滚屏时返回全宽掩码 activeMask=0xFFFF；
// - 当仅局部栏位（如右侧报警列表、主体内容栏）滚动而另一侧有内容图表/侧栏静止时，隔离活跃滚动列与纵向视口区间。
func detectMovingRegion(prev, curr *image.NRGBA, knownTop, knownBot, stepX int, priorMovingMask uint16) regionDetectResult {
	w, h := prev.Bounds().Dx(), prev.Bounds().Dy()
	yLo := clampInt(knownTop, 0, h-1)
	yHi := clampInt(h-knownBot, yLo+1, h)
	res := regionDetectResult{
		activeMask: 0xFFFF,
		evalLo:     yLo,
		evalHi:     yHi,
	}

	var diffSum [matchChunks]int
	var diffCnt [matchChunks]int
	var changedRows [matchChunks]int
	var contentRows [matchChunks]int
	sampledRows := 0

	for y := yLo; y < yHi; y += 2 {
		sampledRows++
		pixA := prev.Pix[y*prev.Stride:]
		pixB := curr.Pix[y*curr.Stride:]
		var prevRowA []byte
		if y >= 2 {
			prevRowA = prev.Pix[(y-2)*prev.Stride:]
		}

		var rDiff [matchChunks]int
		var rMaxDiff [matchChunks]int
		var rCnt [matchChunks]int
		var rHGrad [matchChunks]int
		var rVGrad [matchChunks]int
		prevOff := 0
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			off := x * 4
			d := absInt(int(pixA[off])-int(pixB[off])) +
				absInt(int(pixA[off+1])-int(pixB[off+1])) +
				absInt(int(pixA[off+2])-int(pixB[off+2]))
			rDiff[ci] += d
			if d > rMaxDiff[ci] {
				rMaxDiff[ci] = d
			}
			diffSum[ci] += d
			diffCnt[ci] += 3
			rCnt[ci]++

			if x > 0 {
				hg := absInt(int(pixA[off])-int(pixA[prevOff])) +
					absInt(int(pixA[off+1])-int(pixA[prevOff+1])) +
					absInt(int(pixA[off+2])-int(pixA[prevOff+2]))
				rHGrad[ci] += hg
			}
			if prevRowA != nil {
				vg := absInt(int(pixA[off])-int(prevRowA[off])) +
					absInt(int(pixA[off+1])-int(prevRowA[off+1])) +
					absInt(int(pixA[off+2])-int(prevRowA[off+2]))
				rVGrad[ci] += vg
			}
			prevOff = off
		}

		for ci := 0; ci < matchChunks; ci++ {
			cnt := rCnt[ci]
			if cnt == 0 {
				continue
			}
			meanRowD := float64(rDiff[ci]) / float64(cnt*3)
			if meanRowD >= 2.2 || rMaxDiff[ci] >= 24 {
				changedRows[ci]++
			}
			hE := float64(rHGrad[ci]) / float64(cnt*3)
			vE := float64(rVGrad[ci]) / float64(cnt*3)
			if hE >= 1.6 || vE >= 1.8 {
				contentRows[ci]++
			}
		}
	}

	if sampledRows == 0 {
		return res
	}

	var movedMask, staticContentMask uint16
	for ci := 0; ci < matchChunks; ci++ {
		if diffCnt[ci] == 0 {
			continue
		}
		staticMean := float64(diffSum[ci]) / float64(diffCnt[ci])
		changedRatio := float64(changedRows[ci]) / float64(sampledRows)
		if changedRows[ci] >= 5 && (changedRatio >= 0.06 || staticMean >= 1.2) {
			movedMask |= 1 << ci
		} else if (priorMovingMask&(1<<ci)) == 0 && changedRatio <= 0.04 && staticMean <= 1.2 && contentRows[ci] >= 5 {
			// 仅将有真实静止图形/边框/文字且完全未动的列标记为静态列；纯空白背景通道（如聊天中间留白）保持自由。
			staticContentMask |= 1 << ci
		}
	}
	res.movedMask = movedMask

	movedCnt := bits.OnesCount16(movedMask)
	staticCnt := bits.OnesCount16(staticContentMask)
	if movedCnt >= 2 && staticCnt >= 3 && movedCnt <= 13 {
		// 存在显式静止有内容侧栏且仅局部列区滚动：构筑连续活跃列区（屏蔽静止有内容列，适当桥接 1 个空白分片）。
		act := movedMask | (priorMovingMask &^ staticContentMask)
		expanded := act
		for ci := 0; ci < matchChunks; ci++ {
			if act&(1<<ci) != 0 {
				if ci > 0 && staticContentMask&(1<<(ci-1)) == 0 {
					expanded |= 1 << (ci - 1)
				}
				if ci+1 < matchChunks && staticContentMask&(1<<(ci+1)) == 0 {
					expanded |= 1 << (ci + 1)
				}
			}
		}
		act = expanded &^ staticContentMask
		if act != 0 {
			res.activeMask = act
			res.partialCols = true
		}
	}

	// 计算 16px 细粒度静态列掩码用于拼接防重，紧邻活跃滚动像素保留 1 片（16px）安全护栏，防止切伤卡片边线。
	if res.partialCols && w >= fillSliceWidth*4 {
		nSlices := (w + fillSliceWidth - 1) / fillSliceWidth
		sliceChanged := make([]int, nSlices)
		for y := yLo; y < yHi; y += 3 {
			pixA := prev.Pix[y*prev.Stride:]
			pixB := curr.Pix[y*curr.Stride:]
			for si := 0; si < nSlices; si++ {
				x0 := si * fillSliceWidth
				x1 := minInt(w, x0+fillSliceWidth)
				var sDiff, sCnt, sMax int
				for x := x0; x < x1; x += stepX {
					off := x * 4
					d := absInt(int(pixA[off])-int(pixB[off])) +
						absInt(int(pixA[off+1])-int(pixB[off+1])) +
						absInt(int(pixA[off+2])-int(pixB[off+2]))
					sDiff += d
					if d > sMax {
						sMax = d
					}
					sCnt++
				}
				if sCnt > 0 && (float64(sDiff)/float64(sCnt*3) >= 2.0 || sMax >= 22) {
					sliceChanged[si]++
				}
			}
		}
		movedSlice := make([]bool, nSlices)
		for si := 0; si < nSlices; si++ {
			if sliceChanged[si] >= 4 {
				movedSlice[si] = true
			}
		}
		staticBand := make([]bool, nSlices)
		for si := 0; si < nSlices; si++ {
			xCenter := minInt(w-1, si*fillSliceWidth+fillSliceWidth/2)
			ci := (xCenter * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			if staticContentMask&(1<<ci) == 0 {
				continue
			}
			if movedSlice[si] || (si > 0 && movedSlice[si-1]) || (si+1 < nSlices && movedSlice[si+1]) {
				continue
			}
			staticBand[si] = true
		}
		res.staticBand = staticBand
	}

	// 检查在 activeMask 列内纵向是否存在明显内嵌滚动窗口 [firstCluster .. lastCluster]
	// （例如固定上半屏 KPI + 下半屏独立滚动容器）。
	rowHasDiff := make([]bool, h)
	rowStaticErr := make([]float64, h)
	rowContentCnt := make([]int, h)
	for y := yLo; y < yHi; y++ {
		pixA := prev.Pix[y*prev.Stride:]
		pixB := curr.Pix[y*curr.Stride:]
		var prevRowA []byte
		if y >= 1 {
			prevRowA = prev.Pix[(y-1)*prev.Stride:]
		}
		var dSum, dMax, cnt, hgSum, vgSum int
		prevXOff := -1
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			if res.activeMask&(1<<ci) == 0 {
				continue
			}
			off := x * 4
			d := absInt(int(pixA[off])-int(pixB[off])) +
				absInt(int(pixA[off+1])-int(pixB[off+1])) +
				absInt(int(pixA[off+2])-int(pixB[off+2]))
			dSum += d
			if d > dMax {
				dMax = d
			}
			if prevXOff >= 0 {
				hgSum += absInt(int(pixA[off])-int(pixA[prevXOff])) +
					absInt(int(pixA[off+1])-int(pixA[prevXOff+1])) +
					absInt(int(pixA[off+2])-int(pixA[prevXOff+2]))
			}
			if prevRowA != nil {
				vgSum += absInt(int(pixA[off])-int(prevRowA[off])) +
					absInt(int(pixA[off+1])-int(prevRowA[off+1])) +
					absInt(int(pixA[off+2])-int(prevRowA[off+2]))
			}
			prevXOff = off
			cnt++
		}
		if cnt > 0 {
			meanD := float64(dSum) / float64(cnt*3)
			rowStaticErr[y] = meanD
			if meanD >= 1.8 || dMax >= 24 {
				rowHasDiff[y] = true
			}
			if float64(hgSum)/float64(cnt*3) >= 1.6 || float64(vgSum)/float64(cnt*3) >= 1.8 {
				rowContentCnt[y] = 1
			}
		}
	}

	firstCluster := -1
	for y := yLo; y <= yHi-10; y++ {
		hits := 0
		for r := 0; r < 10; r++ {
			if rowHasDiff[y+r] {
				hits++
			}
		}
		if hits >= 3 {
			firstCluster = y
			break
		}
	}
	lastCluster := -1
	for y := yHi - 1; y >= yLo+9; y-- {
		hits := 0
		for r := 0; r < 10; r++ {
			if rowHasDiff[y-r] {
				hits++
			}
		}
		if hits >= 3 {
			lastCluster = y
			break
		}
	}

	if firstCluster >= yLo && lastCluster > firstCluster {
		// 仅在局部列滚动模式或已知存在高位静止大块头区时收窄评估区间，避免影响全屏含顶部大片留白页。
		span := lastCluster - firstCluster + 1
		if (res.partialCols && span >= maxInt(56, h/8)) ||
			(!res.partialCols && knownTop == 0 && knownBot == 0 && firstCluster >= maxInt(124, h/5) && h-firstCluster >= maxInt(90, h/5) && span >= maxInt(72, h/6)) {
			var topSum float64
			var topCnt, topContent int
			for y := yLo; y < firstCluster; y++ {
				topSum += rowStaticErr[y]
				topCnt++
				topContent += rowContentCnt[y]
			}
			if topCnt == 0 || (topSum/float64(topCnt) <= 1.2 && (res.partialCols || topContent >= 8)) {
				res.evalLo = clampInt(firstCluster-2, yLo, yHi-1)
				res.evalHi = clampInt(lastCluster+3, res.evalLo+1, yHi)
			}
		}
	}

	return res
}
