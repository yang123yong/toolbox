// useBase64Hex.js: Base64 与 16 进制及纯文本双向互转状态管理组合式函数
import { reactive, watch } from 'vue'
import { bytesToHex, inspectHexInput } from '../utils/hexUtils.js'
import { loadHexPrefs, saveHexPrefs } from '../utils/hexPrefs.js'

export function useBase64Hex() {
  const prefs = loadHexPrefs()
  const base64State = reactive({
    base64Text: 'SGVsbG8gV29ybGQ=', // 默认 Hello World
    hexText: '48 65 6C 6C 6F 20 57 6F 72 6C 64',
    plainText: 'Hello World',
    hexFormat: prefs.base64HexFormat || 'space', // 'space' | 'compact' | 'prefix'
    uppercase: prefs.base64Uppercase !== undefined ? Boolean(prefs.base64Uppercase) : true,
    urlSafe: Boolean(prefs.base64UrlSafe),
    lastSource: 'base64', // 'base64' | 'hex' | 'plain'
    base64Error: '',
    hexWarning: '',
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

  function encodeBytesToBase64(bytes) {
    let binary = ''
    for (let i = 0; i < bytes.length; i++) {
      binary += String.fromCharCode(bytes[i])
    }
    let b64 = btoa(binary)
    if (base64State.urlSafe) {
      b64 = b64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
    }
    return b64
  }

  function decodeBytesToText(bytes) {
    try {
      return new TextDecoder('utf-8').decode(new Uint8Array(bytes))
    } catch {
      return bytes.map(b => String.fromCharCode(b)).join('')
    }
  }

  // Base64 转 Hex 和文本
  function updateFromBase64() {
    base64State.lastSource = 'base64'
    base64State.hexWarning = ''
    const b64 = base64State.base64Text.replace(/\s+/g, '')
    if (!b64) {
      base64State.base64Error = ''
      base64State.hexText = ''
      base64State.plainText = ''
      return
    }
    try {
      const std = b64.replace(/-/g, '+').replace(/_/g, '/')
      const padded = std.length % 4 === 0 ? std : std + '='.repeat(4 - (std.length % 4))
      const raw = atob(padded)
      const bytes = []
      for (let i = 0; i < raw.length; i++) {
        bytes.push(raw.charCodeAt(i))
      }
      base64State.base64Error = ''
      formatHexOutput(bytes)
      base64State.plainText = decodeBytesToText(bytes)
    } catch {
      base64State.base64Error = '无效的 Base64 格式（请检查字符或长度对齐）'
      base64State.hexText = ''
      base64State.plainText = ''
    }
  }

  // Hex 转 Base64 和文本
  function updateFromHex() {
    base64State.lastSource = 'hex'
    base64State.base64Error = ''
    const info = inspectHexInput(base64State.hexText)
    base64State.hexWarning = info.errorMessage || info.warningMessage
    const bytes = info.bytes
    if (bytes.length === 0) {
      base64State.base64Text = ''
      base64State.plainText = ''
      return
    }
    try {
      base64State.base64Text = encodeBytesToBase64(bytes)
      base64State.plainText = decodeBytesToText(bytes)
    } catch {
      base64State.base64Error = 'Hex 转 Base64 失败'
    }
  }

  // 文本转 Base64 与 Hex
  function updateFromPlainText() {
    base64State.lastSource = 'plain'
    base64State.base64Error = ''
    base64State.hexWarning = ''
    const txt = base64State.plainText
    if (!txt) {
      base64State.base64Text = ''
      base64State.hexText = ''
      return
    }
    const bytes = Array.from(new TextEncoder().encode(txt))
    formatHexOutput(bytes)
    base64State.base64Text = encodeBytesToBase64(bytes)
  }

  // 选项变化时自动联动刷新并持久化偏好
  watch(
    [() => base64State.hexFormat, () => base64State.uppercase, () => base64State.urlSafe],
    ([hexFormat, uppercase, urlSafe]) => {
      saveHexPrefs({
        base64HexFormat: hexFormat,
        base64Uppercase: uppercase,
        base64UrlSafe: urlSafe,
      })
      if (base64State.lastSource === 'plain') {
        updateFromPlainText()
        return
      }
      const bytes = inspectHexInput(base64State.hexText).bytes
      if (bytes.length > 0) {
        formatHexOutput(bytes)
        base64State.base64Text = encodeBytesToBase64(bytes)
      } else if (base64State.base64Text.trim()) {
        updateFromBase64()
      }
    },
    { immediate: true },
  )

  return {
    base64State,
    updateFromBase64,
    updateFromHex,
    updateFromPlainText,
    formatHexOutput,
  }
}
