// mqttHelpers.js: mqtt-client HEX 校验、严格大小写 MQTT 主题匹配与消息导出格式化辅助

/**
 * 校验并清洗十六进制发送载荷，兼容空格、换行、制表符、逗号、分号及 0x 前缀。
 */
export function parseMqttHexInput(raw) {
  if (typeof raw !== 'string') {
    return { ok: false, normalized: '', error: 'HEX 载荷不能为空' }
  }
  const tokens = raw.trim().split(/[\s,;]+/).filter(Boolean)
  const cleanHex = tokens.map((tok) => tok.replace(/^0x/i, '')).join('')

  if (!cleanHex) {
    return { ok: false, normalized: '', error: 'HEX 载荷不能为空' }
  }
  if (/[^0-9a-fA-F]/.test(cleanHex)) {
    return {
      ok: false,
      normalized: '',
      error: 'HEX 数据包含非法字符（仅支持 0-9 / A-F、空格、逗号、分号及 0x 前缀）',
    }
  }
  if (cleanHex.length % 2 !== 0) {
    return {
      ok: false,
      normalized: '',
      error: `HEX 字符串长度必须为偶数位（当前 ${cleanHex.length} 位）`,
    }
  }
  return { ok: true, normalized: cleanHex.toUpperCase(), error: '' }
}

/**
 * MQTT 主题通配符匹配（遵循 MQTT 规范，严格区分大小写，支持 + 和 #）。
 */
export function matchMqttTopicStrict(filter, topic) {
  if (!filter || !topic) return false
  if (filter === '#' || filter === topic) return true

  const filterParts = filter.split('/')
  const topicParts = topic.split('/')

  for (let i = 0; i < filterParts.length; i++) {
    const f = filterParts[i]
    if (f === '#') {
      return true
    }
    if (i >= topicParts.length) {
      return false
    }
    if (f !== '+' && f !== topicParts[i]) {
      return false
    }
  }
  return filterParts.length === topicParts.length
}

/**
 * 格式化导出 JSON（带 UTF-8 BOM）。
 */
export function formatMqttMessagesExport(list) {
  if (!Array.isArray(list) || list.length === 0) return ''
  const exportData = list.map((item) => ({
    id: item.id,
    time: item.time,
    direction: item.direction === 'rx' ? '接收 (RX)' : (item.direction === 'tx' ? '发布 (TX)' : '系统 (SYS)'),
    topic: item.topic,
    qos: item.qos,
    retained: item.retained,
    size: item.size,
    payload: item.payload,
  }))
  return '\uFEFF' + JSON.stringify(exportData, null, 2)
}
