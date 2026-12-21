// Redis Key 值格式化与视图状态：String 编码转换、JSON 树/代码视图、TTL 展示格式化
import { computed, reactive, ref, watch } from 'vue'
import { loadRedisClientPrefs, saveRedisClientPrefs } from '../utils/redisClientPrefs.js'
import { stringToUtf8Hex, utf8HexToString } from '../utils/redisHelpers.js'

export function useKeyDetailFormatters({ showToast }) {
  const initialPrefs = loadRedisClientPrefs()

  // String 编辑器格式与视图 (Text | JSON | Hex | Base64)
  const stringFormat = ref('Text')
  const stringEditValue = ref('')
  const jsonViewMode = ref(initialPrefs.jsonViewMode) // 'tree' | 'code'
  const jsonCollapsedPaths = reactive(new Set())

  watch(jsonViewMode, (mode) => {
    saveRedisClientPrefs({ jsonViewMode: mode })
  })

  // 编码转换辅助（基于 UTF-8 字节编码，避免中文/多字节字符 Hex 失真）
  function stringToHex(str) {
    return stringToUtf8Hex(str)
  }

  function hexToString(hex) {
    return utf8HexToString(hex)
  }

  function stringToBase64(str) {
    try {
      return btoa(unescape(encodeURIComponent(str)))
    } catch {
      return btoa(str)
    }
  }

  function base64ToString(b64) {
    try {
      return decodeURIComponent(escape(atob(b64.trim())))
    } catch {
      try {
        return atob(b64.trim())
      } catch {
        return b64
      }
    }
  }

  const stringHexView = computed({
    get: () => stringToHex(stringEditValue.value),
    set: (val) => { stringEditValue.value = hexToString(val) },
  })

  const stringBase64View = computed({
    get: () => stringToBase64(stringEditValue.value),
    set: (val) => { stringEditValue.value = base64ToString(val) },
  })

  // 监听格式切换为 JSON 时自动尝试格式化美化
  watch(stringFormat, (newFmt) => {
    if (newFmt === 'JSON' && stringEditValue.value) {
      try {
        const parsed = JSON.parse(stringEditValue.value)
        stringEditValue.value = JSON.stringify(parsed, null, 2)
      } catch {}
    }
  })

  // 一键美化 JSON
  function formatJsonValue(indent = 2) {
    try {
      const parsed = JSON.parse(stringEditValue.value)
      stringEditValue.value = JSON.stringify(parsed, null, indent)
      showToast('JSON 格式化成功', 'success')
    } catch (err) {
      showToast(`JSON 语法解析失败: ${err.message}`, 'error')
    }
  }

  // 一键压缩 JSON 为单行紧凑形式
  function compactJsonValue() {
    try {
      const parsed = JSON.parse(stringEditValue.value)
      stringEditValue.value = JSON.stringify(parsed)
      showToast('已压缩为单行紧凑 JSON', 'success')
    } catch (err) {
      showToast(`JSON 语法解析失败: ${err.message}`, 'error')
    }
  }

  // 实时校验当前文本框的 JSON 语法状态
  const jsonValidateState = computed(() => {
    if (stringFormat.value !== 'JSON' || !stringEditValue.value.trim()) return null
    try {
      JSON.parse(stringEditValue.value)
      return { valid: true, error: '' }
    } catch (e) {
      return { valid: false, error: e.message }
    }
  })

  // 解析 JSON 对象
  const parsedJsonObject = computed(() => {
    if (stringFormat.value !== 'JSON') return null
    try {
      return JSON.parse(stringEditValue.value)
    } catch {
      return null
    }
  })

  // 切换某个 JSON 节点的展开/折叠路径
  function toggleJsonPath(p) {
    if (jsonCollapsedPaths.has(p)) {
      jsonCollapsedPaths.delete(p)
    } else {
      jsonCollapsedPaths.add(p)
    }
  }

  // 全部展开 JSON
  function expandAllJson() {
    jsonCollapsedPaths.clear()
  }

  // 全部折叠 JSON
  function collapseAllJson() {
    jsonCollapsedPaths.clear()
    if (!parsedJsonObject.value) return
    function collectPaths(obj, currentPath) {
      if (obj !== null && typeof obj === 'object') {
        jsonCollapsedPaths.add(currentPath)
        const entries = Array.isArray(obj) ? obj.map((v, i) => [i, v]) : Object.entries(obj)
        for (const [k, v] of entries) {
          collectPaths(v, `${currentPath}.${k}`)
        }
      }
    }
    collectPaths(parsedJsonObject.value, '$')
  }

  function formatTtl(seconds) {
    if (seconds === -1 || seconds === undefined) return '永久'
    if (seconds <= 0) return '已过期'
    if (seconds < 60) return `${seconds}s`
    if (seconds < 3600) return `${Math.floor(seconds / 60)}m`
    if (seconds < 86400) return `${(seconds / 3600).toFixed(1)}h`
    return `${(seconds / 86400).toFixed(1)}d`
  }

  return {
    stringFormat,
    stringEditValue,
    jsonViewMode,
    jsonCollapsedPaths,
    stringHexView,
    stringBase64View,
    formatJsonValue,
    compactJsonValue,
    jsonValidateState,
    parsedJsonObject,
    toggleJsonPath,
    expandAllJson,
    collapseAllJson,
    formatTtl,
  }
}
