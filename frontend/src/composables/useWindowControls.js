// 主窗口标题栏窗口控制逻辑：最小化/最大化/关闭确认/退出前落盘与桌宠启动
import { onMounted, onUnmounted, ref } from 'vue'
import { flushSQLiteWrites } from '@/utils/sqliteStore.js'
import { Quit, WindowIsMaximised, WindowMinimise, WindowToggleMaximise } from '@wailsjs/runtime/runtime'

export function useWindowControls({ isStandalone, closeAction, setCloseAction }) {
  const isMaximised = ref(false)
  const showExitModal = ref(false)

  async function updateMaximisedState() {
    try {
      isMaximised.value = await WindowIsMaximised()
    } catch (e) {
      // 忽略未在 Wails 容器中运行时的异常
    }
  }

  async function handleMinimise() {
    try {
      await WindowMinimise()
    } catch (e) {}
  }

  async function handleToggleMaximise() {
    try {
      await WindowToggleMaximise()
      setTimeout(updateMaximisedState, 150)
    } catch (e) {}
  }

  async function handleClose() {
    if (isStandalone.value) {
      try {
        await Quit()
      } catch (e) {}
      return
    }
    // 若用户设置了记住关闭偏好，直接执行对应行为
    if (closeAction.value === 'minimize') {
      handleMinimise()
      return
    }
    if (closeAction.value === 'quit') {
      confirmQuit()
      return
    }
    showExitModal.value = true
  }

  async function handleLaunchPet() {
    try {
      if (window?.go?.main?.App?.OpenToolInNewWindow) {
        await window.go.main.App.OpenToolInNewWindow('pet')
      }
    } catch (e) {
      console.error('打开桌宠失败:', e)
    }
  }

  async function confirmQuit() {
    showExitModal.value = false
    try {
      if (!isStandalone.value) {
        window.dispatchEvent(new CustomEvent('toolbox:before-quit'))
        await window?.go?.main?.App?.SaveMainWindowBounds?.()
        await flushSQLiteWrites(500)
      }
    } catch (e) {}
    try {
      await Quit()
    } catch (e) {}
  }

  function confirmMinimise() {
    showExitModal.value = false
    handleMinimise()
  }

  function cancelQuit() {
    showExitModal.value = false
  }

  function handleRememberPreference(action) {
    setCloseAction(action)
  }

  onMounted(() => {
    updateMaximisedState()
    window.addEventListener('resize', updateMaximisedState)
  })

  onUnmounted(() => {
    window.removeEventListener('resize', updateMaximisedState)
  })

  return {
    isMaximised,
    showExitModal,
    handleMinimise,
    handleToggleMaximise,
    handleClose,
    handleLaunchPet,
    confirmQuit,
    confirmMinimise,
    cancelQuit,
    handleRememberPreference,
  }
}
