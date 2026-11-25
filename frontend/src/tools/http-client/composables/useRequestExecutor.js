import { computed, ref } from 'vue'

export function useRequestExecutor({
  currentReq,
  activeProject,
  runner,
  run,
  reset,
  buildEffectiveRequestData,
  saveToStorage,
  showToast,
  copy,
  ensureTrailingEmptyRows,
}) {
  const responseResult = ref(null)
  const responseTab = ref('body') // 'body' | 'headers' | 'cookies' | 'timeline'
  const responseBodyView = ref('pretty') // 'pretty' | 'raw' | 'preview'
  const copySuccessMsg = ref('')
  let activeRequestId = ''

  // 当前项目的请求历史记录 (按项目严格隔离)
  const currentProjectHistory = computed(() => {
    if (!activeProject.value) return []
    if (!Array.isArray(activeProject.value.history)) {
      activeProject.value.history = []
    }
    return activeProject.value.history
  })

  // 响应高亮 / 格式化文本
  const prettyFormattedBody = computed(() => {
    if (!responseResult.value?.bodyText) return ''
    const raw = responseResult.value.bodyText
    const ct = (responseResult.value.contentType || '').toLowerCase()

    if (ct.includes('json') || raw.trim().startsWith('{') || raw.trim().startsWith('[')) {
      try {
        const obj = JSON.parse(raw)
        return JSON.stringify(obj, null, 2)
      } catch {
        return raw
      }
    }
    return raw
  })

  // 响应是否是图片内容
  const isImageResponse = computed(() => {
    if (!responseResult.value) return false
    const ct = (responseResult.value.contentType || '').toLowerCase()
    return ct.startsWith('image/')
  })

  async function sendRequest() {
    if (runner.running) return
    responseResult.value = null

    const eff = buildEffectiveRequestData()
    const targetUrl = eff.targetUrl
    if (!targetUrl) {
      showToast('请输入请求地址 (URL)', 'warning')
      return
    }

    const reqId = 'req_' + Date.now() + '_' + Math.random().toString(36).slice(2, 7)
    activeRequestId = reqId

    const payload = {
      requestId: reqId,
      method: currentReq.method,
      url: targetUrl,
      queryParams: eff.queryParams,
      headers: eff.headers,
      bodyType: currentReq.bodyType,
      rawBody: eff.rawBody,
      formData: eff.formData,
      urlEncodedData: eff.urlEncodedData,
      authType: currentReq.authType,
      bearerToken: eff.bearerToken,
      basicUsername: eff.basicUsername,
      basicPassword: eff.basicPassword,
      apiKeyName: eff.apiKeyName,
      apiKeyValue: eff.apiKeyValue,
      apiKeyLocation: currentReq.apiKeyLocation,
      timeoutMs: Number(currentReq.timeoutMs) || 30000,
      followRedirects: currentReq.followRedirects,
      insecureSkipVerify: currentReq.insecureSkipVerify,
    }

    const res = await run(payload)
    if (activeRequestId !== reqId) {
      return
    }
    activeRequestId = ''
    if (res) {
      responseResult.value = res

      const snap = JSON.parse(JSON.stringify(currentReq))
      if (snap.rawBody && snap.rawBody.length > 32768) {
        snap.rawBody = snap.rawBody.slice(0, 32768) + '\n...[超过32KB历史快照自动截断]'
      }

      if (activeProject.value) {
        if (!Array.isArray(activeProject.value.history)) {
          activeProject.value.history = []
        }
        const historyItem = {
          id: 'hist_' + Date.now(),
          projectId: activeProject.value.id,
          method: currentReq.method,
          url: targetUrl,
          name: currentReq.name,
          statusCode: res.statusCode,
          success: res.success,
          durationMs: res.timing?.totalDurationMs || 0,
          createdAtMs: Date.now(),
          timestamp: new Date().toLocaleTimeString(),
          snapshot: snap,
        }
        activeProject.value.history.unshift(historyItem)
        if (activeProject.value.history.length > 200) {
          activeProject.value.history = activeProject.value.history.slice(0, 200)
        }
        const api = globalThis.window?.go?.main?.App
        if (api?.AppendToolHistory) {
          Promise.resolve(
            api.AppendToolHistory('http_history:' + activeProject.value.id, historyItem.id, JSON.stringify(historyItem), 200),
          ).catch(() => {})
        } else {
          saveToStorage()
        }
      }
    }
  }

  async function cancelRequest() {
    if (!runner.running) return
    const cancelId = activeRequestId
    activeRequestId = ''

    if (typeof reset === 'function') {
      reset()
    } else {
      runner.running = false
      runner.status = 'idle'
      runner.statusText = '已取消'
    }

    try {
      if (globalThis.window?.go?.main?.App?.RunTool) {
        await window.go.main.App.RunTool('http-client', JSON.stringify({
          action: 'cancel',
          requestId: cancelId,
        }))
      }
    } catch (err) {
      console.warn('通知后端取消请求失败:', err)
    }

    responseResult.value = {
      success: false,
      errorMessage: '请求已由用户手动取消',
      statusCode: 0,
      statusText: 'Canceled',
      timing: { totalDurationMs: 0 },
    }
    showToast('已取消请求', 'info')
  }

  function loadHistoryItem(item) {
    if (!item.snapshot) return
    Object.assign(currentReq, JSON.parse(JSON.stringify(item.snapshot)))
    ensureTrailingEmptyRows()
    showToast('已恢复历史请求', 'success')
  }

  function clearHistory() {
    if (activeProject.value) {
      activeProject.value.history = []
      const api = globalThis.window?.go?.main?.App
      if (api?.ClearToolHistory) {
        Promise.resolve(api.ClearToolHistory('http_history:' + activeProject.value.id)).catch(() => {})
      } else {
        saveToStorage()
      }
      showToast('已清空当前项目的历史记录', 'success')
    }
  }

  function copyText(txt) {
    if (!txt) return
    copy(txt)
    copySuccessMsg.value = '已复制到剪贴板'
    showToast('已复制到剪贴板', 'success')
    setTimeout(() => {
      copySuccessMsg.value = ''
    }, 2000)
  }

  function downloadResponseBody() {
    if (!responseResult.value?.bodyText) return
    const blob = new Blob([responseResult.value.bodyText], {
      type: responseResult.value.contentType || 'text/plain',
    })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `response_${Date.now()}.txt`
    a.click()
    URL.revokeObjectURL(url)
  }

  function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
  }

  function getStatusBadgeClass(code) {
    if (!code) return 'code-error'
    if (code >= 200 && code < 300) return 'code-2xx'
    if (code >= 300 && code < 400) return 'code-3xx'
    if (code >= 400 && code < 500) return 'code-4xx'
    return 'code-5xx'
  }

  return {
    responseResult,
    responseTab,
    responseBodyView,
    copySuccessMsg,
    currentProjectHistory,
    prettyFormattedBody,
    isImageResponse,
    sendRequest,
    cancelRequest,
    loadHistoryItem,
    clearHistory,
    copyText,
    downloadResponseBody,
    formatBytes,
    getStatusBadgeClass,
  }
}
