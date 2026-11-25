<!-- 图片放大查看灯箱弹窗组件：支持自适应、缩放倍率调节、ESC 关闭与下载 -->
<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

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

const scale = ref(1)
const fitMode = ref(true) // true: 适应窗口; false: 按 scale 百分比显示

watch(
  () => props.visible,
  (val) => {
    if (val) {
      fitMode.value = true
      scale.value = 1
    }
  }
)

function zoomIn() {
  fitMode.value = false
  scale.value = Math.min(4, +(scale.value + 0.25).toFixed(2))
}

function zoomOut() {
  fitMode.value = false
  scale.value = Math.max(0.25, +(scale.value - 0.25).toFixed(2))
}

function setOriginalSize() {
  fitMode.value = false
  scale.value = 1
}

function setFitWindow() {
  fitMode.value = true
  scale.value = 1
}

function handleWheel(e) {
  if (!props.visible) return
  e.preventDefault()
  if (e.deltaY < 0) zoomIn()
  else zoomOut()
}

function handleKeydown(e) {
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

        <div class="img-lightbox-stage" @wheel="handleWheel" @click.self="emit('close')">
          <img
            :src="src"
            :alt="title"
            class="img-lightbox-img"
            :class="{ 'is-fit': fitMode }"
            :style="fitMode ? undefined : { transform: `scale(${scale})` }"
          />
        </div>
      </div>
    </div>
  </Teleport>
</template>
