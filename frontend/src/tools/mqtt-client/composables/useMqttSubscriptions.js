// 业务逻辑组合式函数：负责 MQTT 主题订阅列表维护、专属主题色彩映射、新增订阅表单校验与退订处理
import { ref, reactive } from 'vue'
import { matchMqttTopicStrict } from '../utils/mqttHelpers.js'

export function useMqttSubscriptions({ run, runnerState, showToast, onStatusApply }) {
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

  // MQTT 主题通配符匹配（严格区分大小写）
  function matchMqttTopic(filter, topic) {
    return matchMqttTopicStrict(filter, topic)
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
      return false
    }

    const res = await run({
      action: 'subscribe',
      topic,
      qos: Number(newSub.qos) || 0,
      color: newSub.color,
    }, `已订阅主题: ${topic}`)

    if (!res) {
      showToast(runnerState?.error || '订阅主题失败', 'error')
      return false
    }
    if (typeof onStatusApply === 'function') {
      onStatusApply(res)
    }
    showAddSubModal.value = false
    return true
  }

  // 取消订阅
  async function handleUnsubscribe(topic) {
    const res = await run({
      action: 'unsubscribe',
      topic,
    }, `已取消订阅: ${topic}`)

    if (!res) {
      showToast(runnerState?.error || '取消订阅失败', 'error')
      return false
    }
    if (typeof onStatusApply === 'function') {
      onStatusApply(res)
    }
    return true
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
