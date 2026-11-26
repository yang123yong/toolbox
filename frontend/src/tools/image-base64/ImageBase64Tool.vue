<!-- 图片与 Base64 编解码互转主视图容器组件 -->
<script setup>
import { onMounted, onUnmounted } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useImageBase64 } from './composables/useImageBase64.js'
import { getAndClearPendingImageBase64 } from './composables/imageBase64Bridge.js'
import ImageBase64Toolbar from './components/ImageBase64Toolbar.vue'
import ImageToB64Card from './components/ImageToB64Card.vue'
import B64ToImageCard from './components/B64ToImageCard.vue'
import './styles/image-base64.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const {
  runner,
  activeTab,
  imgPreview,
  imgFileName,
  imgFileSizeText,
  imgFileSizeWarning,
  imgError,
  imgDimensions,
  imgMimeType,
  pureBase64,
  dataUrl,
  htmlCode,
  cssCode,
  b64Input,
  decodedPreview,
  decodedInfo,
  decodeError,
  handleFileDrop,
  handleFileSelect,
  handlePaste,
  clearImageToB64,
  parseB64ToImg,
  fillExampleB64,
  clearDecoded,
  downloadDecodedImage,
  handleCopy,
} = useImageBase64()

function loadIncomingDataUrl(dataUrl) {
  if (!dataUrl) return
  activeTab.value = 'b642img'
  b64Input.value = dataUrl
  parseB64ToImg()
}

function handleExternalImageLoad(e) {
  if (e?.detail?.dataUrl) {
    loadIncomingDataUrl(e.detail.dataUrl)
  }
}

onMounted(() => {
  const pending = getAndClearPendingImageBase64()
  if (pending) {
    loadIncomingDataUrl(pending)
  }
  window.addEventListener('toolbox:image-base64-load', handleExternalImageLoad)
})

onUnmounted(() => {
  window.removeEventListener('toolbox:image-base64-load', handleExternalImageLoad)
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <template #toolbar>
      <ImageBase64Toolbar v-model:active-tab="activeTab" />
    </template>

    <div class="img-container">
      <ImageToB64Card
        v-if="activeTab === 'img2b64'"
        :img-file-name="imgFileName"
        :img-file-size-text="imgFileSizeText"
        :img-file-size-warning="imgFileSizeWarning"
        :img-error="imgError"
        :img-dimensions="imgDimensions"
        :img-mime-type="imgMimeType"
        :img-preview="imgPreview"
        :data-url="dataUrl"
        :pure-base64="pureBase64"
        :html-code="htmlCode"
        :css-code="cssCode"
        @file-drop="handleFileDrop"
        @file-select="handleFileSelect"
        @paste="handlePaste"
        @clear="clearImageToB64"
        @copy="handleCopy"
      />

      <B64ToImageCard
        v-else-if="activeTab === 'b642img'"
        v-model:b64-input="b64Input"
        :runner="runner"
        :decode-error="decodeError"
        :decoded-preview="decodedPreview"
        :decoded-info="decodedInfo"
        @parse="parseB64ToImg"
        @fill-example="fillExampleB64"
        @clear="clearDecoded"
        @download="downloadDecodedImage"
        @copy="handleCopy"
      />
    </div>
  </ToolLayout>
</template>
