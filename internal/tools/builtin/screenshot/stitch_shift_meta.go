package screenshot

import (
	"image"
)

type scrollRowMeta struct {
	energy  float64
	actMask uint16
	sig     [matchChunks * 3]uint8
}

type scrollAnchor struct {
	y      int
	energy float64
}

// buildPrevRowMeta 计算上一帧各行的分片颜色指纹、横向/纵向纹理能量与活跃分片掩码
func buildPrevRowMeta(prev *image.NRGBA, w, h, stepX int, region regionDetectResult, evalLo, evalHi int) ([]scrollRowMeta, []float64, int) {
	rowsMeta := make([]scrollRowMeta, h)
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
	return rowsMeta, rowEnergies, informativeTotal
}

// buildCurrRowSig 计算当前帧各行的分片平均颜色指纹
func buildCurrRowSig(curr *image.NRGBA, w, h, stepX int) [][matchChunks * 3]uint8 {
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
	return currSig
}

// makeRowSigDiff 生成比较两行分片指纹差异的闭包（仅比对活跃列内有纹理的分片）
func makeRowSigDiff(rowsMeta []scrollRowMeta, currSig [][matchChunks * 3]uint8, activeMask uint16) func(py, cy int) int {
	return func(py, cy int) int {
		a := &rowsMeta[py].sig
		b := &currSig[cy]
		// 仅比对当前允许的滚动列内具有实际文字/线框纹理的分片，彻底隔离静止侧栏或大面积同色底噪
		effMask := rowsMeta[py].actMask & activeMask
		if effMask != 0 && effMask != activeMask {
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
			if activeMask&(1<<ci) == 0 {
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
}

// collectScrollAnchors 在搜索区间内按行能量挑选匹配锚点，不足时按比例回退采样
func collectScrollAnchors(rowEnergies []float64, evalLo, evalHi, evalH, searchLo, searchHi, stripH int) []scrollAnchor {
	var anchors []scrollAnchor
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
			anchors = append(anchors, scrollAnchor{y: y, energy: peakE})
		}
	}
	if len(anchors) > 10 {
		picked := make([]scrollAnchor, 0, 10)
		for i := 0; i < 10; i++ {
			idx := (i * (len(anchors) - 1)) / 9
			picked = append(picked, anchors[idx])
		}
		anchors = picked
	}
	if len(anchors) == 0 {
		for _, frac := range []float64{0.78, 0.62, 0.45, 0.28, 0.14} {
			ay := clampInt(evalLo+int(float64(evalH)*frac)-stripH/2, maxInt(2, evalLo), maxInt(2, evalHi-stripH-2))
			anchors = append(anchors, scrollAnchor{y: ay, energy: 1})
		}
	}
	return anchors
}
