// w200pWatchPrefs.js: W200P 腕表协议工具工作台偏好持久化（写入 toolbox.db）与纯位掩码辅助函数
import { writeStorage } from '../../../utils/storage.js'

export const W200P_PREFS_STORAGE_KEY = 'toolbox.w200p_watch.prefs_v1'
export const MAX_SAVED_W200P_HEX_LEN = 32 * 1024

const VALID_TABS = new Set(['parse', 'build'])
const VALID_MSG_TYPES = new Set(['F9', '02', 'B5', '03', '32', 'C3', 'FF', '28', 'CE'])
const VALID_NS = new Set(['N', 'S'])
const VALID_EW = new Set(['E', 'W'])
const VALID_GPS_STATUS = new Set(['A', 'V'])

export const WARN_BITFIELD_FLAGS = [
  { bit: 1, hex: '0x0001', label: '低电量' },
  { bit: 2, hex: '0x0002', label: 'SOS 报警' },
  { bit: 4, hex: '0x0004', label: '关机' },
  { bit: 16, hex: '0x0010', label: '脱落报警' },
  { bit: 128, hex: '0x0080', label: 'SOS 取消' },
  { bit: 256, hex: '0x0100', label: '设备佩戴' },
  { bit: 16384, hex: '0x4000', label: '跌落报警' },
]

export const DEFAULT_W200P_PREFS = {
  currentTab: 'parse',
  parseInput: 'bdf9010300006400009404000028f2cd5f03',
  build: {
    msgType: 'F9',
    batType: 1,
    batVolt: 3,
    signalType: 0,
    signalStrength: 100,
    otherType: 0,
    stepNum: 1172,
    timestamp: 0,
    warnBitfield: 16384,
    lon: 113.914233,
    lat: 22.58461,
    northSouth: 'N',
    eastWest: 'E',
    gpsStatus: 'A',
    bpHigh: 116,
    bpLow: 81,
    hrs: 83,
    spo2: 98,
    wristTemp: 33.1,
    bodyTemp: 36.5,
    healthBat: 4,
    healthSig: 100,
    chargeStatus: 0,
    calibTime: '2026-09-15 17:20:00',
    seqId: 3,
    textContent: 'hello,world',
    ceType: 2,
    ceValid: 0,
    ceBody: '0300000500',
  },
}

function toFiniteInt(val, min, max, fallback) {
  const n = Number(val)
  if (!Number.isFinite(n)) return fallback
  const i = Math.trunc(n)
  if (i < min || i > max) return fallback
  return i
}

function toFiniteFloat(val, min, max, fallback) {
  const n = Number(val)
  if (!Number.isFinite(n) || n < min || n > max) return fallback
  return n
}

function normalizeStr(val, fallback, maxLen) {
  if (typeof val !== 'string') return fallback
  return val.slice(0, maxLen)
}

export function normalizeW200pPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_W200P_PREFS)
  }
  const b = parsed.build && typeof parsed.build === 'object' ? parsed.build : {}
  const d = DEFAULT_W200P_PREFS.build

  return {
    currentTab: VALID_TABS.has(parsed.currentTab) ? parsed.currentTab : DEFAULT_W200P_PREFS.currentTab,
    parseInput: normalizeStr(parsed.parseInput, DEFAULT_W200P_PREFS.parseInput, MAX_SAVED_W200P_HEX_LEN),
    build: {
      msgType: VALID_MSG_TYPES.has(b.msgType) ? b.msgType : d.msgType,
      batType: toFiniteInt(b.batType, 0, 255, d.batType),
      batVolt: toFiniteInt(b.batVolt, 0, 65535, d.batVolt),
      signalType: toFiniteInt(b.signalType, 0, 255, d.signalType),
      signalStrength: toFiniteInt(b.signalStrength, -32768, 32767, d.signalStrength),
      otherType: toFiniteInt(b.otherType, 0, 255, d.otherType),
      stepNum: toFiniteInt(b.stepNum, 0, 4294967295, d.stepNum),
      timestamp: toFiniteInt(b.timestamp, 0, 4294967295, d.timestamp),
      warnBitfield: toFiniteInt(b.warnBitfield, 0, 65535, d.warnBitfield),
      lon: toFiniteFloat(b.lon, -180, 180, d.lon),
      lat: toFiniteFloat(b.lat, -90, 90, d.lat),
      northSouth: VALID_NS.has(b.northSouth) ? b.northSouth : d.northSouth,
      eastWest: VALID_EW.has(b.eastWest) ? b.eastWest : d.eastWest,
      gpsStatus: VALID_GPS_STATUS.has(b.gpsStatus) ? b.gpsStatus : d.gpsStatus,
      bpHigh: toFiniteInt(b.bpHigh, 0, 255, d.bpHigh),
      bpLow: toFiniteInt(b.bpLow, 0, 255, d.bpLow),
      hrs: toFiniteInt(b.hrs, 0, 255, d.hrs),
      spo2: toFiniteInt(b.spo2, 0, 255, d.spo2),
      wristTemp: toFiniteFloat(b.wristTemp, 0, 100, d.wristTemp),
      bodyTemp: toFiniteFloat(b.bodyTemp, 0, 100, d.bodyTemp),
      healthBat: toFiniteInt(b.healthBat, 0, 255, d.healthBat),
      healthSig: toFiniteInt(b.healthSig, 0, 255, d.healthSig),
      chargeStatus: toFiniteInt(b.chargeStatus, 0, 255, d.chargeStatus),
      calibTime: normalizeStr(b.calibTime, d.calibTime, 64),
      seqId: toFiniteInt(b.seqId, 0, 4294967295, d.seqId),
      textContent: normalizeStr(b.textContent, d.textContent, 1024),
      ceType: toFiniteInt(b.ceType, 0, 255, d.ceType),
      ceValid: toFiniteInt(b.ceValid, 0, 255, d.ceValid),
      ceBody: normalizeStr(b.ceBody, d.ceBody, 2048),
    },
  }
}

export function loadW200pWatchPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(W200P_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_W200P_PREFS)
    return normalizeW200pPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_W200P_PREFS)
  }
}

export function saveW200pWatchPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadW200pWatchPrefs()
  const merged = {
    ...current,
    ...patch,
    build: patch.build ? { ...current.build, ...patch.build } : current.build,
  }
  const next = normalizeW200pPrefs(merged)
  try {
    writeStorage('w200p-watch', W200P_PREFS_STORAGE_KEY, JSON.stringify(next))
  } catch {
    // 兼容非浏览器单元测试环境
  }
}

export function isWarnBitSet(mask, bit) {
  return ((Number(mask) || 0) & Number(bit)) !== 0
}

export function toggleWarnBit(mask, bit) {
  return (Number(mask) || 0) ^ Number(bit)
}

export function formatSpacedWatchHex(raw) {
  const cleaned = String(raw || '')
    .replace(/0x/gi, '')
    .replace(/[\s,;]+/g, '')
    .toUpperCase()
  if (!cleaned || !/^[0-9A-F]+$/.test(cleaned)) {
    return String(raw || '').trim()
  }
  return cleaned.match(/.{1,2}/g)?.join(' ') || cleaned
}
