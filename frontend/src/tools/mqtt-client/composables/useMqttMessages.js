import { ref, computed, nextTick } from 'vue'

export function useMqttMessages({ copy, showToast, run, matchMqttTopic, onStatusApply }) {
  const logs = ref([])
  const filterDirection = ref('all')
  const filterTopic = ref('')
  const filterKeyword = ref('')
  const autoScroll = ref(true)
  const logsContainerRef = ref(null)

  // 消息卡片展开状态与显示模式: { [msgId]: 'json' | 'text' | 'hex' }
  const payloadViewModes = ref({})

  // 自动滚动到最新消息
  function scrollToBottom() {
    nextTick(() => {
      if (logsContainerRef.value) {
        logsContainerRef.value.scrollTop = logsContainerRef.value.scrollHeight
      }
    })
  }

  function setLogs(newLogs) {
    const prevCount = logs.value.length
    logs.value = newLogs || []

    if (autoScroll.value && logs.value.length > prevCount) {
      scrollToBottom()
    }
  }

  // 过滤后的日志列表
  const filteredLogs = computed(() => {
    return logs.value.filter(item => {
      // 方向过滤
      if (filterDirection.value !== 'all') {
        if (filterDirection.value === 'rx' && item.direction !== 'rx') return false
        if (filterDirection.value === 'tx' && item.direction !== 'tx') return false
      }

      // 主题过滤（支持 MQTT 通配符模式如 sensor/+/data，以及常规子串模糊搜索）
      if (filterTopic.value.trim()) {
        const ft = filterTopic.value.trim()
        const itemTopic = item.topic || ''
        const isWildcard = ft.includes('+') || ft.includes('#')

        if (isWildcard) {
          if (!matchMqttTopic(ft, itemTopic)) return false
        } else {
          const matchesSubstr = itemTopic.toLowerCase().includes(ft.toLowerCase())
          const matchesWildcard = matchMqttTopic(ft, itemTopic)
          if (!matchesSubstr && !matchesWildcard) return false
        }
      }

      // 关键词过滤
      if (filterKeyword.value.trim()) {
        const kw = filterKeyword.value.trim().toLowerCase()
        const inPayload = item.payload && item.payload.toLowerCase().includes(kw)
        const inTopic = item.topic && item.topic.toLowerCase().includes(kw)
        if (!inPayload && !inTopic) return false
      }

      return true
    })
  })

  // 切换单条消息的查看模式
  function getPayloadMode(msg) {
    return payloadViewModes.value[msg.id] || msg.format || 'text'
  }

  function setPayloadMode(msgId, mode) {
    payloadViewModes.value[msgId] = mode
  }

  // 复制载荷
  function copyPayload(text) {
    copy(text, '消息载荷已复制到剪贴板')
  }

  // 清空日志
  async function handleClearLogs() {
    try {
      const res = await run({ action: 'clear-logs' }, '已清空消息日志')
      if (res && typeof onStatusApply === 'function') {
        onStatusApply(res)
      }
    } catch (err) {
      showToast(`清空失败: ${err?.message || err}`, 'error')
    }
  }

  // 导出日志
  function exportLogs() {
    if (filteredLogs.value.length === 0) {
      showToast('当前暂无可导出的消息记录', 'warn')
      return
    }

    const exportData = filteredLogs.value.map(item => ({
      id: item.id,
      time: item.time,
      direction: item.direction === 'rx' ? '接收 (RX)' : (item.direction === 'tx' ? '发布 (TX)' : '系统 (SYS)'),
      topic: item.topic,
      qos: item.qos,
      retained: item.retained,
      size: item.size,
      payload: item.payload,
    }))

    const blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `mqtt_messages_${new Date().toISOString().slice(0, 10)}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)

    showToast(`已导出 ${filteredLogs.value.length} 条消息记录为 JSON 文件`, 'success')
  }

  return {
    logs,
    filterDirection,
    filterTopic,
    filterKeyword,
    autoScroll,
    logsContainerRef,
    filteredLogs,
    scrollToBottom,
    setLogs,
    getPayloadMode,
    setPayloadMode,
    copyPayload,
    handleClearLogs,
    exportLogs,
  }
}
