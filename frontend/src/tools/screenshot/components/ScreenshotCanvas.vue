<!-- ScreenshotCanvas.vue: 截图预览、交互式标注画板与无图像引导区 -->
<script setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  capture: { type: Object, default: null },
  capturing: { type: Boolean, default: false },
  countdown: { type: Number, default: 0 },
  annotation: { type: Object, required: true },
})

const emit = defineEmits(['capture-region', 'capture-fullscreen', 'copy-image'])

const canvasRef = ref(null)
const textInputRef = ref(null)
const fitMode = ref(true)
const scalePercent = ref(100)

let isDrawing = false
let currentPenPoints = []
let startX = 0
let startY = 0

function updateDisplayScale() {
  const el = canvasRef.value
  if (!el) return
  if (!fitMode.value) {
    scalePercent.value = Math.round((props.annotation.zoom.value || 1) * 100)
    return
  }
  const rect = el.getBoundingClientRect()
  if (el.width > 0 && rect.width > 0) {
    scalePercent.value = Math.round((rect.width / el.width) * 100)
  }
}

watch(
  () => props.capture?.id,
  () => {
    fitMode.value = true
    nextTick(() => {
      props.annotation.loadBaseImage(props.capture?.dataUrl || '', canvasRef.value, () => {
        nextTick(updateDisplayScale)
      })
    })
  },
  { immediate: true }
)

function toCanvasPoint(e) {
  const el = canvasRef.value
  if (!el) return { x: 0, y: 0 }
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

function commitTextBox() {
  const te = props.annotation.textEditor.value
  if (!te.visible) return
  const txt = te.value.trim()
  te.visible = false
  te.value = ''
  if (!txt) return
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

function handlePointerDown(e) {
  if (!props.capture || !canvasRef.value) return
  const tool = props.annotation.activeTool.value
  if (tool === 'select') return

  const pt = toCanvasPoint(e)
  if (tool === 'text') {
    if (props.annotation.textEditor.value.visible) {
      commitTextBox()
    }
    props.annotation.textEditor.value = {
      visible: true,
      canvasX: pt.x,
      canvasY: pt.y,
      cssX: pt.cssX,
      cssY: pt.cssY,
      value: '',
    }
    nextTick(() => {
      textInputRef.value?.focus()
    })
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
  if (!isDrawing || !canvasRef.value || !props.annotation.draftShape.value) return
  const pt = toCanvasPoint(e)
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

function handlePointerUp(e) {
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
  window.addEventListener('resize', updateDisplayScale)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('resize', updateDisplayScale)
})

defineExpose({
  getCanvasEl: () => canvasRef.value,
})
</script>

<template>
  <div class="shot-stage">
    <!-- 空状态 -->
    <div v-if="!capture" class="shot-empty">
      <div class="shot-empty-card">
        <div class="shot-empty-icon">
          <IconBase name="crop" :size="36" />
        </div>
        <h3>原生桌面冻结框选截屏</h3>
        <p>
          点击下方按钮将立即冻结当前桌面画面（支持多显示器、高分屏物理像素与放大镜像素取色），松手或确认后进入画板标注与一键粘贴。
        </p>
        <div class="shot-empty-actions">
          <button type="button" class="shot-btn primary lg" :disabled="capturing" @click="$emit('capture-region')">
            <IconBase name="crop" :size="16" />
            <span>{{ countdown > 0 ? `正在倒计时 ${countdown}s...` : '开始框选截屏' }}</span>
          </button>
          <button type="button" class="shot-btn lg" :disabled="capturing" @click="$emit('capture-fullscreen', -1)">
            <IconBase name="monitor" :size="16" />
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
      <div class="shot-canvas-scroll custom-scroll">
        <div class="shot-canvas-frame" :class="{ 'is-drawing': annotation.activeTool.value !== 'select' }">
          <canvas
            ref="canvasRef"
            class="shot-canvas"
            :class="{ 'fit-view': fitMode }"
            @pointerdown="handlePointerDown"
            @pointermove="handlePointerMove"
            @pointerup="handlePointerUp"
            @pointercancel="handlePointerUp"
          />
          <input
            v-if="annotation.textEditor.value.visible"
            ref="textInputRef"
            v-model="annotation.textEditor.value.value"
            type="text"
            class="canvas-floating-text"
            placeholder="输入标注文字，回车确认"
            :style="{
              left: `${annotation.textEditor.value.cssX}px`,
              top: `${annotation.textEditor.value.cssY}px`,
              color: annotation.strokeColor.value,
            }"
            @keydown.enter.prevent="commitTextBox"
            @keydown.escape.prevent="annotation.textEditor.value.visible = false"
            @blur="commitTextBox"
          />
        </div>
      </div>

      <div class="shot-canvas-meta">
        <span>尺寸: <b>{{ capture.width }} × {{ capture.height }}</b> px</span>
        <span>起点: ({{ capture.x }}, {{ capture.y }})</span>
        <span>视图比例: <b>{{ scalePercent }}%</b></span>
        <button type="button" class="shot-link-btn" @click="fitMode = !fitMode; $nextTick(updateDisplayScale)">
          {{ fitMode ? '切换为 100% 原始尺寸' : '适应窗口宽度' }}
        </button>
      </div>
    </div>
  </div>
</template>
