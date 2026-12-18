<!-- ScreenshotCanvas.vue: 截图自适应视口、实时缩放与交互式可编辑文字/图形画板 -->
<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { getTextFontSize } from '../composables/useAnnotationCanvas.js'

const props = defineProps({
  capture: { type: Object, default: null },
  dataUrl: { type: String, default: '' },
  loading: { type: Boolean, default: false },
  capturing: { type: Boolean, default: false },
  countdown: { type: Number, default: 0 },
  annotation: { type: Object, required: true },
})

const emit = defineEmits(['capture-region', 'capture-scroll', 'capture-fullscreen', 'copy-image'])

const scrollContainerRef = ref(null)
const canvasRef = ref(null)
const textInputRef = ref(null)
const viewMode = ref('auto') // 'auto' | 'actual' | 'fit-page'
const naturalSize = ref({ width: 0, height: 0 })
const containerSize = ref({ width: 0, height: 0 })
const hoverMovableCursor = ref(false)

let resizeObserver = null
let isDrawing = false
let dragShapeIndex = -1
let dragLastPt = { x: 0, y: 0 }
let currentPenPoints = []
let startX = 0
let startY = 0
let isComposing = false
let ignoreBlurUntil = 0

const isTallShot = computed(() => {
  const nw = naturalSize.value.width || props.capture?.width || 0
  const nh = naturalSize.value.height || props.capture?.height || 0
  const availH = Math.max(120, (containerSize.value.height || 500) - 24)
  return nw > 0 && nh > nw * 1.75 && nh > availH
})

const displayMetrics = computed(() => {
  const nw = naturalSize.value.width || props.capture?.width || 0
  const nh = naturalSize.value.height || props.capture?.height || 0
  if (!nw || !nh) {
    return { width: 0, height: 0, scale: 1 }
  }
  if (viewMode.value === 'actual') {
    return { width: nw, height: nh, scale: 1 }
  }
  const cw = containerSize.value.width
  const ch = containerSize.value.height
  if (cw <= 0 || ch <= 0) {
    return { width: nw, height: nh, scale: 1 }
  }
  const availW = Math.max(120, cw - 24)
  const availH = Math.max(120, ch - 24)
  const scale =
    viewMode.value === 'auto' && isTallShot.value
      ? Math.min(1, availW / nw)
      : Math.min(1, availW / nw, availH / nh)
  return {
    width: Math.max(1, Math.round(nw * scale)),
    height: Math.max(1, Math.round(nh * scale)),
    scale,
  }
})

function cycleViewMode() {
  if (isTallShot.value) {
    viewMode.value =
      viewMode.value === 'auto' ? 'actual' : viewMode.value === 'actual' ? 'fit-page' : 'auto'
  } else {
    viewMode.value = viewMode.value === 'actual' ? 'auto' : 'actual'
  }
}

const viewModeBtnLabel = computed(() => {
  if (isTallShot.value) {
    if (viewMode.value === 'auto') return '切换 100% 原图'
    if (viewMode.value === 'actual') return '缩略全览'
    return '适应宽度'
  }
  return viewMode.value === 'actual' ? '适应窗口' : '100% 原始尺寸'
})

const scalePercent = computed(() => Math.round(displayMetrics.value.scale * 100))

const canvasDisplayStyle = computed(() => {
  if (!displayMetrics.value.width || !displayMetrics.value.height) return {}
  return {
    width: `${displayMetrics.value.width}px`,
    height: `${displayMetrics.value.height}px`,
  }
})

const floatingEditorStyle = computed(() => {
  const te = props.annotation.textEditor.value
  const dw = displayMetrics.value.width || 300
  const dh = displayMetrics.value.height || 200
  const left = Math.max(4, Math.min(te.cssX, dw - 170))
  const top = Math.max(4, Math.min(te.cssY, dh - 44))
  const fs = Math.max(12, Math.round(getTextFontSize(props.annotation.strokeWidth.value) * displayMetrics.value.scale))
  return {
    left: `${left}px`,
    top: `${top}px`,
    color: props.annotation.strokeColor.value,
    fontSize: `${fs}px`,
  }
})

function syncContainerBounds() {
  const box = scrollContainerRef.value
  if (!box) return
  containerSize.value = {
    width: box.clientWidth,
    height: box.clientHeight,
  }
}

watch(
  () => props.capture?.id,
  () => {
    viewMode.value = 'auto'
    isDrawing = false
    dragShapeIndex = -1
    hoverMovableCursor.value = false
    naturalSize.value = { width: 0, height: 0 }
    nextTick(() => {
      syncContainerBounds()
      if (scrollContainerRef.value) {
        scrollContainerRef.value.scrollTop = 0
      }
    })
  },
  { immediate: true }
)

watch(
  () => [props.capture?.id, props.dataUrl],
  ([captureId, dataUrl]) => {
    nextTick(() => {
      props.annotation.loadBaseImage(captureId ? dataUrl || '' : '', canvasRef.value, (meta) => {
        naturalSize.value = { width: meta.width, height: meta.height }
        nextTick(syncContainerBounds)
      })
    })
  },
  { immediate: true }
)

watch(
  () => props.annotation.activeTool.value,
  (nextTool) => {
    if (nextTool !== 'text' && props.annotation.textEditor.value.visible) {
      commitTextBox()
    }
    if (props.annotation.hoveredShapeIndex.value !== -1) {
      props.annotation.hoveredShapeIndex.value = -1
      hoverMovableCursor.value = false
      props.annotation.renderCanvas(canvasRef.value)
    }
  }
)

function toCanvasPoint(e) {
  const el = canvasRef.value
  if (!el) return { x: 0, y: 0, cssX: 0, cssY: 0 }
  const rect = el.getBoundingClientRect()
  const scaleX = el.width / Math.max(1, rect.width)
  const scaleY = el.height / Math.max(1, rect.height)
  return {
    x: (e.clientX - rect.left) * scaleX,
    y: (e.clientY - rect.top) * scaleY,
    cssX: e.clientX - rect.left,
    cssY: e.clientY - rect.top,
  }
}

function openTextEditorAt(canvasX, canvasY, existingIdx = -1) {
  const scale = displayMetrics.value.scale || 1
  let initialText = ''
  if (existingIdx >= 0) {
    const existing = props.annotation.shapes.value[existingIdx]
    if (existing) {
      initialText = existing.text || ''
      canvasX = existing.x1
      canvasY = existing.y1
      props.annotation.strokeColor.value = existing.color
      props.annotation.strokeWidth.value = existing.width
    }
  }
  ignoreBlurUntil = performance.now() + 220
  props.annotation.textEditor.value = {
    visible: true,
    editingIndex: existingIdx,
    canvasX,
    canvasY,
    cssX: canvasX * scale,
    cssY: canvasY * scale,
    value: initialText,
  }
  props.annotation.renderCanvas(canvasRef.value)
  nextTick(() => {
    requestAnimationFrame(() => {
      const inp = textInputRef.value
      if (inp) {
        inp.focus()
        const len = inp.value.length
        inp.setSelectionRange?.(len, len)
      }
    })
  })
}

function commitTextBox() {
  const te = props.annotation.textEditor.value
  if (!te.visible) return
  const txt = te.value.trimEnd()
  const editingIdx = te.editingIndex
  te.visible = false
  te.editingIndex = -1
  te.value = ''

  if (editingIdx >= 0) {
    if (!txt.trim()) {
      props.annotation.replaceShapeAt(editingIdx, null, canvasRef.value)
    } else {
      props.annotation.replaceShapeAt(
        editingIdx,
        {
          type: 'text',
          x1: te.canvasX,
          y1: te.canvasY,
          text: txt,
          color: props.annotation.strokeColor.value,
          width: props.annotation.strokeWidth.value,
        },
        canvasRef.value
      )
    }
    return
  }

  if (!txt.trim()) {
    props.annotation.renderCanvas(canvasRef.value)
    return
  }

  props.annotation.commitShape(
    {
      type: 'text',
      x1: te.canvasX,
      y1: te.canvasY,
      text: txt,
      color: props.annotation.strokeColor.value,
      width: props.annotation.strokeWidth.value,
    },
    canvasRef.value
  )
}

function cancelTextBox() {
  const te = props.annotation.textEditor.value
  if (!te.visible) return
  te.visible = false
  te.editingIndex = -1
  te.value = ''
  props.annotation.renderCanvas(canvasRef.value)
}

function handleTextBlur() {
  if (performance.now() < ignoreBlurUntil) {
    textInputRef.value?.focus()
    return
  }
  commitTextBox()
}

function handleTextKeydown(e) {
  if (e.isComposing || isComposing || e.keyCode === 229) return
  if (e.key === 'Escape') {
    e.preventDefault()
    cancelTextBox()
    return
  }
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    commitTextBox()
  }
}

const MOVABLE_TOOLS = new Set(['select', 'rect', 'ellipse', 'arrow', 'pen', 'text', 'step'])
let dragMoved = false

function getHitTolerance() {
  const scale = displayMetrics.value.scale || 1
  return Math.max(6, 7 / scale)
}

function handlePointerDown(e) {
  if (!props.capture || !canvasRef.value) return
  const tool = props.annotation.activeTool.value
  const pt = toCanvasPoint(e)

  if (MOVABLE_TOOLS.has(tool)) {
    const hitIdx = props.annotation.findMovableShapeAt(canvasRef.value, pt.x, pt.y, getHitTolerance(), {
      includeMosaic: tool === 'select',
    })
    if (hitIdx >= 0) {
      if (props.annotation.textEditor.value.visible) {
        commitTextBox()
      }
      dragShapeIndex = hitIdx
      dragMoved = false
      dragLastPt = { x: pt.x, y: pt.y }
      props.annotation.beginDragSnapshot()
      props.annotation.selectedShapeIndex.value = hitIdx
      props.annotation.hoveredShapeIndex.value = hitIdx
      hoverMovableCursor.value = true
      props.annotation.renderCanvas(canvasRef.value)
      canvasRef.value.setPointerCapture?.(e.pointerId)
      return
    }
  }

  // 点击空白处清除当前选中态
  if (props.annotation.selectedShapeIndex.value !== -1) {
    props.annotation.selectedShapeIndex.value = -1
    props.annotation.renderCanvas(canvasRef.value)
  }

  if (tool === 'text') {
    // 空白区域点击：阻止默认 pointerdown 抢回焦点，新建文字输入框
    e.preventDefault()
    if (props.annotation.textEditor.value.visible) {
      commitTextBox()
    }
    openTextEditorAt(pt.x, pt.y, -1)
    return
  }

  if (tool === 'step') {
    props.annotation.commitShape(
      {
        type: 'step',
        x1: pt.x,
        y1: pt.y,
        number: props.annotation.nextStepNumber.value,
        color: props.annotation.strokeColor.value,
        width: props.annotation.strokeWidth.value,
      },
      canvasRef.value
    )
    return
  }

  if (tool === 'select') {
    return
  }

  isDrawing = true
  startX = pt.x
  startY = pt.y
  canvasRef.value.setPointerCapture?.(e.pointerId)

  if (tool === 'pen') {
    currentPenPoints = [{ x: pt.x, y: pt.y }]
    props.annotation.draftShape.value = {
      type: 'pen',
      points: currentPenPoints,
      color: props.annotation.strokeColor.value,
      width: props.annotation.strokeWidth.value,
    }
  } else {
    props.annotation.draftShape.value = {
      type: tool,
      x1: startX,
      y1: startY,
      x2: startX,
      y2: startY,
      color: props.annotation.strokeColor.value,
      width: props.annotation.strokeWidth.value,
    }
  }
  props.annotation.renderCanvas(canvasRef.value)
}

function handlePointerMove(e) {
  if (!canvasRef.value) return
  const pt = toCanvasPoint(e)

  if (dragShapeIndex >= 0) {
    const dx = pt.x - dragLastPt.x
    const dy = pt.y - dragLastPt.y
    const moved = props.annotation.moveShapeBy(dragShapeIndex, dx, dy, canvasRef.value)
    if (Math.abs(moved.dx) > 0.2 || Math.abs(moved.dy) > 0.2) {
      dragMoved = true
    }
    dragLastPt = { x: dragLastPt.x + moved.dx, y: dragLastPt.y + moved.dy }
    return
  }

  if (!isDrawing) {
    const tool = props.annotation.activeTool.value
    if (MOVABLE_TOOLS.has(tool)) {
      const hitIdx = props.annotation.findMovableShapeAt(canvasRef.value, pt.x, pt.y, getHitTolerance(), {
        includeMosaic: tool === 'select',
      })
      hoverMovableCursor.value = hitIdx >= 0
      if (props.annotation.hoveredShapeIndex.value !== hitIdx) {
        props.annotation.hoveredShapeIndex.value = hitIdx
        props.annotation.renderCanvas(canvasRef.value)
      }
    } else {
      hoverMovableCursor.value = false
      if (props.annotation.hoveredShapeIndex.value !== -1) {
        props.annotation.hoveredShapeIndex.value = -1
        props.annotation.renderCanvas(canvasRef.value)
      }
    }
    return
  }

  if (!props.annotation.draftShape.value) return
  const draft = props.annotation.draftShape.value
  if (draft.type === 'pen') {
    currentPenPoints.push({ x: pt.x, y: pt.y })
    draft.points = currentPenPoints
  } else {
    draft.x2 = pt.x
    draft.y2 = pt.y
  }
  props.annotation.renderCanvas(canvasRef.value)
}

function handlePointerLeave() {
  if (dragShapeIndex >= 0 || isDrawing) return
  if (hoverMovableCursor.value || props.annotation.hoveredShapeIndex.value !== -1) {
    hoverMovableCursor.value = false
    props.annotation.hoveredShapeIndex.value = -1
    props.annotation.renderCanvas(canvasRef.value)
  }
}

function handlePointerUp(e) {
  if (dragShapeIndex >= 0) {
    dragShapeIndex = -1
    props.annotation.commitDragSnapshot(dragMoved)
    dragMoved = false
    canvasRef.value?.releasePointerCapture?.(e.pointerId)
    return
  }

  if (!isDrawing || !canvasRef.value) return
  isDrawing = false
  canvasRef.value.releasePointerCapture?.(e.pointerId)

  const draft = props.annotation.draftShape.value
  props.annotation.draftShape.value = null
  if (!draft) return

  const valid =
    draft.type === 'pen'
      ? draft.points.length >= 2
      : Math.hypot((draft.x2 || 0) - draft.x1, (draft.y2 || 0) - draft.y1) >= 4

  if (valid) {
    props.annotation.commitShape({ ...draft }, canvasRef.value)
  } else {
    props.annotation.renderCanvas(canvasRef.value)
  }
}

function handleDoubleClick(e) {
  if (!props.capture || !canvasRef.value) return
  const pt = toCanvasPoint(e)
  const hitIdx = props.annotation.findTextShapeAt(canvasRef.value, pt.x, pt.y)
  if (hitIdx >= 0) {
    props.annotation.activeTool.value = 'text'
    openTextEditorAt(pt.x, pt.y, hitIdx)
  }
}

function handleKeydown(e) {
  if (!props.capture) return
  if (props.annotation.textEditor.value.visible) return
  const tag = document.activeElement?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z') {
    e.preventDefault()
    props.annotation.undo(canvasRef.value)
  } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'y') {
    e.preventDefault()
    props.annotation.redo(canvasRef.value)
  } else if (e.key === 'Delete' || e.key === 'Backspace') {
    const targetIdx =
      props.annotation.selectedShapeIndex.value >= 0
        ? props.annotation.selectedShapeIndex.value
        : props.annotation.hoveredShapeIndex.value
    if (targetIdx >= 0) {
      e.preventDefault()
      props.annotation.deleteShapeAt(targetIdx, canvasRef.value)
    }
  } else if (e.key === 'Escape' && props.annotation.selectedShapeIndex.value >= 0) {
    e.preventDefault()
    props.annotation.selectedShapeIndex.value = -1
    props.annotation.renderCanvas(canvasRef.value)
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('resize', syncContainerBounds)
  if (typeof ResizeObserver !== 'undefined' && scrollContainerRef.value) {
    resizeObserver = new ResizeObserver(() => syncContainerBounds())
    resizeObserver.observe(scrollContainerRef.value)
  }
  syncContainerBounds()
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('resize', syncContainerBounds)
  resizeObserver?.disconnect()
})

defineExpose({
  getCanvasEl: () => canvasRef.value,
  commitTextBox,
})
</script>

<template>
  <div class="shot-stage">
    <!-- 空状态 -->
    <div v-if="!capture" class="shot-empty">
      <div class="shot-empty-card">
        <div class="shot-empty-icon">
          <IconBase name="crop" :size="32" />
        </div>
        <h3>原生桌面冻结框选截屏</h3>
        <p>
          点击下方按钮将立即冻结当前桌面画面（支持多显示器、高分屏物理像素与放大镜像素取色），松手或确认后进入画板标注与一键粘贴。
        </p>
        <div class="shot-empty-actions">
          <button type="button" class="shot-btn primary lg" :disabled="capturing" @click="$emit('capture-region')">
            <IconBase name="crop" :size="15" />
            <span>{{ countdown > 0 ? `正在倒计时 ${countdown}s...` : '开始框选截屏 (Alt+Q)' }}</span>
          </button>
          <button type="button" class="shot-btn lg" :disabled="capturing" @click="$emit('capture-scroll')">
            <IconBase name="scroll" :size="15" />
            <span>长截屏</span>
          </button>
          <button type="button" class="shot-btn lg" :disabled="capturing" @click="$emit('capture-fullscreen', -1)">
            <IconBase name="monitor" :size="15" />
            <span>捕获全屏</span>
          </button>
        </div>
        <div class="shot-hints">
          <span><b>Alt+Q</b> 全局随时呼出框选 · <b>长截屏</b>：框选后滚轮去重拼接 · 悬浮栏支持桌面直编与贴图置顶（<b>Esc</b> 取消）</span>
        </div>
      </div>
    </div>

    <!-- 画布与标注区 -->
    <div v-else class="shot-canvas-workspace">
      <div v-if="loading" class="shot-canvas-loading">正在加载历史截图...</div>
      <div ref="scrollContainerRef" class="shot-canvas-scroll custom-scroll">
        <div
          class="shot-canvas-frame"
          :class="{
            'is-drawing': annotation.activeTool.value !== 'select' && annotation.activeTool.value !== 'text',
            'is-text-mode': annotation.activeTool.value === 'text',
            'is-shape-hover': hoverMovableCursor,
          }"
        >
          <canvas
            ref="canvasRef"
            class="shot-canvas"
            :style="canvasDisplayStyle"
            @pointerdown="handlePointerDown"
            @pointermove="handlePointerMove"
            @pointerup="handlePointerUp"
            @pointercancel="handlePointerUp"
            @pointerleave="handlePointerLeave"
            @dblclick="handleDoubleClick"
          />

          <div
            v-if="annotation.textEditor.value.visible"
            class="canvas-floating-text-wrap"
            :style="{ left: floatingEditorStyle.left, top: floatingEditorStyle.top }"
            @pointerdown.stop
            @mousedown.stop
            @click.stop
          >
            <textarea
              ref="textInputRef"
              v-model="annotation.textEditor.value.value"
              rows="1"
              class="canvas-floating-text"
              placeholder="输入文字，Enter 确认 / Shift+Enter 换行"
              :style="{
                color: floatingEditorStyle.color,
                fontSize: floatingEditorStyle.fontSize,
              }"
              @compositionstart="isComposing = true"
              @compositionend="isComposing = false"
              @keydown="handleTextKeydown"
              @blur="handleTextBlur"
            />
            <div class="floating-text-actions">
              <button
                type="button"
                class="floating-text-btn confirm"
                title="确认文字 (Enter)"
                @mousedown.prevent
                @click="commitTextBox"
              >
                ✓ 确定
              </button>
              <button
                type="button"
                class="floating-text-btn cancel"
                title="取消 (Esc)"
                @mousedown.prevent
                @click="cancelTextBox"
              >
                ✕
              </button>
            </div>
          </div>
        </div>
      </div>

      <div class="shot-canvas-meta">
        <span>尺寸: <b>{{ capture.width }}×{{ capture.height }}</b> px</span>
        <span v-if="capture.frameCount > 1">拼接: <b>{{ capture.frameCount }} 帧</b></span>
        <span>起点: ({{ capture.x }}, {{ capture.y }})</span>
        <span>比例: <b>{{ scalePercent }}%</b></span>
        <span class="shot-meta-tip">点选/悬停图形按 Delete 单删（可改色/改粗细）· 序号自动递增 ①②③ · 双击文字编辑</span>
        <button type="button" class="shot-link-btn" @click="cycleViewMode">
          {{ viewModeBtnLabel }}
        </button>
      </div>
    </div>
  </div>
</template>
