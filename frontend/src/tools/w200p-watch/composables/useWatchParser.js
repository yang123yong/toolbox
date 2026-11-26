// useWatchParser.js: W200P 腕表报文解析逻辑、预设示例、防抖自动解析与持久化
import { onUnmounted, ref, watch } from 'vue'
import {
  formatSpacedWatchHex,
  loadW200pWatchPrefs,
  saveW200pWatchPrefs,
} from '../utils/w200pWatchPrefs.js'

export const SAMPLES = [
  { label: '0xF9 电量计步', hex: 'bdf9010300006400009404000028f2cd5f03' },
  { label: 'Base64 编码报文', hex: 'vfkBAwAAZAAAlAQAACjyzV8D' },
  { label: '0x02 跌落报警', hex: 'bd02004028f2cd5fba' },
  { label: '0xB5 SOS报警', hex: 'bdb50128f2cd5f46' },
  { label: '0x03 GPS定位', hex: 'bd0322fb20cb827a5c4021ea3e00a99536404e4541cf084e5f4a' },
  { label: '0xD6 蓝牙LBE', hex: 'bdd60001be20315f0443271794ac43273094aa4327b956a54327fe94a5a1' },
  { label: '0x32 健康体征', hex: 'bd32745153624b016d01040400000464049ed36196' },
  { label: '0xFF 时间校准', hex: 'FF1007E409020B1B28FF' },
  { label: '0x28 文字下发', hex: 'bd2803030000000b68656c6c6f2c776f726c64a1' },
  { label: '连续并包多帧', hex: 'bdd60001be20315f0443271794ac43273094aa4327b956a54327fe94a5a1bdf9010000006400002800000019a9cf61ca' },
]

export function useWatchParser(callTool) {
  const initialPrefs = loadW200pWatchPrefs()
  const parseInput = ref(initialPrefs.parseInput)
  const parsedPackets = ref(null)
  const parseLoading = ref(false)
  const parseError = ref('')

  let debounceTimer = null
  let requestSeq = 0

  async function doParse() {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    const trimmed = parseInput.value.trim()
    if (!trimmed) {
      requestSeq += 1
      parsedPackets.value = null
      parseError.value = ''
      parseLoading.value = false
      return
    }

    const seq = ++requestSeq
    parseLoading.value = true
    parseError.value = ''
    try {
      const res = await callTool('parse', { hex: trimmed })
      if (seq !== requestSeq) return
      parsedPackets.value = res
    } catch (err) {
      if (seq !== requestSeq) return
      parseError.value = err?.message || String(err)
      parsedPackets.value = null
    } finally {
      if (seq === requestSeq) {
        parseLoading.value = false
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
    }, 150)
  }

  watch(parseInput, (val) => {
    saveW200pWatchPrefs({ parseInput: val })
    scheduleParse(false)
  })

  function fillSample(hex) {
    parseInput.value = hex
    scheduleParse(true)
  }

  function formatInputHex() {
    const formatted = formatSpacedWatchHex(parseInput.value)
    if (formatted) {
      parseInput.value = formatted
      scheduleParse(true)
    }
  }

  function resetParse() {
    requestSeq += 1
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    parseInput.value = ''
    parsedPackets.value = null
    parseError.value = ''
  }

  onUnmounted(() => {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
  })

  return {
    parseInput,
    parsedPackets,
    parseLoading,
    parseError,
    samples: SAMPLES,
    doParse,
    fillSample,
    formatInputHex,
    resetParse,
  }
}
