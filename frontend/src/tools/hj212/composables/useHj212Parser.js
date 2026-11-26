// useHj212Parser.js: HJ212 环保国标协议报文解析状态与逻辑管理
import { computed, onUnmounted, ref, watch } from 'vue'
import { loadHj212Prefs, saveHj212Prefs } from '../utils/hj212Prefs.js'

// 示例报文：数据段 134 字节 → 长度字段 0134（十进制），CRC 6B80
export const SAMPLE_FRAME = '##0134QN=20260914093000123001;ST=32;CN=2011;PW=123456;MN=91330100TEST0001;Flag=5;CP=&&DataTime=20260914093000;a21001-Rtd=2.1,a21001-Flag=N&&6B80'

// 现场真实报文：数据段 182 字节 → 长度字段 0182（十进制），CRC F881
export const REAL_FRAME = '##0182QN=20260914115500000;ST=22;CN=2051;PW=123456;MN=1440-0028-lwhb-1523;Flag=5;CP=&&DataTime=20260914115500;a05002-Rtd=0.00;a19001-Rtd=21.1;a21005-Rtd=12.20;a21028-Rtd=0.0;BATTERY=22.1&&F881'

export const SAMPLE_FRAMES = [
  { key: 'sample', label: '填入示例', frame: SAMPLE_FRAME },
  { key: 'real', label: '填入现场报文', frame: REAL_FRAME },
]

export const ENCODINGS = [
  { key: 'ascii', label: 'ASCII 报文' },
  { key: 'hex', label: '十六进制字符串' },
]

const FORM_BLOCKS = {
  hex: { title: '整帧十六进制字符串', field: 'hexFrame' },
  decoded: { title: '还原后的完整报文（由十六进制解码）', field: 'asciiFrame' },
  raw: { title: '输入原文（未能按所选编码处理，仅供核对）', field: 'asciiFrame' },
}

export function toHex(text) {
  return Array.from(new TextEncoder().encode(text), (b) => b.toString(16).padStart(2, '0')).join('').toUpperCase()
}

export function pad4(len) {
  return String(len).padStart(4, '0')
}

export function lengthDesc(frame) {
  if (!frame) return ''
  if (frame.lengthMode === 'dec') {
    return `十进制口径（标准），${frame.declaredLen} 字节`
  }
  if (frame.lengthMode === 'hex') {
    return `历史十六进制写法，${frame.declaredLen} 字节（按标准应写作 ${pad4(frame.actualLen)}）`
  }
  const dec = frame.declaredDec ? `${frame.declaredDec} 字节` : '无法解读'
  const hex = frame.declaredHex ? `${frame.declaredHex} 字节` : '无法解读'
  return `未匹配（按十进制 ${dec} / 按历史十六进制 ${hex}）`
}

export function useHj212Parser(callTool) {
  const initialPrefs = loadHj212Prefs()
  const parseInput = ref(initialPrefs.parseInput)
  const parseEncoding = ref(initialPrefs.parseEncoding)
  const frame = ref(null)

  let saveTimer = null
  function persistParseDraft() {
    saveHj212Prefs({
      parseInput: parseInput.value,
      parseEncoding: parseEncoding.value,
    })
  }

  watch(parseInput, () => {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      saveTimer = null
      persistParseDraft()
    }, 250)
  })

  onUnmounted(() => {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
      persistParseDraft()
    }
  })

  function fillParseSample(sampleFrame) {
    parseInput.value = parseEncoding.value === 'hex' ? toHex(sampleFrame) : sampleFrame
  }

  function resetParse() {
    parseInput.value = ''
    frame.value = null
  }

  // 切换编码时若输入框内容恰为内置示例，则同步换算，便于直接对照两种编码的结果
  watch(parseEncoding, (encoding) => {
    frame.value = null
    const matched = SAMPLE_FRAMES.find((item) => item.frame === parseInput.value || toHex(item.frame) === parseInput.value)
    if (matched) {
      parseInput.value = encoding === 'hex' ? toHex(matched.frame) : matched.frame
    }
    saveHj212Prefs({ parseEncoding: encoding })
  })

  const formBlock = computed(() => {
    if (!frame.value) return null
    const block = FORM_BLOCKS[frame.value.formRole] || FORM_BLOCKS.hex
    const text = frame.value[block.field]
    if (!text) return null
    return { title: block.title, text, key: block.field }
  })

  async function doParse() {
    frame.value = await callTool('parse', {
      raw: parseInput.value,
      encoding: parseEncoding.value,
    })
  }

  return {
    parseInput,
    parseEncoding,
    frame,
    formBlock,
    SAMPLE_FRAMES,
    ENCODINGS,
    fillParseSample,
    resetParse,
    lengthDesc,
    doParse,
  }
}
