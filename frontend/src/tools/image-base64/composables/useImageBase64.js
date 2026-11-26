// 图片与 Base64 编解码互转业务状态管理与文件读取 Composable
import { onUnmounted, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import {
  escapeHtmlAttr,
  formatBytes,
  inferMimeFromFileName,
  isSupportedImageFile,
  loadImageBase64Prefs,
  mimeToExtension,
  normalizeDataUrlMime,
  saveImageBase64Prefs,
} from '../utils/imageBase64Prefs.js'

export const EXAMPLE_BASE64 =
  'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAACAAAAAgCAYAAABzenr0AAAACXBIWXMAAAsTAAALEwEAmpwYAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAABMSURBVHgB7dKxDQAgDATAxP0n5Q1E0FGBGflI2p3b3B1f5x0A/lV2AAB/CgEAe0oBAHtKAQBsKQQA7CkFAOCfEgDAlkoAgE/1ACDXA851DxKylKvgAAAAAElFTkSuQmCC'

const LARGE_IMAGE_THRESHOLD_BYTES = 1024 * 1024

export function useImageBase64() {
  const { state: runner, run } = useToolRunner('image-base64')
  const { copy } = useClipboard()

  const prefs = loadImageBase64Prefs()
  const activeTab = ref(prefs.activeTab) // 'img2b64' | 'b642img'

  watch(activeTab, (val) => {
    saveImageBase64Prefs({ activeTab: val })
  })

  // Mode 1: Image to Base64
  const imgFile = ref(null)
  const imgPreview = ref('')
  const imgFileName = ref('')
  const imgFileSizeText = ref('')
  const imgFileSizeWarning = ref('')
  const imgError = ref('')
  const imgDimensions = ref('')
  const imgMimeType = ref('')
  const pureBase64 = ref('')
  const dataUrl = ref('')
  const htmlCode = ref('')
  const cssCode = ref('')

  // Mode 2: Base64 to Image
  const b64Input = ref('')
  const decodedPreview = ref('')
  const decodedInfo = ref(null)
  const decodeError = ref('')

  let fileSeq = 0
  let decodeSeq = 0
  let isMounted = true

  onUnmounted(() => {
    isMounted = false
    fileSeq++
    decodeSeq++
  })

  function processImageFile(file) {
    const seq = ++fileSeq
    imgError.value = ''
    imgFileSizeWarning.value = ''

    if (!isSupportedImageFile(file)) {
      const msg = '请选择有效的图片文件 (.png, .jpg, .gif, .webp, .svg, .ico 等)'
      imgError.value = msg
      runner.status = 'error'
      runner.statusText = msg
      return
    }

    const resolvedMime =
      (file.type && file.type.startsWith('image/') ? file.type : inferMimeFromFileName(file.name)) ||
      'image/png'

    imgFile.value = file
    imgFileName.value = file.name || `clipboard_${Date.now()}.${mimeToExtension(resolvedMime)}`
    imgMimeType.value = resolvedMime
    imgFileSizeText.value = formatBytes(file.size)
    imgDimensions.value = ''

    if (file.size > LARGE_IMAGE_THRESHOLD_BYTES) {
      imgFileSizeWarning.value = `当前图片体积较大 (${imgFileSizeText.value})，生成的 Base64 字符串较长，直接内联到 HTML/CSS 可能影响页面加载性能。`
    }

    const reader = new FileReader()
    reader.onload = (evt) => {
      if (!isMounted || seq !== fileSeq) return
      const rawDataUrl = normalizeDataUrlMime(evt.target.result, resolvedMime)
      dataUrl.value = rawDataUrl
      imgPreview.value = rawDataUrl

      const idx = rawDataUrl.indexOf(';base64,')
      pureBase64.value = idx !== -1 ? rawDataUrl.substring(idx + 8) : rawDataUrl

      const safeAlt = escapeHtmlAttr(imgFileName.value)
      htmlCode.value = `<img src="${rawDataUrl}" alt="${safeAlt}" />`
      cssCode.value = `background-image: url("${rawDataUrl}");`

      const tempImg = new Image()
      tempImg.onload = () => {
        if (!isMounted || seq !== fileSeq) return
        imgDimensions.value = `${tempImg.naturalWidth} × ${tempImg.naturalHeight} px`
      }
      tempImg.src = rawDataUrl

      runner.status = 'ok'
      runner.statusText = `图片已转换为 Base64 (大小: ${imgFileSizeText.value})`
    }
    reader.onerror = () => {
      if (!isMounted || seq !== fileSeq) return
      imgError.value = '读取本地图片文件失败，请重试'
      runner.status = 'error'
      runner.statusText = imgError.value
    }

    reader.readAsDataURL(file)
  }

  function clearImageToB64() {
    imgFile.value = null
    imgPreview.value = ''
    imgFileName.value = ''
    imgFileSizeText.value = ''
    imgFileSizeWarning.value = ''
    imgError.value = ''
    imgDimensions.value = ''
    imgMimeType.value = ''
    pureBase64.value = ''
    dataUrl.value = ''
    htmlCode.value = ''
    cssCode.value = ''
    runner.status = 'idle'
    runner.statusText = '就绪'
  }

  function handleFileDrop(e) {
    const files = e.dataTransfer ? e.dataTransfer.files : e.target?.files
    if (files && files[0]) {
      processImageFile(files[0])
    }
  }

  function handleFileSelect(e) {
    const inputEl = e.target
    if (inputEl.files && inputEl.files[0]) {
      processImageFile(inputEl.files[0])
    }
    inputEl.value = ''
  }

  function handlePaste(e) {
    const items = e.clipboardData?.items
    if (!items) return

    for (const item of items) {
      if (item.type.startsWith('image/') || item.kind === 'file') {
        const blob = item.getAsFile()
        if (blob) {
          e.preventDefault()
          const ext = mimeToExtension(blob.type || 'image/png')
          const namedFile =
            blob.name && blob.name !== 'image.png'
              ? blob
              : new File([blob], `clipboard_${Date.now()}.${ext}`, { type: blob.type || 'image/png' })
          processImageFile(namedFile)
          return
        }
      }
    }
  }

  async function parseB64ToImg() {
    const seq = ++decodeSeq
    decodeError.value = ''
    decodedPreview.value = ''
    decodedInfo.value = null

    const raw = b64Input.value.trim()
    if (!raw) {
      decodeError.value = '请输入 Base64 编码或 DataURL 字符串'
      runner.status = 'error'
      runner.statusText = decodeError.value
      return
    }

    const res = await run({
      action: 'parse-base64',
      base64: raw,
    })

    if (!isMounted || seq !== decodeSeq) return
    if (!res) {
      decodeError.value = runner.error || 'Base64 解析失败'
      return
    }

    if (res.isValid) {
      decodedInfo.value = { ...res }
      decodedPreview.value = res.dataUrl

      const tempImg = new Image()
      tempImg.onload = () => {
        if (!isMounted || seq !== decodeSeq) return
        if (decodedInfo.value) {
          decodedInfo.value.dimensions = `${tempImg.naturalWidth} × ${tempImg.naturalHeight} px`
        }
      }
      tempImg.onerror = () => {
        if (!isMounted || seq !== decodeSeq) return
        decodeError.value = '浏览器无法渲染该图片数据，请检查编码内容是否完整'
      }
      tempImg.src = res.dataUrl

      runner.status = 'ok'
      runner.statusText = `Base64 解析成功！图片大小: ${res.sizeText}`
    } else {
      decodeError.value = res.errText || 'Base64 解析失败'
      runner.status = 'error'
      runner.statusText = decodeError.value
    }
  }

  function fillExampleB64() {
    b64Input.value = EXAMPLE_BASE64
    parseB64ToImg()
  }

  function clearDecoded() {
    b64Input.value = ''
    decodedPreview.value = ''
    decodedInfo.value = null
    decodeError.value = ''
    runner.status = 'idle'
    runner.statusText = '就绪'
  }

  function downloadDecodedImage() {
    if (!decodedPreview.value) return
    const link = document.createElement('a')
    link.href = decodedPreview.value
    const ext = mimeToExtension(decodedInfo.value?.mimeType || 'image/png')
    link.download = `decoded_image_${Date.now()}.${ext}`
    link.click()
  }

  async function handleCopy(text, label = '代码') {
    if (!text) return
    await copy(text, `已成功复制 ${label} 到剪贴板`)
  }

  return {
    runner,
    activeTab,
    imgFile,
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
  }
}
