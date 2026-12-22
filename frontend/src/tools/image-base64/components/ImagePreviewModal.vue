<!-- 图片放大查看灯箱弹窗组件：支持自适应、基于实际尺寸的居中缩放、ESC 关闭与下载 -->
<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToolActive } from '@/composables/useToolActive.js'

const props = defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  src: {
    type: String,
    default: '',
  },
  title: {
    type: String,
    default: '图片预览',
  },
  subtitle: {
    type: String,
    default: '',
  },
  showDownload: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['close', 'download'])

const stageRef = ref(null)
const imgRef = ref(null)
const scale = ref(1)
const fitMode = ref(true) // true: 自适应窗口; false: 按 scale 倍率精确渲染宽高
const naturalSize = ref({ width: 0, height: 0 })

watch(
  () => [props.visible, props.src],
  ([vis]) => {
    if (vis) {
      fitMode.value = true
      scale.value = 1
      naturalSize.value = { width: 0, height: 0 }
    }
  }
)

const imgStyle = computed(() => {
  if (fitMode.value || !naturalSize.value.width || !naturalSize.value.height) {
    return undefined
  }
  return {
    width: `${Math.max(1, Math.round(naturalSize.value.width * scale.value))}px`,
    height: `${Math.max(1, Math.round(naturalSize.value.height * scale.value))}px`,
  }
})

function onImageLoad(e) {
  const el = e.target
  const w = el.naturalWidth || el.clientWidth || 0
  const h = el.naturalHeight || el.clientHeight || 0
  if (w > 0 && h > 0) {
    naturalSize.value = { width: w, height: h }
  }
}

function getCurrentEffectiveScale() {
  if (!fitMode.value) return scale.value
  const img = imgRef.value
  if (img && naturalSize.value.width > 0 && img.clientWidth > 0) {
    return img.clientWidth / naturalSize.value.width
  }
  return 1
}

async function centerStageScroll() {
  await nextTick()
  const stage = stageRef.value
  if (!stage) return
  stage.scrollLeft = Math.max(0, (stage.scrollWidth - stage.clientWidth) / 2)
  stage.scrollTop = Math.max(0, (stage.scrollHeight - stage.clientHeight) / 2)
}

function applyScale(nextScale) {
  fitMode.value = false
  scale.value = Math.min(8, Math.max(0.1, +nextScale.toFixed(2)))
  centerStageScroll()
}

function zoomIn() {
  const base = getCurrentEffectiveScale()
  const step = base >= 1 ? 0.25 : 0.15
  applyScale(base + step)
}

function zoomOut() {
  const base = getCurrentEffectiveScale()
  const step = base > 1 ? 0.25 : 0.15
  applyScale(base - step)
}

function setOriginalSize() {
  applyScale(1)
}

function setFitWindow() {
  fitMode.value = true
  scale.value = 1
  nextTick(() => {
    if (stageRef.value) {
      stageRef.value.scrollLeft = 0
      stageRef.value.scrollTop = 0
    }
  })
}

function handleWheel(e) {
  if (!props.visible) return
  e.preventDefault()
  if (e.deltaY < 0) zoomIn()
  else zoomOut()
}

const isToolActive = useToolActive('image-base64')

function handleKeydown(e) {
  if (!isToolActive.value) return
  if (!props.visible) return
  if (e.key === 'Escape') {
    emit('close')
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible && src"
      class="img-lightbox-backdrop"
      @click.self="emit('close')"
    >
      <div class="img-lightbox-dialog" role="dialog" aria-modal="true" :aria-label="title">
        <div class="img-lightbox-header">
          <div class="img-lightbox-title">
            <IconBase name="image" :size="15" />
            <span>{{ title }}</span>
            <span v-if="subtitle" class="img-lightbox-sub">{{ subtitle }}</span>
          </div>

          <div class="img-lightbox-actions">
            <div class="zoom-group">
              <button class="lightbox-btn" type="button" title="缩小" @click="zoomOut">－</button>
              <button
                class="lightbox-btn zoom-label"
                :class="{ active: !fitMode && scale === 1 }"
                type="button"
                title="原始大小 (100%)"
                @click="setOriginalSize"
              >
                {{ fitMode ? '适应' : `${Math.round(scale * 100)}%` }}
              </button>
              <button class="lightbox-btn" type="button" title="放大" @click="zoomIn">＋</button>
              <button
                class="lightbox-btn"
                :class="{ active: fitMode }"
                type="button"
                title="自适应窗口"
                @click="setFitWindow"
              >
                自适应
              </button>
            </div>

            <button
              v-if="showDownload"
              class="btn-download lightbox-download"
              type="button"
              @click="emit('download')"
            >
              <IconBase name="download" :size="13" />
              <span>下载图片</span>
            </button>

            <button
              class="lightbox-btn lightbox-close"
              type="button"
              title="关闭 (Esc)"
              @click="emit('close')"
            >
              <IconBase name="close" :size="15" />
            </button>
          </div>
        </div>

        <div
          ref="stageRef"
          class="img-lightbox-stage"
          @wheel="handleWheel"
          @click.self="emit('close')"
        >
          <img
            ref="imgRef"
            :src="src"
            :alt="title"
            class="img-lightbox-img"
            :class="{ 'is-fit': fitMode }"
            :style="imgStyle"
            @load="onImageLoad"
          />
        </div>
      </div>
    </div>
  </Teleport>
</template>
