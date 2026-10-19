// hexUtils.js: 16进制转换工具通用字节清洗、大小端处理与CRC32校验和工具函数

/**
 * 解析并清洗用户输入的 16 进制字符串为字节数组
 * 兼容 0x、\x、空格、逗号、连字符、换行等分隔符
 * @param {string} raw - 原始输入
 * @returns {number[]} 字节数组
 */
export function parseHexBytes(raw) {
  if (!raw) return []
  let s = String(raw)
    .replace(/0x|0X|\\x|\\X/g, '')
    .replace(/[\s,\-_:;\r\n\t]/g, '')
  if (s.length % 2 !== 0) {
    s = '0' + s
  }
  const bytes = []
  for (let i = 0; i < s.length; i += 2) {
    const val = parseInt(s.substring(i, i + 2), 16)
    if (!isNaN(val)) {
      bytes.push(val)
    }
  }
  return bytes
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
