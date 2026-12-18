// 首次启动桌面快捷方式引导状态机
import { ref } from 'vue'
import { syncKVToSQLite } from '@/utils/sqliteStore.js'
import { CreateDesktopShortcut, HasDesktopShortcut } from '@wailsjs/go/main/App'

export function useShortcutPrompt({ isStandalone, licenseStatus, showToast }) {
  const STORAGE_KEY_SHORTCUT_PROMPTED = 'toolbox.shortcut.prompted_v1'
  const showShortcutModal = ref(false)
  const creatingShortcut = ref(false)

  async function checkDesktopShortcutOnStartup() {
    if (isStandalone.value) return
    try {
      const prompted = window.localStorage.getItem(STORAGE_KEY_SHORTCUT_PROMPTED)
      if (prompted) return

      if (window?.go?.main?.App?.HasDesktopShortcut) {
        const hasShortcut = await HasDesktopShortcut()
        if (!hasShortcut) {
          // 等主窗口加载稳妥后，延迟 800ms 弹出新手向导
          setTimeout(() => {
            // 若存在全局授权未激活阻断，暂不抢占视觉焦点
            if (!licenseStatus.value.canUse) return
            showShortcutModal.value = true
          }, 800)
        } else {
          window.localStorage.setItem(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
          syncKVToSQLite(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
        }
      }
    } catch (e) {
      console.warn('检测桌面快捷方式状态失败:', e)
    }
  }

  async function handleConfirmCreateShortcut() {
    creatingShortcut.value = true
    try {
      if (window?.go?.main?.App?.CreateDesktopShortcut) {
        await CreateDesktopShortcut()
        showToast('桌面快捷方式已成功创建！', 'success')
      } else {
        showToast('当前环境不支持快捷方式生成', 'info')
      }
    } catch (e) {
      showToast(`创建快捷方式失败: ${e?.message || e}`, 'error')
    } finally {
      creatingShortcut.value = false
      showShortcutModal.value = false
      try {
        window.localStorage.setItem(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
        syncKVToSQLite(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
      } catch (e) {}
    }
  }

  function handleCancelShortcut() {
    showShortcutModal.value = false
    try {
      window.localStorage.setItem(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
      syncKVToSQLite(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
    } catch (e) {}
  }

  return {
    showShortcutModal,
    creatingShortcut,
    checkDesktopShortcutOnStartup,
    handleConfirmCreateShortcut,
    handleCancelShortcut,
  }
}
