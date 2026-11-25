// sqliteStore.js: Frontend <-> toolbox.db (SQLite) bootstrap, one-time migration & async write mirror

const MIGRATION_KEY = 'localstorage_v1'
const SQL_HISTORY_MODULE = 'sql_history'
const LEGACY_SQL_HISTORY_KEY = 'toolbox_db_sql_history'

export const SQLITE_SKIP_KEYS = new Set([
  'toolbox.ssh.hosts_v1',
  'toolbox_database_bookmarks',
  'toolbox_redis_bookmarks',
])

const lastKnownKV = new Map()
const pendingWrites = new Map()
let bootstrapPromise = null

function getLocalStorage() {
  return globalThis.localStorage || (typeof window !== 'undefined' ? window.localStorage : null)
}

function getAppApi() {
  return globalThis.window?.go?.main?.App || null
}

function isMigratableLocalKey(key) {
  if (!key || SQLITE_SKIP_KEYS.has(key) || key === LEGACY_SQL_HISTORY_KEY) return false
  return key.startsWith('toolbox') || key.startsWith('tb_apifox_') || key.startsWith('yhy_pet_')
}

export function isSQLiteBackendAvailable() {
  const api = getAppApi()
  return Boolean(api && typeof api.GetConfigSnapshot === 'function' && typeof api.SetConfigItem === 'function')
}

function collectLegacyKV(ls) {
  const items = {}
  if (!ls) return items
  for (let i = 0; i < ls.length; i++) {
    const key = ls.key(i)
    if (!isMigratableLocalKey(key)) continue
    const val = ls.getItem(key)
    if (typeof val === 'string') {
      items[key] = val
    }
  }
  return items
}

export function buildHistoryRows(module, items, { limit = 200, timestampField = 'timestamp', stripDbId = false } = {}) {
  if (!Array.isArray(items) || !module) return []
  const now = Date.now()
  return items
    .filter((item) => item && typeof item === 'object')
    .slice(0, limit)
    .map((item, idx) => {
      const payloadObj = stripDbId && '_dbId' in item ? (({ _dbId, ...rest }) => rest)(item) : item
      return {
        id: 0,
        module,
        itemId: String(item.id || ''),
        payload: JSON.stringify(payloadObj),
        createdAt: Number(item[timestampField]) || (now - idx),
      }
    })
}

export function parseHistoryPage(page, { attachDbId = false } = {}) {
  const rows = Array.isArray(page?.items) ? page.items : []
  return rows
    .map((row) => {
      try {
        const parsed = JSON.parse(row.payload)
        if (!parsed || typeof parsed !== 'object') return null
        return attachDbId ? { ...parsed, _dbId: row.id } : parsed
      } catch {
        return null
      }
    })
    .filter(Boolean)
}

async function migrateLegacySqlHistoryIfNeeded(api, ls) {
  if (!ls || typeof api?.GetToolHistory !== 'function' || typeof api?.ReplaceToolHistory !== 'function') {
    return
  }
  try {
    const raw = ls.getItem(LEGACY_SQL_HISTORY_KEY)
    if (!raw) return
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed) || parsed.length === 0) return

    const existing = await api.GetToolHistory(SQL_HISTORY_MODULE, '', 1, 0)
    if ((existing?.total || 0) > 0) return

    const rows = buildHistoryRows(SQL_HISTORY_MODULE, parsed, { limit: 500, timestampField: 'timestamp' })
    if (rows.length > 0) {
      await api.ReplaceToolHistory(SQL_HISTORY_MODULE, rows)
    }
  } catch (err) {
    console.warn('迁移 legacy SQL 历史到 SQLite 失败:', err)
  }
}

/**
 * Bootstraps localStorage <-> toolbox.db synchronization once on startup.
 * 1. Migrates existing localStorage keys into kv_store once (idempotent via meta_migrations).
 * 2. Migrates legacy SQL history into history_records if empty.
 * 3. Hydrates localStorage mirror from SQLite snapshot so synchronous tool readers stay up to date.
 */
export async function bootstrapSQLiteStore({ force = false, clearMissing = false } = {}) {
  if (bootstrapPromise && !force) {
    return bootstrapPromise
  }

  bootstrapPromise = (async () => {
    const api = getAppApi()
    const ls = getLocalStorage()
    if (!api || typeof api.GetConfigSnapshot !== 'function') {
      return { available: false, migrated: false, keysCount: 0 }
    }

    let migrated = false
    try {
      if (force) {
        lastKnownKV.clear()
      }
      if (typeof api.MigrateLocalConfigBatch === 'function' && !force) {
        const legacyItems = collectLegacyKV(ls)
        migrated = Boolean(await api.MigrateLocalConfigBatch(MIGRATION_KEY, legacyItems))
      }

      if (!force) {
        await migrateLegacySqlHistoryIfNeeded(api, ls)
      }

      const snapshot = await api.GetConfigSnapshot()
      if (snapshot && typeof snapshot === 'object') {
        if (clearMissing && ls) {
          const toRemove = []
          for (let i = 0; i < ls.length; i++) {
            const k = ls.key(i)
            if (isMigratableLocalKey(k) && !(k in snapshot)) {
              toRemove.push(k)
            }
          }
          toRemove.forEach((k) => {
            try { ls.removeItem(k) } catch {}
          })
        }
        let count = 0
        for (const [key, value] of Object.entries(snapshot)) {
          if (!key || SQLITE_SKIP_KEYS.has(key) || typeof value !== 'string') continue
          lastKnownKV.set(key, value)
          count++
          try {
            if (ls && ls.getItem(key) !== value) {
              ls.setItem(key, value)
            }
          } catch (e) {
            // Ignore renderer quota errors; SQLite holds authoritative copy
          }
        }
        return { available: true, migrated, keysCount: count }
      }
    } catch (err) {
      console.warn('初始化 SQLite 配置中心失败，降级使用 localStorage:', err)
    }

    return { available: false, migrated: false, keysCount: 0 }
  })()

  return bootstrapPromise
}

/**
 * Queues a serialized per-key write to toolbox.db so rapid reactive updates stay ordered.
 */
export function syncKVToSQLite(key, value) {
  if (!key || SQLITE_SKIP_KEYS.has(key) || key === LEGACY_SQL_HISTORY_KEY) {
    return Promise.resolve(false)
  }
  const strVal = String(value ?? '')
  if (lastKnownKV.get(key) === strVal) {
    return Promise.resolve(true)
  }

  const api = getAppApi()
  if (!api || typeof api.SetConfigItem !== 'function') {
    return Promise.resolve(false)
  }

  lastKnownKV.set(key, strVal)
  const prev = pendingWrites.get(key) || Promise.resolve()
  const task = prev
    .catch(() => {})
    .then(() => api.SetConfigItem(key, strVal))
    .then(() => true)
    .catch((err) => {
      if (lastKnownKV.get(key) === strVal) {
        lastKnownKV.delete(key)
      }
      console.warn(`写入 SQLite 配置键 ${key} 失败:`, err)
      return false
    })
    .finally(() => {
      if (pendingWrites.get(key) === task) {
        pendingWrites.delete(key)
      }
    })

  pendingWrites.set(key, task)
  return task
}

export function deleteKVFromSQLite(key) {
  if (!key || SQLITE_SKIP_KEYS.has(key)) {
    return Promise.resolve(false)
  }
  lastKnownKV.delete(key)
  const api = getAppApi()
  if (!api || typeof api.DeleteConfigItem !== 'function') {
    return Promise.resolve(false)
  }
  const prev = pendingWrites.get(key) || Promise.resolve()
  const task = prev
    .catch(() => {})
    .then(() => api.DeleteConfigItem(key))
    .then(() => true)
    .catch((err) => {
      console.warn(`删除 SQLite 配置键 ${key} 失败:`, err)
      return false
    })
    .finally(() => {
      if (pendingWrites.get(key) === task) {
        pendingWrites.delete(key)
      }
    })
  pendingWrites.set(key, task)
  return task
}

export async function readKVFromSQLite(key) {
  const api = getAppApi()
  if (!api || typeof api.GetConfigValue !== 'function') return ''
  try {
    const val = await api.GetConfigValue(key)
    if (val) {
      lastKnownKV.set(key, val)
    }
    return val || ''
  } catch {
    return ''
  }
}

let lastRefreshAt = 0

/**
 * Pulls latest snapshot from toolbox.db (e.g. on window focus) so sibling standalone
 * or pet windows automatically pick up preference/config updates made in another process.
 */
export async function refreshSQLiteSnapshot({ minIntervalMs = 2000 } = {}) {
  const now = Date.now()
  if (now - lastRefreshAt < minIntervalMs) {
    return { changedKeys: [] }
  }
  const api = getAppApi()
  const ls = getLocalStorage()
  if (!api || typeof api.GetConfigSnapshot !== 'function') {
    return { changedKeys: [] }
  }
  lastRefreshAt = now
  try {
    const snapshot = await api.GetConfigSnapshot()
    if (!snapshot || typeof snapshot !== 'object') {
      return { changedKeys: [] }
    }
    const changedKeys = []
    for (const [key, value] of Object.entries(snapshot)) {
      if (!key || SQLITE_SKIP_KEYS.has(key) || typeof value !== 'string') continue
      if (lastKnownKV.get(key) !== value) {
        lastKnownKV.set(key, value)
        changedKeys.push(key)
      }
      try {
        if (ls && ls.getItem(key) !== value) {
          ls.setItem(key, value)
        }
      } catch {}
    }
    return { changedKeys }
  } catch {
    return { changedKeys: [] }
  }
}
