// useServerClients.js: 在线客户端管理、关键字过滤与踢出控制
import { computed, ref } from 'vue'

export function useServerClients({ run, showToast, onStatusApply }) {
  const searchQuery = ref('')
  const selectedClientId = ref('')

  // 根据搜索关键字过滤客户端
  function getFilteredClients(clients) {
    if (!clients || !Array.isArray(clients)) return []
    const q = searchQuery.value.trim().toLowerCase()
    if (!q) return clients

    return clients.filter((c) => {
      const matchId = c.id && c.id.toLowerCase().includes(q)
      const matchRemote = c.remote && c.remote.toLowerCase().includes(q)
      const matchUser = c.username && c.username.toLowerCase().includes(q)
      const matchSubs = c.subscriptions && c.subscriptions.some((s) => s.topic.toLowerCase().includes(q))
      return matchId || matchRemote || matchUser || matchSubs
    })
  }

  // 踢出指定客户端
  async function kickClient(clientId) {
    if (!clientId) return
    try {
      const res = await run({ action: 'kick', clientId }, `踢出客户端 ${clientId}`)
      if (res) {
        showToast(`已强制断开客户端: ${clientId}`, 'success')
        if (onStatusApply) {
          onStatusApply(res)
        }
      }
    } catch (err) {
      showToast(err?.message || '踢出客户端失败', 'error')
    }
  }

  return {
    searchQuery,
    selectedClientId,
    getFilteredClients,
    kickClient,
  }
}

