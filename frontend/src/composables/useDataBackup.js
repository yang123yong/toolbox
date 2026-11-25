// useDataBackup.js: 全局连接与配置的一键加密导出/导入备份组合式函数
// 支持 AES-256-GCM 强加密（基于 Web Crypto API 与 PBKDF2 10万次哈希推导）
import { ref } from 'vue'
import { reloadPreferences } from './usePreferences.js'
import { readProfiles, saveProfiles, stripCredentials, SECURE_KEYS } from '../utils/secureProfiles.js'
import { buildHistoryRows, deleteKVFromSQLite, parseHistoryPage, readKVFromSQLite, syncKVToSQLite } from '../utils/sqliteStore.js'
import {useToolFeedback} from './toolFeedback.js'

// 本地存储键名定义映射
export const STORAGE_KEYS = {
  // SSH 客户端
  SSH_HOSTS: 'toolbox.ssh.hosts_v1',
  SSH_SNIPPETS: 'toolbox.ssh.snippets',
  SSH_COLLAPSED_GROUPS: 'toolbox.ssh.collapsed_groups_v1',

  // 数据库客户端
  DB_BOOKMARKS: 'toolbox_database_bookmarks',
  DB_SQL_HISTORY: 'toolbox_db_sql_history',

  // Redis 客户端
  REDIS_BOOKMARKS: 'toolbox_redis_bookmarks',

  // HTTP 接口客户端
  HTTP_PROJECTS: 'tb_apifox_projects',
  HTTP_HISTORY: 'tb_apifox_history',
  HTTP_ACTIVE_PROJ: 'tb_apifox_active_proj',
  HTTP_ACTIVE_API: 'tb_apifox_active_api',
  HTTP_VIEW: 'tb_apifox_current_view',

  // Web 浏览器
  BROWSER_BOOKMARKS: 'toolbox_webbrowser_bookmarks_v2',

  // 全局用户偏好
  PREF_THEME: 'toolbox.preferences.theme',
  PREF_FAVORITES: 'toolbox.preferences.favorites',
  PREF_RECENT: 'toolbox.preferences.recent',
  PREF_VISIBLE_TOOLS: 'toolbox.preferences.visible_tools_v4',
  PREF_KNOWN_TOOLS: 'toolbox.preferences.known_tools_v1',
  PREF_COMPACT_HEADER: 'toolbox.preferences.compact_header',
  NAV_COLLAPSED: 'toolbox.nav.collapsed',
}

// 模块定义元数据
export const BACKUP_MODULES = [
  {id: 'notebook', name: '随手记笔记库', icon: 'edit', desc: '包含笔记正文与目录；合并时放入独立导入目录', keys: []},
  {id: 'companion', name: '宠物成长与记忆', icon: 'heart', desc: '包含属性、日记和陪伴记忆；恢复时整体替换，不含 AI 密钥', keys: []},
  {
    id: 'ssh',
    name: 'SSH 远程主机与指令簿',
    icon: 'terminal',
    desc: '包含 SSH 主机连接配置（IP/端口/凭证/私钥）、常用指令簿及分组偏好',
    keys: [STORAGE_KEYS.SSH_HOSTS, STORAGE_KEYS.SSH_SNIPPETS, STORAGE_KEYS.SSH_COLLAPSED_GROUPS],
  },
  {
    id: 'database',
    name: '数据库连接与历史',
    icon: 'database',
    desc: '包含 MySQL / PostgreSQL / SQLite 数据源连接配置及近期 SQL 查询历史',
    keys: [STORAGE_KEYS.DB_BOOKMARKS, STORAGE_KEYS.DB_SQL_HISTORY],
  },
  {
    id: 'redis',
    name: 'Redis 缓存服务器连接',
    icon: 'server',
    desc: '包含所有已保存的 Redis 实例连接节点配置及连接密码',
    keys: [STORAGE_KEYS.REDIS_BOOKMARKS],
  },
  {
    id: 'httpClient',
    name: 'HTTP 接口项目与环境',
    icon: 'send',
    desc: '包含 API 接口项目、接口分组、环境配置变量及请求调试历史',
    keys: [STORAGE_KEYS.HTTP_PROJECTS, STORAGE_KEYS.HTTP_HISTORY],
  },
  {
    id: 'browser',
    name: '内置浏览器书签',
    icon: 'globe',
    desc: '包含常用开发网站与文档收藏书签',
    keys: [STORAGE_KEYS.BROWSER_BOOKMARKS],
  },
  {
    id: 'preferences',
    name: '全局外观与工作区偏好',
    icon: 'settings',
    desc: '包含界面主题、顶栏紧凑模式、收藏卡片与侧边栏展示自定义配置',
    keys: [
      STORAGE_KEYS.PREF_THEME,
      STORAGE_KEYS.PREF_FAVORITES,
      STORAGE_KEYS.PREF_RECENT,
      STORAGE_KEYS.PREF_VISIBLE_TOOLS,
      STORAGE_KEYS.PREF_KNOWN_TOOLS,
      STORAGE_KEYS.PREF_COMPACT_HEADER,
      STORAGE_KEYS.NAV_COLLAPSED,
    ],
  },
]

// ArrayBuffer 与 Base64 互转工具
function arrayBufferToBase64(buffer) {
  const bytes = new Uint8Array(buffer)
  let binary = ''
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
}

function base64ToArrayBuffer(base64) {
  const binary = atob(base64)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i)
  }
  return bytes.buffer
}

/**
 * 核心加密函数：使用 Web Crypto API 的 PBKDF2 派生 AES-GCM 256 位密钥加密
 */
async function encryptWithPassword(plainText, password) {
  const enc = new TextEncoder()
  const salt = crypto.getRandomValues(new Uint8Array(16))
  const iv = crypto.getRandomValues(new Uint8Array(12))

  const keyMaterial = await crypto.subtle.importKey(
    'raw',
    enc.encode(password),
    { name: 'PBKDF2' },
    false,
    ['deriveKey']
  )

  const key = await crypto.subtle.deriveKey(
    {
      name: 'PBKDF2',
      salt,
      iterations: 100000,
      hash: 'SHA-256',
    },
    keyMaterial,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt']
  )

  const ciphertext = await crypto.subtle.encrypt(
    { name: 'AES-GCM', iv },
    key,
    enc.encode(plainText)
  )

  return {
    encrypted: true,
    cipher: 'AES-GCM-256',
    kdf: 'PBKDF2-SHA256-100K',
    salt: arrayBufferToBase64(salt),
    iv: arrayBufferToBase64(iv),
    payload: arrayBufferToBase64(ciphertext),
  }
}

/**
 * 核心解密函数：使用密码解密还原明文
 */
async function decryptWithPassword(encryptedData, password) {
  const enc = new TextEncoder()
  const dec = new TextDecoder()

  const salt = base64ToArrayBuffer(encryptedData.salt)
  const iv = base64ToArrayBuffer(encryptedData.iv)
  const ciphertext = base64ToArrayBuffer(encryptedData.payload)

  const keyMaterial = await crypto.subtle.importKey(
    'raw',
    enc.encode(password),
    { name: 'PBKDF2' },
    false,
    ['deriveKey']
  )

  const key = await crypto.subtle.deriveKey(
    {
      name: 'PBKDF2',
      salt,
      iterations: 100000,
      hash: 'SHA-256',
    },
    keyMaterial,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt']
  )

  try {
    const decryptedBuffer = await crypto.subtle.decrypt(
      { name: 'AES-GCM', iv },
      key,
      ciphertext
    )
    return dec.decode(decryptedBuffer)
  } catch (err) {
    throw new Error('解密失败：密码不正确或备份数据已遭篡改')
  }
}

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
      const rawCollapsedGroups =
        localStorage.getItem(STORAGE_KEYS.SSH_COLLAPSED_GROUPS) ||
        localStorage.getItem('toolbox.ssh.collapsed_groups')
      data.ssh = {
        hosts: await readProfiles(STORAGE_KEYS.SSH_HOSTS),
        snippets: safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_SNIPPETS), []),
        collapsedGroups: safeJsonParse(rawCollapsedGroups, []),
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

  // 将解密后的数据恢复写入本地存储
  function stageRestoreData(data, { mode = 'merge', selectedModules = [] }, storage) {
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

function safeJsonParse(str, fallback) {
  if (!str) return fallback
  try {
    return JSON.parse(str)
  } catch (e) {
    throw new Error('当前存储含无效 JSON，已停止备份或恢复，请先修复原数据')
  }
}


function desktop() {
  const api = globalThis.window?.go?.main?.App
  if (!api) throw new Error('完整备份与恢复需要在桌面工具箱中操作')
  return api
}

function validateBackupData(data) {
  if (!data || Array.isArray(data) || typeof data !== 'object') throw new Error('备份数据结构无效')
  if (JSON.stringify(data).length > 64*1024*1024) throw new Error('备份数据过大')
  for (const [id, module] of Object.entries(data)) {
    if (!BACKUP_MODULES.some(m => m.id === id) || !module || Array.isArray(module) || typeof module !== 'object') throw new Error('备份模块无效：' + id)
    if (id === 'notebook' && !Array.isArray(module.nodes)) throw new Error('笔记备份缺少节点列表')
    if (id === 'preferences') {
      if (module.theme !== undefined && !['light','dark'].includes(module.theme)) throw new Error('主题值无效')
      for (const field of ['compactHeader','collapsed']) if (module[field] !== undefined && !['0','1'].includes(module[field])) throw new Error('偏好开关无效')
    }
    if (id === 'companion') for (const [name, raw] of Object.entries(module)) {
      if (!['pet_attributes.json','pet_memory.json'].includes(name) || typeof raw !== 'string' || raw.length > 1024*1024) throw new Error('宠物存档无效')
      const value = JSON.parse(raw)
      if (!value || typeof value !== 'object' || Array.isArray(value)) throw new Error('宠物存档结构无效')
    }
    for (const [key, value] of Object.entries(module)) {
      if (['favorites','recent','visibleTools','knownTools','collapsedGroups','openTabs'].includes(key) && Array.isArray(value) && value.some(v => typeof v !== 'string')) throw new Error('备份列表必须包含文本 ID')
      if (key === 'nodes' && Array.isArray(value) && value.some(n => !n || !['file','folder'].includes(n.type) || typeof n.id !== 'string' || !n.id || typeof n.name !== 'string' || typeof n.parentId !== 'string' || (n.content !== undefined && typeof n.content !== 'string'))) throw new Error('笔记节点无效')
      if (['__proto__', 'prototype', 'constructor'].includes(key)) throw new Error('备份字段无效')
      if (['hosts','snippets','collapsedGroups','bookmarks','sqlHistory','projects','history','favorites','recent','visibleTools','knownTools','nodes','openTabs'].includes(key) && value !== null && !Array.isArray(value)) throw new Error('备份列表无效：' + key)
      if (['hosts','snippets','bookmarks','projects','nodes'].includes(key) && Array.isArray(value) && value.some(item => !item || typeof item !== 'object' || Array.isArray(item))) throw new Error('备份列表包含无效项目')
    }
  }
}
