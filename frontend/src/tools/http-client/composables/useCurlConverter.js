import { ref } from 'vue'
import { buildCurlCommand, parseCurlCommand } from '../utils/httpHelpers.js'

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
    return buildCurlCommand(currentReq, eff)
  }

  function parseAndImportCurl() {
    const parsed = parseCurlCommand(curlInputText.value)
    if (!parsed.ok) {
      showToast(parsed.error || '解析 cURL 失败', 'error')
      return
    }
    const r = parsed.result
    currentReq.url = r.url
    currentReq.method = r.method
    if (r.headers.length > 0) {
      currentReq.headers = r.headers
    }
    currentReq.bodyType = r.bodyType
    if (r.rawBody) {
      currentReq.rawBody = r.rawBody
    }
    if (r.urlEncodedData.length > 0) {
      currentReq.urlEncodedData = r.urlEncodedData
    }
    if (r.formData.length > 0) {
      currentReq.formData = r.formData
    }
    if (r.authType === 'basic') {
      currentReq.authType = 'basic'
      currentReq.basicUsername = r.basicUsername
      currentReq.basicPassword = r.basicPassword
    }
    currentReq.insecureSkipVerify = r.insecureSkipVerify
    currentReq.followRedirects = r.followRedirects

    ensureTrailingEmptyRows()
    showCurlModal.value = false
    showToast('cURL 已导入', 'success')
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
