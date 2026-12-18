// 数据库客户端：窗口事件监听与卸载清理
import { onMounted, onUnmounted } from 'vue'

export function setupDatabaseClientLifecycle({
  loadConnections,
  loadSqlHistory,
  handleGlobalClickForTabs,
  handleGlobalPointerDown,
  handleTableKeyDown,
  cleanupAllConnections,
}) {
  onMounted(async () => {
    await loadConnections()
    loadSqlHistory()
    window.addEventListener('pointerdown', handleGlobalClickForTabs)
    window.addEventListener('pointerdown', handleGlobalPointerDown)
    window.addEventListener('click', handleGlobalPointerDown)
    window.addEventListener('contextmenu', handleGlobalPointerDown)
    window.addEventListener('keydown', handleTableKeyDown, true)
    window.addEventListener('beforeunload', cleanupAllConnections)
  })

  onUnmounted(() => {
    window.removeEventListener('pointerdown', handleGlobalClickForTabs)
    window.removeEventListener('pointerdown', handleGlobalPointerDown)
    window.removeEventListener('click', handleGlobalPointerDown)
    window.removeEventListener('contextmenu', handleGlobalPointerDown)
    window.removeEventListener('keydown', handleTableKeyDown, true)
    window.removeEventListener('beforeunload', cleanupAllConnections)
    cleanupAllConnections()
  })
}
