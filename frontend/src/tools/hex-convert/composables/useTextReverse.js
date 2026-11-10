// useTextReverse.js: 文本与 16 进制字节序列倒序/反转状态管理 Composable
import { reactive, computed, watch } from 'vue'

export function useTextReverse() {
  const reverseState = reactive({
    inputText: 'Hello World! 16进制与文本反转\nLine 2: 01 02 03 04 0A 0B 0C 0D\nLine 3: The Quick Brown Fox',
    outputText: '',
    mode: 'chars', // 'chars' | 'hex-bytes' | 'lines' | 'words' | 'line-chars'
    hexStep: '1',  // '1' (1 Byte = 2 hex chars), '2' (2 Bytes = 4 hex), '4' (4 Bytes = 8 hex)
    hexSeparator: 'space', // 'space' | 'none' | 'prefix-0x' | 'comma'
    swapCase: false, // 大小写互换
    trimLines: false, // 去除每行首尾空格
  })

  // 统计信息
  const stats = computed(() => {
    const text = reverseState.inputText || ''
    const chars = [...text].length
    const lines = text ? text.split('\n').length : 0
    const words = text ? text.trim().split(/\s+/).filter(Boolean).length : 0
    const bytes = new TextEncoder().encode(text).length
    return { chars, lines, words, bytes }
  })

  // 大小写互换
  function swapCaseString(str) {
    return str
      .split('')
      .map((c) => {
        if (c >= 'a' && c <= 'z') return c.toUpperCase()
        if (c >= 'A' && c <= 'Z') return c.toLowerCase()
        return c
      })
      .join('')
  }

  // Hex 字节对倒序处理
  function reverseHexBytes(raw, byteStep = 1, separator = 'space') {
    const lines = raw.split('\n')
    return lines
      .map((line) => {
        // 清洗提取纯十六进制字符
        let cleaned = line.replace(/0x/gi, '').replace(/[^0-9a-fA-F]/g, '')
        if (!cleaned) return ''

        const charStep = byteStep * 2 // 每个字节对应 2 个十六进制字符
        // 若长度不齐，前补 0 对齐
        if (cleaned.length % charStep !== 0) {
          const padLen = charStep - (cleaned.length % charStep)
          cleaned = '0'.repeat(padLen) + cleaned
        }

        const chunks = []
        for (let i = 0; i < cleaned.length; i += charStep) {
          chunks.push(cleaned.substring(i, i + charStep))
        }

        chunks.reverse()

        if (separator === 'none') {
          return chunks.join('')
        } else if (separator === 'prefix-0x') {
          return chunks.map((c) => '0x' + c).join(' ')
        } else if (separator === 'comma') {
          return chunks.join(', ')
        }
        return chunks.join(' ')
      })
      .join('\n')
  }

  // 执行反转核心计算
  function doReverse() {
    let input = reverseState.inputText
    if (!input) {
      reverseState.outputText = ''
      return
    }

    if (reverseState.swapCase) {
      input = swapCaseString(input)
    }

    switch (reverseState.mode) {
      case 'chars': {
        // 整体字符倒序 (支持 Emoji 和多字节 Unicode 标量)
        reverseState.outputText = [...input].reverse().join('')
        break
      }
      case 'lines': {
        // 按行倒序
        let lines = input.split('\n')
        if (reverseState.trimLines) {
          lines = lines.map((l) => l.trim())
        }
        reverseState.outputText = lines.reverse().join('\n')
        break
      }
      case 'line-chars': {
        // 每行自身字符倒序，保持行顺序
        let lines = input.split('\n')
        reverseState.outputText = lines
          .map((line) => {
            const l = reverseState.trimLines ? line.trim() : line
            return [...l].reverse().join('')
          })
          .join('\n')
        break
      }
      case 'words': {
        // 单词词语倒序
        let lines = input.split('\n')
        reverseState.outputText = lines
          .map((line) => {
            const words = line.trim().split(/(\s+)/)
            return words.reverse().join('')
          })
          .join('\n')
        break
      }
      case 'hex-bytes': {
        // 16 进制字节翻转 (大小端字节序重排)
        const step = parseInt(reverseState.hexStep, 10) || 1
        reverseState.outputText = reverseHexBytes(input, step, reverseState.hexSeparator)
        break
      }
      default:
        reverseState.outputText = [...input].reverse().join('')
    }
  }

  // 监听输入与选项变动实时计算
  watch(
    () => [
      reverseState.inputText,
      reverseState.mode,
      reverseState.hexStep,
      reverseState.hexSeparator,
      reverseState.swapCase,
      reverseState.trimLines,
    ],
    () => {
      doReverse()
    },
    { immediate: true }
  )

  // 交换输入与输出
  function swapInputOutput() {
    if (!reverseState.outputText) return
    const temp = reverseState.inputText
    reverseState.inputText = reverseState.outputText
    reverseState.outputText = temp
  }

  // 清空
  function clearAll() {
    reverseState.inputText = ''
    reverseState.outputText = ''
  }

  // 载入预设示例
  function setExample(type = 'text') {
    if (type === 'hex') {
      reverseState.mode = 'hex-bytes'
      reverseState.hexStep = '1'
      reverseState.hexSeparator = 'space'
      reverseState.inputText = '01 02 03 04 05 06 07 08\nAA BB CC DD EE FF 11 22'
    } else if (type === 'lines') {
      reverseState.mode = 'lines'
      reverseState.inputText = '第 1 步: 初始化网络协议栈\n第 2 步: 连接远程服务器 127.0.0.1:8080\n第 3 步: 握手成功，开始数据传输\n第 4 步: 传输结束，安全断开'
    } else if (type === 'words') {
      reverseState.mode = 'words'
      reverseState.inputText = 'The quick brown fox jumps over the lazy dog\nHello Antigravity Desktop Pet'
    } else {
      reverseState.mode = 'chars'
      reverseState.inputText = 'Hello World! 悠悠科技少女 ✨\nToolbox Hex 进制转换与文本反转'
    }
    doReverse()
  }

  return {
    reverseState,
    stats,
    doReverse,
    swapInputOutput,
    clearAll,
    setExample,
  }
}

