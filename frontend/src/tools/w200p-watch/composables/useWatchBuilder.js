// useWatchBuilder.js: W200P 腕表各指令构建状态管理、防抖自动组包与偏好持久化
import { onUnmounted, reactive, ref, watch } from 'vue'
import {
  isWarnBitSet,
  loadW200pWatchPrefs,
  saveW200pWatchPrefs,
  toggleWarnBit,
} from '../utils/w200pWatchPrefs.js'

export const MSG_OPTIONS = [
  { value: 'F9', label: '0xF9 电量与计步上传 (上行)' },
  { value: '02', label: '0x02 报警数据上传 (上行)' },
  { value: 'B5', label: '0xB5 SOS 紧急报警 (上行)' },
  { value: '03', label: '0x03 GPS 位置上传 (上行)' },
  { value: '32', label: '0x32 健康数据上传 (上行)' },
  { value: 'C3', label: '0xC3 充电状态上传 (上行)' },
  { value: 'FF', label: '0xFF 服务器时间同步回复 (下行)' },
  { value: '28', label: '0x28 文字消息下发 (下行)' },
  { value: 'CE', label: '0xCE 综合设置指令 (下行)' },
]

export function useWatchBuilder(callTool) {
  const initialBuild = loadW200pWatchPrefs().build
  const build = reactive({ ...initialBuild })
  const builtResult = ref(null)
  const buildLoading = ref(false)
  const buildError = ref('')

  let debounceTimer = null
  let requestSeq = 0

  async function doBuild() {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    const seq = ++requestSeq
    buildLoading.value = true
    buildError.value = ''
    try {
      const res = await callTool('build', { build: { ...build } })
      if (seq !== requestSeq) return
      builtResult.value = res
    } catch (err) {
      if (seq !== requestSeq) return
      buildError.value = err?.message || String(err)
      builtResult.value = null
    } finally {
      if (seq === requestSeq) {
        buildLoading.value = false
      }
    }
  }

  function scheduleBuild(immediate = false) {
    saveW200pWatchPrefs({ build: { ...build } })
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

  watch(
    () => build.msgType,
    () => {
      scheduleBuild(true)
    }
  )

  watch(
    () => ({ ...build }),
    () => {
      scheduleBuild(false)
    },
    { deep: true }
  )

  function toggleWarnFlag(bit) {
    build.warnBitfield = toggleWarnBit(build.warnBitfield, bit)
  }

  function hasWarnFlag(bit) {
    return isWarnBitSet(build.warnBitfield, bit)
  }

  onUnmounted(() => {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
  })

  return {
    build,
    builtResult,
    buildLoading,
    buildError,
    msgOptions: MSG_OPTIONS,
    doBuild,
    toggleWarnFlag,
    hasWarnFlag,
  }
}
