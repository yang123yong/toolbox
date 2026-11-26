// useModbusCRC.js: 独立 Modbus CRC-16 校验计算与追加报文生成
import { onUnmounted, ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import {
  formatSpacedHex,
  loadModbusDebuggerPrefs,
  saveModbusDebuggerPrefs,
} from '../utils/modbusDebuggerPrefs.js'

export function useModbusCRC() {
  const initialPrefs = loadModbusDebuggerPrefs()

  const crcInput = ref(initialPrefs.crcInput)
  const crcResult = ref(null)
  const crcError = ref('')

  let debounceTimer = null
  let requestSeq = 0

  async function doCalcCRC() {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    const raw = crcInput.value.trim()
    if (!raw) {
      requestSeq += 1
      crcResult.value = null
      crcError.value = ''
      return
    }
    const seq = ++requestSeq
    crcError.value = ''
    try {
      const payload = JSON.stringify({
        action: 'crc',
        rawHex: raw,
      })
      const res = await RunTool('modbus-debugger', payload)
      if (seq !== requestSeq) return
      crcResult.value = res
    } catch (err) {
      if (seq !== requestSeq) return
      crcError.value = err?.message || String(err)
      crcResult.value = null
    }
  }

  function scheduleCalcCRC(immediate = false) {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    if (immediate) {
      doCalcCRC()
      return
    }
    debounceTimer = setTimeout(() => {
      debounceTimer = null
      doCalcCRC()
    }, 140)
  }

  watch(crcInput, (val) => {
    saveModbusDebuggerPrefs({ crcInput: val })
    scheduleCalcCRC(false)
  })

  function loadCrcInput(hex) {
    crcInput.value = formatSpacedHex(hex) || String(hex || '')
    scheduleCalcCRC(true)
  }

  function formatCrcHex() {
    const formatted = formatSpacedHex(crcInput.value)
    if (!formatted) return
    crcInput.value = formatted
    scheduleCalcCRC(true)
  }

  function clearCrcInput() {
    crcInput.value = ''
    crcResult.value = null
    crcError.value = ''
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
    crcInput,
    crcResult,
    crcError,
    doCalcCRC,
    loadCrcInput,
    formatCrcHex,
    clearCrcInput,
  }
}
