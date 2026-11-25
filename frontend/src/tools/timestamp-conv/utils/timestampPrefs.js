// timestampPrefs.js: timestamp-conv 偏好持久化（写入 toolbox.db）与日期输入格式化辅助函数
import { writeStorage } from '../../../utils/storage.js'

export const TS_PREFS_STORAGE_KEY = 'toolbox.timestamp_conv.prefs_v1'

export const DEFAULT_TS_PREFS = {
  unit: 'auto',
  tsTimezone: 'local',
  dateTimezone: 'local',
}

export function loadTimestampPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(TS_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_TS_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_TS_PREFS }
    return { ...DEFAULT_TS_PREFS, ...parsed }
  } catch {
    return { ...DEFAULT_TS_PREFS }
  }
}

export function saveTimestampPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadTimestampPrefs(), ...patch }
  writeStorage('timestamp-conv', TS_PREFS_STORAGE_KEY, JSON.stringify(next))
}

export function formatDateTimeInput(date, includeMs = false) {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  const hh = String(date.getHours()).padStart(2, '0')
  const mm = String(date.getMinutes()).padStart(2, '0')
  const ss = String(date.getSeconds()).padStart(2, '0')
  const base = `${y}-${m}-${d} ${hh}:${mm}:${ss}`
  if (!includeMs) return base
  return `${base}.${String(date.getMilliseconds()).padStart(3, '0')}`
}

export const UNIT_LABELS = {
  s: '秒 (s · 10位)',
  ms: '毫秒 (ms · 13位)',
  us: '微秒 (µs · 16位)',
  ns: '纳秒 (ns · 19位)',
}
