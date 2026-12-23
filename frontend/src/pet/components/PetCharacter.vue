<script setup>
/**
 * PetCharacter.vue - 悠悠 桌宠角色渲染与高可靠鼠标交互层
 * 依据手册第三、五、六、八章规范：
 * - 纯透明画布展现，无任何浏览器默认 title 提示框
 * - 512×640 统一宽高比与足底基线锁定 (Y=634)
 * - 毫秒级位移/时长计算，完美分流：单击(戳戳)、双击(开工具箱)、右键(开菜单)、长按拖拽(移动窗口)
 */
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { ANIMATION_STATES, MOOD_STATES, CANVAS_SPEC } from '../config/petConfig.js'

const props = defineProps({
  frameSrc: {
    type: String,
    required: true,
  },
  animationState: {
    type: String,
    default: ANIMATION_STATES.IDLE,
  },
  mood: {
    type: String,
    default: MOOD_STATES.NORMAL,
  },
  scaleRatio: {
    type: Number,
    default: 1.0,
  },
})

const emit = defineEmits(['poke', 'dblclick', 'contextmenu', 'dragend'])

const actionCssClass = computed(() => {
  // New frame sequences already contain their own body motion.
  if (props.animationState === ANIMATION_STATES.HAPPY) return 'pet-anim-happy'
  return ''
})

const moodCssClass = computed(() => {
  if (props.mood === MOOD_STATES.HAPPY) return 'is-happy'
  if (props.mood === MOOD_STATES.ALERT) return 'is-alert'
  if (props.mood === MOOD_STATES.WORKING) return 'is-working'
  if (props.mood === MOOD_STATES.SLEEPY) return 'is-sleeping'
  return 'is-normal'
})

// Canvas 渲染与显存物理级主动清空 (彻底消除旧帧残影)
const canvasRef = ref(null)
const CANVAS_WIDTH = CANVAS_SPEC?.width || 256
const CANVAS_HEIGHT = CANVAS_SPEC?.height || 256
let ctx = null
const imageCache = new Map()

function renderFrame(src) {
  if (!src || !canvasRef.value) return
  if (!ctx) ctx = canvasRef.value.getContext('2d', { alpha: true })
  if (!ctx) return

  let cached = imageCache.get(src)
  if (!cached) {
    const img = new Image()
    img.onload = () => {
      imageCache.set(src, img)
      if (props.frameSrc === src) {
        ctx.clearRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT)
        ctx.drawImage(img, 0, 0, CANVAS_WIDTH, CANVAS_HEIGHT)
      }
    }
    img.src = src
    return
  }

  // 关键：在绘制新一帧前，显式把整张 256×256 物理显存全部清零为完全透明！
  ctx.clearRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT)
  ctx.drawImage(cached, 0, 0, CANVAS_WIDTH, CANVAS_HEIGHT)
}

watch(() => props.frameSrc, (newSrc) => {
  renderFrame(newSrc)
})

onMounted(() => {
  renderFrame(props.frameSrc)
})

// 鼠标交互与平滑无边框拖拽识别
const isWindows = typeof navigator !== 'undefined' && navigator.userAgent.includes('Windows')
let startX = 0
let startY = 0
let lastX = 0
let lastY = 0
let startTime = 0
let isDragging = false
let clickCount = 0
let clickTimer = null

function onWindowMouseMove(e) {
  const totalDist = Math.hypot(e.screenX - startX, e.screenY - startY)
  if (totalDist > 3) {
    isDragging = true
    if (!isWindows) {
      // Linux/macOS: 使用原生 Wails/GTK gtk_window_begin_move_drag 拖拽
      if (window?.WailsInvoke) {
        window.WailsInvoke('drag')
      }
      return
    }
    const dx = e.screenX - lastX
    const dy = e.screenY - lastY
    lastX = e.screenX
    lastY = e.screenY
    if (dx !== 0 || dy !== 0) {
      if (window?.go?.main?.App?.MovePetDelta) {
        window.go.main.App.MovePetDelta(dx, dy)
      }
    }
  }
}

function onWindowMouseUp(e) {
  window.removeEventListener('mousemove', onWindowMouseMove)
  window.removeEventListener('mouseup', onWindowMouseUp)

  const dist = Math.hypot(e.screenX - startX, e.screenY - startY)
  const duration = Date.now() - startTime

  // 1. 若发生过拖拽，不触发任何点击交互
  if (isDragging || dist >= 6) {
    isDragging = false
    emit('dragend')
    return
  }

  // 2. 左键且非拖拽移动 (位移小于 6px，耗时小于 320ms)
  if (e.button === 0 && duration < 320) {
    clickCount++
    if (clickCount === 1) {
      clickTimer = setTimeout(() => {
        clickCount = 0
        emit('poke')
      }, 240)
    } else if (clickCount >= 2) {
      if (clickTimer) {
        clearTimeout(clickTimer)
        clickTimer = null
      }
      clickCount = 0
      emit('dblclick')
    }
  }
}

function handleMouseDown(e) {
  // 右键由 contextmenu 事件处理，此处仅捕获左键拖拽与点击
  if (e.button !== 0) return

  startX = e.screenX
  startY = e.screenY
  lastX = e.screenX
  lastY = e.screenY
  startTime = Date.now()
  isDragging = false

  window.addEventListener('mousemove', onWindowMouseMove)
  window.addEventListener('mouseup', onWindowMouseUp)
}

function handleContextMenu(e) {
  e.preventDefault()
  e.stopPropagation()
  emit('contextmenu', e)
}

onUnmounted(() => {
  window.removeEventListener('mousemove', onWindowMouseMove)
  window.removeEventListener('mouseup', onWindowMouseUp)
  if (clickTimer) {
    clearTimeout(clickTimer)
    clickTimer = null
  }
})
</script>

<template>
  <div
    class="pet-stage"
    :style="[
      { transform: `scale(${scaleRatio})` },
      !isWindows ? { '--wails-draggable': 'drag' } : { '--wails-draggable': 'no-drag' }
    ]"
    @mousedown="handleMouseDown"
    @contextmenu.prevent.stop="handleContextMenu"
  >
    <div
      class="pet-character-wrapper"
      :class="[actionCssClass, moodCssClass]"
    >
      <!-- 显式双缓冲主动擦除 Canvas 渲染层，足底严格对齐 -->
      <canvas
        ref="canvasRef"
        :width="CANVAS_WIDTH"
        :height="CANVAS_HEIGHT"
        class="pet-character-canvas"
      ></canvas>
    </div>
  </div>
</template>
