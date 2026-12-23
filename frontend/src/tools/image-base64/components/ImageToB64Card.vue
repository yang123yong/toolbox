<!-- 图片转 Base64 视图与转换结果面板组件 -->
<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToolActive } from '@/composables/useToolActive.js'
import ImagePreviewModal from './ImagePreviewModal.vue'

const props = defineProps({
  imgFileName: {
    type: String,
    default: '',
  },
  imgFileSizeText: {
    type: String,
    default: '',
  },
  imgFileSizeWarning: {
    type: String,
    default: '',
  },
  imgError: {
    type: String,
    default: '',
  },
  imgDimensions: {
    type: String,
    default: '',
  },
  imgMimeType: {
    type: String,
    default: '',
  },
  imgPreview: {
    type: String,
    default: '',
  },
  dataUrl: {
    type: String,
    default: '',
  },
  pureBase64: {
    type: String,
    default: '',
  },
  htmlCode: {
    type: String,
    default: '',
  },
  cssCode: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['file-drop', 'file-select', 'paste', 'clear', 'copy'])
const isToolActive = useToolActive('image-base64')

const fileInput = ref(null)
const dragDepth = ref(0)
const isDragOver = ref(false)
const showLightbox = ref(false)

const lightboxSubtitle = computed(() =>
  [props.imgMimeType, props.imgDimensions, props.imgFileSizeText].filter(Boolean).join(' · ')
)

function triggerFileInput() {
  if (fileInput.value) {
    fileInput.value.click()
  }
}

function onDragEnter() {
  dragDepth.value += 1
  isDragOver.value = true
}

function onDragLeave() {
  dragDepth.value = Math.max(0, dragDepth.value - 1)
  if (dragDepth.value === 0) {
    isDragOver.value = false
  }
}

function onDrop(e) {
  dragDepth.value = 0
  isDragOver.value = false
  emit('file-drop', e)
}

function onWindowPaste(e) {
  // 后台保活标签不响应粘贴，避免抢走当前激活工具的剪贴板图片
  if (!isToolActive.value) return
  emit('paste', e)
}

function handleClear() {
  if (fileInput.value) {
    fileInput.value.value = ''
  }
  emit('clear')
}

onMounted(() => {
  window.addEventListener('paste', onWindowPaste)
})

onUnmounted(() => {
  window.removeEventListener('paste', onWindowPaste)
})
</script>

<template>
  <div class="tab-pane">
    <!-- 文件拖拽/选择/粘贴区域 -->
    <div
      class="drop-zone"
      :class="{ 'drag-over': isDragOver }"
      @dragenter.prevent="onDragEnter"
      @dragover.prevent
      @dragleave.prevent="onDragLeave"
      @drop.prevent="onDrop"
      @click="triggerFileInput"
    >
      <input
        ref="fileInput"
        type="file"
        accept="image/*,.ico,.avif,.webp,.svg"
        class="file-input-hidden"
        @change="emit('file-select', $event)"
      />
      <div class="drop-icon">
        <IconBase name="folder-open" :size="36" />
      </div>
      <div class="drop-text">点击选择本地图片、拖拽至此处，或 Ctrl+V 粘贴剪贴板图片</div>
      <div class="drop-sub">支持 PNG, JPG, JPEG, GIF, WEBP, SVG, ICO, AVIF 等常见图片格式</div>
    </div>

    <div v-if="imgError" class="error-tip">
      <IconBase name="alert-circle" :size="14" />
      <span>{{ imgError }}</span>
    </div>

    <!-- 图片转换结果面板 -->
    <div v-if="dataUrl" class="card-box">
      <div class="card-head">
        <div class="card-title">
          <span class="card-icon">
            <IconBase name="image" :size="15" />
          </span>
          <span>图片文件信息与预览</span>
        </div>
        <div class="head-right">
          <div class="file-tags">
            <span class="tag-badge">{{ imgFileName }}</span>
            <span class="tag-badge">{{ imgFileSizeText }}</span>
            <span v-if="imgDimensions" class="tag-badge">{{ imgDimensions }}</span>
            <span class="tag-badge mime">{{ imgMimeType }}</span>
          </div>
          <button class="ghost small" type="button" title="清空当前图片结果" @click="handleClear">
            清空
          </button>
        </div>
      </div>

      <div v-if="imgFileSizeWarning" class="warning-banner">
        <IconBase name="alert" :size="14" />
        <span>{{ imgFileSizeWarning }}</span>
      </div>

      <div class="card-body row-layout">
        <!-- 预览视窗 -->
        <div class="preview-box preview-box-zoomable" @click="showLightbox = true">
          <img :src="imgPreview" alt="Preview" class="preview-img" />
          <button
            class="preview-zoom-btn"
            type="button"
            title="放大查看图片"
            @click.stop="showLightbox = true"
          >
            <IconBase name="search" :size="14" />
          </button>
        </div>

        <!-- 代码及 Base64 文本框 -->
        <div class="code-outputs">
          <div class="output-item">
            <div class="output-head">
              <span>Data URL (标准语法: data:image/...;base64,...)</span>
              <div class="output-btn-group">
                <button class="copy-btn" type="button" @click="emit('copy', dataUrl, 'Data URL')">
                  <IconBase name="copy" :size="12" />
                  <span>复制 DataURL</span>
                </button>
                <button
                  class="copy-btn copy-btn-pure"
                  type="button"
                  title="仅复制 Base64 编码本体 (不含 data:image/... 前缀)"
                  @click="emit('copy', pureBase64, '纯 Base64')"
                >
                  <IconBase name="copy" :size="12" />
                  <span>复制纯 Base64</span>
                </button>
              </div>
            </div>
            <textarea class="code-textarea" readonly :value="dataUrl" rows="3"></textarea>
          </div>

          <div class="output-item">
            <div class="output-head">
              <span>HTML &lt;img&gt; 标签代码</span>
              <button class="copy-btn" type="button" @click="emit('copy', htmlCode, 'HTML 代码')">
                <IconBase name="copy" :size="12" />
                <span>复制 HTML</span>
              </button>
            </div>
            <input type="text" class="code-input font-mono" readonly :value="htmlCode" />
          </div>

          <div class="output-item">
            <div class="output-head">
              <span>CSS background-image 属性代码</span>
              <button class="copy-btn" type="button" @click="emit('copy', cssCode, 'CSS 代码')">
                <IconBase name="copy" :size="12" />
                <span>复制 CSS</span>
              </button>
            </div>
            <input type="text" class="code-input font-mono" readonly :value="cssCode" />
          </div>
        </div>
      </div>
    </div>

    <ImagePreviewModal
      :visible="showLightbox"
      :src="imgPreview"
      :title="imgFileName || '图片预览'"
      :subtitle="lightboxSubtitle"
      @close="showLightbox = false"
    />
  </div>
</template>
