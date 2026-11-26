// useServerPublish.js: 服务端主动发布消息与模拟下发
import { onUnmounted, reactive, ref, watch } from 'vue'
import { parseMqttServerHex } from '../utils/mqttServerHelpers.js'
import { loadMqttServerPrefs, saveMqttServerPrefs } from '../utils/mqttServerPrefs.js'

export function useServerPublish({ runner, run, showToast, onStatusApply }) {
  const initialPrefs = loadMqttServerPrefs()
  const showModal = ref(false)
  const isPublishing = ref(false)

  const form = reactive({
    topic: initialPrefs.publish.topic,
    qos: initialPrefs.publish.qos,
    retained: initialPrefs.publish.retained,
    format: initialPrefs.publish.format, // text | json | hex
    payload: initialPrefs.publish.payload,
  })

  let payloadSaveTimer = null
  function savePublishDraft() {
    saveMqttServerPrefs({
      publish: {
        topic: form.topic,
        qos: form.qos,
        retained: form.retained,
        format: form.format,
        payload: form.payload,
      },
    })
  }

  watch(
    () => [form.topic, form.qos, form.retained, form.format],
    () => {
      savePublishDraft()
    }
  )

  watch(
    () => form.payload,
    () => {
      if (payloadSaveTimer) clearTimeout(payloadSaveTimer)
      payloadSaveTimer = setTimeout(() => {
        payloadSaveTimer = null
        savePublishDraft()
      }, 250)
    }
  )

  onUnmounted(() => {
    if (payloadSaveTimer) {
      clearTimeout(payloadSaveTimer)
      payloadSaveTimer = null
      savePublishDraft()
    }
  })

  // 快捷预设模板
  const presets = [
    {
      label: '广播通知',
      topic: 'broadcast/notice',
      qos: 0,
      retained: false,
      format: 'json',
      payload: '{"type": "notice", "text": "系统正在例行检查"}',
    },
    {
      label: '设备重启指令',
      topic: 'device/control/cmd',
      qos: 1,
      retained: false,
      format: 'json',
      payload: '{"action": "reboot", "delaySeconds": 5}',
    },
    {
      label: 'HEX 控制码',
      topic: 'sensor/raw/bytes',
      qos: 0,
      retained: false,
      format: 'hex',
      payload: '01 03 00 00 00 02 C4 0B',
    },
  ]

  function applyPreset(preset) {
    form.topic = preset.topic
    form.qos = preset.qos
    form.retained = preset.retained
    form.format = preset.format
    form.payload = preset.payload
  }

  async function publishMessage() {
    const trimmedTopic = form.topic.trim()
    if (!trimmedTopic) {
      showToast('发布主题不能为空', 'warning')
      return
    }

    let finalPayload = form.payload
    if (form.format === 'hex') {
      const hexCheck = parseMqttServerHex(form.payload)
      if (!hexCheck.ok) {
        showToast(hexCheck.error, 'warning')
        return
      }
      finalPayload = hexCheck.normalized
    }

    isPublishing.value = true
    try {
      const res = await run(
        {
          action: 'publish',
          topic: trimmedTopic,
          qos: Number(form.qos),
          retained: Boolean(form.retained),
          payload: finalPayload,
          format: form.format,
        },
        '发布消息'
      )
      if (res) {
        showToast(`已向主题 ${trimmedTopic} 发送消息`, 'success')
        showModal.value = false
        if (onStatusApply) {
          onStatusApply(res)
        }
      } else {
        showToast(runner?.error || '发布消息失败', 'error')
      }
    } catch (err) {
      showToast(err?.message || '发布消息失败', 'error')
    } finally {
      isPublishing.value = false
    }
  }

  return {
    showModal,
    isPublishing,
    form,
    presets,
    applyPreset,
    publishMessage,
  }
}

