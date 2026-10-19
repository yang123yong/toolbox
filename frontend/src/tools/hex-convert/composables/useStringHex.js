// useStringHex.js: 文本字符串与 16 进制双向多编码转码组合式函数
import { reactive, watch } from 'vue'
import { bytesToHex, parseHexBytes } from '../utils/hexUtils.js'

export function useStringHex(runTool, runnerState) {
  const strState = reactive({
    text: 'Toolbox 极速工具箱！',
    encoding: 'utf-8', // 'utf-8' | 'gbk' | 'ascii'
    hexFormat: 'space', // 'space' | 'compact' | 'c-array' | 'go-slice' | 'escape'
    hexOutput: '',
    byteCount: 0,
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
    if (!strState.text) {
      strState.hexOutput = ''
      strState.byteCount = 0
      return
    }

    // 若为 GBK 则请求后端精确处理
    if (strState.encoding === 'gbk' && runTool) {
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

    // 本地 UTF-8 / ASCII 高性能秒级转码
    const bytes = Array.from(new TextEncoder().encode(strState.text))
    strState.byteCount = bytes.length
    renderCustomHex(bytes)
  }

  async function convertHexToStr() {
    if (!strState.hexOutput) {
      strState.text = ''
      strState.byteCount = 0
      return
    }
    const bytes = parseHexBytes(strState.hexOutput)
    strState.byteCount = bytes.length

    if (strState.encoding === 'gbk' && runTool) {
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

    try {
      strState.text = new TextDecoder(strState.encoding === 'ascii' ? 'ascii' : 'utf-8').decode(new Uint8Array(bytes))
    } catch (err) {
      strState.text = '解码失败'
    }
  }

  watch([() => strState.encoding, () => strState.hexFormat], () => {
    convertStrToHex()
  })

  return {
    strState,
    convertStrToHex,
    convertHexToStr,
  }
}
