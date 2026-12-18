// 业务逻辑组合式函数：负责 MQTT 接收消息流水缓存、主题/内容实时过滤检索、偏好持久化与日志导出
import { ref, computed, watch } from 'vue'
import { loadMqttClientPrefs, saveMqttClientPrefs } from '../utils/mqttClientPrefs.js'
import { formatMqttMessagesExport } from '../utils/mqttHelpers.js'

export function useMqttMessages({ copy, showToast, run, runnerState, matchMqttTopic, onStatusApply }) {
  const prefs = loadMqttClientPrefs().messages

  const logs = ref([])
  // 与后端 maxLogs 保持一致；记录最新日志 ID 用于增量轮询
  const MAX_LOGS = 600
  let lastLogID = 0
  const filterDirection = ref(prefs.filterDirection)
  const filterTopic = ref(prefs.filterTopic)
  const filterKeyword = ref(prefs.filterKeyword)
  const autoScroll = ref(prefs.autoScroll)

  watch([filterDirection, filterTopic, filterKeyword, autoScroll], ([dir, topic, kw, scroll]) => {
    saveMqttClientPrefs({
      messages: {
        filterDirection: dir,
        filterTopic: topic,
        filterKeyword: kw,
        autoScroll: scroll,
      },
    })
  })

  // 消息卡片展开状态与显示模式: { [msgId]: 'json' | 'text' | 'hex' }
  const payloadViewModes = ref({})

  function setLogs(newLogs, incremental = false) {
    const incoming = newLogs || []
    if (incremental) {
      // 增量响应：仅合并 ID 更新的新消息，并按上限裁剪
      const fresh = incoming.filter((l) => l.id > lastLogID)
      if (fresh.length === 0) return
      const merged = logs.value.concat(fresh)
      logs.value = merged.length > MAX_LOGS ? merged.slice(merged.length - MAX_LOGS) : merged
      lastLogID = fresh[fresh.length - 1].id || lastLogID
      return
    }
    logs.value = incoming
    lastLogID = incoming.length ? (incoming[incoming.length - 1].id || 0) : 0
  }

  function getLastLogId() {
    return lastLogID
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
    const res = await run({ action: 'clear-logs' }, '已清空消息日志')
    if (!res) {
      showToast(runnerState?.error || '清空消息日志失败', 'error')
      return false
    }
    if (typeof onStatusApply === 'function') {
      onStatusApply(res)
    }
    return true
  }

  // 导出日志
  function exportLogs() {
    if (filteredLogs.value.length === 0) {
      showToast('当前暂无可导出的消息记录', 'warn')
      return
    }

    const content = formatMqttMessagesExport(filteredLogs.value)
    const blob = new Blob([content], { type: 'application/json;charset=utf-8' })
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
    filteredLogs,
    setLogs,
    getLastLogId,
    getPayloadMode,
    setPayloadMode,
    copyPayload,
    handleClearLogs,
    exportLogs,
  }
}
