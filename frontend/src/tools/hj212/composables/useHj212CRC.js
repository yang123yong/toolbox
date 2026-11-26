// useHj212CRC.js: HJ212 环保国标协议报文 CRC 计算状态与逻辑管理
import { onUnmounted, ref, watch } from 'vue'
import { SAMPLE_FRAME } from './useHj212Parser.js'
import { loadHj212Prefs, saveHj212Prefs } from '../utils/hj212Prefs.js'

export function useHj212CRC(callTool) {
  const initialPrefs = loadHj212Prefs()
  const crcInput = ref(initialPrefs.crcInput)
  const crc = ref(null)

  let saveTimer = null
  watch(crcInput, (val) => {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      saveTimer = null
      saveHj212Prefs({ crcInput: val })
    }, 250)
  })

  onUnmounted(() => {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
      saveHj212Prefs({ crcInput: crcInput.value })
    }
  })

  function fillSampleFrame() {
    crcInput.value = SAMPLE_FRAME
  }

  function fillTestVector() {
    crcInput.value = '123456789'
  }

  function clearCRC() {
    crcInput.value = ''
    crc.value = null
  }

  async function doCRC() {
    crc.value = await callTool('crc', { text: crcInput.value })
  }

  return {
    crcInput,
    crc,
    SAMPLE_FRAME,
    fillSampleFrame,
    fillTestVector,
    clearCRC,
    doCRC,
  }
}
