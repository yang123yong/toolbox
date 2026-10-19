// 图片与 Base64 编解码互转业务状态管理与文件读取 Composable
import { ref } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

export const EXAMPLE_BASE64 = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAACAAAAAgCAYAAABzenr0AAAACXBIWXMAAAsTAAALEwEAmpwYAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAABMSURBVHgB7dKxDQAgDATAxP0n5Q1E0FGBGflI2p3b3B1f5x0A/lV2AAB/CgEAe0oBAHtKAQBsKQQA7CkFAOCfEgDAlkoAgE/1ACDXA851DxKylKvgAAAAAElFTkSuQmCC'

export function useImageBase64() {
  const { state: runner, run } = useToolRunner('image-base64')
  const { copy } = useClipboard()

  const activeTab = ref('img2b64') // 'img2b64' | 'b642img'

  // Mode 1: Image to Base64
  const imgFile = ref(null)
  const imgPreview = ref('')
  const imgFileName = ref('')
  const imgFileSizeText = ref('')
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

  function formatBytes(bytes) {
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(2)} KB`
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
  }

  function processImageFile(file) {
    if (!file.type.startsWith('image/')) {
      runner.statusLevel = 'error'
      runner.statusText = '请选择有效的图片文件 (.png, .jpg, .gif, .webp, .svg等)'
      return
    }

    imgFile.value = file
    imgFileName.value = file.name
    imgMimeType.value = file.type || 'image/png'
    imgFileSizeText.value = formatBytes(file.size)

    const reader = new FileReader()
    reader.onload = (evt) => {
      const rawDataUrl = evt.target.result
      dataUrl.value = rawDataUrl
      imgPreview.value = rawDataUrl

      const idx = rawDataUrl.indexOf(';base64,')
      if (idx !== -1) {
        pureBase64.value = rawDataUrl.substring(idx + 8)
      } else {
        pureBase64.value = rawDataUrl
      }

      htmlCode.value = `<img src="${rawDataUrl}" alt="${file.name}" />`
      cssCode.value = `background-image: url("${rawDataUrl}");`

      // 获取图片尺寸
      const tempImg = new Image()
      tempImg.onload = () => {
        imgDimensions.value = `${tempImg.naturalWidth} × ${tempImg.naturalHeight} px`
      }
      tempImg.src = rawDataUrl

      runner.statusLevel = 'ok'
      runner.statusText = `图片已转换为 Base64 (大小: ${imgFileSizeText.value})`
    }

    reader.readAsDataURL(file)
  }

  function handleFileDrop(e) {
    const files = e.dataTransfer ? e.dataTransfer.files : e.target.files
    if (files && files[0]) {
      processImageFile(files[0])
    }
  }

  function handleFileSelect(e) {
    if (e.target.files && e.target.files[0]) {
      processImageFile(e.target.files[0])
    }
  }

  async function parseB64ToImg() {
    decodeError.value = ''
    decodedPreview.value = ''
    decodedInfo.value = null

    if (!b64Input.value.trim()) {
      decodeError.value = '请输入 Base64 编码或 DataURL 字符串'
      return
    }

    runner.running = true
    runner.statusLevel = 'running'
    runner.statusText = '正在解析 Base64 并提取图片数据...'

    try {
      const res = await run({
        action: 'parse-base64',
        base64: b64Input.value.trim(),
      })

      if (res && res.isValid) {
        decodedInfo.value = res
        decodedPreview.value = res.dataUrl

        const tempImg = new Image()
        tempImg.onload = () => {
          if (decodedInfo.value) {
            decodedInfo.value.dimensions = `${tempImg.naturalWidth} × ${tempImg.naturalHeight} px`
          }
        }
        tempImg.src = res.dataUrl

        runner.running = false
        runner.statusLevel = 'ok'
        runner.statusText = `Base64 解析成功！图片大小: ${res.sizeText}`
      } else {
        decodeError.value = res?.errText || 'Base64 解析失败'
        runner.running = false
        runner.statusLevel = 'error'
        runner.statusText = decodeError.value
      }
    } catch (e) {
      decodeError.value = e?.message || String(e)
      runner.running = false
      runner.statusLevel = 'error'
      runner.statusText = `解析失败: ${decodeError.value}`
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
  }

  function downloadDecodedImage() {
    if (!decodedPreview.value) return
    const link = document.createElement('a')
    link.href = decodedPreview.value
    const ext = (decodedInfo.value?.mimeType || 'image/png').split('/')[1] || 'png'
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
    parseB64ToImg,
    fillExampleB64,
    clearDecoded,
    downloadDecodedImage,
    handleCopy,
  }
}
