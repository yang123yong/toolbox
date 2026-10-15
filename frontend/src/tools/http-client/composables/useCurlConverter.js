import { ref } from 'vue'

export function useCurlConverter({
  currentReq,
  buildEffectiveRequestData,
  ensureTrailingEmptyRows,
  showToast,
  copyText,
}) {
  const showCurlModal = ref(false)
  const curlInputText = ref('')
  const curlExportText = ref('')
  const curlTab = ref('import') // 'import' | 'export'

  function openCurlModal(tab = 'import') {
    curlTab.value = tab
    if (tab === 'export') {
      curlExportText.value = generateCurlCommand()
    } else {
      curlInputText.value = ''
    }
    showCurlModal.value = true
  }

  function generateCurlCommand() {
    const eff = buildEffectiveRequestData()
    const method = currentReq.method.toUpperCase()
    let url = eff.targetUrl

    if (eff.queryParams.length > 0 && !url.includes('?')) {
      const qStr = eff.queryParams.map(q => `${encodeURIComponent(q.key)}=${encodeURIComponent(q.value)}`).join('&')
      url += (url.includes('?') ? '&' : '?') + qStr
    }

    const parts = ['curl', '-X', method, `"${url}"`]

    for (const h of eff.headers) {
      parts.push('-H', `"${h.key}: ${h.value}"`)
    }

    if (currentReq.authType === 'bearer' && eff.bearerToken) {
      parts.push('-H', `"Authorization: Bearer ${eff.bearerToken}"`)
    } else if (currentReq.authType === 'basic') {
      parts.push('-u', `"${eff.basicUsername}:${eff.basicPassword}"`)
    }

    if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
      if (currentReq.bodyType === 'json' && eff.rawBody) {
        parts.push('-H', '"Content-Type: application/json"')
        parts.push('-d', `'${eff.rawBody.replace(/'/g, "'\\''")}'`)
      } else if (currentReq.bodyType === 'x-www-form-urlencoded') {
        for (const item of eff.urlEncodedData) {
          parts.push('--data-urlencode', `"${item.key}=${item.value}"`)
        }
      }
    }

    return parts.join(' ')
  }

  function parseAndImportCurl() {
    const text = curlInputText.value.trim()
    if (!text) return

    try {
      let method = 'GET'
      let url = ''
      const headers = []
      let body = ''
      let bType = 'none'

      const urlMatch = text.match(/(?:curl|\s)\s+['"]?(https?:\/\/[^\s'"]+)['"]?/i)
      if (urlMatch) {
        url = urlMatch[1]
      }

      const methodMatch = text.match(/-X\s+([A-Za-z]+)/i)
      if (methodMatch) {
        method = methodMatch[1].toUpperCase()
      }

      const headerRegex = /-H\s+['"]([^'"]+)['"]/gi
      let hMatch
      while ((hMatch = headerRegex.exec(text)) !== null) {
        const colonIdx = hMatch[1].indexOf(':')
        if (colonIdx > 0) {
          const k = hMatch[1].substring(0, colonIdx).trim()
          const v = hMatch[1].substring(colonIdx + 1).trim()
          headers.push({ key: k, value: v, enabled: true })
          if (k.toLowerCase() === 'content-type' && v.includes('json')) {
            bType = 'json'
          }
        }
      }

      const dataMatch = text.match(/(?:-d|--data|--data-raw)\s+['"]([\s\S]*?)['"](?:\s|$)/)
      if (dataMatch) {
        body = dataMatch[1]
        if (bType === 'none') bType = 'raw'
      }

      if (url) currentReq.url = url
      currentReq.method = method
      if (headers.length > 0) currentReq.headers = headers
      if (body) {
        currentReq.rawBody = body
        currentReq.bodyType = bType
      }

      ensureTrailingEmptyRows()
      showCurlModal.value = false
      showToast('cURL 已导入', 'success')
    } catch (err) {
      showToast('解析 cURL 失败: ' + String(err), 'error')
    }
  }

  return {
    showCurlModal,
    curlInputText,
    curlExportText,
    curlTab,
    openCurlModal,
    generateCurlCommand,
    parseAndImportCurl,
  }
}
