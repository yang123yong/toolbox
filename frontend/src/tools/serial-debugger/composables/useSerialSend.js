// useSerialSend.js: 串口数据发送控制、HEX转换、校验算法计算 (CRC16/Sum8/XOR8) 与定时循环发送。
import { reactive, ref, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { computeChecksum, parseHexInput } from '../utils/serialHelpers.js'
import { loadSerialDebuggerPrefs, saveSerialDebuggerPrefs } from '../utils/serialDebuggerPrefs.js'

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
  const { state: runnerState, run } = runner
  const { showToast } = useToast()
  const prefs = loadSerialDebuggerPrefs()

  const sendConfig = reactive({
    hexSend: prefs.hexSend,
    data: prefs.sendData,
    appendCrlf: prefs.appendCrlf,
    autoSend: false,
    intervalMs: prefs.intervalMs,
    checksum: prefs.checksum, // 'none' | 'modbus-crc16' | 'sum8' | 'xor8'
  })

  const sendError = ref('')
  const selectedTemplate = ref('')
  let autoSendTimer = null
  let autoSendToken = 0
  let isSending = false
  let saveDataTimer = null
  // 记录通过 "+校验码" 按钮已附加过校验码的快照，防止点击发送时重复再追加一次
  let appendedSnapshot = null

  watch(
    () => [sendConfig.hexSend, sendConfig.appendCrlf, sendConfig.intervalMs, sendConfig.checksum],
    ([hexSend, appendCrlf, intervalMs, checksum]) => {
      saveSerialDebuggerPrefs({ hexSend, appendCrlf, intervalMs, checksum })
    }
  )

  watch(
    () => sendConfig.data,
    (data) => {
      if (saveDataTimer) clearTimeout(saveDataTimer)
      saveDataTimer = setTimeout(() => {
        saveSerialDebuggerPrefs({ sendData: data })
        saveDataTimer = null
      }, 250)
    }
  )

  function calculateChecksum(rawHexOrText, isHex, type) {
    const res = computeChecksum(rawHexOrText, isHex, type)
    return res.ok ? res.checksum : ''
  }

  function isAppendedSnapshotCurrent() {
    return Boolean(
      appendedSnapshot &&
      appendedSnapshot.data === sendConfig.data &&
      appendedSnapshot.hexSend === sendConfig.hexSend &&
      appendedSnapshot.checksum === sendConfig.checksum
    )
  }

  // 追加校验码到当前输入框
  function appendChecksumToInput() {
    sendError.value = ''
    if (!sendConfig.data) {
      sendError.value = '发送内容为空，无法计算校验码'
      return
    }
    if (!sendConfig.checksum || sendConfig.checksum === 'none') return

    if (isAppendedSnapshotCurrent()) {
      showToast('当前内容已包含该校验码', 'info')
      return
    }

    const res = computeChecksum(sendConfig.data, sendConfig.hexSend, sendConfig.checksum)
    if (!res.ok) {
      sendError.value = res.error
      return
    }
    if (res.checksum) {
      if (sendConfig.hexSend) {
        sendConfig.data = `${sendConfig.data.trim()} ${res.checksum}`
      } else {
        sendConfig.data = `${sendConfig.data}${res.checksum}`
      }
      appendedSnapshot = {
        data: sendConfig.data,
        hexSend: sendConfig.hexSend,
        checksum: sendConfig.checksum,
      }
      showToast(`已追加校验码 ${res.checksum}`, 'success')
    }
  }

  async function sendData(serialState, onStatusApplied) {
    if (isSending) return false
    sendError.value = ''
    if (!serialState.connected) {
      sendError.value = '串口未打开，请先点击【打开串口】'
      return false
    }
    if (!sendConfig.data) {
      sendError.value = '发送数据不能为空'
      return false
    }

    let finalData = sendConfig.data
    if (sendConfig.hexSend) {
      const parsed = parseHexInput(finalData)
      if (!parsed.ok) {
        sendError.value = parsed.error
        return false
      }
    }

    if (sendConfig.checksum && sendConfig.checksum !== 'none' && !isAppendedSnapshotCurrent()) {
      const csRes = computeChecksum(finalData, sendConfig.hexSend, sendConfig.checksum)
      if (!csRes.ok) {
        sendError.value = csRes.error
        return false
      }
      if (csRes.checksum) {
        finalData = sendConfig.hexSend ? `${finalData.trim()} ${csRes.checksum}` : `${finalData}${csRes.checksum}`
      }
    }

    saveSerialDebuggerPrefs({ sendData: sendConfig.data })

    isSending = true
    try {
      const res = await run({
        action: 'send',
        dataType: sendConfig.hexSend ? 'hex' : 'text',
        data: finalData,
        appendCrlf: sendConfig.hexSend ? false : sendConfig.appendCrlf,
      }, '数据发送成功')
      if (!res) {
        sendError.value = runnerState.error || '数据发送失败'
        return false
      }
      if (typeof onStatusApplied === 'function') {
        onStatusApplied(res)
      }
      return true
    } finally {
      isSending = false
    }
  }

  function startAutoSend(serialState, onStatusApplied) {
    stopAutoSend()
    if (!serialState.connected) {
      sendConfig.autoSend = false
      sendError.value = '串口未连接，无法启动循环发送'
      return
    }
    const interval = Math.min(3600000, Math.max(Number(sendConfig.intervalMs) || 1000, 50))
    sendConfig.intervalMs = interval
    sendConfig.autoSend = true
    const token = ++autoSendToken

    const scheduleNext = () => {
      if (token !== autoSendToken || !serialState.connected || !sendConfig.autoSend) {
        if (token === autoSendToken) stopAutoSend()
        return
      }
      autoSendTimer = setTimeout(async () => {
        autoSendTimer = null
        if (token !== autoSendToken || !serialState.connected || !sendConfig.autoSend) {
          if (token === autoSendToken) stopAutoSend()
          return
        }
        const ok = await sendData(serialState, onStatusApplied)
        if (token !== autoSendToken) return
        if (!ok && !serialState.connected) {
          stopAutoSend()
          return
        }
        if (sendConfig.autoSend && serialState.connected) {
          scheduleNext()
        } else {
          stopAutoSend()
        }
      }, interval)
    }

    scheduleNext()
  }

  function stopAutoSend() {
    autoSendToken++
    if (autoSendTimer) {
      clearTimeout(autoSendTimer)
      autoSendTimer = null
    }
    if (saveDataTimer) {
      clearTimeout(saveDataTimer)
      saveDataTimer = null
      saveSerialDebuggerPrefs({ sendData: sendConfig.data })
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
      sendError.value = ''
      appendedSnapshot = null
      sendConfig.hexSend = item.type === 'hex'
      sendConfig.data = item.value
      if (item.type === 'text') {
        sendConfig.appendCrlf = true
      }
    }
  }

  function clearSendData() {
    sendConfig.data = ''
    appendedSnapshot = null
    sendError.value = ''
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
