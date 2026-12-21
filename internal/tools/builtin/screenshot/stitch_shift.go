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

	rowsMeta, rowEnergies, informativeTotal := buildPrevRowMeta(prev, w, h, stepX, region, evalLo, evalHi)
	currSig := buildCurrRowSig(curr, w, h, stepX)
	sigRowDiff := makeRowSigDiff(rowsMeta, currSig, region.activeMask)

	searchLo := evalLo + 2
	searchHi := evalHi - stripH - 2
	if searchHi <= searchLo {
		searchLo = maxInt(2, evalLo)
		searchHi = maxInt(searchLo, evalHi-stripH-2)
	}

	anchors := collectScrollAnchors(rowEnergies, evalLo, evalHi, evalH, searchLo, searchHi, stripH)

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

	// 非极大抑制 + 局部极小值优先选取候选位移
	topPos := pickScrollCandidates(posTotSum, posTotCnt, posHits, 1, 36, maxShift)
	topNeg := pickScrollCandidates(negTotSum, negTotCnt, negHits, -1, 36, maxShift)

	baseAllRatio, baseAllMean, baseActRatio, baseActMean, baseActRows := evalScrollStaticBaseline(prev, curr, w, stepX, region, rowsMeta, rowEnergies, evalLo, evalHi)

	evalCtx := &scrollEvalContext{
		prev:             prev,
		curr:             curr,
		w:                w,
		stepX:            stepX,
		region:           region,
		rowsMeta:         rowsMeta,
		rowEnergies:      rowEnergies,
		evalLo:           evalLo,
		evalHi:           evalHi,
		minOverlap:       minOverlap,
		informativeTotal: informativeTotal,
		baseAllRatio:     baseAllRatio,
		baseAllMean:      baseAllMean,
		baseActRatio:     baseActRatio,
		baseActMean:      baseActMean,
		baseActRows:      baseActRows,
	}

	bestScore := math.MaxFloat64
	bestSignedDy := 0

	for _, dy := range topPos {
		if score, ok := evalScrollCandidate(evalCtx, dy); ok && score < bestScore {
			bestScore = score
			bestSignedDy = dy
		}
	}
	for _, dy := range topNeg {
		if score, ok := evalScrollCandidate(evalCtx, dy); ok && score < bestScore {
			bestScore = score
			bestSignedDy = dy
		}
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
