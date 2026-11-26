// usePortActions.js: 端口快捷操作调度（浏览器打开、资源管理器定位、复制信息、进程安全查杀）
import { ref } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'
import { buildPortBrowserUrl } from '../utils/portInspectorPrefs.js'

export function usePortActions() {
  const { showToast } = useToast()

  // 确认终止弹窗状态
  const confirmModalOpen = ref(false)
  const pendingKillItem = ref(null)
  const killing = ref(false)

  function isWebPort(port) {
    const common = [80, 443, 3000, 5000, 5173, 8000, 8080, 8081, 8888, 9000, 9527]
    return common.includes(port)
  }

  // 在外部默认浏览器中快速打开 Web 端口
  async function openWeb(item) {
    const url = buildPortBrowserUrl(item)
    if (!url) {
      showToast('无效的端口地址', 'warn')
      return
    }
    try {
      const payload = JSON.stringify({
        action: 'open-browser',
        url,
      })
      const res = await RunTool('port-inspector', payload)
      if (res && res.success) {
        showToast(`已在浏览器中打开: ${res.url || url}`, 'success')
      } else {
        showToast(res?.message || '打开外部浏览器失败', 'error')
      }
    } catch (err) {
      showToast(`打开外部浏览器失败: ${err?.message || err}`, 'error')
    }
  }

  // 在系统资源管理器中定位并选中可执行文件
  async function openLocation(item) {
    if (!item.processPath && item.pid <= 4) {
      showToast('系统核心保护进程无独立程序路径', 'warn')
      return
    }
    try {
      const payload = JSON.stringify({
        action: 'open-location',
        pid: item.pid,
        path: item.processPath || '',
      })
      const res = await RunTool('port-inspector', payload)
      if (res && res.success) {
        showToast(`已在资源管理器中定位: ${item.processName}`, 'success')
      } else {
        showToast(res?.message || '未能定位该进程文件位置', 'warn')
      }
    } catch (err) {
      showToast(`定位文件失败: ${err?.message || err}`, 'error')
    }
  }

  // 复制详细信息
  function copyInfo(item) {
    const parts = [
      `${item.localAddr} (${item.protocol})`,
      `外部地址: ${item.foreignAddr}`,
      `状态: ${item.state}`,
      `PID: ${item.pid}`,
      `进程名: ${item.processName}`,
    ]
    if (item.processPath) {
      parts.push(`文件路径: ${item.processPath}`)
    }
    const text = parts.join(' | ')
    navigator.clipboard
      .writeText(text)
      .then(() => {
        showToast('已复制端口与完整进程信息')
      })
      .catch(() => {
        showToast('复制失败', 'error')
      })
  }

  // 触发终止弹窗确认
  function promptKill(item) {
    if (item.isSystem || item.pid <= 4) {
      showToast('受保护的系统核心进程，禁止终止', 'warn')
      return
    }
    pendingKillItem.value = item
    confirmModalOpen.value = true
  }

  // 执行查杀逻辑
  async function executeKill(onSuccess) {
    if (!pendingKillItem.value) return
    killing.value = true
    try {
      const payload = JSON.stringify({
        action: 'kill-process',
        pid: pendingKillItem.value.pid,
      })
      const res = await RunTool('port-inspector', payload)
      if (res && res.success) {
        showToast(res.message || '进程已成功终止', 'success')
        confirmModalOpen.value = false
        pendingKillItem.value = null
        if (typeof onSuccess === 'function') {
          await onSuccess()
        }
      } else {
        showToast(res?.message || '终止进程失败', 'error')
      }
    } catch (err) {
      showToast(`终止进程失败: ${err?.message || err}`, 'error')
    } finally {
      killing.value = false
    }
  }

  return {
    confirmModalOpen,
    pendingKillItem,
    killing,
    isWebPort,
    openWeb,
    openLocation,
    copyInfo,
    promptKill,
    executeKill,
  }
}
