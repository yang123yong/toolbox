// wsHelpers.js: websocket-debugger URL/端口/HEX 校验及日志导出格式化辅助

/**
 * 校验 WebSocket 连接 URL 合法性（ws:// 或 wss://）。
 */
export function validateWsUrl(rawUrl) {
  const trimmed = typeof rawUrl === 'string' ? rawUrl.trim() : ''
  if (!trimmed) {
    return { ok: false, url: '', error: 'WebSocket 目标 URL 不能为空' }
  }
  if (!/^wss?:\/\/\S+$/i.test(trimmed)) {
    return { ok: false, url: '', error: 'URL 必须以 ws:// 或 wss:// 开头且包含主机地址' }
  }
  return { ok: true, url: trimmed, error: '' }
}

/**
 * 校验监听端口范围 (1-65535)。
 */
export function validateWsPort(rawPort) {
  const n = Number(rawPort)
  if (!Number.isInteger(n) || n < 1 || n > 65535) {
    return { ok: false, port: 0, error: '监听端口号必须为 1-65535 之间的整数' }
  }
  return { ok: true, port: n, error: '' }
}

/**
 * 校验并清洗 Binary/HEX 数据，兼容空格、换行、制表符、逗号、分号与 0x 前缀。
 */
export function parseWsHexInput(raw) {
  if (typeof raw !== 'string') {
    return { ok: false, normalized: '', error: '发送内容不能为空' }
  }
  const tokens = raw.trim().split(/[\s,;]+/).filter(Boolean)
  const cleanHex = tokens.map((tok) => tok.replace(/^0x/i, '')).join('')

  if (!cleanHex) {
    return { ok: false, normalized: '', error: '发送内容不能为空' }
  }
  if (/[^0-9a-fA-F]/.test(cleanHex)) {
    return {
      ok: false,
      normalized: '',
      error: 'HEX 内容包含非法字符（仅支持 0-9 / A-F、空格、逗号、分号及 0x 前缀）',
    }
  }
  if (cleanHex.length % 2 !== 0) {
    return {
      ok: false,
      normalized: '',
      error: `HEX 字符串长度必须为偶数位（当前 ${cleanHex.length} 位）`,
    }
  }
  return { ok: true, normalized: cleanHex.toUpperCase(), error: '' }
}

/**
 * 将筛选后的 WebSocket 日志格式化为带 UTF-8 BOM 的文本内容以便导出。
 */
export function formatWsLogsForExport(list) {
  if (!Array.isArray(list) || list.length === 0) return ''
  const lines = list.map((item) => {
    const dirTag = String(item.direction || 'sys').toUpperCase()
    const typeTag = String(item.type || 'text').toUpperCase()
    const sender = item.clientId ? `[${item.clientId}] ` : ''
    return `[${item.time || ''}] [${dirTag}] [${typeTag}] ${sender}${item.data || ''}`
  })
  return '\uFEFF' + lines.join('\r\n')
}
