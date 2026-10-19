// useModbusParser.js: Modbus 报文智能解析、测试用例载入与异常诊断逻辑
import { ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

export function useModbusParser() {
  const { showToast } = useToast()

  const parseProtocol = ref('rtu')
  const rawHexInput = ref('01 03 04 01 02 03 04 5B 32')
  const parsing = ref(false)
  const parseResult = ref(null)
  const parseError = ref('')

  async function doParse() {
    const hex = rawHexInput.value.trim()
    if (!hex) {
      parseResult.value = null
      parseError.value = ''
      return
    }
    parsing.value = true
    parseError.value = ''
    try {
      const payload = JSON.stringify({
        action: 'parse',
        rawHex: hex,
        protocol: parseProtocol.value,
      })
      const res = await RunTool('modbus-debugger', payload)
      parseResult.value = res
    } catch (err) {
      parseError.value = err?.message || String(err)
      parseResult.value = null
    } finally {
      parsing.value = false
    }
  }

  watch([parseProtocol, rawHexInput], () => {
    doParse()
  })

  function loadSample(type) {
    if (type === 'read-req') {
      parseProtocol.value = 'rtu'
      rawHexInput.value = '01 03 00 00 00 02 C4 0B'
    } else if (type === 'read-resp') {
      parseProtocol.value = 'rtu'
      rawHexInput.value = '01 03 04 01 02 03 04 5B 32'
    } else if (type === 'exception') {
      parseProtocol.value = 'rtu'
      rawHexInput.value = '01 83 02 C0 F1'
    } else if (type === 'tcp-req') {
      parseProtocol.value = 'tcp'
      rawHexInput.value = '00 01 00 00 00 06 01 03 00 00 00 0A'
    }
    showToast('已载入测试示例')
  }

  function clearInput() {
    rawHexInput.value = ''
    parseResult.value = null
    parseError.value = ''
  }

  return {
    parseProtocol,
    rawHexInput,
    parsing,
    parseResult,
    parseError,
    doParse,
    loadSample,
    clearInput,
  }
}
