// useAnnotationCanvas.js: 无损矢量/马赛克/序号圆标/可重编辑与可单删标注引擎，支持快照式 Undo/Redo 与 1:1 原始像素导出
import { computed, ref, watch } from 'vue'
import { loadScreenshotPrefs, saveScreenshotPrefs } from '../utils/screenshotPrefs.js'
import {
  cloneShapes,
  drawFocusOutline,
  drawShape,
  getShapeBounds,
  isPointOnShapeOutline,
  measureTextShapeBox,
} from '../utils/annotationShapes.js'

export { distPointToSegment, getStepRadius, getTextFontSize } from '../utils/annotationShapes.js'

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
