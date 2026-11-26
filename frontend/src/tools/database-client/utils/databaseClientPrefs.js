// databaseClientPrefs.js: database-client 连接树过滤与表格列宽偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const DATABASE_CLIENT_PREFS_STORAGE_KEY = 'toolbox.database_client.prefs_v1'
export const MAX_SAVED_COL_WIDTHS = 200

export const DEFAULT_DATABASE_CLIENT_PREFS = {
  connectionFilter: '',
  tableColWidths: {},
}

export function normalizeTableColWidths(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return {}
  const entries = Object.entries(raw)
    .filter(([k, v]) => typeof k === 'string' && k && Number.isFinite(Number(v)) && Number(v) >= 60 && Number(v) <= 2000)
    .slice(-MAX_SAVED_COL_WIDTHS)
  return Object.fromEntries(entries.map(([k, v]) => [k, Math.round(Number(v))]))
}

export function normalizeDatabaseClientPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { connectionFilter: '', tableColWidths: {} }
  }
  return {
    connectionFilter: typeof parsed.connectionFilter === 'string' ? parsed.connectionFilter : '',
    tableColWidths: normalizeTableColWidths(parsed.tableColWidths),
  }
}

export function loadDatabaseClientPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(DATABASE_CLIENT_PREFS_STORAGE_KEY)
    if (!raw) return normalizeDatabaseClientPrefs(null)
    return normalizeDatabaseClientPrefs(JSON.parse(raw))
  } catch {
    return normalizeDatabaseClientPrefs(null)
  }
}

export function saveDatabaseClientPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeDatabaseClientPrefs({ ...loadDatabaseClientPrefs(), ...patch })
  writeStorage('database-client', DATABASE_CLIENT_PREFS_STORAGE_KEY, JSON.stringify(next))
}
