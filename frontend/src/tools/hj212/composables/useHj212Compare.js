// useHj212Compare.js: HJ212 环保国标协议报文批量对照状态与逻辑管理
import { ref } from 'vue'
import { SAMPLE_FRAME } from './useHj212Parser.js'

// 批量对照示例：第 1 条合法，第 2 条 CRC 错误，第 3 条长度字段不符，第 4 条缺少包头
export const SAMPLE_BATCH = [
  SAMPLE_FRAME,
  SAMPLE_FRAME.slice(0, -4) + '0000',
  '##0010' + SAMPLE_FRAME.slice(6),
  'QN=20260914093000123001;ST=32;CN=2011;MN=91330100TEST0001;Flag=5;CP=&&&&',
].join('\n')

export function useHj212Compare(callTool) {
  const compareInput = ref('')
  const compare = ref(null)

  function fillSampleBatch() {
    compareInput.value = SAMPLE_BATCH
  }

  function clearCompare() {
    compareInput.value = ''
    compare.value = null
  }

  async function doCompare() {
    compare.value = await callTool('compare', { raw: compareInput.value })
  }

  return {
    compareInput,
    compare,
    SAMPLE_BATCH,
    fillSampleBatch,
    clearCompare,
    doCompare,
  }
}
