// httpHelpers.js: http-client cURL 导入导出解析器、响应下载格式推断与 Base64 解码

const CONTENT_TYPE_EXT_MAP = [
  ['application/json', '.json'],
  ['text/json', '.json'],
  ['text/html', '.html'],
  ['text/csv', '.csv'],
  ['application/xml', '.xml'],
  ['text/xml', '.xml'],
  ['image/png', '.png'],
  ['image/jpeg', '.jpg'],
  ['image/jpg', '.jpg'],
  ['image/gif', '.gif'],
  ['image/webp', '.webp'],
  ['image/svg+xml', '.svg'],
  ['application/pdf', '.pdf'],
  ['application/zip', '.zip'],
  ['application/octet-stream', '.bin'],
]

export function guessDownloadFilename(contentType, prefix = 'response') {
  const ct = String(contentType || '').toLowerCase()
  let ext = '.txt'
  for (const [needle, suffix] of CONTENT_TYPE_EXT_MAP) {
    if (ct.includes(needle)) {
      ext = suffix
      break
    }
  }
  return `${prefix}_${Date.now()}${ext}`
}

export function base64ToUint8Array(base64) {
  const clean = String(base64 || '').replace(/\s+/g, '')
  const binaryStr = atob(clean)
  const bytes = new Uint8Array(binaryStr.length)
  for (let i = 0; i < binaryStr.length; i++) {
    bytes[i] = binaryStr.charCodeAt(i)
  }
  return bytes
}

function escapeSingleQuote(str) {
  return String(str ?? '').replace(/'/g, "'\\''")
}

function escapeDoubleQuote(str) {
  return String(str ?? '').replace(/\\/g, '\\\\').replace(/"/g, '\\"')
}

/**
 * 构建完整可执行的 cURL 命令行（修复带 ? 忽略 queryParams 及遗漏 raw/form-data/apikey 的问题）。
 */
export function buildCurlCommand(currentReq, eff) {
  const method = String(currentReq.method || 'GET').toUpperCase()
  let url = String(eff.targetUrl || '')

  if (Array.isArray(eff.queryParams) && eff.queryParams.length > 0) {
    const qStr = eff.queryParams
      .filter((q) => q && q.key)
      .map((q) => `${encodeURIComponent(q.key)}=${encodeURIComponent(q.value ?? '')}`)
      .join('&')
    if (qStr) {
      url += (url.includes('?') ? '&' : '?') + qStr
    }
  }
  if (currentReq.authType === 'apikey' && currentReq.apiKeyLocation === 'query' && eff.apiKeyName) {
    const kv = `${encodeURIComponent(eff.apiKeyName)}=${encodeURIComponent(eff.apiKeyValue ?? '')}`
    url += (url.includes('?') ? '&' : '?') + kv
  }

  const parts = ['curl', '-X', method, `"${escapeDoubleQuote(url)}"`]
  const hasContentType = Array.isArray(eff.headers) && eff.headers.some((h) => String(h.key || '').toLowerCase() === 'content-type')

  for (const h of eff.headers || []) {
    if (h?.key) {
      parts.push('-H', `"${escapeDoubleQuote(h.key)}: ${escapeDoubleQuote(h.value ?? '')}"`)
    }
  }

  if (currentReq.authType === 'bearer' && eff.bearerToken) {
    parts.push('-H', `"Authorization: Bearer ${escapeDoubleQuote(eff.bearerToken)}"`)
  } else if (currentReq.authType === 'basic' && (eff.basicUsername || eff.basicPassword)) {
    parts.push('-u', `"${escapeDoubleQuote(eff.basicUsername)}:${escapeDoubleQuote(eff.basicPassword)}"`)
  } else if (currentReq.authType === 'apikey' && currentReq.apiKeyLocation === 'header' && eff.apiKeyName) {
    parts.push('-H', `"${escapeDoubleQuote(eff.apiKeyName)}: ${escapeDoubleQuote(eff.apiKeyValue ?? '')}"`)
  }

  if (currentReq.insecureSkipVerify) {
    parts.push('-k')
  }
  if (currentReq.followRedirects === false) {
    // 默认不加 -L；保持与前端配置一致
  } else {
    parts.push('-L')
  }

  if (!['GET', 'HEAD'].includes(method) || currentReq.bodyType !== 'none') {
    if (currentReq.bodyType === 'json' && eff.rawBody) {
      if (!hasContentType) parts.push('-H', '"Content-Type: application/json"')
      parts.push('-d', `'${escapeSingleQuote(eff.rawBody)}'`)
    } else if (currentReq.bodyType === 'raw' && eff.rawBody) {
      if (!hasContentType) parts.push('-H', '"Content-Type: text/plain"')
      parts.push('-d', `'${escapeSingleQuote(eff.rawBody)}'`)
    } else if (currentReq.bodyType === 'x-www-form-urlencoded') {
      for (const item of eff.urlEncodedData || []) {
        if (item?.key) {
          parts.push('--data-urlencode', `'${escapeSingleQuote(`${item.key}=${item.value ?? ''}`)}'`)
        }
      }
    } else if (currentReq.bodyType === 'form-data') {
      for (const item of eff.formData || []) {
        if (item?.key) {
          parts.push('-F', `'${escapeSingleQuote(`${item.key}=${item.value ?? ''}`)}'`)
        }
      }
    }
  }

  return parts.join(' ')
}

/**
 * 将 shell 风格的 cURL 命令拆分为 token 列表（支持单引号、双引号、转义与换行续行 \）。
 */
export function tokenizeShellArgs(input) {
  const normalized = String(input || '').replace(/\\\r?\n/g, ' ')
  const tokens = []
  let current = ''
  let inSingle = false
  let inDouble = false
  let hasToken = false

  for (let i = 0; i < normalized.length; i++) {
    const ch = normalized[i]
    if (inSingle) {
      if (ch === "'") {
        inSingle = false
      } else {
        current += ch
      }
      hasToken = true
      continue
    }
    if (inDouble) {
      if (ch === '\\' && i + 1 < normalized.length) {
        const next = normalized[i + 1]
        if (next === '"' || next === '\\' || next === '$' || next === '`') {
          current += next
          i++
          hasToken = true
          continue
        }
      }
      if (ch === '"') {
        inDouble = false
      } else {
        current += ch
      }
      hasToken = true
      continue
    }

    if (ch === "'") {
      inSingle = true
      hasToken = true
    } else if (ch === '"') {
      inDouble = true
      hasToken = true
    } else if (ch === '\\' && i + 1 < normalized.length) {
      current += normalized[++i]
      hasToken = true
    } else if (/\s/.test(ch)) {
      if (hasToken) {
        tokens.push(current)
        current = ''
        hasToken = false
      }
    } else {
      current += ch
      hasToken = true
    }
  }

  if (hasToken) {
    tokens.push(current)
  }
  return tokens
}

/**
 * 解析 cURL 命令行文本，支持多顺序、常用参数与自动推断 GET/POST 及 BodyType。
 */
export function parseCurlCommand(rawText) {
  const trimmed = String(rawText || '').trim()
  if (!trimmed) {
    return { ok: false, error: '请输入 cURL 命令文本', result: null }
  }

  const tokens = tokenizeShellArgs(trimmed)
  if (tokens.length === 0) {
    return { ok: false, error: '未识别到有效的 cURL 命令参数', result: null }
  }

  let method = ''
  let url = ''
  const headers = []
  const dataParts = []
  const urlEncodedData = []
  const formData = []
  let bodyType = 'none'
  let authType = 'none'
  let basicUsername = ''
  let basicPassword = ''
  let insecureSkipVerify = false
  let followRedirects = false

  const startIdx = tokens[0].toLowerCase() === 'curl' ? 1 : 0
  for (let i = startIdx; i < tokens.length; i++) {
    const tok = tokens[i]
    if (tok === '-X' || tok === '--request') {
      if (i + 1 < tokens.length) method = tokens[++i].toUpperCase()
    } else if (tok.startsWith('-X') && tok.length > 2) {
      method = tok.slice(2).toUpperCase()
    } else if (tok === '--url') {
      if (i + 1 < tokens.length) url = tokens[++i]
    } else if (tok === '-H' || tok === '--header') {
      if (i + 1 < tokens.length) {
        const hdr = tokens[++i]
        const colonIdx = hdr.indexOf(':')
        if (colonIdx > 0) {
          const k = hdr.slice(0, colonIdx).trim()
          const v = hdr.slice(colonIdx + 1).trim()
          headers.push({ key: k, value: v, enabled: true, desc: '' })
          if (k.toLowerCase() === 'content-type') {
            const lv = v.toLowerCase()
            if (lv.includes('json')) bodyType = 'json'
            else if (lv.includes('x-www-form-urlencoded')) bodyType = 'x-www-form-urlencoded'
            else if (lv.includes('multipart/form-data')) bodyType = 'form-data'
          }
        }
      }
    } else if (tok === '-d' || tok === '--data' || tok === '--data-raw' || tok === '--data-binary') {
      if (i + 1 < tokens.length) {
        dataParts.push(tokens[++i])
      }
    } else if (tok === '--data-urlencode') {
      if (i + 1 < tokens.length) {
        const kv = tokens[++i]
        const eqIdx = kv.indexOf('=')
        if (eqIdx > 0) {
          urlEncodedData.push({ key: kv.slice(0, eqIdx), value: kv.slice(eqIdx + 1), enabled: true, desc: '' })
        }
        bodyType = 'x-www-form-urlencoded'
      }
    } else if (tok === '-F' || tok === '--form') {
      if (i + 1 < tokens.length) {
        const kv = tokens[++i]
        const eqIdx = kv.indexOf('=')
        if (eqIdx > 0) {
          formData.push({ key: kv.slice(0, eqIdx), value: kv.slice(eqIdx + 1), enabled: true, desc: '' })
        }
        bodyType = 'form-data'
      }
    } else if (tok === '-u' || tok === '--user') {
      if (i + 1 < tokens.length) {
        const creds = tokens[++i]
        const colonIdx = creds.indexOf(':')
        authType = 'basic'
        basicUsername = colonIdx >= 0 ? creds.slice(0, colonIdx) : creds
        basicPassword = colonIdx >= 0 ? creds.slice(colonIdx + 1) : ''
      }
    } else if (tok === '-k' || tok === '--insecure') {
      insecureSkipVerify = true
    } else if (tok === '-L' || tok === '--location') {
      followRedirects = true
    } else if (!tok.startsWith('-') && !url) {
      url = tok
    }
  }

  if (!url) {
    return { ok: false, error: '未在 cURL 命令中识别到目标 URL', result: null }
  }

  const rawBody = dataParts.join('&')
  if (rawBody && bodyType === 'none') {
    const trimmedBody = rawBody.trim()
    bodyType = (trimmedBody.startsWith('{') || trimmedBody.startsWith('[')) ? 'json' : 'raw'
  }
  if (!method) {
    method = (rawBody || urlEncodedData.length > 0 || formData.length > 0) ? 'POST' : 'GET'
  }

  return {
    ok: true,
    error: '',
    result: {
      method,
      url,
      headers,
      bodyType,
      rawBody,
      urlEncodedData,
      formData,
      authType,
      basicUsername,
      basicPassword,
      insecureSkipVerify,
      followRedirects,
    },
  }
}
