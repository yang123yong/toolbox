// 应用启动流程：独立窗口/桌宠模式识别、目录与授权加载、会话恢复入口
import { bootstrapSQLiteStore, refreshSQLiteSnapshot } from '@/utils/sqliteStore.js'
import { reloadPreferences } from '@/composables/usePreferences.js'
import { GetStartupTool } from '@wailsjs/go/main/App'
import { WindowSetTitle } from '@wailsjs/runtime/runtime'

export function parseToolTarget(raw) {
  if (!raw) return { toolId: '', subMode: '' }
  const idx = raw.indexOf(':')
  if (idx !== -1) {
    return { toolId: raw.slice(0, idx), subMode: raw.slice(idx + 1) }
  }
  return { toolId: raw, subMode: '' }
}

export function enablePetModeDocument() {
  if (typeof document === 'undefined') return
  document.documentElement.classList.add('pet-mode')
  document.body.classList.add('pet-mode')
  document.documentElement.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
  document.body.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
}

export function resolveStandaloneWindowTitle(toolId, subMode, toolMeta) {
  if (toolId === 'tcp-debugger' && subMode === 'client') {
    return 'TCP 客户端 - Toolbox'
  }
  if (toolId === 'tcp-debugger' && subMode === 'server') {
    return 'TCP 服务端 - Toolbox'
  }
  if (toolId === 'websocket-debugger' && subMode === 'client') {
    return 'WebSocket 客户端 - Toolbox'
  }
  if (toolId === 'websocket-debugger' && subMode === 'server') {
    return 'WebSocket 服务端 - Toolbox'
  }
  return toolMeta?.name ? `${toolMeta.name} - Toolbox` : 'Toolbox'
}

export async function runAppStartup({
  urlTool,
  isPetMode,
  isStandalone,
  activeId,
  activeTabId,
  subMode,
  startupChecked,
  sessionRestored,
  allCatalog,
  byId,
  load,
  loadLicenseStatus,
  prune,
  restoreWorkspaceSessionIfNeeded,
  checkDesktopShortcutOnStartup,
}) {
  try {
    // 先完成 toolbox.db 初始化与一次性迁移，确保跨窗口与备份迁移后的配置立即可用
    await bootstrapSQLiteStore()
    reloadPreferences()

    // 1. 优先探测是否为独立窗口启动（GetStartupTool 为毫秒级后端内存变量读取）
    let rawStartup = urlTool
    if (!rawStartup && window?.go?.main?.App?.GetStartupTool) {
      try {
        rawStartup = await GetStartupTool()
      } catch (err) {
        console.warn('获取 GetStartupTool 失败:', err)
      }
    }

    if (rawStartup === 'pet' || isPetMode.value) {
      isPetMode.value = true
      enablePetModeDocument()
      startupChecked.value = true
      return
    }

    if (rawStartup) {
      const { toolId, subMode: parsedSubMode } = parseToolTarget(rawStartup)
      isStandalone.value = true
      activeId.value = toolId
      activeTabId.value = toolId
      subMode.value = parsedSubMode

      // 并行加载工具目录与证书状态，确保挂载工具前工具元数据已就绪
      await Promise.all([load(), loadLicenseStatus()])
      startupChecked.value = true

      const targetTitle = resolveStandaloneWindowTitle(toolId, parsedSubMode, byId.value[toolId])
      if (window?.runtime?.WindowSetTitle) {
        WindowSetTitle(targetTitle)
      }
      return
    }

    // 2. 主窗口正常启动加载流程
    await Promise.all([load(), loadLicenseStatus()])
    prune(allCatalog.value.map((item) => item.id))
    restoreWorkspaceSessionIfNeeded()
    sessionRestored.value = true
    startupChecked.value = true
    checkDesktopShortcutOnStartup()
  } catch (e) {
    console.error('初始化失败:', e)
    sessionRestored.value = true
    startupChecked.value = true
  }
}

export async function handleAppWindowFocus() {
  if (typeof document !== 'undefined' && document.visibilityState === 'hidden') return
  const { changedKeys } = await refreshSQLiteSnapshot()
  if (changedKeys.some((k) => k.startsWith('toolbox.preferences.') || k.startsWith('toolbox.nav.'))) {
    reloadPreferences()
  }
}
