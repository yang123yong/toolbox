// serialHelpers.js: serial-debugger HEX 解析校验、校验码计算与日志导出辅助函数

/**
 * 解析常见分隔格式的 HEX 字符串，校验非法字符与奇数字节。
 */
export function parseHexInput(raw) {
  if (typeof raw !== 'string') {
    return { ok: false, bytes: [], normalized: '', error: '发送内容不能为空' }
  }
  const tokens = raw.trim().split(/[\s,;]+/).filter(Boolean)
  const cleanHex = tokens.map((tok) => tok.replace(/^0x/i, '')).join('')

  if (!cleanHex) {
    return { ok: false, bytes: [], normalized: '', error: '发送内容不能为空' }
  }
  if (/[^0-9a-fA-F]/.test(cleanHex)) {
    return {
      ok: false,
      bytes: [],
      normalized: '',
      error: 'HEX 数据包含非法字符（仅支持 0-9 / A-F、空格、逗号、分号或 0x 前缀）',
    }
  }
  if (cleanHex.length % 2 !== 0) {
    return {
      ok: false,
      bytes: [],
      normalized: '',
      error: `HEX 十六进制数据长度必须为偶数位（当前 ${cleanHex.length} 位）`,
    }
  }

  const bytes = []
  const spaced = []
  for (let i = 0; i < cleanHex.length; i += 2) {
    const pair = cleanHex.slice(i, i + 2).toUpperCase()
    bytes.push(parseInt(pair, 16))
    spaced.push(pair)
  }
  return { ok: true, bytes, normalized: spaced.join(' '), error: '' }
}

/**
 * 计算串口帧校验码，返回 { ok, checksum, error }。
 */
export function computeChecksum(rawHexOrText, isHex, type) {
  if (!type || type === 'none') {
    return { ok: true, checksum: '', error: '' }
  }
  if (!rawHexOrText) {
    return { ok: false, checksum: '', error: '发送内容不能为空' }
  }

  let bytes = []
  if (isHex) {
    const parsed = parseHexInput(rawHexOrText)
    if (!parsed.ok) {
      return { ok: false, checksum: '', error: parsed.error }
    }
    bytes = parsed.bytes
  } else {
    bytes = Array.from(new TextEncoder().encode(rawHexOrText))
  }

  if (bytes.length === 0) {
    return { ok: false, checksum: '', error: '发送内容不能为空' }
  }

  if (type === 'modbus-crc16') {
    let crc = 0xFFFF
    for (let i = 0; i < bytes.length; i++) {
      crc ^= bytes[i]
      for (let j = 0; j < 8; j++) {
        if ((crc & 0x0001) !== 0) {
          crc = (crc >> 1) ^ 0xA001
        } else {
          crc = crc >> 1
        }
      }
    }
    const low = (crc & 0xFF).toString(16).padStart(2, '0').toUpperCase()
    const high = ((crc >> 8) & 0xFF).toString(16).padStart(2, '0').toUpperCase()
    return { ok: true, checksum: `${low} ${high}`, error: '' }
  }

  if (type === 'sum8') {
    let sum = 0
    for (let i = 0; i < bytes.length; i++) {
      sum = (sum + bytes[i]) & 0xFF
    }
    return { ok: true, checksum: sum.toString(16).padStart(2, '0').toUpperCase(), error: '' }
  }

  if (type === 'xor8') {
    let xor = 0
    for (let i = 0; i < bytes.length; i++) {
      xor ^= bytes[i]
    }
    return { ok: true, checksum: xor.toString(16).padStart(2, '0').toUpperCase(), error: '' }
  }

  return { ok: false, checksum: '', error: `不支持的校验类型: ${type}` }
}

/**
 * 格式化收发日志用于导出文本文件（含 UTF-8 BOM）。
 */
export function formatLogsForExport(logs, hexDisplay) {
  if (!Array.isArray(logs) || logs.length === 0) return ''
  const lines = logs.map((l) => {
    const dir = l.direction === 'rx' ? '[RX]' : l.direction === 'tx' ? '[TX]' : '[SYS]'
    const payload = hexDisplay ? (l.hex || l.text || '') : (l.text || l.hex || '')
    return `[${l.time || ''}] ${dir} (${Number(l.size) || 0}B) ${payload}`
  })
  return '\uFEFF' + lines.join('\r\n')
}

export function sanitizePortFilename(portName) {
  const cleaned = String(portName || 'COM').trim().replace(/[^a-zA-Z0-9._-]+/g, '_')
  return cleaned || 'COM'
}
