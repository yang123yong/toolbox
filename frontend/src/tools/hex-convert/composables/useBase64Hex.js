// useBase64Hex.js: Base64 与 16 进制及纯文本双向互转状态管理组合式函数
import { reactive } from 'vue'
import { bytesToHex, parseHexBytes } from '../utils/hexUtils.js'

export function useBase64Hex() {
  const base64State = reactive({
    base64Text: 'SGVsbG8gV29ybGQ=', // 默认 Hello World
    hexText: '48 65 6C 6C 6F 20 57 6F 72 6C 64',
    plainText: 'Hello World',
    hexFormat: 'space', // 'space' | 'compact' | 'prefix'
    uppercase: true,
    urlSafe: false,
  })

  function formatHexOutput(bytes) {
    if (base64State.hexFormat === 'compact') {
      base64State.hexText = bytesToHex(bytes, '', base64State.uppercase)
    } else if (base64State.hexFormat === 'prefix') {
      const list = bytes.map(b => '0x' + (b & 0xff).toString(16).padStart(2, '0'))
      base64State.hexText = base64State.uppercase ? list.map(s => s.toUpperCase()).join(', ') : list.join(', ')
    } else {
      base64State.hexText = bytesToHex(bytes, ' ', base64State.uppercase)
    }
  }

  // Base64 转 Hex 和文本
  function updateFromBase64() {
    const b64 = base64State.base64Text.trim()
    if (!b64) {
      base64State.hexText = ''
      base64State.plainText = ''
      return
    }
    try {
      const raw = atob(b64.replace(/-/g, '+').replace(/_/g, '/'))
      const bytes = []
      for (let i = 0; i < raw.length; i++) {
        bytes.push(raw.charCodeAt(i))
      }
      formatHexOutput(bytes)
      try {
        base64State.plainText = new TextDecoder('utf-8').decode(new Uint8Array(bytes))
      } catch {
        base64State.plainText = raw
      }
    } catch (err) {
      base64State.hexText = '无效的 Base64 格式'
      base64State.plainText = ''
    }
  }

  // Hex 转 Base64 和文本
  function updateFromHex() {
    const bytes = parseHexBytes(base64State.hexText)
    if (bytes.length === 0) {
      base64State.base64Text = ''
      base64State.plainText = ''
      return
    }
    try {
      let binary = ''
      for (let i = 0; i < bytes.length; i++) {
        binary += String.fromCharCode(bytes[i])
      }
      let b64 = btoa(binary)
      if (base64State.urlSafe) {
        b64 = b64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
      }
      base64State.base64Text = b64
      try {
        base64State.plainText = new TextDecoder('utf-8').decode(new Uint8Array(bytes))
      } catch {
        base64State.plainText = binary
      }
    } catch (err) {
      base64State.base64Text = '转换失败'
    }
  }

  // 文本转 Base64 与 Hex
  function updateFromPlainText() {
    const txt = base64State.plainText
    if (!txt) {
      base64State.base64Text = ''
      base64State.hexText = ''
      return
    }
    const bytes = Array.from(new TextEncoder().encode(txt))
    formatHexOutput(bytes)
    let binary = ''
    for (let i = 0; i < bytes.length; i++) {
      binary += String.fromCharCode(bytes[i])
    }
    let b64 = btoa(binary)
    if (base64State.urlSafe) {
      b64 = b64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
    }
    base64State.base64Text = b64
  }

  return {
    base64State,
    updateFromBase64,
    updateFromHex,
    updateFromPlainText,
    formatHexOutput,
  }
}
