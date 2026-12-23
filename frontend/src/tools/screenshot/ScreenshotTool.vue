<!-- ScreenshotTool.vue: 屏幕截图与标注主入口组件 -->
<script setup>
import { inject, onMounted, onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import SendToMenu from '@/components/SendToMenu.vue'
import ScreenshotToolbar from './components/ScreenshotToolbar.vue'
import AnnotationBar from './components/AnnotationBar.vue'
import ScreenshotCanvas from './components/ScreenshotCanvas.vue'
import CaptureHistoryStrip from './components/CaptureHistoryStrip.vue'
import { useScreenshot } from './composables/useScreenshot.js'
import { useAnnotationCanvas } from './composables/useAnnotationCanvas.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { sendToTool } from '@/composables/useToolLink.js'
import './styles/screenshot.css'

const props = defineProps({
  tool: { type: Object, required: true },
})

defineEmits(['back', 'open-doc'])

const canvasCompRef = ref(null)
const openTool = inject('openTool', null)

const {
  runner,
  hideWindow,
  delaySec,
  autoCopy,
  overlayEdit,
  exportFormat,
  displays,
  capturing,
  countdown,
  history,
  activeCaptureId,
  currentCapture,
  currentCaptureDataUrl,
  loadingCapture,
  runCapture,
  cancelPendingCapture,
  copyImage,
  saveImage,
  pinImage,
  sendToImageBase64,
  ocrLoading,
  ocrOpen,
  ocrText,
  ocrError,
  ocrMeta,
  recognizeOCR,
  recognizeOCRWithAI,
  copyOCRText,
  removeHistoryItem,
  clearHistory,
} = useScreenshot()

const annotation = useAnnotationCanvas()

// 截屏/OCR 进行中时保留实例，避免冷标签卸载中断当前操作
useTabDiscardGuard(props.tool?.id || 'screenshot', () => Boolean(capturing.value || ocrLoading.value))

function getCanvasEl() {
  return canvasCompRef.value?.getCanvasEl?.() || null
}

function getAnnotatedOutput(format = 'png') {
  canvasCompRef.value?.commitTextBox?.()
  const el = getCanvasEl()
  if (el && annotation.shapes.value.length > 0) {
    return annotation.exportAnnotatedDataUrl(el, format)
  }
  return currentCaptureDataUrl.value || ''
}

function handleCopyAnnotated() {
  const dataUrl = getAnnotatedOutput('png')
  if (dataUrl) copyImage(dataUrl)
}

function handleSaveAnnotated() {
  const dataUrl = getAnnotatedOutput(exportFormat.value)
  if (dataUrl) saveImage(dataUrl)
}

function handlePinAnnotated() {
  const dataUrl = getAnnotatedOutput('png')
  if (dataUrl) pinImage(dataUrl)
}

function handleSendToBase64() {
  const dataUrl = getAnnotatedOutput('png')
  if (dataUrl) sendToImageBase64(dataUrl)
}

function handleRecognizeOCR() {
  const dataUrl = currentCaptureDataUrl.value || getAnnotatedOutput('png')
  if (dataUrl) recognizeOCR(dataUrl)
}

function handleRecognizeOCRWithAI() {
  const dataUrl = currentCaptureDataUrl.value || getAnnotatedOutput('png')
  if (dataUrl) recognizeOCRWithAI(dataUrl)
}

const ocrSendTargets = [
  { id: 'text-diff', name: '文本对比', icon: 'text' },
  { id: 'quick-notepad', name: '随手记', icon: 'edit' },
]

function handleSendOCRTo(toolId) {
  const text = String(ocrText.value || '').trim()
  if (!text) return
  sendToTool(toolId, text, { label: '截图 OCR' })
  if (openTool) openTool(toolId)
}

function startRegionCapture(skipDelay = false) {
  runCapture('region', -1, {
    color: annotation.strokeColor.value,
    strokeWidth: annotation.strokeWidth.value,
    skipDelay: skipDelay === true,
  })
}

function handleHotkeyCaptureEvent() {
  window.__pendingScreenshotHotkeyAt = 0
  startRegionCapture(true)
}

let isUnmounted = false

onMounted(async () => {
  window.addEventListener('toolbox:screenshot-hotkey', handleHotkeyCaptureEvent)
  const pendingAt = Number(window.__pendingScreenshotHotkeyAt || 0)
  if (pendingAt > 0 && Date.now() - pendingAt < 3000) {
    window.__pendingScreenshotHotkeyAt = 0
    startRegionCapture(true)
  }
  try {
    const status = await window.go?.main?.App?.GetScreenshotHotkeyStatus?.()
    if (isUnmounted) return
    if (status && status.registered === false && status.error) {
      runner.statusText = `${status.error}（应用窗口聚焦时仍支持 Alt+Q）`
    }
  } catch {
    // 非 Wails 环境或忽略查询失败
  }
})

onUnmounted(() => {
  isUnmounted = true
  window.removeEventListener('toolbox:screenshot-hotkey', handleHotkeyCaptureEvent)
})

function handleColorChange(color) {
  annotation.strokeColor.value = color
  if (!annotation.textEditor.value.visible) {
    annotation.applyStyleToSelected({ color }, getCanvasEl())
  }
}

function handleWidthChange(width) {
  annotation.strokeWidth.value = width
  if (!annotation.textEditor.value.visible) {
    annotation.applyStyleToSelected({ width }, getCanvasEl())
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <div class="screenshot-container">
      <ScreenshotToolbar
        v-model:hideWindow="hideWindow"
        v-model:delaySec="delaySec"
        v-model:autoCopy="autoCopy"
        v-model:overlayEdit="overlayEdit"
        :capturing="capturing"
        :countdown="countdown"
        :displays="displays"
        :has-capture="history.length > 0"
        @capture-region="startRegionCapture"
        @capture-scroll="runCapture('scroll', -1)"
        @capture-fullscreen="runCapture('fullscreen', $event)"
        @cancel-capture="cancelPendingCapture"
        @clear-history="clearHistory"
      />

      <AnnotationBar
        v-model:activeTool="annotation.activeTool.value"
        :stroke-color="annotation.strokeColor.value"
        :stroke-width="annotation.strokeWidth.value"
        v-model:exportFormat="exportFormat"
        :can-undo="annotation.canUndo.value"
        :can-redo="annotation.canRedo.value"
        :has-selection="annotation.hasSelection.value"
        :has-annotations="annotation.shapes.value.length > 0"
        :has-capture="Boolean(currentCapture)"
        :ocr-loading="ocrLoading"
        @update:strokeColor="handleColorChange"
        @update:strokeWidth="handleWidthChange"
        @undo="annotation.undo(getCanvasEl())"
        @redo="annotation.redo(getCanvasEl())"
        @delete-selected="annotation.deleteSelectedShape(getCanvasEl())"
        @clear-annotations="annotation.clearAnnotations(getCanvasEl())"
        @copy-image="handleCopyAnnotated"
        @save-image="handleSaveAnnotated"
        @pin-image="handlePinAnnotated"
        @send-base64="handleSendToBase64"
        @recognize-ocr="handleRecognizeOCR"
      />

      <div class="shot-workspace-body">
        <ScreenshotCanvas
          ref="canvasCompRef"
          :capture="currentCapture"
          :data-url="currentCaptureDataUrl"
          :loading="loadingCapture"
          :capturing="capturing"
          :countdown="countdown"
          :annotation="annotation"
          @capture-region="startRegionCapture"
          @capture-scroll="runCapture('scroll', -1)"
          @capture-fullscreen="runCapture('fullscreen', $event)"
        />

        <!-- 本地离线 OCR 识别结果侧边面板 -->
        <aside v-if="ocrOpen" class="shot-ocr-panel">
          <div class="shot-ocr-header">
            <div class="shot-ocr-title-wrap">
              <span class="shot-ocr-title">文字识别结果 (OCR)</span>
              <span v-if="ocrMeta.engine" class="shot-ocr-badge">
                {{ ocrMeta.engine }}<template v-if="ocrMeta.lineCount"> · {{ ocrMeta.lineCount }} 行</template><template v-if="ocrMeta.durationMs"> · {{ ocrMeta.durationMs }}ms</template>
              </span>
            </div>
            <button
              type="button"
              class="shot-ocr-close"
              title="关闭识别面板"
              @click="ocrOpen = false"
            >
              <IconBase name="close" :size="13" />
            </button>
          </div>

          <div v-if="ocrLoading" class="shot-ocr-loading">正在调用系统离线引擎识别中...</div>
          <div v-else-if="ocrError" class="shot-ocr-error">{{ ocrError }}</div>
          <textarea
            v-else
            v-model="ocrText"
            class="shot-ocr-textarea custom-scroll"
            placeholder="未识别到文字或可在此手动编辑识别内容..."
            spellcheck="false"
          />

          <div class="shot-ocr-footer">
            <button
              type="button"
              class="shot-btn primary"
              :disabled="ocrLoading || !ocrText.trim()"
              @click="copyOCRText()"
            >
              <IconBase name="copy" :size="13" />
              <span>复制文本</span>
            </button>
            <SendToMenu
              :items="ocrSendTargets"
              :disabled="ocrLoading || !ocrText.trim()"
              label="发送到"
              title="把识别结果发送到文本对比或随手记"
              @select="handleSendOCRTo"
            />
            <button
              type="button"
              class="shot-btn"
              :disabled="ocrLoading || !currentCapture"
              @click="handleRecognizeOCR"
            >
              <span>重新识别</span>
            </button>
            <button
              type="button"
              class="shot-btn"
              :disabled="ocrLoading || !currentCapture"
              title="若本地离线 OCR 对极小字/复杂表格存在误差，可改用已配置的 AI 大模型高精度识字"
              @click="handleRecognizeOCRWithAI"
            >
              <span>AI高精度</span>
            </button>
          </div>
        </aside>
      </div>

      <CaptureHistoryStrip
        :history="history"
        :active-id="activeCaptureId"
        @select="activeCaptureId = $event"
        @remove="removeHistoryItem"
      />
    </div>
  </ToolLayout>
</template>
