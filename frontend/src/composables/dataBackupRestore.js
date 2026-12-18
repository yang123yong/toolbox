// dataBackupRestore.js: 将解密后的备份数据按模块暂存写入目标存储（支持覆盖与增量合并）
import { STORAGE_KEYS, safeJsonParse } from './dataBackupSchema.js'

export function stageRestoreData(data, { mode = 'merge', selectedModules = [] }, storage) {
  if (!data || typeof data !== 'object') {
    throw new Error('恢复数据为空或无效')
  }

  const modulesToRestore = selectedModules.length > 0 ? selectedModules : Object.keys(data)
  const set = new Set(modulesToRestore)

  // 1. SSH 恢复
  if (set.has('ssh') && data.ssh) {
    if (mode === 'overwrite') {
      if (data.ssh.hosts) storage.setItem(STORAGE_KEYS.SSH_HOSTS, JSON.stringify(data.ssh.hosts))
      if (data.ssh.snippets) storage.setItem(STORAGE_KEYS.SSH_SNIPPETS, JSON.stringify(data.ssh.snippets))
      if (data.ssh.collapsedGroups) storage.setItem(STORAGE_KEYS.SSH_COLLAPSED_GROUPS, JSON.stringify(data.ssh.collapsedGroups))
    } else {
      // 增量合并
      const currHosts = safeJsonParse(storage.getItem(STORAGE_KEYS.SSH_HOSTS), [])
      const incomingHosts = data.ssh.hosts || []
      const hostKeys = new Set(currHosts.map((h) => h.id || `${h.host}:${h.port}@${h.username}`))
      incomingHosts.forEach((h) => {
        const k = h.id || `${h.host}:${h.port}@${h.username}`
        if (!hostKeys.has(k)) {
          currHosts.push(h)
          hostKeys.add(k)
        }
      })
      storage.setItem(STORAGE_KEYS.SSH_HOSTS, JSON.stringify(currHosts))

      // 指令簿合并
      const currSnippets = safeJsonParse(storage.getItem(STORAGE_KEYS.SSH_SNIPPETS), [])
      const incomingSnippets = data.ssh.snippets || []
      const snipKeys = new Set(currSnippets.map((s) => s.id || s.command))
      incomingSnippets.forEach((s) => {
        const k = s.id || s.command
        if (!snipKeys.has(k)) {
          currSnippets.push(s)
          snipKeys.add(k)
        }
      })
      storage.setItem(STORAGE_KEYS.SSH_SNIPPETS, JSON.stringify(currSnippets))
    }
  }

  // 2. Database 恢复
  if (set.has('database') && data.database) {
    if (mode === 'overwrite') {
      if (data.database.bookmarks) storage.setItem(STORAGE_KEYS.DB_BOOKMARKS, JSON.stringify(data.database.bookmarks))
      if (data.database.sqlHistory) storage.setItem(STORAGE_KEYS.DB_SQL_HISTORY, JSON.stringify(data.database.sqlHistory))
    } else {
      const currDb = safeJsonParse(storage.getItem(STORAGE_KEYS.DB_BOOKMARKS), [])
      const incomingDb = data.database.bookmarks || []
      const dbKeys = new Set(currDb.map((c) => c.id || `${c.type}:${c.host}:${c.port}/${c.database}@${c.user}`))
      incomingDb.forEach((c) => {
        const k = c.id || `${c.type}:${c.host}:${c.port}/${c.database}@${c.user}`
        if (!dbKeys.has(k)) {
          currDb.push(c)
          dbKeys.add(k)
        }
      })
      storage.setItem(STORAGE_KEYS.DB_BOOKMARKS, JSON.stringify(currDb))

      // SQL 历史合并
      const currHist = safeJsonParse(storage.getItem(STORAGE_KEYS.DB_SQL_HISTORY), [])
      const incomingHist = data.database.sqlHistory || []
      const histSet = new Set(currHist)
      incomingHist.forEach((h) => {
        if (!histSet.has(h)) {
          currHist.push(h)
          histSet.add(h)
        }
      })
      storage.setItem(STORAGE_KEYS.DB_SQL_HISTORY, JSON.stringify(currHist.slice(0, 100)))
    }
  }

  // 3. Redis 恢复
  if (set.has('redis') && data.redis) {
    if (mode === 'overwrite') {
      if (data.redis.bookmarks) storage.setItem(STORAGE_KEYS.REDIS_BOOKMARKS, JSON.stringify(data.redis.bookmarks))
    } else {
      const currRedis = safeJsonParse(storage.getItem(STORAGE_KEYS.REDIS_BOOKMARKS), [])
      const incomingRedis = data.redis.bookmarks || []
      const redisKeys = new Set(currRedis.map((r) => r.id || `${r.host}:${r.port}/${r.db || 0}`))
      incomingRedis.forEach((r) => {
        const k = r.id || `${r.host}:${r.port}/${r.db || 0}`
        if (!redisKeys.has(k)) {
          currRedis.push(r)
          redisKeys.add(k)
        }
      })
      storage.setItem(STORAGE_KEYS.REDIS_BOOKMARKS, JSON.stringify(currRedis))
    }
  }

  // 4. HTTP Client 恢复
  if (set.has('httpClient') && data.httpClient) {
    if (mode === 'overwrite') {
      if (data.httpClient.projects) storage.setItem(STORAGE_KEYS.HTTP_PROJECTS, JSON.stringify(data.httpClient.projects))
      if (data.httpClient.history) storage.setItem(STORAGE_KEYS.HTTP_HISTORY, JSON.stringify(data.httpClient.history))
    } else {
      const currProj = safeJsonParse(storage.getItem(STORAGE_KEYS.HTTP_PROJECTS), [])
      const incomingProj = data.httpClient.projects || []
      const projKeys = new Set(currProj.map((p) => p.id || p.name))
      incomingProj.forEach((p) => {
        const k = p.id || p.name
        if (!projKeys.has(k)) {
          currProj.push(p)
          projKeys.add(k)
        }
      })
      storage.setItem(STORAGE_KEYS.HTTP_PROJECTS, JSON.stringify(currProj))
    }
  }

  // 5. Browser 恢复
  if (set.has('browser') && data.browser) {
    if (mode === 'overwrite') {
      if (data.browser.bookmarks) storage.setItem(STORAGE_KEYS.BROWSER_BOOKMARKS, JSON.stringify(data.browser.bookmarks))
    } else {
      const currB = safeJsonParse(storage.getItem(STORAGE_KEYS.BROWSER_BOOKMARKS), [])
      const incomingB = data.browser.bookmarks || []
      const bKeys = new Set(currB.map((b) => b.url))
      incomingB.forEach((b) => {
        if (b.url && !bKeys.has(b.url)) {
          currB.push(b)
          bKeys.add(b.url)
        }
      })
      storage.setItem(STORAGE_KEYS.BROWSER_BOOKMARKS, JSON.stringify(currB))
    }
  }

  // 6. Preferences 恢复
  if (set.has('preferences') && data.preferences) {
    const p = data.preferences
    if (mode === 'overwrite') {
      if (p.theme) storage.setItem(STORAGE_KEYS.PREF_THEME, p.theme)
      if (p.favorites) storage.setItem(STORAGE_KEYS.PREF_FAVORITES, JSON.stringify(p.favorites))
      if (p.recent) storage.setItem(STORAGE_KEYS.PREF_RECENT, JSON.stringify(p.recent))
      if (p.knownTools) storage.setItem(STORAGE_KEYS.PREF_KNOWN_TOOLS, JSON.stringify(p.knownTools))
      if (p.visibleTools) storage.setItem(STORAGE_KEYS.PREF_VISIBLE_TOOLS, JSON.stringify(p.visibleTools))
      if (p.compactHeader) storage.setItem(STORAGE_KEYS.PREF_COMPACT_HEADER, p.compactHeader)
      if (p.collapsed) storage.setItem(STORAGE_KEYS.NAV_COLLAPSED, p.collapsed)
    } else {
      if (p.favorites && Array.isArray(p.favorites)) {
        const currFav = safeJsonParse(storage.getItem(STORAGE_KEYS.PREF_FAVORITES), [])
        const favSet = new Set(currFav)
        p.favorites.forEach((id) => favSet.add(id))
        storage.setItem(STORAGE_KEYS.PREF_FAVORITES, JSON.stringify(Array.from(favSet)))
      }
    }

  }

}
