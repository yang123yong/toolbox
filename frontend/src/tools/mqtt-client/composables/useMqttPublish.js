// 业务逻辑组合式函数：负责 MQTT 报文发布表单状态、JSON 语法格式化、发布历史回溯与消息发送调度
import { reactive } from 'vue'

export function useMqttPublish({ run, showToast, isConnected, onStatusApply }) {
  // 消息发布表单
  const publishForm = reactive({
    topic: 'test/topic',
    qos: 0,
    retained: false,
    format: 'json', // 'json' | 'text' | 'hex'
    payload: '{\n  "msg": "Hello MQTT Broker!",\n  "timestamp": ' + Date.now() + '\n}',
  })

  // 定时循环自动发布
  const autoPublish = reactive({
    running: false,
    intervalMs: 2000,
    repeatCount: 10,
    sentCount: 0,
  })
  let autoPublishTimer = null

  // 发送单条消息
  async function handlePublish() {
    const topic = publishForm.topic.trim()
    if (!topic) {
      showToast('请输入发布目标主题', 'warn')
      return
    }

    if (!isConnected.value) {
      showToast('请先连接 Broker 再发布消息', 'warn')
      return
    }

    try {
      const res = await run({
        action: 'publish',
        topic,
        qos: Number(publishForm.qos) || 0,
        retained: publishForm.retained,
        payload: publishForm.payload,
        format: publishForm.format,
      })

      if (res) {
        if (typeof onStatusApply === 'function') {
          onStatusApply(res)
        }
        showToast('消息发布成功', 'success')
      }
    } catch (err) {
      showToast(`发布失败: ${err?.message || err}`, 'error')
    }
  }

  // 定时循环自动发布
  function startAutoPublish() {
    if (!isConnected.value) {
      showToast('请先连接 Broker', 'warn')
      return
    }
    autoPublish.running = true
    autoPublish.sentCount = 0

    handlePublish()
    autoPublish.sentCount++

    if (autoPublishTimer) clearInterval(autoPublishTimer)
    autoPublishTimer = setInterval(() => {
      if (!autoPublish.running || !isConnected.value) {
        stopAutoPublish()
        return
      }

      if (autoPublish.repeatCount > 0 && autoPublish.sentCount >= autoPublish.repeatCount) {
        stopAutoPublish()
        showToast(`已完成 ${autoPublish.repeatCount} 次定时发布`, 'info')
        return
      }

      handlePublish()
      autoPublish.sentCount++
    }, Math.max(200, autoPublish.intervalMs))

    showToast(`已开启自动循环发布 (每 ${autoPublish.intervalMs}ms)`, 'info')
  }

  function stopAutoPublish() {
    autoPublish.running = false
    if (autoPublishTimer) {
      clearInterval(autoPublishTimer)
      autoPublishTimer = null
    }
  }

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
