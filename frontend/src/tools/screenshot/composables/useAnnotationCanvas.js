// useAnnotationCanvas.js: 无损矢量/马赛克/可重编辑文字标注引擎，支持 Undo/Redo 与 1:1 原始像素导出
import { computed, ref, watch } from 'vue'
import { computeArrowHead, loadScreenshotPrefs, normalizeRectCoords, saveScreenshotPrefs } from '../utils/screenshotPrefs.js'

export function getTextFontSize(strokeWidth) {
  return Math.max(15, (Number(strokeWidth) || 4) * 3 + 6)
}

export function useAnnotationCanvas() {
  const prefs = loadScreenshotPrefs()

  const activeTool = ref('rect') // 'select' | 'rect' | 'ellipse' | 'arrow' | 'pen' | 'mosaic' | 'text'
  const strokeColor = ref(prefs.color)
  const strokeWidth = ref(prefs.strokeWidth)
  const zoom = ref(1)

  const shapes = ref([])
  const redoStack = ref([])
  const draftShape = ref(null)
  const hoveredTextIndex = ref(-1)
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

  watch([strokeColor, strokeWidth], () => {
    saveScreenshotPrefs({
      color: strokeColor.value,
      strokeWidth: strokeWidth.value,
    })
  })

  const canUndo = computed(() => shapes.value.length > 0)
  const canRedo = computed(() => redoStack.value.length > 0)

  function loadBaseImage(dataUrl, canvasEl, onLoaded) {
    shapes.value = []
    redoStack.value = []
    draftShape.value = null
    hoveredTextIndex.value = -1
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
    img.src = dataUrl
  }

  function renderCanvas(canvasEl, options = {}) {
    if (!canvasEl || !loadedImage) return
    const ctx = canvasEl.getContext('2d')
    if (!ctx) return

    ctx.clearRect(0, 0, canvasEl.width, canvasEl.height)
    ctx.drawImage(loadedImage, 0, 0)

    const hiddenIdx = textEditor.value.visible ? textEditor.value.editingIndex : -1
    const hoverIdx = options.forExport ? -1 : hoveredTextIndex.value
    for (let i = 0; i < shapes.value.length; i++) {
      if (i === hiddenIdx) continue
      drawShape(ctx, shapes.value[i], canvasEl.width, canvasEl.height)
      if (i === hoverIdx && shapes.value[i]?.type === 'text') {
        const box = measureTextShapeBox(ctx, shapes.value[i])
        ctx.save()
        ctx.strokeStyle = 'rgba(56, 189, 248, 0.9)'
        ctx.lineWidth = 1.5
        ctx.setLineDash([4, 3])
        ctx.strokeRect(box.x, box.y, box.width, box.height)
        ctx.restore()
      }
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
    }

    ctx.restore()
  }

  function undo(canvasEl) {
    if (shapes.value.length === 0) return
    const last = shapes.value.pop()
    redoStack.value.push(last)
    renderCanvas(canvasEl)
  }

  function redo(canvasEl) {
    if (redoStack.value.length === 0) return
    const item = redoStack.value.pop()
    shapes.value.push(item)
    renderCanvas(canvasEl)
  }

  function clearAnnotations(canvasEl) {
    textEditor.value.visible = false
    textEditor.value.editingIndex = -1
    if (shapes.value.length === 0) return
    shapes.value = []
    redoStack.value = []
    renderCanvas(canvasEl)
  }

  function commitShape(shape, canvasEl) {
    shapes.value.push(shape)
    redoStack.value = []
    renderCanvas(canvasEl)
  }

  function replaceShapeAt(index, nextShape, canvasEl) {
    if (index < 0 || index >= shapes.value.length) return
    if (!nextShape) {
      shapes.value.splice(index, 1)
    } else {
      shapes.value[index] = nextShape
    }
    redoStack.value = []
    renderCanvas(canvasEl)
  }

  function moveTextShape(index, x, y, canvasEl) {
    const s = shapes.value[index]
    if (!s || s.type !== 'text') return
    s.x1 = x
    s.y1 = y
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
    hoveredTextIndex,
    textEditor,
    canUndo,
    canRedo,
    baseWidth: () => baseCanvasWidth,
    baseHeight: () => baseCanvasHeight,
    loadBaseImage,
    renderCanvas,
    findTextShapeAt,
    undo,
    redo,
    clearAnnotations,
    commitShape,
    replaceShapeAt,
    moveTextShape,
    exportAnnotatedDataUrl,
  }
}
