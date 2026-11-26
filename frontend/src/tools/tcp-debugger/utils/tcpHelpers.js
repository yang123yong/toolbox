// tcpHelpers.js: tcp-debugger 端口与 HEX 预校验、地址端口解析及日志导出格式化辅助

/**
 * 校验端口号是否处于有效范围 (1-65535)。
 */
export function validateTcpPort(rawPort) {
  const n = Number(rawPort)
  if (!Number.isInteger(n) || n < 1 || n > 65535) {
    return { ok: false, port: 0, error: '端口号必须为 1-65535 之间的整数' }
  }
  return { ok: true, port: n, error: '' }
}

/**
 * 校验并清洗 HEX 字符串，兼容空格、换行、制表符、逗号、分号与 0x 前缀。
 */
export function parseTcpHexInput(raw) {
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
 * 从 "127.0.0.1:8080" 或 "[::1]:8080" 中提取合法端口号。
 */
export function extractPortFromAddr(addr) {
  if (typeof addr !== 'string' || !addr) return 0
  const lastColon = addr.lastIndexOf(':')
  if (lastColon === -1) return 0
  const port = parseInt(addr.slice(lastColon + 1), 10)
  return Number.isInteger(port) && port >= 1 && port <= 65535 ? port : 0
}

/**
 * 将筛选后的 TCP 日志格式化为带 UTF-8 BOM 的文本内容以便导出。
 */
export function formatTcpLogsForExport(logs, displayFormat, getLogText, getLogHex) {
  if (!Array.isArray(logs) || logs.length === 0) return ''
  const lines = logs.map((l) => {
    const dir = l.direction === 'rx' ? '[RX]' : l.direction === 'tx' ? '[TX]' : '[SYS]'
    const remote = l.remote ? ` (${l.remote})` : ''
    const size = l.size ? ` [${l.size}B]` : ''
    let body = ''
    if (l.direction === 'sys') {
      body = l.text || ''
    } else if (displayFormat === 'hex') {
      body = getLogHex(l) || getLogText(l)
    } else if (displayFormat === 'text') {
      body = getLogText(l) || getLogHex(l)
    } else {
      const txt = getLogText(l)
      const hx = getLogHex(l)
      body = txt && hx && txt !== hx ? `${txt} | HEX: ${hx}` : (txt || hx)
    }
    return `[${l.time || ''}] ${dir}${remote}${size} ${body}`.trimEnd()
  })
  return '\uFEFF' + lines.join('\r\n')
}

export function sanitizeTcpFilename(mode) {
  const safeMode = mode === 'server' ? 'server' : 'client'
  return `tcp_logs_${safeMode}_${Date.now()}.txt`
}
