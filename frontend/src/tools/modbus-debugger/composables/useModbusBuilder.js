// useModbusBuilder.js: Modbus 标准请求指令组包表单与生成逻辑
import { ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

export function useModbusBuilder() {
  const { showToast } = useToast()

  const buildProtocol = ref('rtu')
  const buildSlaveId = ref(1)
  const buildFuncCode = ref(3)
  const buildStartAddr = ref(0)
  const buildCount = ref(2)
  const buildWriteValues = ref('0102 0304')
  const buildTransId = ref(1)

  const buildResult = ref(null)
  const building = ref(false)

  async function doBuild() {
    building.value = true
    try {
      const payload = JSON.stringify({
        action: 'build',
        protocol: buildProtocol.value,
        slaveId: Number(buildSlaveId.value) || 1,
        functionCode: Number(buildFuncCode.value) || 3,
        startAddress: Number(buildStartAddr.value) || 0,
        count: Number(buildCount.value) || 1,
        writeValues: buildWriteValues.value,
        transId: Number(buildTransId.value) || 1,
      })
      const res = await RunTool('modbus-debugger', payload)
      buildResult.value = res
    } catch (err) {
      showToast(`组包失败: ${err?.message || err}`, 'error')
    } finally {
      building.value = false
    }
  }

  watch(
    [buildProtocol, buildSlaveId, buildFuncCode, buildStartAddr, buildCount, buildWriteValues, buildTransId],
    () => {
      doBuild()
    }
  )

  return {
    buildProtocol,
    buildSlaveId,
    buildFuncCode,
    buildStartAddr,
    buildCount,
    buildWriteValues,
    buildTransId,
    buildResult,
    building,
    doBuild,
  }
}
