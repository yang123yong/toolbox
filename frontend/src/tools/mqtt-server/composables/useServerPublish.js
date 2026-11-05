// useServerPublish.js: 服务端主动发布消息与模拟下发
import { reactive, ref } from 'vue'

export function useServerPublish({ run, showToast, onStatusApply }) {
  const showModal = ref(false)
  const isPublishing = ref(false)

  const form = reactive({
    topic: 'test/topic',
    qos: 0,
    retained: false,
    format: 'text', // text | json | hex
    payload: '{"msg": "hello from server", "timestamp": ' + Date.now() + '}',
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
    if (!form.topic.trim()) {
      showToast('发布主题不能为空', 'warning')
      return
    }

    isPublishing.value = true
    try {
      const res = await run(
        {
          action: 'publish',
          topic: form.topic.trim(),
          qos: Number(form.qos),
          retained: Boolean(form.retained),
          payload: form.payload,
          format: form.format,
        },
        '发布消息'
      )
      if (res) {
        showToast(`已向主题 ${form.topic} 发送消息`, 'success')
        showModal.value = false
        if (onStatusApply) {
          onStatusApply(res)
        }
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

