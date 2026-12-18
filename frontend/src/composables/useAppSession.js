// 应用会话持久化：工作区标签恢复、窗口尺寸保存与退出前落盘
import { watch } from 'vue'
import { loadWorkspaceSession, persistWorkspaceSession } from '@/utils/sessionState.js'
import { resolveToolComponent } from '@/tools/index.js'
import { flushSQLiteWrites } from '@/utils/sqliteStore.js'

export function useAppSession({
  openTabs,
  activeTabId,
  view,
  listMode,
  activeCategory,
  activeId,
  isStandalone,
  isPetMode,
  sessionRestored,
  byId,
  restoreSession,
}) {
  /**
   * 在主窗口启动阶段，按上次退出前保留的会话状态恢复已打开的工具标签与当前窗口视图。
   */
  function restoreWorkspaceSessionIfNeeded() {
    if (isStandalone.value || isPetMode.value || !restoreSession.value) {
      return
    }
    const saved = loadWorkspaceSession(byId.value)
    if (!saved) {
      return
    }
    const validIds = saved.openTabIds.filter((id) => Boolean(byId.value[id] && resolveToolComponent(id)))
    if (validIds.length > 0) {
      openTabs.value = validIds.map((id) => {
        const tool = byId.value[id]
        return {
          id: tool.id,
          name: tool.name,
          icon: tool.icon || 'box',
        }
      })
    }
    view.value = saved.view
    listMode.value = saved.listMode
    activeCategory.value = saved.activeCategory
    if (saved.activeTabId !== 'home' && validIds.includes(saved.activeTabId)) {
      activeTabId.value = saved.activeTabId
      activeId.value = saved.activeTabId
    } else {
      activeTabId.value = 'home'
      activeId.value = ''
    }
  }

  function saveCurrentWorkspaceSession() {
    if (!sessionRestored.value || isStandalone.value || isPetMode.value) return
    persistWorkspaceSession({
      openTabs: openTabs.value,
      activeTabId: activeTabId.value,
      view: view.value,
      listMode: listMode.value,
      activeCategory: activeCategory.value,
    })
  }

  watch(
    [openTabs, activeTabId, view, listMode, activeCategory],
    () => {
      saveCurrentWorkspaceSession()
    },
    { deep: true }
  )

  let resizeBoundsTimer = null
  function handleWindowResizeSave() {
    if (!sessionRestored.value || isStandalone.value || isPetMode.value) return
    if (resizeBoundsTimer) clearTimeout(resizeBoundsTimer)
    resizeBoundsTimer = setTimeout(() => {
      try {
        window?.go?.main?.App?.SaveMainWindowBounds?.()
      } catch {}
    }, 450)
  }

  function handleBeforeUnload() {
    saveCurrentWorkspaceSession()
    try {
      window?.go?.main?.App?.SaveMainWindowBounds?.()
    } catch {}
    flushSQLiteWrites(200)
  }

  function cleanupSessionTimers() {
    if (resizeBoundsTimer) clearTimeout(resizeBoundsTimer)
  }

  return {
    restoreWorkspaceSessionIfNeeded,
    saveCurrentWorkspaceSession,
    handleWindowResizeSave,
    handleBeforeUnload,
    cleanupSessionTimers,
  }
}
