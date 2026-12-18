package screenshot

import (
	"image"
	"math"
	"math/bits"
)

const fillSliceWidth = 16

func sampleStepX(w int) int {
	// 提高横向采样密度（上限 5px 步长），确保暗色主题下 1-2px 细字体笔画与细边框不会被跳过。
	step := w / 240
	if step < 1 {
		return 1
	}
	if step > 5 {
		return 5
	}
	return step
}

func framesNearlyEqual(a, b *image.NRGBA) bool {
	w, h := a.Bounds().Dx(), a.Bounds().Dy()
	stepX := sampleStepX(w)
	stepY := 2
	if h > 900 {
		stepY = 3
	}
	var totalSamples, diffSamples int
	for y := 0; y < h; y += stepY {
		rowA := a.Pix[y*a.Stride:]
		rowB := b.Pix[y*b.Stride:]
		for x := 0; x < w; x += stepX {
			off := x * 4
			dr := absInt(int(rowA[off]) - int(rowB[off]))
			dg := absInt(int(rowA[off+1]) - int(rowB[off+1]))
			db := absInt(int(rowA[off+2]) - int(rowB[off+2]))
			totalSamples++
			if dr+dg+db > 14 {
				diffSamples++
			}
		}
	}
	if totalSamples == 0 {
		return true
	}
	if diffSamples < 10 {
		return true
	}
	return float64(diffSamples)/float64(totalSamples) <= 0.0008
}

func bgrasNearlyEqual(a, b []byte, w, h int) bool {
	if len(a) != len(b) || len(a) < w*h*4 {
		return false
	}
	stepX := sampleStepX(w)
	stepY := 3
	if h > 900 {
		stepY = 4
	}
	stride := w * 4
	var totalSamples, diffSamples int
	for y := 0; y < h; y += stepY {
		rowOff := y * stride
		for x := 0; x < w; x += stepX {
			off := rowOff + x*4
			dr := absInt(int(a[off+2]) - int(b[off+2]))
			dg := absInt(int(a[off+1]) - int(b[off+1]))
			db := absInt(int(a[off]) - int(b[off]))
			totalSamples++
			if dr+dg+db > 14 {
				diffSamples++
			}
		}
	}
	if totalSamples == 0 || diffSamples < 10 {
		return true
	}
	return float64(diffSamples)/float64(totalSamples) <= 0.0008
}

// rowColMaskMeanAbsDiff 计算指定 16 分片位掩码 colsMask 范围内的行均值绝对像素差。
// 当 trimWorst 为 true 且参与分片数 >= 4 时剔除 1 个最大离群分片，以容忍动态贴纸或局部悬停闪烁。
func rowColMaskMeanAbsDiff(a *image.NRGBA, rowA int, b *image.NRGBA, rowB int, w, stepX int, colsMask uint16, trimWorst bool) float64 {
	pixA := a.Pix[rowA*a.Stride:]
	pixB := b.Pix[rowB*b.Stride:]

	if colsMask == 0 {
		colsMask = 0xFFFF
	}
	chunkCount := bits.OnesCount16(colsMask)
	if w < 160 || chunkCount < 4 || !trimWorst {
		var sum, count int
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			if colsMask&(1<<ci) == 0 {
				continue
			}
			off := x * 4
			sum += absInt(int(pixA[off]) - int(pixB[off]))
			sum += absInt(int(pixA[off+1]) - int(pixB[off+1]))
			sum += absInt(int(pixA[off+2]) - int(pixB[off+2]))
			count += 3
		}
		if count == 0 {
			return 0
		}
		return float64(sum) / float64(count)
	}

	var chunkSum [matchChunks]int
	var chunkCnt [matchChunks]int
	for x := 0; x < w; x += stepX {
		ci := (x * matchChunks) / w
		if ci >= matchChunks {
			ci = matchChunks - 1
		}
		if colsMask&(1<<ci) == 0 {
			continue
		}
		off := x * 4
		chunkSum[ci] += absInt(int(pixA[off]) - int(pixB[off]))
		chunkSum[ci] += absInt(int(pixA[off+1]) - int(pixB[off+1]))
		chunkSum[ci] += absInt(int(pixA[off+2]) - int(pixB[off+2]))
		chunkCnt[ci] += 3
	}

	var totalSum, totalCnt int
	maxChunkAvg := -1.0
	maxChunkIdx := -1
	for i := 0; i < matchChunks; i++ {
		if chunkCnt[i] == 0 {
			continue
		}
		avg := float64(chunkSum[i]) / float64(chunkCnt[i])
		if avg > maxChunkAvg {
			maxChunkAvg = avg
			maxChunkIdx = i
		}
		totalSum += chunkSum[i]
		totalCnt += chunkCnt[i]
	}

	// 当可用分片数 >= 6 时可安全裁剪最差两片（约 12.5% 宽度，与原 8 分片去 1 相当），4-5 片裁剪 1 片。
	if maxChunkIdx >= 0 && totalCnt > chunkCnt[maxChunkIdx] {
		totalSum -= chunkSum[maxChunkIdx]
		totalCnt -= chunkCnt[maxChunkIdx]
	}
	if totalCnt == 0 {
		return 0
	}
	return float64(totalSum) / float64(totalCnt)
}

func rowTrimmedMeanAbsDiff(a *image.NRGBA, rowA int, b *image.NRGBA, rowB int, w, stepX int) float64 {
	return rowColMaskMeanAbsDiff(a, rowA, b, rowB, w, stepX, 0xFFFF, true)
}

// fillStaticColumnsInStrip 当仅局部列容器在滚动时，对新增条带中静止的列片采用低梯度纯净行或外边距纯色填充，
// 防止静止图表/卡片底框被多次切条重复出现在长图尾部。
func fillStaticColumnsInStrip(strip *stitchStrip, curr *image.NRGBA, staticBand []bool, stickyTop, stickyBot int, downward bool) {
	if strip == nil || curr == nil || strip.rows <= 0 || len(staticBand) == 0 {
		return
	}
	w, h := curr.Bounds().Dx(), curr.Bounds().Dy()
	rowBytes := w * 4
	stepX := maxInt(1, sampleStepX(w))

	// 搜索候选背景行的安全纵坐标窗口：尽量贴近拼接边界但避开横边框与文字行
	var yMin, yMax int
	if downward {
		yMax = h - stickyBot
		if yMax > h {
			yMax = h
		}
		winH := 40
		if stickyBot == 0 {
			winH = 24
		}
		yMin = maxInt(stickyTop, yMax-winH)
	} else {
		yMin = stickyTop
		yMax = minInt(h-stickyBot, yMin+40)
	}
	if yMax <= yMin {
		return
	}

	sliceCount := len(staticBand)
	for si := 0; si < sliceCount; {
		if !staticBand[si] {
			si++
			continue
		}
		endSi := si + 1
		for endSi < sliceCount && staticBand[endSi] {
			endSi++
		}
		xStart := si * fillSliceWidth
		xEnd := endSi * fillSliceWidth
		if xEnd > w {
			xEnd = w
		}
		if xStart >= xEnd {
			si = endSi
			continue
		}

		// 在 [yMin, yMax) 中寻找水平梯度与垂直梯度均最低的一行，确保既无横边框也无文字曲线。
		bestY := yMin
		bestScore := math.MaxFloat64
		for y := yMin; y < yMax; y++ {
			pix := curr.Pix[y*curr.Stride:]
			var prevRow []byte
			if y > 0 {
				prevRow = curr.Pix[(y-1)*curr.Stride:]
			}
			var nextRow []byte
			if y+1 < h {
				nextRow = curr.Pix[(y+1)*curr.Stride:]
			}

			var gradSum, cnt int
			prevX := xStart
			for x := xStart + stepX; x < xEnd; x += stepX {
				off := x * 4
				poff := prevX * 4
				gradSum += absInt(int(pix[off]) - int(pix[poff]))
				gradSum += absInt(int(pix[off+1]) - int(pix[poff+1]))
				gradSum += absInt(int(pix[off+2]) - int(pix[poff+2]))
				if prevRow != nil {
					gradSum += absInt(int(pix[off]) - int(prevRow[off]))
					gradSum += absInt(int(pix[off+1]) - int(prevRow[off+1]))
					gradSum += absInt(int(pix[off+2]) - int(prevRow[off+2]))
				}
				if nextRow != nil {
					gradSum += absInt(int(pix[off]) - int(nextRow[off]))
					gradSum += absInt(int(pix[off+1]) - int(nextRow[off+1]))
					gradSum += absInt(int(pix[off+2]) - int(nextRow[off+2]))
				}
				cnt += 3
				if prevRow != nil {
					cnt += 3
				}
				if nextRow != nil {
					cnt += 3
				}
				prevX = x
			}
			score := 0.0
			if cnt > 0 {
				score = float64(gradSum) / float64(cnt)
			}
			if score < bestScore {
				bestScore = score
				bestY = y
			}
		}

		offStart := xStart * 4
		offEnd := xEnd * 4
		if bestScore <= 1.8 {
			srcSeg := curr.Pix[bestY*curr.Stride+offStart : bestY*curr.Stride+offEnd]
			for r := 0; r < strip.rows; r++ {
				dstSeg := strip.pix[r*rowBytes+offStart : r*rowBytes+offEnd]
				copy(dstSeg, srcSeg)
			}
		} else {
			// 若靠近切割边全是密集图表或文字（无洁净空行），回退使用最外缘纯背景色填充，避免纵向拉丝条纹。
			edgeY := clampInt(h-2, 0, h-1)
			if !downward {
				edgeY = clampInt(1, 0, h-1)
			}
			edgeX := xStart
			if edgeX >= w {
				edgeX = 0
			}
			bgOff := edgeY*curr.Stride + edgeX*4
			r0, g0, b0 := curr.Pix[bgOff], curr.Pix[bgOff+1], curr.Pix[bgOff+2]
			for r := 0; r < strip.rows; r++ {
				rowPix := strip.pix[r*rowBytes:]
				for x := offStart; x < offEnd; x += 4 {
					rowPix[x] = r0
					rowPix[x+1] = g0
					rowPix[x+2] = b0
					rowPix[x+3] = 255
				}
			}
		}

		si = endSi
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
