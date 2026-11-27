<!-- ScreenshotTool.vue: 屏幕截图与标注主入口组件 -->
<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import ScreenshotToolbar from './components/ScreenshotToolbar.vue'
import AnnotationBar from './components/AnnotationBar.vue'
import ScreenshotCanvas from './components/ScreenshotCanvas.vue'
import CaptureHistoryStrip from './components/CaptureHistoryStrip.vue'
import { useScreenshot } from './composables/useScreenshot.js'
import { useAnnotationCanvas } from './composables/useAnnotationCanvas.js'
import './styles/screenshot.css'

defineProps({
  tool: { type: Object, required: true },
})

defineEmits(['back', 'open-doc'])

const canvasCompRef = ref(null)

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
  runCapture,
  cancelPendingCapture,
  copyImage,
  saveImage,
  pinImage,
  sendToImageBase64,
  removeHistoryItem,
  clearHistory,
} = useScreenshot()

const annotation = useAnnotationCanvas()

function getCanvasEl() {
  return canvasCompRef.value?.getCanvasEl?.() || null
}

function getAnnotatedOutput(format = 'png') {
  canvasCompRef.value?.commitTextBox?.()
  const el = getCanvasEl()
  if (el && annotation.shapes.value.length > 0) {
    return annotation.exportAnnotatedDataUrl(el, format)
  }
  return currentCapture.value?.dataUrl || ''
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

onMounted(async () => {
  window.addEventListener('toolbox:screenshot-hotkey', handleHotkeyCaptureEvent)
  const pendingAt = Number(window.__pendingScreenshotHotkeyAt || 0)
  if (pendingAt > 0 && Date.now() - pendingAt < 3000) {
    window.__pendingScreenshotHotkeyAt = 0
    startRegionCapture(true)
  }
  try {
    const status = await window.go?.main?.App?.GetScreenshotHotkeyStatus?.()
    if (status && status.registered === false && status.error) {
      runner.statusText = `${status.error}（应用窗口聚焦时仍支持 Alt+Q）`
    }
  } catch {
    // 非 Wails 环境或忽略查询失败
  }
})

onUnmounted(() => {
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
      />

      <ScreenshotCanvas
        ref="canvasCompRef"
        :capture="currentCapture"
        :capturing="capturing"
        :countdown="countdown"
        :annotation="annotation"
        @capture-region="startRegionCapture"
        @capture-scroll="runCapture('scroll', -1)"
        @capture-fullscreen="runCapture('fullscreen', $event)"
      />

      <CaptureHistoryStrip
        :history="history"
        :active-id="activeCaptureId"
        @select="activeCaptureId = $event"
        @remove="removeHistoryItem"
      />
    </div>
  </ToolLayout>
</template>
