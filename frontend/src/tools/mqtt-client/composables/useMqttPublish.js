// 业务逻辑组合式函数：负责 MQTT 报文发布表单状态、JSON 语法格式化、发布历史回溯与消息发送调度
import { onUnmounted, reactive, watch } from 'vue'
import { loadMqttClientPrefs, saveMqttClientPrefs } from '../utils/mqttClientPrefs.js'
import { parseMqttHexInput } from '../utils/mqttHelpers.js'

export function useMqttPublish({ run, runnerState, showToast, isConnected, onStatusApply }) {
  const prefs = loadMqttClientPrefs().publish

  // 消息发布表单
  const publishForm = reactive({
    topic: prefs.topic,
    qos: prefs.qos,
    retained: prefs.retained,
    format: prefs.format, // 'json' | 'text' | 'hex'
    payload: prefs.payload,
  })

  // 定时循环自动发布
  const autoPublish = reactive({
    running: false,
    intervalMs: prefs.intervalMs,
    repeatCount: prefs.repeatCount,
    sentCount: 0,
  })
  let autoPublishTimer = null
  let autoPublishToken = 0
  let isPublishing = false
  let savePayloadTimer = null

  watch(
    () => [publishForm.topic, publishForm.qos, publishForm.retained, publishForm.format, autoPublish.intervalMs, autoPublish.repeatCount],
    ([topic, qos, retained, format, intervalMs, repeatCount]) => {
      saveMqttClientPrefs({
        publish: { topic, qos, retained, format, intervalMs, repeatCount },
      })
    }
  )

  watch(
    () => publishForm.payload,
    (payload) => {
      if (savePayloadTimer) clearTimeout(savePayloadTimer)
      savePayloadTimer = setTimeout(() => {
        saveMqttClientPrefs({ publish: { payload } })
        savePayloadTimer = null
      }, 250)
    }
  )

  // 发送单条消息
  async function handlePublish() {
    if (isPublishing) return false
    const topic = publishForm.topic.trim()
    if (!topic) {
      showToast('请输入发布目标主题', 'warn')
      return false
    }

    if (!isConnected.value) {
      showToast('请先连接 Broker 再发布消息', 'warn')
      return false
    }

    if (publishForm.format === 'hex') {
      const hexCheck = parseMqttHexInput(publishForm.payload)
      if (!hexCheck.ok) {
        showToast(hexCheck.error, 'error')
        return false
      }
    }

    saveMqttClientPrefs({ publish: { payload: publishForm.payload } })
    isPublishing = true
    try {
      const res = await run({
        action: 'publish',
        topic,
        qos: Number(publishForm.qos) || 0,
        retained: publishForm.retained,
        payload: publishForm.payload,
        format: publishForm.format,
      }, '消息发布成功')

      if (!res) {
        showToast(runnerState?.error || '消息发布失败', 'error')
        return false
      }
      if (typeof onStatusApply === 'function') {
        onStatusApply(res)
      }
      showToast('消息发布成功', 'success')
      return true
    } finally {
      isPublishing = false
    }
  }

  // 定时循环自动发布（串行 setTimeout 防重叠，仅成功发送才计入次数）
  function startAutoPublish() {
    stopAutoPublish()
    if (!isConnected.value) {
      showToast('请先连接 Broker', 'warn')
      return
    }
    const interval = Math.min(3600000, Math.max(200, Number(autoPublish.intervalMs) || 2000))
    autoPublish.intervalMs = interval
    autoPublish.running = true
    autoPublish.sentCount = 0
    const token = ++autoPublishToken

    const runCycle = async () => {
      if (token !== autoPublishToken || !autoPublish.running || !isConnected.value) {
        if (token === autoPublishToken) stopAutoPublish()
        return
      }
      if (autoPublish.repeatCount > 0 && autoPublish.sentCount >= autoPublish.repeatCount) {
        stopAutoPublish()
        showToast(`已完成 ${autoPublish.repeatCount} 次定时发布`, 'info')
        return
      }

      const ok = await handlePublish()
      if (token !== autoPublishToken) return
      if (ok) {
        autoPublish.sentCount++
      } else if (!isConnected.value) {
        stopAutoPublish()
        return
      }

      if (autoPublish.repeatCount > 0 && autoPublish.sentCount >= autoPublish.repeatCount) {
        stopAutoPublish()
        showToast(`已完成 ${autoPublish.repeatCount} 次定时发布`, 'info')
        return
      }

      if (token === autoPublishToken && autoPublish.running && isConnected.value) {
        autoPublishTimer = setTimeout(runCycle, interval)
      }
    }

    runCycle()
    showToast(`已开启自动循环发布 (每 ${interval}ms)`, 'info')
  }

  function stopAutoPublish() {
    autoPublishToken++
    autoPublish.running = false
    if (autoPublishTimer) {
      clearTimeout(autoPublishTimer)
      autoPublishTimer = null
    }
  }

  onUnmounted(() => {
    stopAutoPublish()
    if (savePayloadTimer) {
      clearTimeout(savePayloadTimer)
      savePayloadTimer = null
      saveMqttClientPrefs({ publish: { payload: publishForm.payload } })
    }
  })

  function toggleAutoPublish() {
    if (autoPublish.running) {
      stopAutoPublish()
      showToast('已停止循环发布', 'info')
    } else {
      startAutoPublish()
    }
  }

  // 格式化 JSON Payload
  function formatJsonPayload() {
    try {
      const obj = JSON.parse(publishForm.payload)
      publishForm.payload = JSON.stringify(obj, null, 2)
      publishForm.format = 'json'
      showToast('JSON 格式化成功', 'success')
    } catch (e) {
      showToast('当前文本不是合法的 JSON 格式', 'warn')
    }
  }

  // 压缩 JSON Payload
  function minifyJsonPayload() {
    try {
      const obj = JSON.parse(publishForm.payload)
      publishForm.payload = JSON.stringify(obj)
      publishForm.format = 'json'
      showToast('已压缩为单行 JSON', 'success')
    } catch (e) {
      showToast('当前文本不是合法的 JSON 格式', 'warn')
    }
  }

  // 引用消息到发布框
  function quoteToPublish(msg) {
    if (!msg) return
    publishForm.topic = msg.topic.startsWith('$SYS') ? 'test/topic' : msg.topic
    publishForm.qos = msg.qos
    publishForm.format = msg.format || 'text'
    publishForm.payload = msg.payload
    showToast(`已引用消息到发布输入区 (Topic: ${publishForm.topic})`, 'info')
  }

  // 键盘快捷键监听
  function handleKeydown(e) {
    if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
      handlePublish()
    }
  }

  return {
    publishForm,
    autoPublish,
    handlePublish,
    startAutoPublish,
    stopAutoPublish,
    toggleAutoPublish,
    formatJsonPayload,
    minifyJsonPayload,
    quoteToPublish,
    handleKeydown,
  }
}
