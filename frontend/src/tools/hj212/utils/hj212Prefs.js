// hj212Prefs.js: HJ212 报文工具工作台草稿与偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const HJ212_PREFS_STORAGE_KEY = 'toolbox.hj212.prefs_v1'
export const MAX_SAVED_HJ212_INPUT_LEN = 128 * 1024
export const MAX_SAVED_HJ212_COMPARE_LEN = 256 * 1024

const VALID_TABS = new Set(['parse', 'build', 'crc', 'compare'])
const VALID_ENCODINGS = new Set(['ascii', 'hex'])
const VALID_LENGTH_MODES = new Set(['dec', 'hex'])
const VALID_CP_MODES = new Set(['params', 'raw'])
const VALID_COMPARE_FILTERS = new Set(['all', 'passed', 'failed'])

export const DEFAULT_HJ212_PREFS = {
  activeTab: 'parse',
  parseInput: '',
  parseEncoding: 'ascii',
  build: {
    qn: '',
    st: '32',
    cn: '2011',
    pw: '123456',
    mn: '91330100TEST0001',
    flag: '5',
    cp: 'DataTime=20260914093000;a21001-Rtd=2.1;a21001-Flag=N',
    lengthMode: 'dec',
  },
  cpMode: 'params',
  cpParams: [
    { enabled: true, key: 'DataTime', value: '20260914093000', sep: ';' },
    { enabled: true, key: 'a21001-Rtd', value: '2.1', sep: ';' },
    { enabled: true, key: 'a21001-Flag', value: 'N', sep: ';' },
  ],
  crcInput: '',
  compareInput: '',
  compareFilter: 'all',
}

function normalizeText(val, fallback, maxLen) {
  if (typeof val !== 'string') return fallback
  return val.slice(0, maxLen)
}

function normalizeCpParams(raw) {
  if (!Array.isArray(raw) || raw.length === 0) {
    return structuredClone(DEFAULT_HJ212_PREFS.cpParams)
  }
  const items = raw
    .slice(0, 200)
    .filter((item) => item && typeof item === 'object')
    .map((item) => ({
      enabled: typeof item.enabled === 'boolean' ? item.enabled : true,
      key: typeof item.key === 'string' ? item.key.slice(0, 128) : '',
      value: typeof item.value === 'string' ? item.value.slice(0, 512) : '',
      sep: item.sep === ',' ? ',' : ';',
    }))
  return items.length > 0 ? items : [{ enabled: true, key: '', value: '', sep: ';' }]
}

export function normalizeHj212Prefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_HJ212_PREFS)
  }

  const b = parsed.build && typeof parsed.build === 'object' ? parsed.build : {}
  const d = DEFAULT_HJ212_PREFS.build

  return {
    activeTab: VALID_TABS.has(parsed.activeTab) ? parsed.activeTab : DEFAULT_HJ212_PREFS.activeTab,
    parseInput: normalizeText(parsed.parseInput, DEFAULT_HJ212_PREFS.parseInput, MAX_SAVED_HJ212_INPUT_LEN),
    parseEncoding: VALID_ENCODINGS.has(parsed.parseEncoding) ? parsed.parseEncoding : DEFAULT_HJ212_PREFS.parseEncoding,
    build: {
      qn: normalizeText(b.qn, d.qn, 64),
      st: normalizeText(b.st, d.st, 32),
      cn: normalizeText(b.cn, d.cn, 32),
      pw: normalizeText(b.pw, d.pw, 64),
      mn: normalizeText(b.mn, d.mn, 128),
      flag: normalizeText(b.flag, d.flag, 32),
      cp: normalizeText(b.cp, d.cp, MAX_SAVED_HJ212_INPUT_LEN),
      lengthMode: VALID_LENGTH_MODES.has(b.lengthMode) ? b.lengthMode : d.lengthMode,
    },
    cpMode: VALID_CP_MODES.has(parsed.cpMode) ? parsed.cpMode : DEFAULT_HJ212_PREFS.cpMode,
    cpParams: normalizeCpParams(parsed.cpParams),
    crcInput: normalizeText(parsed.crcInput, DEFAULT_HJ212_PREFS.crcInput, MAX_SAVED_HJ212_INPUT_LEN),
    compareInput: normalizeText(parsed.compareInput, DEFAULT_HJ212_PREFS.compareInput, MAX_SAVED_HJ212_COMPARE_LEN),
    compareFilter: VALID_COMPARE_FILTERS.has(parsed.compareFilter)
      ? parsed.compareFilter
      : DEFAULT_HJ212_PREFS.compareFilter,
  }
}

export function loadHj212Prefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(HJ212_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_HJ212_PREFS)
    return normalizeHj212Prefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_HJ212_PREFS)
  }
}

export function saveHj212Prefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadHj212Prefs()
  const merged = {
    ...current,
    ...patch,
    build: patch.build ? { ...current.build, ...patch.build } : current.build,
    cpParams: Array.isArray(patch.cpParams) ? patch.cpParams : current.cpParams,
  }
  const next = normalizeHj212Prefs(merged)
  writeStorage('hj212', HJ212_PREFS_STORAGE_KEY, JSON.stringify(next))
}
