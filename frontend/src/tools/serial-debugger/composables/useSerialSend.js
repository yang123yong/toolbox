// useSerialSend.js: 串口数据发送控制、HEX转换、校验算法计算 (CRC16/Sum8/XOR8) 与定时循环发送。
import { reactive, ref } from 'vue'

export const templates = [
  { label: '选择常用指令模版...', type: 'hex', value: '' },
  { label: 'Modbus 读保持寄存器 (03)', type: 'hex', value: '01 03 00 00 00 02' },
  { label: 'Modbus 读输入寄存器 (04)', type: 'hex', value: '01 04 00 00 00 02' },
  { label: 'AT 握手测试 (AT\\r\\n)', type: 'text', value: 'AT' },
  { label: 'AT 查询模块版本 (AT+GMR)', type: 'text', value: 'AT+GMR' },
  { label: 'AT 重启模块 (AT+RST)', type: 'text', value: 'AT+RST' },
  { label: '常用传感器查询帧', type: 'hex', value: 'FF 01 86 00 00 00 00 00 79' },
]

export function useSerialSend(runner) {
  const { run } = runner

  const sendConfig = reactive({
    hexSend: false,
    data: '01 03 00 00 00 02',
    appendCrlf: false,
    autoSend: false,
    intervalMs: 1000,
    checksum: 'none', // 'none' | 'modbus-crc16' | 'sum8' | 'xor8'
  })

  const sendError = ref('')
  const selectedTemplate = ref('')
  let autoSendTimer = null

  // 校验算法计算
  function calculateChecksum(rawHexOrText, isHex, type) {
    if (type === 'none') return ''
    let bytes = []
    if (isHex) {
      const cleanHex = rawHexOrText.replace(/[^0-9a-fA-F]/g, '')
      if (!cleanHex) return ''
      for (let i = 0; i < cleanHex.length; i += 2) {
        bytes.push(parseInt(cleanHex.substr(i, 2), 16) || 0)
      }
    } else {
      bytes = Array.from(new TextEncoder().encode(rawHexOrText))
    }
    if (bytes.length === 0) return ''

    if (type === 'modbus-crc16') {
      let crc = 0xFFFF
      for (let i = 0; i < bytes.length; i++) {
        crc ^= bytes[i]
        for (let j = 0; j < 8; j++) {
          if ((crc & 0x0001) !== 0) {
            crc = (crc >> 1) ^ 0xA001
          } else {
            crc = crc >> 1
          }
        }
      }
      // 低字节在前，高字节在后
      const low = (crc & 0xFF).toString(16).padStart(2, '0').toUpperCase()
      const high = ((crc >> 8) & 0xFF).toString(16).padStart(2, '0').toUpperCase()
      return `${low} ${high}`
    } else if (type === 'sum8') {
      let sum = 0
      for (let i = 0; i < bytes.length; i++) {
        sum = (sum + bytes[i]) & 0xFF
      }
      return sum.toString(16).padStart(2, '0').toUpperCase()
    } else if (type === 'xor8') {
      let xor = 0
      for (let i = 0; i < bytes.length; i++) {
        xor ^= bytes[i]
      }
      return xor.toString(16).padStart(2, '0').toUpperCase()
    }
    return ''
  }

  // 追加校验码到当前输入框
  function appendChecksumToInput() {
    if (!sendConfig.data) return
    const cs = calculateChecksum(sendConfig.data, sendConfig.hexSend, sendConfig.checksum)
    if (cs) {
      if (sendConfig.hexSend) {
        sendConfig.data = `${sendConfig.data.trim()} ${cs}`
      } else {
        sendConfig.data = `${sendConfig.data}${cs}`
      }
    }
  }

  async function sendData(serialState, onStatusApplied) {
    sendError.value = ''
    if (!serialState.connected) {
      sendError.value = '串口未打开，请先点击【打开串口】'
      return
    }
    if (!sendConfig.data) {
      sendError.value = '发送数据不能为空'
      return
    }

    let finalData = sendConfig.data
    if (sendConfig.checksum && sendConfig.checksum !== 'none') {
      const cs = calculateChecksum(finalData, sendConfig.hexSend, sendConfig.checksum)
      if (cs) {
        if (sendConfig.hexSend) {
          finalData = `${finalData.trim()} ${cs}`
        } else {
          finalData = `${finalData}${cs}`
        }
      }
    }

    try {
      const res = await run({
        action: 'send',
        dataType: sendConfig.hexSend ? 'hex' : 'text',
        data: finalData,
        appendCrlf: sendConfig.hexSend ? false : sendConfig.appendCrlf,
      }, '数据发送成功')
      if (res && typeof onStatusApplied === 'function') {
        onStatusApplied(res)
      }
    } catch (err) {
      sendError.value = String(err?.message || err)
    }
  }

  function startAutoSend(serialState, onStatusApplied) {
    stopAutoSend()
    if (!serialState.connected) {
      sendConfig.autoSend = false
      sendError.value = '串口未连接，无法启动循环发送'
      return
    }
    const interval = Math.max(Number(sendConfig.intervalMs) || 1000, 50)
    autoSendTimer = setInterval(async () => {
      if (!serialState.connected) {
        stopAutoSend()
        return
      }
      await sendData(serialState, onStatusApplied)
    }, interval)
  }

  function stopAutoSend() {
    if (autoSendTimer) {
      clearInterval(autoSendTimer)
      autoSendTimer = null
    }
    sendConfig.autoSend = false
  }

  function toggleAutoSend(serialState, onStatusApplied) {
    if (sendConfig.autoSend) {
      startAutoSend(serialState, onStatusApplied)
    } else {
      stopAutoSend()
    }
  }

  function onTemplateChange() {
    if (!selectedTemplate.value) return
    const item = templates.find((t) => t.value === selectedTemplate.value)
    if (item && item.value) {
      sendConfig.hexSend = item.type === 'hex'
      sendConfig.data = item.value
      if (item.type === 'text') {
        sendConfig.appendCrlf = true
      }
    }
  }

  function clearSendData() {
    sendConfig.data = ''
  }

  return {
    sendConfig,
    sendError,
    templates,
    selectedTemplate,
    calculateChecksum,
    appendChecksumToInput,
    sendData,
    startAutoSend,
    stopAutoSend,
    toggleAutoSend,
    onTemplateChange,
    clearSendData,
  }
}
