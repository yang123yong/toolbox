// hexUtils.js: 16进制转换工具通用字节清洗、大小端处理与CRC32校验和工具函数

/**
 * 解析并清洗用户输入的 16 进制字符串为字节数组
 * 兼容 0x、\x、空格、逗号、连字符、换行等分隔符
 * @param {string} raw - 原始输入
 * @returns {number[]} 字节数组
 */
/**
 * 校验并解析十六进制文本为字节数组与诊断信息
 */
export function inspectHexInput(raw) {
  if (!raw) {
    return {
      bytes: [],
      cleanHex: '',
      cleanLength: 0,
      invalidChars: [],
      hasInvalidChars: false,
      isOddLength: false,
      errorMessage: '',
      warningMessage: '',
    }
  }
  const stripped = String(raw)
    .replace(/0x|0X|\\x|\\X/g, '')
    .replace(/[\s,\-_:;\r\n\t]/g, '')

  const invalidMatches = stripped.match(/[^0-9a-fA-F]/g) || []
  const invalidChars = [...new Set(invalidMatches)]
  const hasInvalidChars = invalidChars.length > 0

  let cleanHex = stripped.replace(/[^0-9a-fA-F]/g, '')
  const cleanLength = cleanHex.length
  const isOddLength = cleanLength > 0 && cleanLength % 2 !== 0
  if (isOddLength) {
    cleanHex = '0' + cleanHex
  }

  const bytes = []
  for (let i = 0; i < cleanHex.length; i += 2) {
    const val = parseInt(cleanHex.substring(i, i + 2), 16)
    if (!Number.isNaN(val)) {
      bytes.push(val)
    }
  }

  const errorMessage = hasInvalidChars
    ? `检测到非十六进制字符: ${invalidChars.join(' ')}（已忽略无效字符）`
    : ''
  const warningMessage = isOddLength
    ? `十六进制有效字符为奇数位 (${cleanLength} 位)，已自动高位补 0 对齐计算`
    : ''

  return {
    bytes,
    cleanHex,
    cleanLength,
    invalidChars,
    hasInvalidChars,
    isOddLength,
    errorMessage,
    warningMessage,
  }
}

export function parseHexBytes(raw) {
  return inspectHexInput(raw).bytes
}

const INT_TYPE_BOUNDS = {
  int8: { min: -128n, max: 127n, bytes: 1, label: 'Int8 (-128 ~ 127)' },
  uint8: { min: 0n, max: 255n, bytes: 1, label: 'UInt8 (0 ~ 255)' },
  int16: { min: -32768n, max: 32767n, bytes: 2, label: 'Int16 (-32768 ~ 32767)' },
  uint16: { min: 0n, max: 65535n, bytes: 2, label: 'UInt16 (0 ~ 65535)' },
  int32: { min: -2147483648n, max: 2147483647n, bytes: 4, label: 'Int32 (-2147483648 ~ 2147483647)' },
  uint32: { min: 0n, max: 4294967295n, bytes: 4, label: 'UInt32 (0 ~ 4294967295)' },
  int64: {
    min: -9223372036854775808n,
    max: 9223372036854775807n,
    bytes: 8,
    label: 'Int64 (-2^63 ~ 2^63-1)',
  },
  uint64: {
    min: 0n,
    max: 18446744073709551615n,
    bytes: 8,
    label: 'UInt64 (0 ~ 2^64-1)',
  },
}

/** 严格校验十进制字面量与类型范围并编码为字节序列 */
export function encodeNumberToHexBytes(valStr, numType, littleEndian = false) {
  const trimmed = String(valStr ?? '').trim()
  if (!trimmed) {
    return { ok: false, bytes: [], error: '请输入要转换的十进制数值' }
  }

  const intSpec = INT_TYPE_BOUNDS[numType]
  if (intSpec) {
    if (!/^[+-]?\d+$/.test(trimmed)) {
      return { ok: false, bytes: [], error: '请输入有效的十进制整数（不支持小数或非法字符）' }
    }
    const bi = BigInt(trimmed)
    if (bi < intSpec.min || bi > intSpec.max) {
      return { ok: false, bytes: [], error: `数值超出 ${intSpec.label} 范围` }
    }
    const buf = new ArrayBuffer(intSpec.bytes)
    const view = new DataView(buf)
    if (numType === 'int8') view.setInt8(0, Number(bi))
    else if (numType === 'uint8') view.setUint8(0, Number(bi))
    else if (numType === 'int16') view.setInt16(0, Number(bi), littleEndian)
    else if (numType === 'uint16') view.setUint16(0, Number(bi), littleEndian)
    else if (numType === 'int32') view.setInt32(0, Number(bi), littleEndian)
    else if (numType === 'uint32') view.setUint32(0, Number(bi), littleEndian)
    else if (numType === 'int64') view.setBigInt64(0, bi, littleEndian)
    else if (numType === 'uint64') view.setBigUint64(0, bi, littleEndian)
    return { ok: true, bytes: Array.from(new Uint8Array(buf)), error: '' }
  }

  if (numType === 'float32' || numType === 'float64') {
    if (!/^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$/.test(trimmed)) {
      return { ok: false, bytes: [], error: '请输入有效的浮点数字面量' }
    }
    const num = Number(trimmed)
    if (!Number.isFinite(num)) {
      return { ok: false, bytes: [], error: '浮点数超出双精度有效范围' }
    }
    if (numType === 'float32' && !Number.isFinite(Math.fround(num))) {
      return { ok: false, bytes: [], error: '浮点数超出 Float32 有限表示范围' }
    }
    const byteLen = numType === 'float32' ? 4 : 8
    const buf = new ArrayBuffer(byteLen)
    const view = new DataView(buf)
    if (numType === 'float32') view.setFloat32(0, num, littleEndian)
    else view.setFloat64(0, num, littleEndian)
    return { ok: true, bytes: Array.from(new Uint8Array(buf)), error: '' }
  }

  return { ok: false, bytes: [], error: `未知的数据类型: ${numType}` }
}

/**
 * 将字节数组格式化为 16 进制字符串
 * @param {number[]} bytes - 字节数组
 * @param {string} sep - 分隔符 (默认为空格)
 * @param {boolean} upper - 是否大写 (默认 true)
 * @returns {string}
 */
export function bytesToHex(bytes, sep = ' ', upper = true) {
  if (!Array.isArray(bytes) || bytes.length === 0) return ''
  const parts = bytes.map(b => {
    const s = (b & 0xff).toString(16).padStart(2, '0')
    return upper ? s.toUpperCase() : s.toLowerCase()
  })
  return parts.join(sep)
}

// 预计算 IEEE 802.3 CRC32 码表
const crc32Table = (() => {
  const table = new Uint32Array(256)
  for (let i = 0; i < 256; i++) {
    let c = i
    for (let k = 0; k < 8; k++) {
      c = (c & 1) ? (0xedb88320 ^ (c >>> 1)) : (c >>> 1)
    }
    table[i] = c >>> 0
  }
  return table
})()

/**
 * 计算标准 IEEE 802.3 CRC32 校验码
 * @param {number[]} bytes - 字节数组
 * @returns {string} 8 位 16 进制大写字符串
 */
export function calcCrc32(bytes) {
  if (!bytes || bytes.length === 0) return '00000000'
  let crc = 0xffffffff
  for (let i = 0; i < bytes.length; i++) {
    crc = (crc >>> 8) ^ crc32Table[(crc ^ (bytes[i] & 0xff)) & 0xff]
  }
  return ((crc ^ 0xffffffff) >>> 0).toString(16).padStart(8, '0').toUpperCase()
}
