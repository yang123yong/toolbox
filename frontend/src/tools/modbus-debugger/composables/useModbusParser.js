// useModbusParser.js: Modbus 报文智能解析、测试用例载入与异常诊断逻辑
import { onUnmounted, ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'
import {
  formatSpacedHex,
  loadModbusDebuggerPrefs,
  saveModbusDebuggerPrefs,
} from '../utils/modbusDebuggerPrefs.js'

const SAMPLE_FRAMES = {
  'read-req': { protocol: 'rtu', hex: '01 03 00 00 00 02 C4 0B' },
  'read-resp': { protocol: 'rtu', hex: '01 03 04 01 02 03 04 5B 32' },
  'read-coils': { protocol: 'rtu', hex: '01 01 02 0D 03 3C 99' },
  'write-single': { protocol: 'rtu', hex: '01 06 00 01 00 17 98 04' },
  'write-multi': { protocol: 'rtu', hex: '01 10 00 01 00 02 04 00 0A 01 02 92 30' },
  exception: { protocol: 'rtu', hex: '01 83 02 C0 F1' },
  'tcp-req': { protocol: 'tcp', hex: '00 01 00 00 00 06 01 03 00 00 00 0A' },
}

export function useModbusParser() {
  const { showToast } = useToast()
  const initialPrefs = loadModbusDebuggerPrefs()

  const parseProtocol = ref(initialPrefs.parseProtocol)
  const rawHexInput = ref(initialPrefs.rawHexInput)
  const parsing = ref(false)
  const parseResult = ref(null)
  const parseError = ref('')

  let debounceTimer = null
  let requestSeq = 0

  async function doParse() {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    const hex = rawHexInput.value.trim()
    if (!hex) {
      requestSeq += 1
      parseResult.value = null
      parseError.value = ''
      parsing.value = false
      return
    }

    const seq = ++requestSeq
    parsing.value = true
    parseError.value = ''
    try {
      const payload = JSON.stringify({
        action: 'parse',
        rawHex: hex,
        protocol: parseProtocol.value,
      })
      const res = await RunTool('modbus-debugger', payload)
      if (seq !== requestSeq) return
      parseResult.value = res
    } catch (err) {
      if (seq !== requestSeq) return
      parseError.value = err?.message || String(err)
      parseResult.value = null
    } finally {
      if (seq === requestSeq) {
        parsing.value = false
      }
    }
  }

  function scheduleParse(immediate = false) {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    if (immediate) {
      doParse()
      return
    }
    debounceTimer = setTimeout(() => {
      debounceTimer = null
      doParse()
    }, 140)
  }

  watch(parseProtocol, (protocol) => {
    saveModbusDebuggerPrefs({ parseProtocol: protocol })
    scheduleParse(true)
  })

  watch(rawHexInput, (hex) => {
    saveModbusDebuggerPrefs({ rawHexInput: hex })
    scheduleParse(false)
  })

  function loadSample(type) {
    const sample = SAMPLE_FRAMES[type]
    if (!sample) return
    parseProtocol.value = sample.protocol
    rawHexInput.value = sample.hex
    scheduleParse(true)
    showToast('已载入测试示例')
  }

  function loadFrame(hex, protocol = 'rtu') {
    if (protocol === 'rtu' || protocol === 'tcp') {
      parseProtocol.value = protocol
    }
    rawHexInput.value = formatSpacedHex(hex) || String(hex || '')
    scheduleParse(true)
  }

  function formatInputHex() {
    const formatted = formatSpacedHex(rawHexInput.value)
    if (!formatted) return
    rawHexInput.value = formatted
    scheduleParse(true)
  }

  function clearInput() {
    rawHexInput.value = ''
    parseResult.value = null
    parseError.value = ''
    requestSeq += 1
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
  }

  onUnmounted(() => {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
  })

  return {
    parseProtocol,
    rawHexInput,
    parsing,
    parseResult,
    parseError,
    doParse,
    loadSample,
    loadFrame,
    formatInputHex,
    clearInput,
  }
}
