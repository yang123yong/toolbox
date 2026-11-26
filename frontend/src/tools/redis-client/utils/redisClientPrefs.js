// redisClientPrefs.js: redis-client 浏览参数、视图模式与 CLI 历史持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const REDIS_CLIENT_PREFS_STORAGE_KEY = 'toolbox.redis_client.prefs_v1'
export const VALID_JSON_VIEW_MODES = ['tree', 'code']
export const MAX_CLI_HISTORY = 100

export const DEFAULT_REDIS_CLIENT_PREFS = {
  scanPattern: '*',
  scanCount: 200,
  isTreeView: true,
  autoRefreshInterval: 3,
  jsonViewMode: 'tree',
  cliHistory: [],
}

function clampInt(val, min, max, fallback) {
  const n = Number(val)
  if (!Number.isFinite(n)) return fallback
  const r = Math.trunc(n)
  if (r < min || r > max) return fallback
  return r
}

export function normalizeRedisClientPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { ...DEFAULT_REDIS_CLIENT_PREFS, cliHistory: [] }
  }
  const history = Array.isArray(parsed.cliHistory)
    ? parsed.cliHistory
        .filter((item) => typeof item === 'string' && item.trim() !== '')
        .slice(-MAX_CLI_HISTORY)
    : []
  return {
    scanPattern: typeof parsed.scanPattern === 'string' && parsed.scanPattern.trim()
      ? parsed.scanPattern
      : DEFAULT_REDIS_CLIENT_PREFS.scanPattern,
    scanCount: clampInt(parsed.scanCount, 10, 5000, DEFAULT_REDIS_CLIENT_PREFS.scanCount),
    isTreeView: typeof parsed.isTreeView === 'boolean' ? parsed.isTreeView : DEFAULT_REDIS_CLIENT_PREFS.isTreeView,
    autoRefreshInterval: clampInt(parsed.autoRefreshInterval, 1, 300, DEFAULT_REDIS_CLIENT_PREFS.autoRefreshInterval),
    jsonViewMode: VALID_JSON_VIEW_MODES.includes(parsed.jsonViewMode)
      ? parsed.jsonViewMode
      : DEFAULT_REDIS_CLIENT_PREFS.jsonViewMode,
    cliHistory: history,
  }
}

export function loadRedisClientPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(REDIS_CLIENT_PREFS_STORAGE_KEY)
    if (!raw) return normalizeRedisClientPrefs(null)
    return normalizeRedisClientPrefs(JSON.parse(raw))
  } catch {
    return normalizeRedisClientPrefs(null)
  }
}

export function saveRedisClientPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeRedisClientPrefs({ ...loadRedisClientPrefs(), ...patch })
  writeStorage('redis-client', REDIS_CLIENT_PREFS_STORAGE_KEY, JSON.stringify(next))
}
