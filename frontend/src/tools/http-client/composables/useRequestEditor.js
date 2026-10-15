import { computed, reactive, ref } from 'vue'

export function useRequestEditor({ activeEnv, applyVariables }) {
  const currentReq = reactive({
    id: '',
    name: '未命名接口',
    method: 'GET',
    url: 'https://httpbin.org/get',
    queryParams: [{ key: '', value: '', enabled: true, desc: '' }],
    headers: [{ key: '', value: '', enabled: true, desc: '' }],
    bodyType: 'none', // none | json | x-www-form-urlencoded | form-data | raw
    rawBody: '',
    formData: [{ key: '', value: '', enabled: true, desc: '' }],
    urlEncodedData: [{ key: '', value: '', enabled: true, desc: '' }],
    authType: 'none', // none | bearer | basic | apikey
    bearerToken: '',
    basicUsername: '',
    basicPassword: '',
    apiKeyName: '',
    apiKeyValue: '',
    apiKeyLocation: 'header',
    timeoutMs: 30000,
    followRedirects: true,
    insecureSkipVerify: false,
  })

  const activeReqTab = ref('params') // params | body | headers | auth | settings
  const formatErrorMsg = ref('')

  // 拼接实际发送目标的完整 URL (智能拼接 Base URL 与 Query 参数)
  const resolvedFullURL = computed(() => {
    let u = (currentReq.url || '').trim()
    if (!u) return ''

    let base = ''
    if (/^https?:\/\//i.test(u)) {
      // 绝对路径保留
    } else if (u.includes('{{baseUrl}}')) {
      base = activeEnv.value?.baseUrl ? activeEnv.value.baseUrl.replace(/\/+$/, '') : ''
      u = u.replace(/\{\{baseUrl\}\}/g, base)
    } else {
      base = activeEnv.value?.baseUrl ? activeEnv.value.baseUrl.replace(/\/+$/, '') : ''
      if (base) {
        if (!u.startsWith('/')) {
          u = '/' + u
        }
        u = base + u
      }
    }

    // 拼接生效的 Query 参数到完整地址中展示
    const activeParams = cleanTrailingRows(currentReq.queryParams).filter(q => q.enabled)
    if (activeParams.length > 0) {
      const qStr = activeParams
        .filter(q => q.key && q.key.trim() !== '')
        .map(q => `${encodeURIComponent(q.key.trim())}=${encodeURIComponent(q.value || '')}`)
        .join('&')
      if (qStr) {
        u += (u.includes('?') ? '&' : '?') + qStr
      }
    }

    return u
  })

  // 是否为相对路径请求
  const isRelativeUrl = computed(() => {
    const u = (currentReq.url || '').trim()
    return !/^https?:\/\//i.test(u)
  })

  function onParamInput(list, index) {
    if (!Array.isArray(list)) return
    if (index === list.length - 1 && (list[index].key || list[index].value)) {
      list.push({ key: '', value: '', enabled: true, desc: '' })
    }
  }

  function removeTableRow(list, index) {
    if (Array.isArray(list) && index >= 0 && index < list.length) {
      list.splice(index, 1)
    }
    if (Array.isArray(list) && list.length === 0) {
      list.push({ key: '', value: '', enabled: true, desc: '' })
    }
  }

  function addTableRow(list) {
    if (Array.isArray(list)) {
      list.push({ key: '', value: '', enabled: true, desc: '' })
    }
  }

  function ensureTrailingEmptyRows() {
    if (currentReq.queryParams.length === 0 || currentReq.queryParams[currentReq.queryParams.length - 1].key) {
      currentReq.queryParams.push({ key: '', value: '', enabled: true, desc: '' })
    }
    if (currentReq.headers.length === 0 || currentReq.headers[currentReq.headers.length - 1].key) {
      currentReq.headers.push({ key: '', value: '', enabled: true, desc: '' })
    }
    if (currentReq.formData.length === 0 || currentReq.formData[currentReq.formData.length - 1].key) {
      currentReq.formData.push({ key: '', value: '', enabled: true, desc: '' })
    }
    if (currentReq.urlEncodedData.length === 0 || currentReq.urlEncodedData[currentReq.urlEncodedData.length - 1].key) {
      currentReq.urlEncodedData.push({ key: '', value: '', enabled: true, desc: '' })
    }
  }

  function cleanTrailingRows(list) {
    if (!Array.isArray(list)) return []
    return list.filter(item => (item.key && item.key.trim() !== '') || (item.value && item.value.trim() !== ''))
  }

  function prettifyJsonBody() {
    formatErrorMsg.value = ''
    if (!currentReq.rawBody.trim()) return
    try {
      const parsed = JSON.parse(currentReq.rawBody)
      currentReq.rawBody = JSON.stringify(parsed, null, 2)
    } catch (err) {
      formatErrorMsg.value = 'JSON 格式不合法: ' + err.message
      setTimeout(() => {
        formatErrorMsg.value = ''
      }, 3000)
    }
  }

  // 构建当前生效的完整请求数据（合并环境全局参数、全局Header与环境变量替换）
  function buildEffectiveRequestData() {
    const env = activeEnv.value
    const envVars = env?.variables ? cleanTrailingRows(env.variables).filter(v => v.enabled) : []

    // 1. 目标 URL
    let targetUrl = resolvedFullURL.value || currentReq.url || ''
    targetUrl = applyVariables(targetUrl, envVars)

    // 2. Query 参数合并 (接口参数优先于全局参数)
    const globalParams = env?.params ? cleanTrailingRows(env.params).filter(p => p.enabled) : []
    const reqQueryParams = cleanTrailingRows(currentReq.queryParams).filter(q => q.enabled)

    const mergedQueryParams = []
    const seenParamKeys = new Set()

    for (const q of reqQueryParams) {
      mergedQueryParams.push({
        key: applyVariables(q.key, envVars),
        value: applyVariables(q.value, envVars),
        enabled: true,
        desc: q.desc || '',
      })
      seenParamKeys.add(q.key.trim())
    }
    for (const gq of globalParams) {
      if (!seenParamKeys.has(gq.key.trim())) {
        mergedQueryParams.push({
          key: applyVariables(gq.key, envVars),
          value: applyVariables(gq.value, envVars),
          enabled: true,
          desc: gq.desc || '全局参数',
        })
      }
    }

    // 3. Headers 合并 (接口 Header 优先于全局 Header)
    const globalHeaders = env?.headers ? cleanTrailingRows(env.headers).filter(h => h.enabled) : []
    const reqHeaders = cleanTrailingRows(currentReq.headers).filter(h => h.enabled)

    const mergedHeaders = []
    const seenHeaderKeys = new Set()

    for (const h of reqHeaders) {
      mergedHeaders.push({
        key: applyVariables(h.key, envVars),
        value: applyVariables(h.value, envVars),
        enabled: true,
        desc: h.desc || '',
      })
      seenHeaderKeys.add(h.key.trim().toLowerCase())
    }
    for (const gh of globalHeaders) {
      if (!seenHeaderKeys.has(gh.key.trim().toLowerCase())) {
        mergedHeaders.push({
          key: applyVariables(gh.key, envVars),
          value: applyVariables(gh.value, envVars),
          enabled: true,
          desc: gh.desc || '全局Header',
        })
      }
    }

    // 4. Body 变量解析
    let finalRawBody = currentReq.rawBody
    if (finalRawBody && typeof finalRawBody === 'string') {
      finalRawBody = applyVariables(finalRawBody, envVars)
    }

    const finalFormData = cleanTrailingRows(currentReq.formData).map(item => ({
      ...item,
      key: applyVariables(item.key, envVars),
      value: applyVariables(item.value, envVars),
    }))

    const finalUrlEncoded = cleanTrailingRows(currentReq.urlEncodedData).map(item => ({
      ...item,
      key: applyVariables(item.key, envVars),
      value: applyVariables(item.value, envVars),
    }))

    // 5. Auth 变量解析
    const finalBearer = applyVariables(currentReq.bearerToken, envVars)
    const finalBasicUser = applyVariables(currentReq.basicUsername, envVars)
    const finalBasicPass = applyVariables(currentReq.basicPassword, envVars)
    const finalApiKeyName = applyVariables(currentReq.apiKeyName, envVars)
    const finalApiKeyValue = applyVariables(currentReq.apiKeyValue, envVars)

    return {
      targetUrl,
      queryParams: mergedQueryParams,
      headers: mergedHeaders,
      rawBody: finalRawBody,
      formData: finalFormData,
      urlEncodedData: finalUrlEncoded,
      bearerToken: finalBearer,
      basicUsername: finalBasicUser,
      basicPassword: finalBasicPass,
      apiKeyName: finalApiKeyName,
      apiKeyValue: finalApiKeyValue,
    }
  }

  return {
    currentReq,
    activeReqTab,
    formatErrorMsg,
    resolvedFullURL,
    isRelativeUrl,
    onParamInput,
    removeTableRow,
    addTableRow,
    ensureTrailingEmptyRows,
    cleanTrailingRows,
    prettifyJsonBody,
    buildEffectiveRequestData,
  }
}
