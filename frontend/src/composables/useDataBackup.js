// useDataBackup.js: 全局连接与配置的一键加密导出/导入备份组合式函数
// 支持 AES-256-GCM 强加密（基于 Web Crypto API 与 PBKDF2 10万次哈希推导）
import { ref } from 'vue'
import { reloadPreferences } from './usePreferences.js'

// 本地存储键名定义映射
export const STORAGE_KEYS = {
  // SSH 客户端
  SSH_HOSTS: 'toolbox.ssh.hosts_v1',
  SSH_SNIPPETS: 'toolbox.ssh.snippets',
  SSH_COLLAPSED_GROUPS: 'toolbox.ssh.collapsed_groups',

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
  PREF_VISIBLE_TOOLS: 'toolbox.preferences.visible_tools_v3',
  PREF_COMPACT_HEADER: 'toolbox.preferences.compact_header',
  NAV_COLLAPSED: 'toolbox.nav.collapsed',
}

// 模块定义元数据
export const BACKUP_MODULES = [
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
      if (rawHosts) sshHosts = JSON.parse(rawHosts).length || 0

      const rawSnippets = localStorage.getItem(STORAGE_KEYS.SSH_SNIPPETS)
      if (rawSnippets) sshSnippets = JSON.parse(rawSnippets).length || 0

      const rawDb = localStorage.getItem(STORAGE_KEYS.DB_BOOKMARKS)
      if (rawDb) dbConnections = JSON.parse(rawDb).length || 0

      const rawRedis = localStorage.getItem(STORAGE_KEYS.REDIS_BOOKMARKS)
      if (rawRedis) redisConnections = JSON.parse(rawRedis).length || 0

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

  // 收集所选模块的数据
  function collectModulesData(selectedModuleIds = []) {
    const data = {}
    const modulesSet = new Set(selectedModuleIds)

    // 1. SSH
    if (modulesSet.has('ssh')) {
      data.ssh = {
        hosts: safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_HOSTS), []),
        snippets: safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_SNIPPETS), []),
        collapsedGroups: safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_COLLAPSED_GROUPS), []),
      }
    }

    // 2. Database
    if (modulesSet.has('database')) {
      data.database = {
        bookmarks: safeJsonParse(localStorage.getItem(STORAGE_KEYS.DB_BOOKMARKS), []),
        sqlHistory: safeJsonParse(localStorage.getItem(STORAGE_KEYS.DB_SQL_HISTORY), []),
      }
    }

    // 3. Redis
    if (modulesSet.has('redis')) {
      data.redis = {
        bookmarks: safeJsonParse(localStorage.getItem(STORAGE_KEYS.REDIS_BOOKMARKS), []),
      }
    }

    // 4. HTTP Client
    if (modulesSet.has('httpClient')) {
      data.httpClient = {
        projects: safeJsonParse(localStorage.getItem(STORAGE_KEYS.HTTP_PROJECTS), []),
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
        compactHeader: localStorage.getItem(STORAGE_KEYS.PREF_COMPACT_HEADER) || '0',
        collapsed: localStorage.getItem(STORAGE_KEYS.NAV_COLLAPSED) || '0',
      }
    }

    return data
  }

  // 执行导出生成文件
  async function exportBackup({ selectedModules = [], password = '', enableEncryption = false }) {
    isExporting.value = true
    try {
      const assetSummary = getAssetSummary()
      const rawData = collectModulesData(selectedModules)

      const backupPackage = {
        app: 'Toolbox',
        version: '1.0',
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
      if (parsed.app !== 'Toolbox' && !parsed.modules && !parsed.data) {
        throw new Error('未识别到有效的 Toolbox 工具箱备份标识')
      }

      const isEncrypted = Boolean(parsed.encrypted)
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
      return rawParsed.data || {}
    }
    if (!password) {
      throw new Error('该备份文件已设置密码保护，请输入解密密码')
    }
    const decryptedJson = await decryptWithPassword(rawParsed, password)
    return JSON.parse(decryptedJson)
  }

  // 将解密后的数据恢复写入本地存储
  function applyRestoreData(data, { mode = 'merge', selectedModules = [] }) {
    if (!data || typeof data !== 'object') {
      throw new Error('恢复数据为空或无效')
    }

    const modulesToRestore = selectedModules.length > 0 ? selectedModules : Object.keys(data)
    const set = new Set(modulesToRestore)

    // 1. SSH 恢复
    if (set.has('ssh') && data.ssh) {
      if (mode === 'overwrite') {
        if (data.ssh.hosts) localStorage.setItem(STORAGE_KEYS.SSH_HOSTS, JSON.stringify(data.ssh.hosts))
        if (data.ssh.snippets) localStorage.setItem(STORAGE_KEYS.SSH_SNIPPETS, JSON.stringify(data.ssh.snippets))
        if (data.ssh.collapsedGroups) localStorage.setItem(STORAGE_KEYS.SSH_COLLAPSED_GROUPS, JSON.stringify(data.ssh.collapsedGroups))
      } else {
        // 增量合并
        const currHosts = safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_HOSTS), [])
        const incomingHosts = data.ssh.hosts || []
        const hostKeys = new Set(currHosts.map((h) => h.id || `${h.host}:${h.port}@${h.username}`))
        incomingHosts.forEach((h) => {
          const k = h.id || `${h.host}:${h.port}@${h.username}`
          if (!hostKeys.has(k)) {
            currHosts.push(h)
            hostKeys.add(k)
          }
        })
        localStorage.setItem(STORAGE_KEYS.SSH_HOSTS, JSON.stringify(currHosts))

        // 指令簿合并
        const currSnippets = safeJsonParse(localStorage.getItem(STORAGE_KEYS.SSH_SNIPPETS), [])
        const incomingSnippets = data.ssh.snippets || []
        const snipKeys = new Set(currSnippets.map((s) => s.id || s.command))
        incomingSnippets.forEach((s) => {
          const k = s.id || s.command
          if (!snipKeys.has(k)) {
            currSnippets.push(s)
            snipKeys.add(k)
          }
        })
        localStorage.setItem(STORAGE_KEYS.SSH_SNIPPETS, JSON.stringify(currSnippets))
      }
    }

    // 2. Database 恢复
    if (set.has('database') && data.database) {
      if (mode === 'overwrite') {
        if (data.database.bookmarks) localStorage.setItem(STORAGE_KEYS.DB_BOOKMARKS, JSON.stringify(data.database.bookmarks))
        if (data.database.sqlHistory) localStorage.setItem(STORAGE_KEYS.DB_SQL_HISTORY, JSON.stringify(data.database.sqlHistory))
      } else {
        const currDb = safeJsonParse(localStorage.getItem(STORAGE_KEYS.DB_BOOKMARKS), [])
        const incomingDb = data.database.bookmarks || []
        const dbKeys = new Set(currDb.map((c) => c.id || `${c.type}:${c.host}:${c.port}/${c.database}@${c.user}`))
        incomingDb.forEach((c) => {
          const k = c.id || `${c.type}:${c.host}:${c.port}/${c.database}@${c.user}`
          if (!dbKeys.has(k)) {
            currDb.push(c)
            dbKeys.add(k)
          }
        })
        localStorage.setItem(STORAGE_KEYS.DB_BOOKMARKS, JSON.stringify(currDb))

        // SQL 历史合并
        const currHist = safeJsonParse(localStorage.getItem(STORAGE_KEYS.DB_SQL_HISTORY), [])
        const incomingHist = data.database.sqlHistory || []
        const histSet = new Set(currHist)
        incomingHist.forEach((h) => {
          if (!histSet.has(h)) {
            currHist.push(h)
            histSet.add(h)
          }
        })
        localStorage.setItem(STORAGE_KEYS.DB_SQL_HISTORY, JSON.stringify(currHist.slice(0, 100)))
      }
    }

    // 3. Redis 恢复
    if (set.has('redis') && data.redis) {
      if (mode === 'overwrite') {
        if (data.redis.bookmarks) localStorage.setItem(STORAGE_KEYS.REDIS_BOOKMARKS, JSON.stringify(data.redis.bookmarks))
      } else {
        const currRedis = safeJsonParse(localStorage.getItem(STORAGE_KEYS.REDIS_BOOKMARKS), [])
        const incomingRedis = data.redis.bookmarks || []
        const redisKeys = new Set(currRedis.map((r) => r.id || `${r.host}:${r.port}/${r.db || 0}`))
        incomingRedis.forEach((r) => {
          const k = r.id || `${r.host}:${r.port}/${r.db || 0}`
          if (!redisKeys.has(k)) {
            currRedis.push(r)
            redisKeys.add(k)
          }
        })
        localStorage.setItem(STORAGE_KEYS.REDIS_BOOKMARKS, JSON.stringify(currRedis))
      }
    }

    // 4. HTTP Client 恢复
    if (set.has('httpClient') && data.httpClient) {
      if (mode === 'overwrite') {
        if (data.httpClient.projects) localStorage.setItem(STORAGE_KEYS.HTTP_PROJECTS, JSON.stringify(data.httpClient.projects))
        if (data.httpClient.history) localStorage.setItem(STORAGE_KEYS.HTTP_HISTORY, JSON.stringify(data.httpClient.history))
      } else {
        const currProj = safeJsonParse(localStorage.getItem(STORAGE_KEYS.HTTP_PROJECTS), [])
        const incomingProj = data.httpClient.projects || []
        const projKeys = new Set(currProj.map((p) => p.id || p.name))
        incomingProj.forEach((p) => {
          const k = p.id || p.name
          if (!projKeys.has(k)) {
            currProj.push(p)
            projKeys.add(k)
          }
        })
        localStorage.setItem(STORAGE_KEYS.HTTP_PROJECTS, JSON.stringify(currProj))
      }
    }

    // 5. Browser 恢复
    if (set.has('browser') && data.browser) {
      if (mode === 'overwrite') {
        if (data.browser.bookmarks) localStorage.setItem(STORAGE_KEYS.BROWSER_BOOKMARKS, JSON.stringify(data.browser.bookmarks))
      } else {
        const currB = safeJsonParse(localStorage.getItem(STORAGE_KEYS.BROWSER_BOOKMARKS), [])
        const incomingB = data.browser.bookmarks || []
        const bKeys = new Set(currB.map((b) => b.url))
        incomingB.forEach((b) => {
          if (b.url && !bKeys.has(b.url)) {
            currB.push(b)
            bKeys.add(b.url)
          }
        })
        localStorage.setItem(STORAGE_KEYS.BROWSER_BOOKMARKS, JSON.stringify(currB))
      }
    }

    // 6. Preferences 恢复
    if (set.has('preferences') && data.preferences) {
      const p = data.preferences
      if (mode === 'overwrite') {
        if (p.theme) localStorage.setItem(STORAGE_KEYS.PREF_THEME, p.theme)
        if (p.favorites) localStorage.setItem(STORAGE_KEYS.PREF_FAVORITES, JSON.stringify(p.favorites))
        if (p.recent) localStorage.setItem(STORAGE_KEYS.PREF_RECENT, JSON.stringify(p.recent))
        if (p.visibleTools) localStorage.setItem(STORAGE_KEYS.PREF_VISIBLE_TOOLS, JSON.stringify(p.visibleTools))
        if (p.compactHeader) localStorage.setItem(STORAGE_KEYS.PREF_COMPACT_HEADER, p.compactHeader)
        if (p.collapsed) localStorage.setItem(STORAGE_KEYS.NAV_COLLAPSED, p.collapsed)
      } else {
        if (p.favorites && Array.isArray(p.favorites)) {
          const currFav = safeJsonParse(localStorage.getItem(STORAGE_KEYS.PREF_FAVORITES), [])
          const favSet = new Set(currFav)
          p.favorites.forEach((id) => favSet.add(id))
          localStorage.setItem(STORAGE_KEYS.PREF_FAVORITES, JSON.stringify(Array.from(favSet)))
        }
      }
      reloadPreferences()
    }

    // 向全局触发广播，通知所有正在运行的视图热刷新
    window.dispatchEvent(
      new CustomEvent('toolbox:data-restored', {
        detail: { mode, modules: Array.from(set) },
      })
    )
  }

  return {
    isExporting,
    isImporting,
    getAssetSummary,
    exportBackup,
    inspectBackupFile,
    decryptBackupData,
    applyRestoreData,
  }
}

function safeJsonParse(str, fallback) {
  if (!str) return fallback
  try {
    return JSON.parse(str)
  } catch (e) {
    return fallback
  }
}

