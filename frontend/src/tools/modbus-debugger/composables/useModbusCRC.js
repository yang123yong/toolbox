// useModbusCRC.js: 独立 Modbus CRC-16 校验计算与追加报文生成
import { ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

export function useModbusCRC() {
  const { showToast } = useToast()

  const crcInput = ref('01 03 00 00 00 02')
  const crcResult = ref(null)

  async function doCalcCRC() {
    if (!crcInput.value.trim()) {
      crcResult.value = null
      return
    }
    try {
      const payload = JSON.stringify({
        action: 'crc',
        rawHex: crcInput.value.trim(),
      })
      const res = await RunTool('modbus-debugger', payload)
      crcResult.value = res
    } catch (err) {
      showToast(`计算失败: ${err?.message || err}`, 'error')
      crcResult.value = null
    }
  }

  watch(crcInput, () => {
    doCalcCRC()
  })

  return {
    crcInput,
    crcResult,
    doCalcCRC,
  }
}
