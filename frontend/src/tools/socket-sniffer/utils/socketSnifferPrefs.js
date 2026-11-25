// socketSnifferPrefs.js: socket-sniffer 网卡/过滤规则/视图偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const SOCKET_SNIFFER_PREFS_STORAGE_KEY = 'toolbox.socket_sniffer.prefs_v1'

export const VALID_FILTER_MODES = ['include', 'exclude']
export const VALID_MATCH_MODES = ['specific', 'anywhere']
export const VALID_LOGIC_OPS = ['or', 'and']
export const VALID_PAYLOAD_FORMATS = ['text', 'hex']

export function createEmptySlot() {
  return { offsetHex: '0x0000', offset: 0, hexData: '', textData: '', length: 0 }
}

export function createDefaultFilter() {
  return {
    portFilter: {
      enabled: false,
      mode: 'include',
      rules: [],
    },
    dataBlockFilter: {
      enabled: false,
      matchMode: 'specific',
      items: [createEmptySlot(), createEmptySlot(), createEmptySlot()],
      op1: 'or',
      op2: 'or',
    },
  }
}

export const DEFAULT_SOCKET_SNIFFER_PREFS = {
  chosenNicIP: '',
  autoScroll: true,
  showBinaryData: true,
  showTextData: true,
  payloadViewFormat: 'text',
  filter: createDefaultFilter(),
}

function normalizePortRule(rule, idx) {
  if (!rule || typeof rule !== 'object') return null
  const start = parseInt(rule.start, 10)
  if (!Number.isFinite(start) || start < 1 || start > 65535) return null
  let end = parseInt(rule.end, 10)
  if (!Number.isFinite(end) || end < start || end > 65535) {
    end = start
  }
  const isRange = Boolean(rule.isRange) && end > start
  return {
    id: typeof rule.id === 'string' && rule.id ? rule.id : `p_restored_${idx}_${start}`,
    start,
    end,
    isRange,
    label: typeof rule.label === 'string' && rule.label ? rule.label : (isRange ? `${start}-${end}` : String(start)),
  }
}

function normalizeSlot(slot) {
  if (!slot || typeof slot !== 'object') return createEmptySlot()
  const offset = Number.isFinite(Number(slot.offset)) && Number(slot.offset) >= 0
    ? Math.trunc(Number(slot.offset))
    : 0
  const length = Number.isFinite(Number(slot.length)) && Number(slot.length) >= 0
    ? Math.trunc(Number(slot.length))
    : 0
  return {
    offsetHex: typeof slot.offsetHex === 'string' && slot.offsetHex.trim() ? slot.offsetHex : '0x0000',
    offset,
    hexData: typeof slot.hexData === 'string' ? slot.hexData : '',
    textData: typeof slot.textData === 'string' ? slot.textData : '',
    length,
  }
}

export function normalizeSnifferFilter(raw) {
  const def = createDefaultFilter()
  if (!raw || typeof raw !== 'object') return def

  const pf = raw.portFilter && typeof raw.portFilter === 'object' ? raw.portFilter : {}
  const rules = Array.isArray(pf.rules)
    ? pf.rules.map((r, i) => normalizePortRule(r, i)).filter(Boolean)
    : []

  const dbf = raw.dataBlockFilter && typeof raw.dataBlockFilter === 'object' ? raw.dataBlockFilter : {}
  const rawItems = Array.isArray(dbf.items) ? dbf.items : []
  const items = [0, 1, 2].map((i) => normalizeSlot(rawItems[i]))

  return {
    portFilter: {
      enabled: Boolean(pf.enabled) && rules.length > 0,
      mode: VALID_FILTER_MODES.includes(pf.mode) ? pf.mode : 'include',
      rules,
    },
    dataBlockFilter: {
      enabled: Boolean(dbf.enabled) && items.some((it) => it.length > 0 || it.hexData.trim() || it.textData.trim()),
      matchMode: VALID_MATCH_MODES.includes(dbf.matchMode) ? dbf.matchMode : 'specific',
      items,
      op1: VALID_LOGIC_OPS.includes(dbf.op1) ? dbf.op1 : 'or',
      op2: VALID_LOGIC_OPS.includes(dbf.op2) ? dbf.op2 : 'or',
    },
  }
}

export function normalizeSocketSnifferPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return {
      ...DEFAULT_SOCKET_SNIFFER_PREFS,
      filter: createDefaultFilter(),
    }
  }
  return {
    chosenNicIP: typeof parsed.chosenNicIP === 'string' ? parsed.chosenNicIP : '',
    autoScroll: typeof parsed.autoScroll === 'boolean' ? parsed.autoScroll : true,
    showBinaryData: typeof parsed.showBinaryData === 'boolean' ? parsed.showBinaryData : true,
    showTextData: typeof parsed.showTextData === 'boolean' ? parsed.showTextData : true,
    payloadViewFormat: VALID_PAYLOAD_FORMATS.includes(parsed.payloadViewFormat) ? parsed.payloadViewFormat : 'text',
    filter: normalizeSnifferFilter(parsed.filter),
  }
}

export function loadSocketSnifferPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(SOCKET_SNIFFER_PREFS_STORAGE_KEY)
    if (!raw) return normalizeSocketSnifferPrefs(null)
    return normalizeSocketSnifferPrefs(JSON.parse(raw))
  } catch {
    return normalizeSocketSnifferPrefs(null)
  }
}

export function saveSocketSnifferPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeSocketSnifferPrefs({ ...loadSocketSnifferPrefs(), ...patch })
  writeStorage('socket-sniffer', SOCKET_SNIFFER_PREFS_STORAGE_KEY, JSON.stringify(next))
}
