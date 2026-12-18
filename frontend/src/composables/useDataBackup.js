// useDataBackup.js: 全局连接与配置的一键加密导出/导入备份组合式函数
// 支持 AES-256-GCM 强加密（基于 Web Crypto API 与 PBKDF2 10万次哈希推导）
import { ref } from 'vue'
import { reloadPreferences } from './usePreferences.js'
import { readProfiles, saveProfiles, stripCredentials, SECURE_KEYS } from '../utils/secureProfiles.js'
import { buildHistoryRows, deleteKVFromSQLite, parseHistoryPage, readKVFromSQLite, syncKVToSQLite } from '../utils/sqliteStore.js'
import { useToolFeedback } from './toolFeedback.js'
import { STORAGE_KEYS, BACKUP_MODULES, safeJsonParse, desktop, validateBackupData } from './dataBackupSchema.js'
import { encryptWithPassword, decryptWithPassword } from './dataBackupCrypto.js'
import { stageRestoreData } from './dataBackupRestore.js'

export { STORAGE_KEYS, BACKUP_MODULES }

export function useDataBackup() {
  const isExporting = ref(false)
  const isImporting = ref(false)

  // 统计当前本地存储各项资产的数量
  function getAssetSummary() {
    let sshHosts = 0
    let sshSnippets = 0
    let dbConnections = 0
    let redisConnections = 0
    let httpProjects = 0
    let browserBookmarks = 0
    let favoritesCount = 0

    try {
      const rawHosts = localStorage.getItem(STORAGE_KEYS.SSH_HOSTS)
      if (rawHosts) sshHosts = (JSON.parse(rawHosts).length ?? JSON.parse(rawHosts).count) || 0

      const rawSnippets = localStorage.getItem(STORAGE_KEYS.SSH_SNIPPETS)
      if (rawSnippets) sshSnippets = JSON.parse(rawSnippets).length || 0

      const rawDb = localStorage.getItem(STORAGE_KEYS.DB_BOOKMARKS)
      if (rawDb) dbConnections = (JSON.parse(rawDb).length ?? JSON.parse(rawDb).count) || 0

      const rawRedis = localStorage.getItem(STORAGE_KEYS.REDIS_BOOKMARKS)
      if (rawRedis) redisConnections = (JSON.parse(rawRedis).length ?? JSON.parse(rawRedis).count) || 0

      const rawHttp = localStorage.getItem(STORAGE_KEYS.HTTP_PROJECTS)
      if (rawHttp) httpProjects = JSON.parse(rawHttp).length || 0

      const rawBookmarks = localStorage.getItem(STORAGE_KEYS.BROWSER_BOOKMARKS)
      if (rawBookmarks) browserBookmarks = JSON.parse(rawBookmarks).length || 0

      const rawFav = localStorage.getItem(STORAGE_KEYS.PREF_FAVORITES)
      if (rawFav) favoritesCount = JSON.parse(rawFav).length || 0
    } catch (e) {
      console.warn('获取资产统计发生异常:', e)
    }

    return {
      sshHosts,
      sshSnippets,
      dbConnections,
      redisConnections,
      httpProjects,
      browserBookmarks,
      favoritesCount,
    }
  }

  async function getAssetSummaryAsync() {
    const summary = getAssetSummary()
    if (!summary.httpProjects) {
      try {
        const dbHttp = await readKVFromSQLite(STORAGE_KEYS.HTTP_PROJECTS)
        if (dbHttp) summary.httpProjects = JSON.parse(dbHttp).length || 0
      } catch {}
    }
    return summary
  }

  // 收集所选模块的数据
  async function collectModulesData(selectedModuleIds = [], includeCredentials = false) {
    const data = {}
    const modulesSet = new Set(selectedModuleIds)

    // 1. SSH
    if (modulesSet.has('ssh')) {
      data.ssh = {
        hosts: await readProfiles(STORAGE_KEYS.SSH_HOSTS),
        snippets: safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_SNIPPETS), []),
        collapsedGroups: safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_COLLAPSED_GROUPS), []),
      }
    }

    // 2. Database
    if (modulesSet.has('database')) {
      let sqlHistory = safeJsonParse(localStorage.getItem(STORAGE_KEYS.DB_SQL_HISTORY), [])
      try {
        if (desktop()?.GetToolHistory) {
          const page = await desktop().GetToolHistory('sql_history', '', 500, 0)
          const parsed = parseHistoryPage(page)
          if (parsed.length > 0) sqlHistory = parsed
        }
      } catch (e) {}
      data.database = {
        bookmarks: await readProfiles(STORAGE_KEYS.DB_BOOKMARKS),
        sqlHistory,
      }
    }

    // 3. Redis
    if (modulesSet.has('redis')) {
      data.redis = {
        bookmarks: await readProfiles(STORAGE_KEYS.REDIS_BOOKMARKS),
      }
    }

    // 4. HTTP Client
    if (modulesSet.has('httpClient')) {
      const rawHttpProjs = localStorage.getItem(STORAGE_KEYS.HTTP_PROJECTS) || (await readKVFromSQLite(STORAGE_KEYS.HTTP_PROJECTS))
      const projects = safeJsonParse(rawHttpProjs, [])
      try {
        if (Array.isArray(projects) && desktop()?.GetToolHistory) {
          await Promise.all(
            projects.map(async (p) => {
              if (!p?.id || (Array.isArray(p.history) && p.history.length > 0)) return
              const page = await desktop().GetToolHistory('http_history:' + p.id, '', 200, 0)
              const parsed = parseHistoryPage(page)
              if (parsed.length > 0) p.history = parsed
            }),
          )
        }
      } catch (e) {}
      data.httpClient = {
        projects,
        history: safeJsonParse(localStorage.getItem(STORAGE_KEYS.HTTP_HISTORY), []),
      }
    }

    // 5. Browser
    if (modulesSet.has('browser')) {
      data.browser = {
        bookmarks: safeJsonParse(localStorage.getItem(STORAGE_KEYS.BROWSER_BOOKMARKS), []),
      }
    }

    // 6. Preferences
    if (modulesSet.has('preferences')) {
      data.preferences = {
        theme: localStorage.getItem(STORAGE_KEYS.PREF_THEME) || 'dark',
        favorites: safeJsonParse(localStorage.getItem(STORAGE_KEYS.PREF_FAVORITES), []),
        recent: safeJsonParse(localStorage.getItem(STORAGE_KEYS.PREF_RECENT), []),
        visibleTools: safeJsonParse(localStorage.getItem(STORAGE_KEYS.PREF_VISIBLE_TOOLS), null),
        knownTools: safeJsonParse(localStorage.getItem(STORAGE_KEYS.PREF_KNOWN_TOOLS), []),
        compactHeader: localStorage.getItem(STORAGE_KEYS.PREF_COMPACT_HEADER) || '0',
        collapsed: localStorage.getItem(STORAGE_KEYS.NAV_COLLAPSED) || '0',
      }
    }

    if (!includeCredentials) {
      if (data.ssh) data.ssh.hosts = stripCredentials(data.ssh.hosts)
      if (data.database) data.database.bookmarks = stripCredentials(data.database.bookmarks)
      if (data.redis) data.redis.bookmarks = stripCredentials(data.redis.bookmarks)
    }
    if (modulesSet.has('notebook') && ['dirty','saving','error'].includes(useToolFeedback('quick-notepad').saveState)) throw new Error('请先保存或导出笔记中的未保存内容，再执行备份或恢复')
    if (modulesSet.has('notebook')) data.notebook = await desktop().RunTool('quick-notepad', JSON.stringify({action: 'load'}))
    if (modulesSet.has('companion')) data.companion = await desktop().GetCompanionBackup()
    return data
  }

  // 执行导出生成文件
  async function exportBackup({ selectedModules = [], password = '', enableEncryption = false, includeCredentials = false }) {
    isExporting.value = true
    try {
      const assetSummary = getAssetSummary()
      if (enableEncryption && !password.trim()) throw new Error('启用加密时必须设置备份密码')
      if (includeCredentials && !enableEncryption) throw new Error('包含连接凭据的备份必须启用加密')
      const rawData = await collectModulesData(selectedModules, includeCredentials)

      const backupPackage = {
        app: 'Toolbox',
        version: '1.1',
        exportedAt: new Date().toISOString(),
        modules: selectedModules,
        summary: assetSummary,
      }

      let fileContent = ''
      const plainJson = JSON.stringify(rawData, null, 2)

      if (enableEncryption && password.trim()) {
        const encryptedResult = await encryptWithPassword(plainJson, password.trim())
        Object.assign(backupPackage, encryptedResult)
        fileContent = JSON.stringify(backupPackage, null, 2)
      } else {
        backupPackage.encrypted = false
        backupPackage.data = rawData
        fileContent = JSON.stringify(backupPackage, null, 2)
      }

      // 生成文件名：toolbox_backup_20261104_173000.toolbox-backup
      const now = new Date()
      const pad = (n) => String(n).padStart(2, '0')
      const timeStr = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}`
      const filename = `toolbox_backup_${timeStr}.toolbox-backup`

      // 触发浏览器文件下载
      const blob = new Blob([fileContent], { type: 'application/json;charset=utf-8' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = filename
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)

      return { success: true, filename }
    } catch (e) {
      console.error('导出备份失败:', e)
      throw e
    } finally {
      isExporting.value = false
    }
  }

  // 解析并检验备份文件初步信息
  function inspectBackupFile(content) {
    try {
      const parsed = JSON.parse(content)
      if (!parsed || typeof parsed !== 'object') {
        throw new Error('无效的备份文件结构')
      }
      if (parsed.app !== 'Toolbox' || !Array.isArray(parsed.modules) || !['1.0', '1.1'].includes(parsed.version)) {
        throw new Error('未识别到有效的 Toolbox 工具箱备份标识')
      }

      if (content.length > 80 * 1024 * 1024) throw new Error('备份文件过大')
      if (parsed.modules.some(id => !BACKUP_MODULES.some(m => m.id === id))) throw new Error('备份包含不支持的模块')
      if (typeof parsed.encrypted !== 'boolean') throw new Error('备份加密标识无效')
      const isEncrypted = parsed.encrypted
      return {
        isValid: true,
        version: parsed.version || '1.0',
        exportedAt: parsed.exportedAt || '',
        modules: parsed.modules || Object.keys(parsed.data || {}),
        summary: parsed.summary || {},
        isEncrypted,
        rawParsed: parsed,
      }
    } catch (err) {
      return {
        isValid: false,
        error: err.message || '文件解析失败，请确保格式正确',
      }
    }
  }

  // 对加密备份包进行解密并解析出真实数据
  async function decryptBackupData(rawParsed, password = '') {
    if (!rawParsed.encrypted) {
      validateBackupData(rawParsed.data || {})
      return rawParsed.data || {}
    }
    if (!password) {
      throw new Error('该备份文件已设置密码保护，请输入解密密码')
    }
    const decryptedJson = await decryptWithPassword(rawParsed, password)
    const data = JSON.parse(decryptedJson)
    validateBackupData(data)
    return data
  }

  async function applyRestoreData(data, {mode = 'merge', selectedModules = [], recovery = false} = {}) {
    if (isImporting.value) throw new Error('正在恢复数据，请等待当前操作完成')
    isImporting.value = true
    try {
    validateBackupData(data)
    if (!['merge', 'overwrite'].includes(mode)) throw new Error('恢复模式无效')
    const selected = selectedModules.length ? selectedModules : Object.keys(data)
    if (selected.some(id => !BACKUP_MODULES.some(m => m.id === id))) throw new Error('未知备份模块')
    const before = await collectModulesData(selected, true)
    if (!recovery) await desktop().SaveRestorePoint(JSON.stringify(before))
    const values = new Map(Object.values(STORAGE_KEYS).map(key => [key, localStorage.getItem(key)]))
    const original = new Map(values)
    for (const [id, key, field] of [['ssh', STORAGE_KEYS.SSH_HOSTS, 'hosts'], ['database', STORAGE_KEYS.DB_BOOKMARKS, 'bookmarks'], ['redis', STORAGE_KEYS.REDIS_BOOKMARKS, 'bookmarks']]) {
      if (before[id]) values.set(key, JSON.stringify(before[id][field]))
    }
    const changed = new Set()
    const staging = {getItem: key => values.get(key) ?? null, setItem: (key,value) => {values.set(key,String(value)); changed.add(key)}}
    stageRestoreData(data, {mode, selectedModules: selected}, staging)
    isImporting.value = true
    let notesChanged = false, petChanged = false
    const appliedProfiles = []
    const committedKeys = []
    let notebookResult = null
    try {
      if (selected.includes('notebook') && data.notebook) {
        const current = before.notebook
        let nodes = data.notebook.nodes.map(node => ({...node}))
        if (mode === 'merge') {
          const prefix = 'import-' + crypto.randomUUID()
          const root = {id: prefix, parentId: '', type: 'folder', name: '导入笔记 ' + new Date().toISOString().replace(/[:.]/g, '-')}
          nodes = [...current.nodes, root, ...nodes.map(node => ({...node, id: prefix + '/' + node.id, parentId: node.parentId ? prefix + '/' + node.parentId : prefix}))]
        }
        notebookResult = await desktop().RunTool('quick-notepad', JSON.stringify({action: 'save-all', revision: current.revision, nodes, activeId: '', openTabs: []}))
        notesChanged = true
      }
      if (selected.includes('companion') && data.companion) { await desktop().RestoreCompanionBackup(data.companion); petChanged = true }
      for (const key of changed) {
        if (SECURE_KEYS.has(key)) {
          appliedProfiles.push(key)
          await saveProfiles('settings', key, JSON.parse(values.get(key)))
        } else {
          const val = values.get(key)
          if (key === STORAGE_KEYS.DB_SQL_HISTORY && desktop()?.ReplaceToolHistory) {
            try { localStorage.setItem(key, val) } catch {}
            const list = safeJsonParse(val, [])
            const rows = buildHistoryRows('sql_history', list, { limit: 500, timestampField: 'timestamp' })
            await desktop().ReplaceToolHistory('sql_history', rows)
          } else {
            let storeVal = val
            if (key === STORAGE_KEYS.HTTP_PROJECTS && desktop()?.ReplaceToolHistory) {
              const restoredProjs = safeJsonParse(val, [])
              if (Array.isArray(restoredProjs)) {
                await Promise.all(
                  restoredProjs.map(async (proj) => {
                    if (!proj?.id) return
                    const rows = buildHistoryRows('http_history:' + proj.id, proj.history, {
                      limit: 200,
                      timestampField: 'createdAtMs',
                    })
                    await desktop().ReplaceToolHistory('http_history:' + proj.id, rows)
                  }),
                )
                storeVal = JSON.stringify(restoredProjs.map((proj) => ({ ...proj, history: [] })))
              }
            }
            const synced = await syncKVToSQLite(key, storeVal)
            try {
              localStorage.setItem(key, storeVal)
            } catch (err) {
              if (!synced) throw err
            }
          }
          committedKeys.push(key)
        }
      }
    } catch (error) {
      const failures = []
      for (const key of committedKeys) {
        try {
          if (original.get(key) === null) {
            localStorage.removeItem(key)
            await deleteKVFromSQLite(key)
          } else {
            localStorage.setItem(key, original.get(key))
            await syncKVToSQLite(key, original.get(key))
          }
        } catch {
          failures.push('本地设置')
        }
      }
      for (const key of appliedProfiles) {
        const mapping = key === STORAGE_KEYS.SSH_HOSTS ? ['ssh','hosts'] : key === STORAGE_KEYS.DB_BOOKMARKS ? ['database','bookmarks'] : ['redis','bookmarks']
        try {await saveProfiles('settings', key, before[mapping[0]][mapping[1]])} catch {failures.push('连接配置')}
      }
      if (petChanged) {try {await desktop().RestoreCompanionBackup(before.companion)} catch {failures.push('宠物存档')} }
      if (notesChanged) {
        try {await desktop().RunTool('quick-notepad', JSON.stringify({action: 'save-all', revision: notebookResult.revision, nodes: before.notebook.nodes, activeId: before.notebook.activeId, openTabs: before.notebook.openTabs}))} catch {failures.push('笔记库')}
      }
      throw new Error(error.message + (failures.length ? '；部分回滚失败，请使用“恢复上次恢复点”：' + failures.join('、') : '；已回滚已应用的数据'))
    } finally {isImporting.value = false}
    reloadPreferences()
    window.dispatchEvent(new CustomEvent('toolbox:data-restored', {detail: {mode, modules: selected}}))
    return true
    } finally { isImporting.value = false }
  }

  async function restorePreviousPoint() {
    const data = JSON.parse(await desktop().LoadRestorePoint())
    return applyRestoreData(data, {mode: 'overwrite', selectedModules: Object.keys(data), recovery: true})
  }

  return {
    isExporting,
    isImporting,
    getAssetSummary,
    getAssetSummaryAsync,
    exportBackup,
    inspectBackupFile,
    decryptBackupData,
    applyRestoreData,
    restorePreviousPoint,
  }
}
