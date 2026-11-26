<!-- ScreenshotCanvas.vue: 截图自适应视口、实时缩放与交互式可编辑文字/图形画板 -->
<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { getTextFontSize } from '../composables/useAnnotationCanvas.js'

const props = defineProps({
  capture: { type: Object, default: null },
  capturing: { type: Boolean, default: false },
  countdown: { type: Number, default: 0 },
  annotation: { type: Object, required: true },
})

const emit = defineEmits(['capture-region', 'capture-fullscreen', 'copy-image'])

const scrollContainerRef = ref(null)
const canvasRef = ref(null)
const textInputRef = ref(null)
const fitMode = ref(true)
const naturalSize = ref({ width: 0, height: 0 })
const containerSize = ref({ width: 0, height: 0 })
const hoverTextCursor = ref(false)

let resizeObserver = null
let isDrawing = false
let dragTextIndex = -1
let dragTextOffset = { x: 0, y: 0 }
let currentPenPoints = []
let startX = 0
let startY = 0
let isComposing = false
let ignoreBlurUntil = 0

const displayMetrics = computed(() => {
  const nw = naturalSize.value.width || props.capture?.width || 0
  const nh = naturalSize.value.height || props.capture?.height || 0
  if (!nw || !nh) {
    return { width: 0, height: 0, scale: 1 }
  }
  if (!fitMode.value) {
    return { width: nw, height: nh, scale: 1 }
  }
  const cw = containerSize.value.width
  const ch = containerSize.value.height
  if (cw <= 0 || ch <= 0) {
    return { width: nw, height: nh, scale: 1 }
  }
  const availW = Math.max(120, cw - 24)
  const availH = Math.max(120, ch - 24)
  const scale = Math.min(1, availW / nw, availH / nh)
  return {
    width: Math.max(1, Math.round(nw * scale)),
    height: Math.max(1, Math.round(nh * scale)),
    scale,
  }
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
    fitMode.value = true
    isDrawing = false
    dragTextIndex = -1
    nextTick(() => {
      syncContainerBounds()
      props.annotation.loadBaseImage(props.capture?.dataUrl || '', canvasRef.value, (meta) => {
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
    if (nextTool !== 'text' && nextTool !== 'select' && props.annotation.hoveredTextIndex.value !== -1) {
      props.annotation.hoveredTextIndex.value = -1
      hoverTextCursor.value = false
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

function handlePointerDown(e) {
  if (!props.capture || !canvasRef.value) return
  const tool = props.annotation.activeTool.value
  const pt = toCanvasPoint(e)

  if (tool === 'text') {
    const hitIdx = props.annotation.findTextShapeAt(canvasRef.value, pt.x, pt.y)
    if (hitIdx >= 0) {
      // 鼠标移入已有文字时：单击按住可拖动移动位置，双击触发重新编辑
      if (props.annotation.textEditor.value.visible) {
        commitTextBox()
      }
      const s = props.annotation.shapes.value[hitIdx]
      dragTextIndex = hitIdx
      dragTextOffset = { x: pt.x - s.x1, y: pt.y - s.y1 }
      canvasRef.value.setPointerCapture?.(e.pointerId)
      return
    }

    // 空白区域点击：阻止默认 pointerdown 抢回焦点，新建文字输入框
    e.preventDefault()
    if (props.annotation.textEditor.value.visible) {
      commitTextBox()
    }
    openTextEditorAt(pt.x, pt.y, -1)
    return
  }

  if (tool === 'select') {
    const hitIdx = props.annotation.findTextShapeAt(canvasRef.value, pt.x, pt.y)
    if (hitIdx >= 0) {
      const s = props.annotation.shapes.value[hitIdx]
      dragTextIndex = hitIdx
      dragTextOffset = { x: pt.x - s.x1, y: pt.y - s.y1 }
      canvasRef.value.setPointerCapture?.(e.pointerId)
    }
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

  if (dragTextIndex >= 0) {
    const nextX = Math.max(0, Math.min(canvasRef.value.width - 20, pt.x - dragTextOffset.x))
    const nextY = Math.max(0, Math.min(canvasRef.value.height - 16, pt.y - dragTextOffset.y))
    props.annotation.hoveredTextIndex.value = dragTextIndex
    props.annotation.moveTextShape(dragTextIndex, nextX, nextY, canvasRef.value)
    return
  }

  if (!isDrawing) {
    const tool = props.annotation.activeTool.value
    if (tool === 'select' || tool === 'text') {
      const hitIdx = props.annotation.findTextShapeAt(canvasRef.value, pt.x, pt.y)
      hoverTextCursor.value = hitIdx >= 0
      if (props.annotation.hoveredTextIndex.value !== hitIdx) {
        props.annotation.hoveredTextIndex.value = hitIdx
        props.annotation.renderCanvas(canvasRef.value)
      }
    } else {
      hoverTextCursor.value = false
      if (props.annotation.hoveredTextIndex.value !== -1) {
        props.annotation.hoveredTextIndex.value = -1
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
  if (dragTextIndex >= 0 || isDrawing) return
  if (hoverTextCursor.value || props.annotation.hoveredTextIndex.value !== -1) {
    hoverTextCursor.value = false
    props.annotation.hoveredTextIndex.value = -1
    props.annotation.renderCanvas(canvasRef.value)
  }
}

function handlePointerUp(e) {
  if (dragTextIndex >= 0) {
    dragTextIndex = -1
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
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z') {
    e.preventDefault()
    props.annotation.undo(canvasRef.value)
  } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'y') {
    e.preventDefault()
    props.annotation.redo(canvasRef.value)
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
            <span>{{ countdown > 0 ? `正在倒计时 ${countdown}s...` : '开始框选截屏' }}</span>
          </button>
          <button type="button" class="shot-btn lg" :disabled="capturing" @click="$emit('capture-fullscreen', -1)">
            <IconBase name="monitor" :size="15" />
            <span>捕获全屏</span>
          </button>
        </div>
        <div class="shot-hints">
          <span>框选操作：鼠标左键拖拽 · 拖动选区可移动 · <b>Enter / 双击</b>确认 · <b>Esc / 右键</b>取消</span>
        </div>
      </div>
    </div>

    <!-- 画布与标注区 -->
    <div v-else class="shot-canvas-workspace">
      <div ref="scrollContainerRef" class="shot-canvas-scroll custom-scroll">
        <div
          class="shot-canvas-frame"
          :class="{
            'is-drawing': annotation.activeTool.value !== 'select' && annotation.activeTool.value !== 'text',
            'is-text-mode': annotation.activeTool.value === 'text',
            'is-text-hover': hoverTextCursor && (annotation.activeTool.value === 'text' || annotation.activeTool.value === 'select'),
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
        <span>起点: ({{ capture.x }}, {{ capture.y }})</span>
        <span>比例: <b>{{ scalePercent }}%</b></span>
        <span class="shot-meta-tip">文字工具：移至文字可拖动，双击可编辑，空白处继续输入</span>
        <button type="button" class="shot-link-btn" @click="fitMode = !fitMode">
          {{ fitMode ? '100% 原始尺寸' : '适应窗口' }}
        </button>
      </div>
    </div>
  </div>
</template>
