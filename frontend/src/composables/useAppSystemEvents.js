// 应用全局事件：窗口监听注册/注销、焦点同步与截屏快捷键
import { onMounted, onUnmounted } from 'vue'
import { EventsOff, EventsOn } from '@wailsjs/runtime/runtime'
import { handleAppWindowFocus } from './appStartup.js'

export function useAppSystemEvents({
  openTool,
  onKeydown,
  triggerScreenshotHotkeyCapture,
  handleWindowResizeSave,
  handleBeforeUnload,
  saveCurrentWorkspaceSession,
  cleanupSessionTimers,
  handleDataRestored,
}) {
  function handleOpenToolEvent(e) {
    if (e.detail?.id) openTool(e.detail.id)
  }

  function handleWindowFocus() {
    handleAppWindowFocus()
  }

  onMounted(() => {
    window.addEventListener('keydown', onKeydown)
    window.addEventListener('toolbox:data-restored', handleDataRestored)
    window.addEventListener('focus', handleWindowFocus)
    window.addEventListener('resize', handleWindowResizeSave)
    window.addEventListener('beforeunload', handleBeforeUnload)
    window.addEventListener('toolbox:before-quit', saveCurrentWorkspaceSession)
    window.addEventListener('toolbox:open-tool', handleOpenToolEvent)
    EventsOn?.('toolbox:hotkey-screenshot', triggerScreenshotHotkeyCapture)
  })

  onUnmounted(() => {
    cleanupSessionTimers()
    window.removeEventListener('keydown', onKeydown)
    window.removeEventListener('toolbox:data-restored', handleDataRestored)
    window.removeEventListener('focus', handleWindowFocus)
    window.removeEventListener('resize', handleWindowResizeSave)
    window.removeEventListener('beforeunload', handleBeforeUnload)
    window.removeEventListener('toolbox:before-quit', saveCurrentWorkspaceSession)
    window.removeEventListener('toolbox:open-tool', handleOpenToolEvent)
    EventsOff?.('toolbox:hotkey-screenshot')
  })
}
