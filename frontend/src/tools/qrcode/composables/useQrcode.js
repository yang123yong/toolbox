// useQrcode.js: 二维码生成与图片解析状态管理（纯前端离线执行）
import { onUnmounted, reactive, ref } from 'vue'
import QRCode from 'qrcode'
import jsQR from 'jsqr'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import {
  buildQrFileName,
  buildQrRenderOptions,
  isSupportedImageFile,
  QR_MAX_IMAGE_EDGE,
  QR_MAX_IMAGE_SIZE,
} from '../utils/qrHelpers.js'

export function useQrcode() {
  const { state: runner } = useToolRunner('qrcode')
  const { copy } = useClipboard()
  const activeTab = ref('generate')

  const gen = reactive({
    text: '',
    size: 320,
    margin: 2,
    ecc: 'M',
    dark: '#000000',
    light: '#ffffff',
    dataUrl: '',
    error: '',
    generating: false,
  })

  const dec = reactive({
    fileName: '',
    previewUrl: '',
    result: '',
    error: '',
    decoding: false,
  })

  function setRunner(status, text) {
    runner.status = status
    runner.statusText = text
    runner.error = status === 'error' ? text : ''
  }

  async function generate() {
    gen.error = ''
    if (!gen.text.trim()) {
      gen.error = '请输入需要生成二维码的内容'
      setRunner('error', gen.error)
      return
    }
    gen.generating = true
    try {
      const options = buildQrRenderOptions({
        size: gen.size,
        margin: gen.margin,
        errorCorrectionLevel: gen.ecc,
        dark: gen.dark,
        light: gen.light,
      })
      gen.dataUrl = await QRCode.toDataURL(gen.text, options)
      setRunner('ok', `已生成二维码（${options.width}×${options.width}，纠错 ${options.errorCorrectionLevel}）`)
    } catch (err) {
      gen.dataUrl = ''
      gen.error = `生成失败: ${err?.message || err}`
      setRunner('error', gen.error)
    } finally {
      gen.generating = false
    }
  }

  function clearGenerate() {
    gen.text = ''
    gen.dataUrl = ''
    gen.error = ''
    setRunner('idle', '就绪')
  }

  function revokePreview() {
    if (dec.previewUrl && dec.previewUrl.startsWith('blob:')) {
      URL.revokeObjectURL(dec.previewUrl)
    }
    dec.previewUrl = ''
  }

  function loadImageFromUrl(url) {
    return new Promise((resolve, reject) => {
      const img = new Image()
      img.onload = () => resolve(img)
      img.onerror = () => reject(new Error('图片加载失败'))
      img.src = url
    })
  }

  async function decodeFile(file) {
    if (!file) return
    dec.error = ''
    dec.result = ''
    if (!isSupportedImageFile(file)) {
      dec.error = '请选择图片文件（PNG / JPG / WEBP / BMP / GIF 等）'
      setRunner('error', dec.error)
      return
    }
    if (file.size > QR_MAX_IMAGE_SIZE) {
      dec.error = `图片超过 10 MB（${(file.size / 1024 / 1024).toFixed(1)} MB），请压缩后再试`
      setRunner('error', dec.error)
      return
    }

    revokePreview()
    dec.previewUrl = URL.createObjectURL(file)
    dec.fileName = file.name || `clipboard-${Date.now()}.png`
    dec.decoding = true
    try {
      const img = await loadImageFromUrl(dec.previewUrl)
      const naturalWidth = img.naturalWidth || img.width
      const naturalHeight = img.naturalHeight || img.height
      if (!naturalWidth || !naturalHeight) {
        throw new Error('图片尺寸无效')
      }
      // 超大图片先等比缩小再识别，避免解码耗时过长
      const scale = Math.min(1, QR_MAX_IMAGE_EDGE / Math.max(naturalWidth, naturalHeight))
      const width = Math.max(1, Math.round(naturalWidth * scale))
      const height = Math.max(1, Math.round(naturalHeight * scale))

      const canvas = document.createElement('canvas')
      canvas.width = width
      canvas.height = height
      const ctx = canvas.getContext('2d', { willReadFrequently: true })
      if (!ctx) throw new Error('无法创建画布上下文')
      ctx.drawImage(img, 0, 0, width, height)
      const imageData = ctx.getImageData(0, 0, width, height)
      const code = jsQR(imageData.data, imageData.width, imageData.height)
      if (code && code.data) {
        dec.result = code.data
        setRunner('ok', `识别成功（${width}×${height}）`)
      } else {
        dec.error = '未识别到二维码，请确保二维码清晰完整且占画面主体'
        setRunner('error', dec.error)
      }
    } catch (err) {
      dec.error = `图片解析失败: ${err?.message || err}`
      setRunner('error', dec.error)
    } finally {
      dec.decoding = false
    }
  }

  function clearDecoded() {
    revokePreview()
    dec.fileName = ''
    dec.result = ''
    dec.error = ''
    setRunner('idle', '就绪')
  }

  async function copyText(text, tip = '已复制到剪贴板') {
    if (!text) return
    await copy(String(text), tip)
  }

  function downloadQr() {
    if (!gen.dataUrl) return
    const link = document.createElement('a')
    link.href = gen.dataUrl
    link.download = buildQrFileName()
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }

  onUnmounted(() => {
    revokePreview()
  })

  return {
    runner,
    activeTab,
    gen,
    dec,
    generate,
    clearGenerate,
    decodeFile,
    clearDecoded,
    copyText,
    downloadQr,
  }
}
