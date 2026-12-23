// useScreenshot.js: 截屏调度、延迟倒计时、显示器枚举、系统剪贴板写图与历史记录管理
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useToast } from '@/composables/useToast.js'
import { loadScreenshotPrefs, saveScreenshotPrefs } from '../utils/screenshotPrefs.js'
import { setPendingImageBase64 } from '../../image-base64/composables/imageBase64Bridge.js'

const MAX_HISTORY = 12
const THUMB_MAX_EDGE = 240

function createThumbnail(dataUrl, width, height) {
  return new Promise((resolve) => {
    if (!dataUrl || typeof Image === 'undefined' || typeof document === 'undefined') {
      resolve('')
      return
    }
    try {
      const img = new Image()
      img.onload = () => {
        try {
          const nw = img.naturalWidth || Number(width) || 1
          const nh = img.naturalHeight || Number(height) || 1
          const scale = Math.min(1, THUMB_MAX_EDGE / Math.max(nw, nh))
          const tw = Math.max(1, Math.round(nw * scale))
          const th = Math.max(1, Math.round(nh * scale))
          const canvas = document.createElement('canvas')
          canvas.width = tw
          canvas.height = th
          const ctx = canvas.getContext('2d')
          if (!ctx) {
            resolve('')
            return
          }
          ctx.drawImage(img, 0, 0, tw, th)
          resolve(canvas.toDataURL('image/jpeg', 0.72))
        } catch {
          resolve('')
        }
      }
      img.onerror = () => resolve('')
      img.src = dataUrl
    } catch {
      resolve('')
    }
  })
}

export function useScreenshot() {
  const { state: runner, silentRun } = useToolRunner('screenshot')
  const { showToast } = useToast()
  const initial = loadScreenshotPrefs()

  const hideWindow = ref(initial.hideWindow)
  const delaySec = ref(initial.delaySec)
  const autoCopy = ref(initial.autoCopy)
  const autoConfirm = ref(initial.autoConfirm)
  const overlayEdit = ref(initial.overlayEdit)
  const exportFormat = ref(initial.format)

  const displays = ref([])
  const capturing = ref(false)
  const countdown = ref(0)
  const history = ref([])
  const activeCaptureId = ref('')
  const currentDataUrl = ref('')
  const currentDataId = ref('')
  const loadingCapture = ref(false)
  const ocrLoading = ref(false)
  const ocrOpen = ref(false)
  const ocrText = ref('')
  const ocrError = ref('')
  const ocrMeta = ref({ engine: '', durationMs: 0, lineCount: 0 })

  let countdownTimer = null
  let countdownCancel = null
  let isMounted = true
  let captureSeq = 0
  let dataLoadToken = 0

  watch([hideWindow, delaySec, autoCopy, autoConfirm, overlayEdit, exportFormat], () => {
    saveScreenshotPrefs({
      hideWindow: hideWindow.value,
      delaySec: delaySec.value,
      autoCopy: autoCopy.value,
      autoConfirm: autoConfirm.value,
      overlayEdit: overlayEdit.value,
      format: exportFormat.value,
    })
  })

  const currentCapture = computed(() => {
    return history.value.find((item) => item.id === activeCaptureId.value) || null
  })

  // 仅当前激活历史项保留全分辨率原图，其余项按需从后端缓存加载
  const currentCaptureDataUrl = computed(() => {
    if (!currentCapture.value) return ''
    return currentCapture.value.id === currentDataId.value ? currentDataUrl.value : ''
  })

  function releaseCaptureCache(cacheId) {
    if (!cacheId) return
    void silentRun({ action: 'release-capture', cacheId })
  }

  async function loadCaptureData(entry) {
    const token = ++dataLoadToken
    currentDataUrl.value = ''
    currentDataId.value = ''
    if (!entry) {
      loadingCapture.value = false
      return
    }
    if (entry.dataUrl) {
      currentDataUrl.value = entry.dataUrl
      currentDataId.value = entry.id
      loadingCapture.value = false
      return
    }
    if (!entry.cacheId) {
      loadingCapture.value = false
      return
    }
    loadingCapture.value = true
    try {
      const res = await silentRun({ action: 'load-capture', cacheId: entry.cacheId }, { throwOnError: true })
      if (!isMounted || token !== dataLoadToken) return
      if (!res?.dataUrl) throw new Error('截图缓存内容为空')
      currentDataUrl.value = res.dataUrl
      currentDataId.value = entry.id
    } catch (err) {
      if (!isMounted || token !== dataLoadToken) return
      showToast(`加载历史截图失败: ${err?.message || err}`, 'error')
    } finally {
      if (isMounted && token === dataLoadToken) {
        loadingCapture.value = false
      }
    }
  }

  watch(activeCaptureId, (id) => {
    if (!id) {
      dataLoadToken++
      currentDataUrl.value = ''
      currentDataId.value = ''
      loadingCapture.value = false
      return
    }
    const entry = history.value.find((item) => item.id === id) || null
    if (entry && entry.id === currentDataId.value && currentDataUrl.value) return
    loadCaptureData(entry)
  })

  function clearCountdown() {
    if (countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }
    countdown.value = 0
    const cancel = countdownCancel
    countdownCancel = null
    if (cancel) cancel()
  }

  async function waitDelayIfNeeded() {
    clearCountdown()
    const totalSec = Number(delaySec.value) || 0
    if (totalSec <= 0) return true

    countdown.value = totalSec
    return new Promise((resolve) => {
      const deadline = Date.now() + totalSec * 1000
      let settled = false
      const finish = (ok) => {
        if (settled) return
        settled = true
        if (countdownTimer) {
          clearInterval(countdownTimer)
          countdownTimer = null
        }
        countdownCancel = null
        countdown.value = 0
        resolve(ok)
      }
      // 取消延迟或组件卸载时立刻结束挂起的 Promise，避免 runCapture 永久悬挂
      countdownCancel = () => finish(false)
      countdownTimer = setInterval(() => {
        if (!isMounted) {
          finish(false)
          return
        }
        const remainingMs = deadline - Date.now()
        if (remainingMs <= 0) {
          finish(true)
          return
        }
        countdown.value = Math.max(1, Math.ceil(remainingMs / 1000))
      }, 200)
    })
  }

  async function refreshDisplays() {
    try {
      const res = await silentRun({ action: 'list-displays' })
      if (isMounted && Array.isArray(res?.displays)) {
        displays.value = res.displays
      }
    } catch {
      // ignore non-critical display refresh failure
    }
  }

  async function runCapture(mode, displayIndex = -1, opts = {}) {
    if (capturing.value) return
    const seq = ++captureSeq
    capturing.value = true

    try {
      const okToProceed = opts.skipDelay ? true : await waitDelayIfNeeded()
      if (!okToProceed || !isMounted || seq !== captureSeq) return

      runner.status = 'running'
      runner.statusText =
        mode === 'region'
          ? overlayEdit.value
            ? '请在桌面框选区域，松手后可直接在画面上标注与复制...'
            : '请在桌面框选截图区域...'
          : mode === 'scroll'
            ? '请在桌面框选滚动区域（松手后支持手动向上/向下双向滚轮拼接，浮窗可切自动滚动或完成）...'
            : '正在捕获屏幕...'

      const action =
        mode === 'region'
          ? 'capture-region'
          : mode === 'scroll'
            ? 'capture-scroll'
            : 'capture-fullscreen'

      const res = await silentRun(
        {
          action,
          hideWindow: hideWindow.value,
          delayMs: 0,
          autoCopy: autoCopy.value,
          autoConfirm: overlayEdit.value ? false : true,
          overlayEdit: mode === 'region' ? overlayEdit.value : false,
          color: opts.color || '',
          strokeWidth: Number(opts.strokeWidth) || 0,
          format: exportFormat.value,
          scrollMode: 'manual',
          displayIndex,
        },
        { throwOnError: true }
      )

      if (!isMounted || seq !== captureSeq) return
      if (!res || res.cancelled) {
        runner.status = 'idle'
        runner.statusText = '已取消截屏'
        return
      }

      if (res.skipHistory || !res.dataUrl) {
        const baseLabel = `已处理截图 (${res.width}×${res.height})`
        const parts = [baseLabel]
        if (res.pinned) parts.push('已置顶贴在桌面')
        if (res.clipboardCopied) parts.push('已写入系统剪贴板，可直接 Ctrl+V 粘贴')
        const msg = parts.join('，')
        runner.status = 'ok'
        runner.statusText = msg
        return
      }

      const id = `shot_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`
      const thumbUrl = await createThumbnail(res.dataUrl, res.width, res.height)
      if (!isMounted || seq !== captureSeq) {
        releaseCaptureCache(res.cacheId)
        return
      }
      const entry = {
        id,
        cacheId: res.cacheId || '',
        thumbUrl,
        dataUrl: res.cacheId ? '' : res.dataUrl,
        width: res.width,
        height: res.height,
        x: res.x || 0,
        y: res.y || 0,
        frameCount: res.frameCount || 0,
        capturedAt: new Date().toLocaleTimeString('zh-CN', { hour12: false }),
      }

      const nextHistory = [entry, ...history.value]
      const dropped = nextHistory.slice(MAX_HISTORY)
      history.value = nextHistory.slice(0, MAX_HISTORY)
      dropped.forEach((item) => releaseCaptureCache(item.cacheId))
      dataLoadToken++
      activeCaptureId.value = id
      currentDataUrl.value = res.dataUrl
      currentDataId.value = id
      loadingCapture.value = false

      const baseLabel =
        res.frameCount > 1
          ? `长截屏成功 (${res.width}×${res.height}，拼接 ${res.frameCount} 帧)`
          : `截图成功 (${res.width}×${res.height})`
      const parts = [baseLabel]
      if (res.pinned) parts.push('已置顶贴在桌面（支持拖拽与滚轮缩放）')
      if (res.savedFileName) parts.push(`已保存至 ${res.savedFileName}`)
      if (res.clipboardCopied) parts.push('已复制到剪贴板')
      const msg = parts.join('，')
      runner.status = 'ok'
      runner.statusText = msg
      showToast(msg, 'success')
    } catch (err) {
      if (!isMounted || seq !== captureSeq) return
      const msg = err?.message || String(err)
      runner.status = 'error'
      runner.statusText = msg
      showToast(`截屏失败: ${msg}`, 'error')
    } finally {
      clearCountdown()
      if (isMounted && seq === captureSeq) {
        capturing.value = false
      }
    }
  }

  function cancelPendingCapture() {
    captureSeq++
    clearCountdown()
    capturing.value = false
    runner.status = 'idle'
    runner.statusText = '已取消延迟截屏'
  }

  async function copyImage(dataUrl) {
    if (!dataUrl) return
    try {
      await silentRun({ action: 'copy-image', dataUrl }, { throwOnError: true })
      runner.status = 'ok'
      runner.statusText = '图片已复制到系统剪贴板'
      showToast('已复制图片到系统剪贴板，可直接 Ctrl+V 粘贴', 'success')
    } catch (err) {
      showToast(`复制图片失败: ${err?.message || err}`, 'error')
    }
  }

  async function saveImage(dataUrl) {
    if (!dataUrl) return
    try {
      const res = await silentRun(
        {
          action: 'save-image',
          dataUrl,
          format: exportFormat.value,
        },
        { throwOnError: true }
      )
      if (res && !res.cancelled && res.fileName) {
        runner.status = 'ok'
        runner.statusText = `已保存: ${res.fileName}`
        showToast(`截图已保存至 ${res.fileName}`, 'success')
      }
    } catch (err) {
      showToast(`保存截图失败: ${err?.message || err}`, 'error')
    }
  }

  async function pinImage(dataUrl) {
    if (!dataUrl) return
    try {
      await silentRun({ action: 'pin-image', dataUrl }, { throwOnError: true })
      runner.status = 'ok'
      runner.statusText = '截图已置顶贴在桌面'
      showToast('已置顶贴图到桌面：左键拖动、滚轮缩放、双击/Esc 关闭', 'success')
    } catch (err) {
      showToast(`桌面置顶贴图失败: ${err?.message || err}`, 'error')
    }
  }

  function sendToImageBase64(dataUrl) {
    if (!dataUrl) return
    setPendingImageBase64(dataUrl)
    window.dispatchEvent(new CustomEvent('toolbox:open-tool', { detail: { id: 'image-base64' } }))
    window.dispatchEvent(new CustomEvent('toolbox:image-base64-load', { detail: { dataUrl } }))
  }

  // 调用后端原生离线 OCR（Windows.Media.Ocr）识别当前截图文字
  async function recognizeOCR(dataUrl) {
    if (!dataUrl || ocrLoading.value) return
    ocrLoading.value = true
    ocrOpen.value = true
    ocrError.value = ''
    runner.status = 'running'
    runner.statusText = '正在离线识别截图文字...'
    try {
      const res = await silentRun({ action: 'ocr-image', dataUrl }, { throwOnError: true })
      if (!isMounted) return
      const text = String(res?.text || '')
      const lines = Array.isArray(res?.lines) ? res.lines : []
      ocrText.value = text
      ocrMeta.value = {
        engine: String(res?.engine || '本地离线 OCR'),
        durationMs: Number(res?.durationMs || 0),
        lineCount: lines.length,
      }
      if (lines.length === 0 || !text.trim()) {
        runner.status = 'ok'
        runner.statusText = '离线识别完成：未在截图中检测到文字'
        showToast('未在当前截图中检测到可识别文字', 'info')
      } else {
        runner.status = 'ok'
        runner.statusText = `离线识别完成：共 ${lines.length} 行 (${ocrMeta.value.durationMs}ms)`
        showToast(`已识别 ${lines.length} 行文字 (${ocrMeta.value.durationMs}ms)`, 'success')
      }
    } catch (err) {
      if (!isMounted) return
      const msg = err?.message || String(err)
      ocrError.value = msg
      runner.status = 'error'
      runner.statusText = msg
      showToast(`文字识别失败: ${msg}`, 'error')
    } finally {
      if (isMounted) {
        ocrLoading.value = false
      }
    }
  }

  async function copyOCRText(text = ocrText.value) {
    const content = String(text || '')
    if (!content) return
    try {
      if (navigator?.clipboard?.writeText) {
        await navigator.clipboard.writeText(content)
      } else {
        const ta = document.createElement('textarea')
        ta.value = content
        ta.style.position = 'fixed'
        ta.style.opacity = '0'
        document.body.appendChild(ta)
        ta.select()
        document.execCommand('copy')
        document.body.removeChild(ta)
      }
      showToast('已复制识别文本到剪贴板', 'success')
    } catch (err) {
      showToast(`复制失败: ${err?.message || err}`, 'error')
    }
  }

  // 使用已配置的多模态大模型做高精度文字识别（适合 12px 极小代码/表格截图兜底）
  async function recognizeOCRWithAI(dataUrl) {
    if (!dataUrl || ocrLoading.value) return
    const fn = window?.go?.main?.App?.RecognizeScreenshotWithAI
    if (typeof fn !== 'function') {
      showToast('当前环境不支持 AI 识图', 'warn')
      return
    }
    ocrLoading.value = true
    ocrOpen.value = true
    ocrError.value = ''
    runner.status = 'running'
    runner.statusText = '正在调用 AI 大模型高精度识字...'
    const t0 = Date.now()
    try {
      const text = String((await fn(dataUrl)) || '').trim()
      if (!isMounted) return
      const elapsed = Date.now() - t0
      ocrText.value = text
      const lineCount = text ? text.split(/\r?\n/).length : 0
      ocrMeta.value = {
        engine: 'AI 视觉高精度',
        durationMs: elapsed,
        lineCount,
      }
      runner.status = 'ok'
      runner.statusText = `AI 识字完成：共 ${lineCount} 行 (${elapsed}ms)`
      showToast(`AI 识字完成 (${elapsed}ms)`, 'success')
    } catch (err) {
      if (!isMounted) return
      const msg = err?.message || String(err)
      ocrError.value = msg
      runner.status = 'error'
      runner.statusText = msg
      showToast(msg, 'error')
    } finally {
      if (isMounted) {
        ocrLoading.value = false
      }
    }
  }

  function removeHistoryItem(id) {
    const idx = history.value.findIndex((item) => item.id === id)
    if (idx === -1) return
    const [removed] = history.value.splice(idx, 1)
    releaseCaptureCache(removed?.cacheId)
    if (activeCaptureId.value === id) {
      activeCaptureId.value = history.value[0]?.id || ''
    }
  }

  function clearHistory() {
    dataLoadToken++
    history.value.forEach((item) => releaseCaptureCache(item.cacheId))
    history.value = []
    activeCaptureId.value = ''
    currentDataUrl.value = ''
    currentDataId.value = ''
    loadingCapture.value = false
    runner.status = 'idle'
    runner.statusText = '就绪'
  }

  onMounted(() => {
    isMounted = true
    refreshDisplays()
  })

  onUnmounted(() => {
    isMounted = false
    captureSeq++
    dataLoadToken++
    clearCountdown()
    history.value.forEach((item) => releaseCaptureCache(item.cacheId))
    history.value = []
    currentDataUrl.value = ''
    currentDataId.value = ''
    loadingCapture.value = false
  })

  return {
    runner,
    hideWindow,
    delaySec,
    autoCopy,
    autoConfirm,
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
  }
}
