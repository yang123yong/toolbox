// 业务逻辑组合式函数：负责 MQTT 主题订阅列表维护、专属主题色彩映射、新增订阅表单校验与退订处理
import { ref, reactive } from 'vue'

export function useMqttSubscriptions({ run, showToast, onStatusApply }) {
  const subscriptions = ref([])
  const showAddSubModal = ref(false)

  const newSub = reactive({
    topic: 'test/topic',
    qos: 0,
    color: '#39c5bb',
  })

  // 快捷订阅主题预设
  const quickSubTopics = [
    { label: '全部主题 (#)', topic: '#' },
    { label: '测试主题 (test/#)', topic: 'test/#' },
    { label: '传感器数据 (sensor/+/data)', topic: 'sensor/+/data' },
    { label: '系统监控 ($SYS/#)', topic: '$SYS/#' },
  ]

  // 预设主题标识色
  const colorPalette = [
    '#39c5bb', '#58a6ff', '#3fb950', '#bc8cff',
    '#d29922', '#f0883e', '#ff7b72', '#79c0ff',
  ]

  // MQTT 主题通配符匹配 (+ 与 #)
  function matchMqttTopic(filter, topic) {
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
      if (f !== '+' && f.toLowerCase() !== topicParts[i].toLowerCase()) {
        return false
      }
    }
    return filterParts.length === topicParts.length
  }

  // 根据主题获取对应的色彩标识
  function getTopicColor(topic) {
    const exact = subscriptions.value.find(s => s.topic === topic)
    if (exact && exact.color) return exact.color

    const matched = subscriptions.value.find(s => matchMqttTopic(s.topic, topic))
    if (matched && matched.color) return matched.color

    return '#58a6ff'
  }

  // 订阅主题
  async function handleSubscribe(customTopic) {
    const topic = (customTopic || newSub.topic || '').trim()
    if (!topic) {
      showToast('请输入要订阅的主题 (Topic)', 'warn')
      return
    }

    try {
      const res = await run({
        action: 'subscribe',
        topic,
        qos: Number(newSub.qos) || 0,
        color: newSub.color,
      }, `已订阅主题: ${topic}`)

      if (res) {
        if (typeof onStatusApply === 'function') {
          onStatusApply(res)
        }
        showAddSubModal.value = false
      }
    } catch (err) {
      showToast(`订阅失败: ${err?.message || err}`, 'error')
    }
  }

  // 取消订阅
  async function handleUnsubscribe(topic) {
    try {
      const res = await run({
        action: 'unsubscribe',
        topic,
      }, `已取消订阅: ${topic}`)

      if (res && typeof onStatusApply === 'function') {
        onStatusApply(res)
      }
    } catch (err) {
      showToast(`取消订阅失败: ${err?.message || err}`, 'error')
    }
  }

  function setSubscriptions(newSubs) {
    subscriptions.value = newSubs || []
  }

  return {
    subscriptions,
    showAddSubModal,
    newSub,
    quickSubTopics,
    colorPalette,
    matchMqttTopic,
    getTopicColor,
    handleSubscribe,
    handleUnsubscribe,
    setSubscriptions,
  }
}
