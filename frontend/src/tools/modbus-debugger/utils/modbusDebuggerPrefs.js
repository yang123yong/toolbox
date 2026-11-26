// modbusDebuggerPrefs.js: Modbus 报文助手工作台偏好持久化（写入 toolbox.db）与纯格式化辅助函数
import { writeStorage } from '../../../utils/storage.js'

export const MODBUS_PREFS_STORAGE_KEY = 'toolbox.modbus_debugger.prefs_v1'
export const MAX_SAVED_MODBUS_HEX_LEN = 32 * 1024

const VALID_TABS = new Set(['parse', 'build', 'crc'])
const VALID_PROTOCOLS = new Set(['rtu', 'tcp'])
const VALID_FUNC_CODES = new Set([1, 2, 3, 4, 5, 6, 15, 16])

export const DEFAULT_MODBUS_PREFS = {
  activeTab: 'parse',
  parseProtocol: 'rtu',
  rawHexInput: '01 03 04 01 02 03 04 5B 32',
  build: {
    protocol: 'rtu',
    slaveId: 1,
    funcCode: 3,
    startAddr: 0,
    count: 2,
    writeValues: '0102 0304',
    transId: 1,
  },
  crcInput: '01 03 00 00 00 02',
}

function clampInt(val, min, max, fallback) {
  const num = Number(val)
  if (!Number.isInteger(num) || num < min || num > max) return fallback
  return num
}

function normalizeStr(val, fallback, maxLen) {
  if (typeof val !== 'string') return fallback
  return val.slice(0, maxLen)
}

export function normalizeModbusPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_MODBUS_PREFS)
  }

  const b = parsed.build && typeof parsed.build === 'object' ? parsed.build : {}
  const d = DEFAULT_MODBUS_PREFS.build
  const fc = Number(b.funcCode)

  return {
    activeTab: VALID_TABS.has(parsed.activeTab) ? parsed.activeTab : DEFAULT_MODBUS_PREFS.activeTab,
    parseProtocol: VALID_PROTOCOLS.has(parsed.parseProtocol) ? parsed.parseProtocol : DEFAULT_MODBUS_PREFS.parseProtocol,
    rawHexInput: normalizeStr(parsed.rawHexInput, DEFAULT_MODBUS_PREFS.rawHexInput, MAX_SAVED_MODBUS_HEX_LEN),
    build: {
      protocol: VALID_PROTOCOLS.has(b.protocol) ? b.protocol : d.protocol,
      slaveId: clampInt(b.slaveId, 0, 255, d.slaveId),
      funcCode: VALID_FUNC_CODES.has(fc) ? fc : d.funcCode,
      startAddr: clampInt(b.startAddr, 0, 65535, d.startAddr),
      count: clampInt(b.count, 1, 2000, d.count),
      writeValues: normalizeStr(b.writeValues, d.writeValues, MAX_SAVED_MODBUS_HEX_LEN),
      transId: clampInt(b.transId, 0, 65535, d.transId),
    },
    crcInput: normalizeStr(parsed.crcInput, DEFAULT_MODBUS_PREFS.crcInput, MAX_SAVED_MODBUS_HEX_LEN),
  }
}

export function loadModbusDebuggerPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(MODBUS_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_MODBUS_PREFS)
    return normalizeModbusPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_MODBUS_PREFS)
  }
}

export function saveModbusDebuggerPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadModbusDebuggerPrefs()
  const merged = {
    ...current,
    ...patch,
    build: patch.build ? { ...current.build, ...patch.build } : current.build,
  }
  const next = normalizeModbusPrefs(merged)
  try {
    writeStorage('modbus-debugger', MODBUS_PREFS_STORAGE_KEY, JSON.stringify(next))
  } catch {
    // 兼容非浏览器单元测试环境
  }
}

// 依据功能码与起始地址生成传统 PLC 5 位地址助记符（0xxxx/1xxxx/3xxxx/4xxxx）
export function getModbusPlcAlias(funcCode, startAddr) {
  const addr = Number(startAddr)
  if (!Number.isInteger(addr) || addr < 0 || addr > 65535) return ''
  const offset = (addr + 1).toString().padStart(4, '0')
  switch (Number(funcCode)) {
    case 1:
    case 5:
    case 15:
      return `0${offset}`
    case 2:
      return `1${offset}`
    case 4:
      return `3${offset}`
    case 3:
    case 6:
    case 16:
      return `4${offset}`
    default:
      return ''
  }
}

// 规范化并去掉所有分隔符，返回大写紧凑十六进制
export function formatCompactHex(hexStr) {
  return String(hexStr || '')
    .replace(/0x/gi, '')
    .replace(/[\s,;\-_]+/g, '')
    .toUpperCase()
}

// 按每字节空格重新格式化十六进制串
export function formatSpacedHex(hexStr) {
  const compact = formatCompactHex(hexStr)
  if (!compact) return ''
  return compact.match(/.{1,2}/g)?.join(' ') || ''
}

// 剥离 RTU 报文末尾 2 字节 CRC（少于 3 字节返回原规范化串）
export function stripRtuCrcHex(hexStr) {
  const compact = formatCompactHex(hexStr)
  if (compact.length <= 4) return formatSpacedHex(compact)
  return formatSpacedHex(compact.slice(0, -4))
}

// 导出寄存器表 CSV 文本
export function formatRegistersCsv(registers) {
  if (!Array.isArray(registers) || registers.length === 0) return ''
  const header = 'Index,Address,Hex,Uint16,Int16,Uint32_ABCD,Int32_ABCD,Float32_ABCD,Float32_CDAB,Binary'
  const rows = registers.map((r) => [
    r.index ?? '',
    r.address ?? '',
    `0x${r.hexStr || ''}`,
    r.uint16Val ?? '',
    r.int16Val ?? '',
    r.hasFloat ? (r.uint32Abcd ?? '') : '',
    r.hasFloat ? (r.int32Abcd ?? '') : '',
    r.hasFloat ? (r.float32AbcdText ?? r.float32Abcd ?? '') : '',
    r.hasFloat ? (r.float32CdabText ?? r.float32Cdab ?? '') : '',
    r.binaryStr ?? '',
  ].join(','))
  return [header, ...rows].join('\n')
}
