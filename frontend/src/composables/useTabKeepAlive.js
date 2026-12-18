// useTabKeepAlive.js: 主窗口工具标签保活策略，仅保留最近激活的有限数量工具实例，冷标签卸载释放内存
import { computed, ref, watch } from 'vue'

// 同时保活的工具标签上限（当前活动标签 + 最近激活的 3 个），其余标签切回时重新挂载
export const MAX_ALIVE_TABS = 4

export function useTabKeepAlive({ openTabs, activeTabId, maxAlive = MAX_ALIVE_TABS }) {
  const aliveIds = ref([]) // 最近激活在前
  const guards = new Map() // tabId -> Set<() => boolean>，返回 true 表示暂不允许卸载

  function registerGuard(tabId, guard) {
    const id = String(tabId || '')
    if (!id) return () => {}
    const read = typeof guard === 'function' ? guard : () => Boolean(guard?.value)
    let set = guards.get(id)
    if (!set) {
      set = new Set()
      guards.set(id, set)
    }
    set.add(read)
    return () => {
      const current = guards.get(id)
      if (!current) return
      current.delete(read)
      if (current.size === 0) {
        guards.delete(id)
      }
    }
  }

  function isGuarded(tabId) {
    const set = guards.get(tabId)
    if (!set || set.size === 0) return false
    for (const read of set) {
      try {
        if (read()) return true
      } catch {
        // 守卫异常时按可安全卸载处理
      }
    }
    return false
  }

  function pruneAlive() {
    const openSet = new Set(openTabs.value.map((tab) => tab.id))
    const active = activeTabId.value
    let next = aliveIds.value.filter((id) => openSet.has(id))
    if (active && active !== 'home' && openSet.has(active)) {
      next = [active, ...next.filter((id) => id !== active)]
    }
    if (next.length > maxAlive) {
      for (let i = next.length - 1; i >= 0 && next.length > maxAlive; i--) {
        const id = next[i]
        if (id === active) continue
        if (isGuarded(id)) continue
        next.splice(i, 1)
      }
    }
    const changed =
      next.length !== aliveIds.value.length || next.some((id, idx) => id !== aliveIds.value[idx])
    if (changed) {
      aliveIds.value = next
    }
  }

  // 同步刷新，确保 activeTabId 切换的同一渲染周期内新标签已加入保活列表
  watch(() => activeTabId.value, pruneAlive, { flush: 'sync' })
  watch(() => openTabs.value.map((tab) => tab.id).join('\u0000'), pruneAlive, { flush: 'sync' })
  pruneAlive()

  const visibleTabs = computed(() => {
    const alive = new Set(aliveIds.value)
    return openTabs.value.filter((tab) => alive.has(tab.id))
  })

  return {
    aliveIds,
    visibleTabs,
    registerGuard,
    isGuarded,
  }
}
