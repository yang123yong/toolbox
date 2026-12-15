// sessionState.js: 主窗口退出前打开的工具标签页与视图状态序列化/恢复工具
import { writeStorage } from './storage.js'

export const KEY_LAST_SESSION = 'toolbox.session.last_workspace_v1'
export const MAX_RESTORED_TABS = 24

const VALID_LIST_MODES = new Set(['all', 'favorites', 'recent', 'category'])

function getLocalStorage() {
  try {
    return globalThis.localStorage || (typeof window !== 'undefined' ? window.localStorage : null)
  } catch {
    return null
  }
}

/**
 * 清洗并校验持久化的会话结构，剔除已下线或不存在的工具 ID，确保恢复状态始终安全自洽。
 *
 * @param {unknown} raw - 从存储读取的 JSON 对象或字符串
 * @param {Record<string, object>} validToolsById - 当前已注册工具映射表（id -> toolMeta）
 * @returns {{ openTabIds: string[], activeTabId: string, view: string, listMode: string, activeCategory: string } | null}
 */
export function sanitizeSessionPayload(raw, validToolsById = {}) {
  if (!raw) return null
  let parsed = raw
  if (typeof raw === 'string') {
    try {
      parsed = JSON.parse(raw)
    } catch {
      return null
    }
  }
  if (!parsed || typeof parsed !== 'object') return null

  const seen = new Set()
  const openTabIds = []
  if (Array.isArray(parsed.openTabIds)) {
    for (const item of parsed.openTabIds) {
      const id = typeof item === 'string' ? item.trim() : ''
      // 跳过空 ID、桌宠独立标识或已移除工具，避免恢复出空标签页
      if (!id || id === 'pet' || seen.has(id) || !validToolsById[id]) {
        continue
      }
      seen.add(id)
      openTabIds.push(id)
      if (openTabIds.length >= MAX_RESTORED_TABS) break
    }
  }

  let activeTabId = typeof parsed.activeTabId === 'string' ? parsed.activeTabId.trim() : 'home'
  if (activeTabId !== 'home') {
    if (!validToolsById[activeTabId] || activeTabId === 'pet') {
      activeTabId = openTabIds.length > 0 ? openTabIds[openTabIds.length - 1] : 'home'
    } else if (!seen.has(activeTabId)) {
      // 兜底：若活跃工具未写入列表但本身有效，则补入打开标签列表
      openTabIds.push(activeTabId)
    }
  }

  const view = parsed.view === 'list' ? 'list' : 'home'
  const listMode = VALID_LIST_MODES.has(parsed.listMode) ? parsed.listMode : 'all'
  const activeCategory = listMode === 'category' && typeof parsed.activeCategory === 'string'
    ? parsed.activeCategory.trim()
    : ''

  return {
    openTabIds,
    activeTabId,
    view,
    listMode,
    activeCategory,
  }
}

/**
 * 构造用于落盘的主窗口工作区状态载荷。
 *
 * @param {object} state - 当前主窗口状态
 * @returns {{ openTabIds: string[], activeTabId: string, view: string, listMode: string, activeCategory: string, updatedAt: number }}
 */
export function buildSessionPayload({
  openTabs = [],
  activeTabId = 'home',
  view = 'home',
  listMode = 'all',
  activeCategory = '',
} = {}) {
  const seen = new Set()
  const openTabIds = []
  if (Array.isArray(openTabs)) {
    for (const tab of openTabs) {
      const id = typeof tab === 'string' ? tab : tab?.id
      if (typeof id === 'string' && id && id !== 'pet' && !seen.has(id)) {
        seen.add(id)
        openTabIds.push(id)
        if (openTabIds.length >= MAX_RESTORED_TABS) break
      }
    }
  }

  const cleanActive = typeof activeTabId === 'string' && activeTabId ? activeTabId : 'home'
  const cleanView = view === 'list' ? 'list' : 'home'
  const cleanListMode = VALID_LIST_MODES.has(listMode) ? listMode : 'all'
  const cleanCategory = cleanListMode === 'category' && typeof activeCategory === 'string'
    ? activeCategory
    : ''

  return {
    openTabIds,
    activeTabId: cleanActive,
    view: cleanView,
    listMode: cleanListMode,
    activeCategory: cleanCategory,
    updatedAt: Date.now(),
  }
}

/**
 * 将当前主窗口工具标签与视图状态同步写入 localStorage 与 toolbox.db。
 */
export function persistWorkspaceSession(state) {
  const payload = buildSessionPayload(state)
  try {
    writeStorage('app', KEY_LAST_SESSION, JSON.stringify(payload))
    return true
  } catch {
    return false
  }
}

/**
 * 读取并校验上次保存的主窗口工具会话状态。
 */
export function loadWorkspaceSession(validToolsById = {}) {
  const ls = getLocalStorage()
  if (!ls) return null
  try {
    const raw = ls.getItem(KEY_LAST_SESSION)
    return sanitizeSessionPayload(raw, validToolsById)
  } catch {
    return null
  }
}
