// useModbusBuilder.js: Modbus 标准请求指令组包表单与生成逻辑
import { onUnmounted, ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import {
  loadModbusDebuggerPrefs,
  saveModbusDebuggerPrefs,
} from '../utils/modbusDebuggerPrefs.js'

function toSafeInt(val, fallback) {
  if (val === '' || val === null || val === undefined) return fallback
  const n = Number(val)
  return Number.isFinite(n) ? Math.trunc(n) : fallback
}

export function useModbusBuilder() {
  const initialBuild = loadModbusDebuggerPrefs().build

  const buildProtocol = ref(initialBuild.protocol)
  const buildSlaveId = ref(initialBuild.slaveId)
  const buildFuncCode = ref(initialBuild.funcCode)
  const buildStartAddr = ref(initialBuild.startAddr)
  const buildCount = ref(initialBuild.count)
  const buildWriteValues = ref(initialBuild.writeValues)
  const buildTransId = ref(initialBuild.transId)

  const buildResult = ref(null)
  const buildError = ref('')
  const building = ref(false)

  let debounceTimer = null
  let requestSeq = 0

  async function doBuild() {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    const seq = ++requestSeq
    building.value = true
    buildError.value = ''
    try {
      const payload = JSON.stringify({
        action: 'build',
        protocol: buildProtocol.value,
        slaveId: toSafeInt(buildSlaveId.value, 1),
        functionCode: toSafeInt(buildFuncCode.value, 3),
        startAddress: toSafeInt(buildStartAddr.value, 0),
        count: toSafeInt(buildCount.value, 1),
        writeValues: buildWriteValues.value,
        transId: toSafeInt(buildTransId.value, 0),
      })
      const res = await RunTool('modbus-debugger', payload)
      if (seq !== requestSeq) return
      buildResult.value = res
    } catch (err) {
      if (seq !== requestSeq) return
      buildError.value = err?.message || String(err)
      buildResult.value = null
    } finally {
      if (seq === requestSeq) {
        building.value = false
      }
    }
  }

  function scheduleBuild(immediate = false) {
    saveModbusDebuggerPrefs({
      build: {
        protocol: buildProtocol.value,
        slaveId: toSafeInt(buildSlaveId.value, 1),
        funcCode: toSafeInt(buildFuncCode.value, 3),
        startAddr: toSafeInt(buildStartAddr.value, 0),
        count: toSafeInt(buildCount.value, 1),
        writeValues: buildWriteValues.value,
        transId: toSafeInt(buildTransId.value, 0),
      },
    })
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    if (immediate) {
      doBuild()
      return
    }
    debounceTimer = setTimeout(() => {
      debounceTimer = null
      doBuild()
    }, 120)
  }

  watch([buildProtocol, buildFuncCode], () => {
    scheduleBuild(true)
  })

  watch([buildSlaveId, buildStartAddr, buildCount, buildWriteValues, buildTransId], () => {
    scheduleBuild(false)
  })

  onUnmounted(() => {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
  })

  return {
    buildProtocol,
    buildSlaveId,
    buildFuncCode,
    buildStartAddr,
    buildCount,
    buildWriteValues,
    buildTransId,
    buildResult,
    buildError,
    building,
    doBuild,
  }
}
