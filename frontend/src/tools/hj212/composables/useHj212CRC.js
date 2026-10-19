// useHj212CRC.js: HJ212 环保国标协议报文 CRC 计算状态与逻辑管理
import { ref } from 'vue'
import { SAMPLE_FRAME } from './useHj212Parser.js'

export function useHj212CRC(callTool) {
  const crcInput = ref('')
  const crc = ref(null)

  function fillSampleFrame() {
    crcInput.value = SAMPLE_FRAME
  }

  function fillTestVector() {
    crcInput.value = '123456789'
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
    doCRC,
  }
}
