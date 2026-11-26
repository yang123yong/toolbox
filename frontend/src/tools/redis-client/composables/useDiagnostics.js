// Redis 运维诊断 Composable：慢查询日志 (Slowlog) 监控与客户端连接监控 (Client List)
import { ref } from 'vue'

export function useDiagnostics({
  runner,
  run,
  silentRun,
  showToast,
  showConfirm,
}) {
  const showSlowlogModal = ref(false)
  const slowlogList = ref([])
  const isLoadingSlowlog = ref(false)

  const showClientListModal = ref(false)
  const clientList = ref([])
  const isLoadingClients = ref(false)

  // 慢日志查询与清空
  async function openSlowlogModal() {
    showSlowlogModal.value = true
    isLoadingSlowlog.value = true
    try {
      const res = await silentRun({ action: 'slowlog-get', count: 50 })
      if (res && res.logs) {
        slowlogList.value = res.logs
      } else if (!res && runner?.error) {
        showToast(`获取慢日志失败: ${runner.error}`, 'error')
      }
    } catch (err) {
      showToast(`获取慢日志失败: ${err?.message || err}`, 'error')
    } finally {
      isLoadingSlowlog.value = false
    }
  }

  async function resetSlowlog() {
    showConfirm({
      title: '清空慢查询记录',
      message: '确认清空 Redis 慢查询日志 (Slowlog) 吗？此操作将重置慢日志计数。',
      confirmText: '清空',
      type: 'danger',
      onConfirm: async () => {
        try {
          const res = await run({ action: 'slowlog-reset' }, '慢日志已清空')
          if (!res) {
            showToast(`清空失败: ${runner?.error || '操作未生效'}`, 'error')
            return
          }
          showToast('已清空慢查询记录', 'success')
          slowlogList.value = []
        } catch (err) {
          showToast(`清空失败: ${err?.message || err}`, 'error')
        }
      },
    })
  }

  // 活跃客户端列表
  async function openClientListModal() {
    showClientListModal.value = true
    isLoadingClients.value = true
    try {
      const res = await silentRun({ action: 'client-list' })
      if (res && res.clients) {
        clientList.value = res.clients
      } else if (!res && runner?.error) {
        showToast(`获取客户端列表失败: ${runner.error}`, 'error')
      }
    } catch (err) {
      showToast(`获取客户端列表失败: ${err?.message || err}`, 'error')
    } finally {
      isLoadingClients.value = false
    }
  }

  return {
    showSlowlogModal,
    slowlogList,
    isLoadingSlowlog,
    showClientListModal,
    clientList,
    isLoadingClients,
    openSlowlogModal,
    resetSlowlog,
    openClientListModal,
  }
}
