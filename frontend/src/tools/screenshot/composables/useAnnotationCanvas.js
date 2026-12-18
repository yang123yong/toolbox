// useAnnotationCanvas.js: 无损矢量/马赛克/序号圆标/可重编辑与可单删标注引擎，支持快照式 Undo/Redo 与 1:1 原始像素导出
import { computed, ref, watch } from 'vue'
import { computeArrowHead, loadScreenshotPrefs, normalizeRectCoords, saveScreenshotPrefs } from '../utils/screenshotPrefs.js'

export function getTextFontSize(strokeWidth) {
  return Math.max(15, (Number(strokeWidth) || 4) * 3 + 6)
}

export function getStepRadius(strokeWidth) {
  const w = Number(strokeWidth) || 4
  if (w <= 2) return 12
  if (w <= 4) return 15
  return 18
}

export function distPointToSegment(px, py, x1, y1, x2, y2) {
  const dx = x2 - x1
  const dy = y2 - y1
  const lenSq = dx * dx + dy * dy
  if (lenSq <= 0.0001) {
    return Math.hypot(px - x1, py - y1)
  }
  const t = Math.max(0, Math.min(1, ((px - x1) * dx + (py - y1) * dy) / lenSq))
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy))
}

function distToEllipseBorder(px, py, cx, cy, rx, ry) {
  if (rx <= 0.5 || ry <= 0.5) {
    return Math.hypot(px - cx, py - cy)
  }
  const steps = 40
  let minD = Infinity
  let prevX = cx + rx
  let prevY = cy
  for (let i = 1; i <= steps; i++) {
    const a = (i / steps) * Math.PI * 2
    const nx = cx + rx * Math.cos(a)
    const ny = cy + ry * Math.sin(a)
    const d = distPointToSegment(px, py, prevX, prevY, nx, ny)
    if (d < minD) minD = d
    prevX = nx
    prevY = ny
  }
  return minD
}

function cloneShapes(list) {
  return list.map((s) => (Array.isArray(s.points) ? { ...s, points: s.points.map((p) => ({ ...p })) } : { ...s }))
}

export function useAnnotationCanvas() {
  const prefs = loadScreenshotPrefs()

  const activeTool = ref('rect') // 'select' | 'rect' | 'ellipse' | 'arrow' | 'pen' | 'mosaic' | 'text' | 'step'
  const strokeColor = ref(prefs.color)
  const strokeWidth = ref(prefs.strokeWidth)
  const zoom = ref(1)

  const shapes = ref([])
  const undoSnapshots = ref([])
  const redoSnapshots = ref([])
  const draftShape = ref(null)
  const hoveredShapeIndex = ref(-1)
  const selectedShapeIndex = ref(-1)
  const textEditor = ref({
    visible: false,
    editingIndex: -1,
    canvasX: 0,
    canvasY: 0,
    cssX: 0,
    cssY: 0,
    value: '',
  })

  let loadedImage = null
  let baseCanvasWidth = 0
  let baseCanvasHeight = 0
  let pendingDragSnapshot = null
  let imageLoadToken = 0

  watch([strokeColor, strokeWidth], () => {
    saveScreenshotPrefs({
      color: strokeColor.value,
      strokeWidth: strokeWidth.value,
    })
  })

  const canUndo = computed(() => undoSnapshots.value.length > 0)
  const canRedo = computed(() => redoSnapshots.value.length > 0)
  const hasSelection = computed(
    () => selectedShapeIndex.value >= 0 && selectedShapeIndex.value < shapes.value.length
  )
  const nextStepNumber = computed(() => {
    let maxNum = 0
    for (const s of shapes.value) {
      if (s.type === 'step' && Number(s.number) > maxNum) {
        maxNum = Number(s.number)
      }
    }
    return maxNum + 1
  })

  function pushSnapshot(prevState) {
    undoSnapshots.value.push(prevState)
    if (undoSnapshots.value.length > 50) {
      undoSnapshots.value.shift()
    }
    redoSnapshots.value = []
  }

  function loadBaseImage(dataUrl, canvasEl, onLoaded) {
    const loadToken = ++imageLoadToken
    shapes.value = []
    undoSnapshots.value = []
    redoSnapshots.value = []
    draftShape.value = null
    hoveredShapeIndex.value = -1
    selectedShapeIndex.value = -1
    pendingDragSnapshot = null
    textEditor.value.visible = false
    textEditor.value.editingIndex = -1
    textEditor.value.value = ''

    if (!dataUrl) {
      loadedImage = null
      baseCanvasWidth = 0
      baseCanvasHeight = 0
      return
    }

    const img = new Image()
    img.onload = () => {
      if (loadToken !== imageLoadToken) return
      loadedImage = img
      baseCanvasWidth = img.naturalWidth
      baseCanvasHeight = img.naturalHeight
      if (canvasEl) {
        canvasEl.width = img.naturalWidth
        canvasEl.height = img.naturalHeight
        renderCanvas(canvasEl)
      }
      if (typeof onLoaded === 'function') {
        onLoaded({ width: img.naturalWidth, height: img.naturalHeight })
      }
    }
    img.onerror = () => {
      if (loadToken !== imageLoadToken) return
      loadedImage = null
      baseCanvasWidth = 0
      baseCanvasHeight = 0
    }
    img.src = dataUrl
  }

  function renderCanvas(canvasEl, options = {}) {
    if (!canvasEl || !loadedImage) return
    const ctx = canvasEl.getContext('2d')
    if (!ctx) return

    ctx.clearRect(0, 0, canvasEl.width, canvasEl.height)
    ctx.drawImage(loadedImage, 0, 0)

    const hiddenIdx = textEditor.value.visible ? textEditor.value.editingIndex : -1
    const hoverIdx = options.forExport ? -1 : hoveredShapeIndex.value
    const selIdx = options.forExport ? -1 : selectedShapeIndex.value
    for (let i = 0; i < shapes.value.length; i++) {
      if (i === hiddenIdx) continue
      const shape = shapes.value[i]
      if (i === hoverIdx || i === selIdx) {
        drawFocusOutline(ctx, shape, canvasEl.width, canvasEl.height, i === selIdx)
      }
      drawShape(ctx, shape, canvasEl.width, canvasEl.height)
    }
    if (draftShape.value) {
      drawShape(ctx, draftShape.value, canvasEl.width, canvasEl.height)
    }
  }

  function measureTextShapeBox(ctx, shape) {
    const fontSize = getTextFontSize(shape.width)
    const lineHeight = Math.round(fontSize * 1.3)
    const lines = String(shape.text || '').split('\n')
    ctx.save()
    ctx.font = `600 ${fontSize}px "Segoe UI", "Microsoft YaHei", sans-serif`
    let maxW = 24
    for (const line of lines) {
      const m = ctx.measureText(line || ' ')
      if (m.width > maxW) maxW = m.width
    }
    ctx.restore()
    return {
      x: shape.x1 - 4,
      y: shape.y1 - 2,
      width: Math.ceil(maxW) + 12,
      height: Math.max(lineHeight, lines.length * lineHeight) + 6,
      fontSize,
      lineHeight,
    }
  }

  function drawFocusOutline(ctx, shape, maxW, maxH, isSelected) {
    ctx.save()
    ctx.strokeStyle = isSelected ? 'rgba(59, 130, 246, 0.96)' : 'rgba(56, 189, 248, 0.92)'
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'

    if (shape.type === 'text') {
      const box = measureTextShapeBox(ctx, shape)
      ctx.lineWidth = isSelected ? 2 : 1.5
      ctx.setLineDash([4, 3])
      ctx.strokeRect(box.x, box.y, box.width, box.height)
      ctx.restore()
      return
    }

    if (shape.type === 'step') {
      const rad = getStepRadius(shape.width) + 4
      ctx.lineWidth = isSelected ? 2.5 : 2
      if (isSelected) ctx.setLineDash([4, 3])
      ctx.beginPath()
      ctx.arc(shape.x1, shape.y1, rad, 0, Math.PI * 2)
      ctx.stroke()
      ctx.restore()
      return
    }

    ctx.lineWidth = (Number(shape.width) || 4) + (isSelected ? 6 : 5)
    ctx.globalAlpha = isSelected ? 0.65 : 0.5
    if (shape.type === 'rect' || shape.type === 'mosaic') {
      const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
      ctx.strokeRect(r.x, r.y, r.width, r.height)
    } else if (shape.type === 'ellipse') {
      const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
      ctx.beginPath()
      ctx.ellipse(r.x + r.width / 2, r.y + r.height / 2, r.width / 2, r.height / 2, 0, 0, Math.PI * 2)
      ctx.stroke()
    } else if (shape.type === 'arrow') {
      ctx.beginPath()
      ctx.moveTo(shape.x1, shape.y1)
      ctx.lineTo(shape.x2, shape.y2)
      ctx.stroke()
    } else if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length > 0) {
      ctx.beginPath()
      ctx.moveTo(shape.points[0].x, shape.points[0].y)
      for (let i = 1; i < shape.points.length; i++) {
        ctx.lineTo(shape.points[i].x, shape.points[i].y)
      }
      ctx.stroke()
    }
    ctx.restore()
  }

  function findTextShapeAt(canvasEl, x, y) {
    if (!canvasEl) return -1
    const ctx = canvasEl.getContext('2d')
    if (!ctx) return -1
    for (let i = shapes.value.length - 1; i >= 0; i--) {
      const s = shapes.value[i]
      if (s.type !== 'text' || !s.text) continue
      const box = measureTextShapeBox(ctx, s)
      if (x >= box.x && x <= box.x + box.width && y >= box.y && y <= box.y + box.height) {
        return i
      }
    }
    return -1
  }

  function isPointOnShapeOutline(shape, x, y, ctx, maxW, maxH, baseTol) {
    const tol = baseTol + (Number(shape.width) || 4) * 0.5
    if (shape.type === 'text') {
      if (!shape.text) return false
      const box = measureTextShapeBox(ctx, shape)
      return x >= box.x && x <= box.x + box.width && y >= box.y && y <= box.y + box.height
    }
    if (shape.type === 'step') {
      return Math.hypot(x - shape.x1, y - shape.y1) <= getStepRadius(shape.width) + baseTol
    }
    if (shape.type === 'rect' || shape.type === 'mosaic') {
      const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
      const dTop = distPointToSegment(x, y, r.x, r.y, r.x + r.width, r.y)
      const dBot = distPointToSegment(x, y, r.x, r.y + r.height, r.x + r.width, r.y + r.height)
      const dLeft = distPointToSegment(x, y, r.x, r.y, r.x, r.y + r.height)
      const dRight = distPointToSegment(x, y, r.x + r.width, r.y, r.x + r.width, r.y + r.height)
      return Math.min(dTop, dBot, dLeft, dRight) <= tol
    }
    if (shape.type === 'ellipse') {
      const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
      return distToEllipseBorder(x, y, r.x + r.width / 2, r.y + r.height / 2, r.width / 2, r.height / 2) <= tol
    }
    if (shape.type === 'arrow') {
      if (distPointToSegment(x, y, shape.x1, shape.y1, shape.x2, shape.y2) <= tol) {
        return true
      }
      const head = computeArrowHead(shape.x1, shape.y1, shape.x2, shape.y2, Math.max(12, shape.width * 3.5))
      const d1 = distPointToSegment(x, y, shape.x2, shape.y2, head.left.x, head.left.y)
      const d2 = distPointToSegment(x, y, shape.x2, shape.y2, head.right.x, head.right.y)
      return Math.min(d1, d2) <= tol
    }
    if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length >= 2) {
      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity
      for (const p of shape.points) {
        if (p.x < minX) minX = p.x
        if (p.y < minY) minY = p.y
        if (p.x > maxX) maxX = p.x
        if (p.y > maxY) maxY = p.y
      }
      if (x < minX - tol || x > maxX + tol || y < minY - tol || y > maxY + tol) {
        return false
      }
      for (let i = 1; i < shape.points.length; i++) {
        const a = shape.points[i - 1]
        const b = shape.points[i]
        if (distPointToSegment(x, y, a.x, a.y, b.x, b.y) <= tol) {
          return true
        }
      }
    }
    return false
  }

  function findMovableShapeAt(canvasEl, x, y, baseTol = 7, options = {}) {
    if (!canvasEl) return -1
    const ctx = canvasEl.getContext('2d')
    if (!ctx) return -1
    const includeMosaic = Boolean(options.includeMosaic)
    for (let i = shapes.value.length - 1; i >= 0; i--) {
      const s = shapes.value[i]
      if (s.type === 'mosaic' && !includeMosaic) continue
      if (isPointOnShapeOutline(s, x, y, ctx, canvasEl.width, canvasEl.height, baseTol)) {
        return i
      }
    }
    return -1
  }

  function getShapeBounds(ctx, shape, maxW, maxH) {
    if (shape.type === 'text') {
      const b = measureTextShapeBox(ctx, shape)
      return { minX: b.x, minY: b.y, maxX: b.x + b.width, maxY: b.y + b.height }
    }
    if (shape.type === 'step') {
      const rad = getStepRadius(shape.width)
      return { minX: shape.x1 - rad, minY: shape.y1 - rad, maxX: shape.x1 + rad, maxY: shape.y1 + rad }
    }
    if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length > 0) {
      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity
      for (const p of shape.points) {
        if (p.x < minX) minX = p.x
        if (p.y < minY) minY = p.y
        if (p.x > maxX) maxX = p.x
        if (p.y > maxY) maxY = p.y
      }
      return { minX, minY, maxX, maxY }
    }
    if (shape.type === 'arrow') {
      return {
        minX: Math.min(shape.x1, shape.x2),
        minY: Math.min(shape.y1, shape.y2),
        maxX: Math.max(shape.x1, shape.x2),
        maxY: Math.max(shape.y1, shape.y2),
      }
    }
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    return { minX: r.x, minY: r.y, maxX: r.x + r.width, maxY: r.y + r.height }
  }

  function beginDragSnapshot() {
    pendingDragSnapshot = cloneShapes(shapes.value)
  }

  function commitDragSnapshot(didMove) {
    if (didMove && pendingDragSnapshot) {
      pushSnapshot(pendingDragSnapshot)
    }
    pendingDragSnapshot = null
  }

  function moveShapeBy(index, dx, dy, canvasEl) {
    const s = shapes.value[index]
    if (!s || !canvasEl) return { dx: 0, dy: 0 }
    const ctx = canvasEl.getContext('2d')
    if (!ctx) return { dx: 0, dy: 0 }

    const bounds = getShapeBounds(ctx, s, canvasEl.width, canvasEl.height)
    const minDx = -bounds.minX
    const maxDx = canvasEl.width - bounds.maxX
    const minDy = -bounds.minY
    const maxDy = canvasEl.height - bounds.maxY
    const clampedDx = Math.max(minDx, Math.min(maxDx, dx))
    const clampedDy = Math.max(minDy, Math.min(maxDy, dy))

    if (s.type === 'text' || s.type === 'step') {
      s.x1 += clampedDx
      s.y1 += clampedDy
    } else if (s.type === 'pen' && Array.isArray(s.points)) {
      for (const p of s.points) {
        p.x += clampedDx
        p.y += clampedDy
      }
    } else {
      s.x1 += clampedDx
      s.y1 += clampedDy
      s.x2 += clampedDx
      s.y2 += clampedDy
    }
    renderCanvas(canvasEl)
    return { dx: clampedDx, dy: clampedDy }
  }

  function drawShape(ctx, shape, maxW, maxH) {
    ctx.save()
    ctx.strokeStyle = shape.color
    ctx.fillStyle = shape.color
    ctx.lineWidth = shape.width
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'

    if (shape.type === 'rect') {
      const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
      ctx.strokeRect(r.x, r.y, r.width, r.height)
    } else if (shape.type === 'ellipse') {
      const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
      ctx.beginPath()
      ctx.ellipse(r.x + r.width / 2, r.y + r.height / 2, r.width / 2, r.height / 2, 0, 0, Math.PI * 2)
      ctx.stroke()
    } else if (shape.type === 'arrow') {
      ctx.beginPath()
      ctx.moveTo(shape.x1, shape.y1)
      ctx.lineTo(shape.x2, shape.y2)
      ctx.stroke()
      const head = computeArrowHead(shape.x1, shape.y1, shape.x2, shape.y2, Math.max(12, shape.width * 3.5))
      ctx.beginPath()
      ctx.moveTo(shape.x2, shape.y2)
      ctx.lineTo(head.left.x, head.left.y)
      ctx.lineTo(head.right.x, head.right.y)
      ctx.closePath()
      ctx.fill()
    } else if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length > 0) {
      ctx.beginPath()
      ctx.moveTo(shape.points[0].x, shape.points[0].y)
      for (let i = 1; i < shape.points.length; i++) {
        ctx.lineTo(shape.points[i].x, shape.points[i].y)
      }
      ctx.stroke()
    } else if (shape.type === 'mosaic') {
      const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
      if (r.width >= 4 && r.height >= 4) {
        const block = Math.max(8, shape.width * 3)
        const imgData = ctx.getImageData(r.x, r.y, r.width, r.height)
        const d = imgData.data
        for (let py = 0; py < r.height; py += block) {
          for (let px = 0; px < r.width; px += block) {
            const sampleX = Math.min(r.width - 1, px + Math.floor(block / 2))
            const sampleY = Math.min(r.height - 1, py + Math.floor(block / 2))
            const sIdx = (sampleY * r.width + sampleX) * 4
            const rr = d[sIdx]
            const gg = d[sIdx + 1]
            const bb = d[sIdx + 2]
            const aa = d[sIdx + 3]
            const endY = Math.min(r.height, py + block)
            const endX = Math.min(r.width, px + block)
            for (let yy = py; yy < endY; yy++) {
              for (let xx = px; xx < endX; xx++) {
                const idx = (yy * r.width + xx) * 4
                d[idx] = rr
                d[idx + 1] = gg
                d[idx + 2] = bb
                d[idx + 3] = aa
              }
            }
          }
        }
        ctx.putImageData(imgData, r.x, r.y)
      }
    } else if (shape.type === 'text' && shape.text) {
      const fontSize = getTextFontSize(shape.width)
      const lineHeight = Math.round(fontSize * 1.3)
      ctx.font = `600 ${fontSize}px "Segoe UI", "Microsoft YaHei", sans-serif`
      ctx.textBaseline = 'top'
      ctx.shadowColor = 'rgba(0,0,0,0.45)'
      ctx.shadowBlur = 3
      const lines = String(shape.text).split('\n')
      lines.forEach((line, idx) => {
        ctx.fillText(line, shape.x1, shape.y1 + idx * lineHeight)
      })
    } else if (shape.type === 'step') {
      const rad = getStepRadius(shape.width)
      const isWhiteFill = String(shape.color || '').toLowerCase() === '#ffffff'
      ctx.shadowColor = 'rgba(0,0,0,0.35)'
      ctx.shadowBlur = 4
      ctx.beginPath()
      ctx.arc(shape.x1, shape.y1, rad, 0, Math.PI * 2)
      ctx.fill()
      ctx.shadowBlur = 0
      ctx.lineWidth = 2
      ctx.strokeStyle = isWhiteFill ? '#0f172a' : '#ffffff'
      ctx.stroke()

      const label = String(shape.number ?? 1)
      const numFont = label.length >= 2 ? Math.round(rad * 0.96) : Math.round(rad * 1.15)
      ctx.font = `700 ${numFont}px "Segoe UI", "Microsoft YaHei", sans-serif`
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.fillStyle = isWhiteFill ? '#0f172a' : '#ffffff'
      ctx.fillText(label, shape.x1, shape.y1 + 0.5)
    }

    ctx.restore()
  }

  function undo(canvasEl) {
    if (undoSnapshots.value.length === 0) return
    redoSnapshots.value.push(cloneShapes(shapes.value))
    shapes.value = undoSnapshots.value.pop()
    hoveredShapeIndex.value = -1
    selectedShapeIndex.value = -1
    renderCanvas(canvasEl)
  }

  function redo(canvasEl) {
    if (redoSnapshots.value.length === 0) return
    undoSnapshots.value.push(cloneShapes(shapes.value))
    shapes.value = redoSnapshots.value.pop()
    hoveredShapeIndex.value = -1
    selectedShapeIndex.value = -1
    renderCanvas(canvasEl)
  }

  function clearAnnotations(canvasEl) {
    textEditor.value.visible = false
    textEditor.value.editingIndex = -1
    hoveredShapeIndex.value = -1
    selectedShapeIndex.value = -1
    if (shapes.value.length === 0) return
    pushSnapshot(cloneShapes(shapes.value))
    shapes.value = []
    renderCanvas(canvasEl)
  }

  function commitShape(shape, canvasEl) {
    pushSnapshot(cloneShapes(shapes.value))
    shapes.value.push(shape)
    selectedShapeIndex.value = -1
    renderCanvas(canvasEl)
  }

  function replaceShapeAt(index, nextShape, canvasEl) {
    if (index < 0 || index >= shapes.value.length) return
    pushSnapshot(cloneShapes(shapes.value))
    if (!nextShape) {
      shapes.value.splice(index, 1)
      if (selectedShapeIndex.value === index) {
        selectedShapeIndex.value = -1
      } else if (selectedShapeIndex.value > index) {
        selectedShapeIndex.value -= 1
      }
    } else {
      shapes.value[index] = nextShape
    }
    renderCanvas(canvasEl)
  }

  function deleteShapeAt(index, canvasEl) {
    if (index < 0 || index >= shapes.value.length) return false
    pushSnapshot(cloneShapes(shapes.value))
    shapes.value.splice(index, 1)
    if (hoveredShapeIndex.value === index) {
      hoveredShapeIndex.value = -1
    } else if (hoveredShapeIndex.value > index) {
      hoveredShapeIndex.value -= 1
    }
    if (selectedShapeIndex.value === index) {
      selectedShapeIndex.value = -1
    } else if (selectedShapeIndex.value > index) {
      selectedShapeIndex.value -= 1
    }
    renderCanvas(canvasEl)
    return true
  }

  function deleteSelectedShape(canvasEl) {
    if (!hasSelection.value) return false
    return deleteShapeAt(selectedShapeIndex.value, canvasEl)
  }

  function applyStyleToSelected(patch, canvasEl) {
    if (!hasSelection.value || !patch) return
    const target = shapes.value[selectedShapeIndex.value]
    if (!target) return
    const changedColor = patch.color && target.color !== patch.color
    const changedWidth = patch.width && target.width !== patch.width
    if (!changedColor && !changedWidth) return
    pushSnapshot(cloneShapes(shapes.value))
    if (changedColor) target.color = patch.color
    if (changedWidth) target.width = patch.width
    renderCanvas(canvasEl)
  }

  function exportAnnotatedDataUrl(canvasEl, format = 'png') {
    if (!canvasEl || !loadedImage) return ''
    renderCanvas(canvasEl, { forExport: true })
    const mime = format === 'jpeg' ? 'image/jpeg' : 'image/png'
    const url = canvasEl.toDataURL(mime, 0.94)
    renderCanvas(canvasEl)
    return url
  }

  return {
    activeTool,
    strokeColor,
    strokeWidth,
    zoom,
    shapes,
    draftShape,
    hoveredShapeIndex,
    selectedShapeIndex,
    hasSelection,
    nextStepNumber,
    textEditor,
    canUndo,
    canRedo,
    baseWidth: () => baseCanvasWidth,
    baseHeight: () => baseCanvasHeight,
    loadBaseImage,
    renderCanvas,
    findTextShapeAt,
    findMovableShapeAt,
    beginDragSnapshot,
    commitDragSnapshot,
    undo,
    redo,
    clearAnnotations,
    commitShape,
    replaceShapeAt,
    deleteShapeAt,
    deleteSelectedShape,
    applyStyleToSelected,
    moveShapeBy,
    exportAnnotatedDataUrl,
  }
}
