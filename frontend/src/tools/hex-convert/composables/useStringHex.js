// useStringHex.js: 文本字符串与 16 进制双向多编码转码组合式函数
import { reactive, watch } from 'vue'
import { bytesToHex, inspectHexInput } from '../utils/hexUtils.js'
import { loadHexPrefs, saveHexPrefs } from '../utils/hexPrefs.js'

export function useStringHex(runTool, runnerState) {
  const prefs = loadHexPrefs()
  const strState = reactive({
    text: 'Toolbox 极速工具箱！',
    encoding: prefs.strEncoding || 'utf-8', // 'utf-8' | 'gbk' | 'ascii'
    hexFormat: prefs.strHexFormat || 'space', // 'space' | 'compact' | 'c-array' | 'go-slice' | 'escape'
    hexOutput: '',
    byteCount: 0,
    encodingError: '',
    hexWarning: '',
  })

  function renderCustomHex(bytes) {
    if (strState.hexFormat === 'compact') {
      strState.hexOutput = bytesToHex(bytes, '', true)
    } else if (strState.hexFormat === 'c-array') {
      const arr = bytes.map(b => '0x' + (b & 0xff).toString(16).padStart(2, '0').toUpperCase()).join(', ')
      strState.hexOutput = `const uint8_t data[${bytes.length}] = { ${arr} };`
    } else if (strState.hexFormat === 'go-slice') {
      const arr = bytes.map(b => '0x' + (b & 0xff).toString(16).padStart(2, '0').toUpperCase()).join(', ')
      strState.hexOutput = `[]byte{ ${arr} }`
    } else if (strState.hexFormat === 'escape') {
      strState.hexOutput = bytes.map(b => '\\x' + (b & 0xff).toString(16).padStart(2, '0').toUpperCase()).join('')
    } else {
      strState.hexOutput = bytesToHex(bytes, ' ', true)
    }
  }

  function formatStringResult(res) {
    strState.byteCount = res.byteCount
    if (strState.hexFormat === 'compact') {
      strState.hexOutput = res.cleanHex
    } else if (strState.hexFormat === 'c-array') {
      strState.hexOutput = res.cArrayHex
    } else if (strState.hexFormat === 'go-slice') {
      strState.hexOutput = res.goByteHex
    } else if (strState.hexFormat === 'escape') {
      strState.hexOutput = res.escapeHex
    } else {
      strState.hexOutput = res.spacedHex
    }
  }

  async function convertStrToHex() {
    strState.hexWarning = ''
    if (!strState.text) {
      strState.hexOutput = ''
      strState.byteCount = 0
      strState.encodingError = ''
      return
    }

    // 若为 GBK 则请求后端精确处理
    if (strState.encoding === 'gbk' && runTool) {
      strState.encodingError = ''
      try {
        const res = await runTool({
          action: 'str-to-hex',
          text: strState.text,
          encoding: 'gbk',
        })
        if (res) {
          formatStringResult(res)
        }
      } catch (e) {
        if (runnerState) {
          runnerState.error = e.message || String(e)
        }
      }
      return
    }

    if (strState.encoding === 'ascii') {
      const nonAscii = [...strState.text].filter((ch) => ch.codePointAt(0) > 0x7f)
      if (nonAscii.length > 0) {
        strState.encodingError = `ASCII 模式仅支持 0x00~0x7F 字符，检测到非 ASCII 字符（如 "${nonAscii[0]}"），已按 UTF-8 字节预览`
      } else {
        strState.encodingError = ''
      }
    } else {
      strState.encodingError = ''
    }

    // 本地 UTF-8 / ASCII 高性能秒级转码
    const bytes = Array.from(new TextEncoder().encode(strState.text))
    strState.byteCount = bytes.length
    renderCustomHex(bytes)
  }

  async function convertHexToStr() {
    if (!strState.hexOutput) {
      strState.text = ''
      strState.byteCount = 0
      strState.encodingError = ''
      strState.hexWarning = ''
      return
    }
    const checkRaw = strState.hexFormat === 'space' || strState.hexFormat === 'compact'
      ? strState.hexOutput
      : strState.hexOutput.replace(/^const\s+uint8_t\s+\w+\[\d*\]\s*=\s*\{/, '').replace(/^\[\]byte\{/, '').replace(/[};]+$/g, '')
    const info = inspectHexInput(checkRaw)
    strState.hexWarning = info.errorMessage || info.warningMessage
    const bytes = info.bytes
    strState.byteCount = bytes.length

    if (strState.encoding === 'gbk' && runTool) {
      strState.encodingError = ''
      try {
        const res = await runTool({
          action: 'hex-to-str',
          hex: strState.hexOutput,
          encoding: 'gbk',
        })
        if (res && res.text) {
          strState.text = res.text
        }
      } catch (e) {
        if (runnerState) {
          runnerState.error = e.message || String(e)
        }
      }
      return
    }

    if (strState.encoding === 'ascii' && bytes.some(b => b > 0x7f)) {
      strState.encodingError = '检测到 > 0x7F 的非 ASCII 字节，ASCII 解码结果可能出现替换字符'
    } else {
      strState.encodingError = ''
    }

    try {
      strState.text = new TextDecoder(strState.encoding === 'ascii' ? 'ascii' : 'utf-8').decode(new Uint8Array(bytes))
    } catch {
      strState.text = '解码失败'
    }
  }

  watch([() => strState.encoding, () => strState.hexFormat], ([encoding, hexFormat]) => {
    saveHexPrefs({ strEncoding: encoding, strHexFormat: hexFormat })
    convertStrToHex()
  })

  return {
    strState,
    convertStrToHex,
    convertHexToStr,
  }
}
