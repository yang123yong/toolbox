// dataBackupSchema.js: 备份模块元数据、本地存储键名与备份文件结构校验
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

export function safeJsonParse(str, fallback) {
  if (!str) return fallback
  try {
    return JSON.parse(str)
  } catch (e) {
    throw new Error('当前存储含无效 JSON，已停止备份或恢复，请先修复原数据')
  }
}

export function desktop() {
  const api = globalThis.window?.go?.main?.App
  if (!api) throw new Error('完整备份与恢复需要在桌面工具箱中操作')
  return api
}

export function validateBackupData(data) {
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
