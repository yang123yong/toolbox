// useWatchParser.js: W200P 腕表报文解析逻辑、预设示例与结果状态管理
import { ref } from 'vue'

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
  const parseInput = ref('bdf9010300006400009404000028f2cd5f03')
  const parsedPackets = ref(null)

  async function doParse() {
    parsedPackets.value = await callTool('parse', { hex: parseInput.value })
  }

  function fillSample(hex) {
    parseInput.value = hex
    doParse()
  }

  function resetParse() {
    parseInput.value = ''
    parsedPackets.value = null
  }

  return {
    parseInput,
    parsedPackets,
    samples: SAMPLES,
    doParse,
    fillSample,
    resetParse,
  }
}
