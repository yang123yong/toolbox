// useTabDiscardGuard.js: 工具标签卸载保护，存在活跃连接或未保存内容时阻止 LRU 冷标签卸载
import { inject, onUnmounted } from 'vue'

export function useTabDiscardGuard(tabId, guard) {
  const registry = inject('tabDiscardRegistry', null)
  if (!registry || typeof registry.register !== 'function') return
  const unregister = registry.register(tabId, guard)
  onUnmounted(() => {
    if (typeof unregister === 'function') {
      unregister()
    }
  })
}
