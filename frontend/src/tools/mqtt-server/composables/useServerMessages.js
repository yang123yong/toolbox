// useServerMessages.js: 实时抓包日志过滤、格式化显示与滚动同步
import { computed, nextTick, ref } from 'vue'

export function useServerMessages({ copy, showToast }) {
  const searchQuery = ref('')
  const typeFilter = ref('all') // all | publish | lifecycle | sub
  const formatMode = ref('utf8') // utf8 | json | hex
  const autoScroll = ref(true)
  const listContainerEl = ref(null)

  function scrollToBottom() {
    if (!autoScroll.value || !listContainerEl.value) return
    nextTick(() => {
      listContainerEl.value.scrollTop = listContainerEl.value.scrollHeight
    })
  }

  function getFilteredLogs(logs) {
    if (!logs || !Array.isArray(logs)) return []
    const q = searchQuery.value.trim().toLowerCase()
    const filter = typeFilter.value

    return logs.filter((item) => {
      // 1. 类型过滤
      if (filter === 'publish' && item.type !== 'publish') return false
      if (filter === 'lifecycle' && item.type !== 'connect' && item.type !== 'disconnect') return false
      if (filter === 'sub' && item.type !== 'subscribe' && item.type !== 'unsubscribe') return false

      // 2. 搜索关键词
      if (q) {
        const matchTopic = item.topic && item.topic.toLowerCase().includes(q)
        const matchClient = item.clientId && item.clientId.toLowerCase().includes(q)
        const matchPayload = item.payload && item.payload.toLowerCase().includes(q)
        const matchDetail = item.detail && item.detail.toLowerCase().includes(q)
        return matchTopic || matchClient || matchPayload || matchDetail
      }
      return true
    })
  }

  // 格式化展示单条 Payload
  function formatPayload(payload, mode) {
    if (!payload) return ''
    if (mode === 'json') {
      try {
        const obj = JSON.parse(payload)
        return JSON.stringify(obj, null, 2)
      } catch {
        return payload
      }
    }
    if (mode === 'hex') {
      const bytes = new TextEncoder().encode(payload)
      return Array.from(bytes)
        .map((b) => b.toString(16).padStart(2, '0').toUpperCase())
        .join(' ')
    }
    return payload
  }

  async function copyPayload(payload) {
    if (!payload) return
    await copy(payload)
    showToast('已复制 Payload 到剪切板', 'success')
  }

  return {
    searchQuery,
    typeFilter,
    formatMode,
    autoScroll,
    listContainerEl,
    scrollToBottom,
    getFilteredLogs,
    formatPayload,
    copyPayload,
  }
}

