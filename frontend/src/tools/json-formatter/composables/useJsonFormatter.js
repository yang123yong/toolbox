// useJsonFormatter.js: JSON 格式化与交互状态管理，提供实时解析校验、树形折叠、属性过滤跳转、Key 排序与宽松修复
import { ref, computed, watch, nextTick, onUnmounted } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useToast } from '@/composables/useToast.js'
import {
  loadJsonPrefs,
  saveJsonPrefs,
  joinJsonPath,
  getJsonPathAncestors,
  detectUnsafeBigInt,
  sortJsonValue,
  repairLooseJSON,
  unescapeJsonText,
} from '../utils/jsonHelpers.js'

export const SAMPLE_JSON = JSON.stringify({
  name: 'toolbox',
  version: '1.2.0',
  description: '极简高效的跨平台开发者与工程师多功能工具箱',
  author: {
    name: 'Admin',
    email: 'dev@example.com'
  },
  features: [
    'Redis 客户端与实时监控',
    'MySQL / SQLite 数据库终端',
    'JSON 树状解析与智能格式化',
    '局域网设备扫描与端口侦测',
    'Socket 抓包与报文分析'
  ],
  settings: {
    theme: 'dark',
    autoSave: true,
    maxHistory: 100,
    timeoutMs: 5000,
    proxy: null
  },
  active: true
}, null, 2)

export function useJsonFormatter() {
  const { showToast } = useToast()
  const { state: runner, run } = useToolRunner('json-formatter')
  const savedPrefs = loadJsonPrefs()

  // 编辑器核心状态
  const inputText = ref('')
  const indent = ref(savedPrefs.indent)
  const viewMode = ref(savedPrefs.viewMode) // 'code' | 'tree'
  const searchQuery = ref('')
  const currentMatchIndex = ref(0)
  const collapsedPaths = ref(new Set())

  watch(viewMode, (mode) => {
    saveJsonPrefs({ viewMode: mode })
  })

  // 解析状态计算
  const parsedResult = computed(() => {
    const raw = inputText.value.trim()
    if (!raw) {
      return { ok: true, data: null, error: null, isEmpty: true }
    }
    try {
      const data = JSON.parse(raw)
      return { ok: true, data, error: null, isEmpty: false }
    } catch (e) {
      return {
        ok: false,
        data: null,
        error: e.message || 'JSON 语法错误',
        isEmpty: false,
      }
    }
  })

  const isValid = computed(() => parsedResult.value.ok && !parsedResult.value.isEmpty)
  const parsedData = computed(() => parsedResult.value.data)
  const parseError = computed(() => parsedResult.value.error)
  const hasLargeInteger = computed(() => isValid.value && detectUnsafeBigInt(inputText.value))

  // 格式化文本输出（仅作只读衍生备份，复制与编辑器保持工作区一致）
  const formattedText = computed(() => {
    if (!isValid.value || parsedData.value === null) return ''
    try {
      return JSON.stringify(parsedData.value, null, indent.value)
    } catch {
      return ''
    }
  })

  // 统计信息（字节、节点数、数据类型、大整数保真标记）
  const stats = computed(() => {
    const raw = inputText.value
    const byteLen = new Blob([raw]).size
    const lines = raw ? raw.split('\n').length : 0

    if (!isValid.value) {
      return {
        bytes: byteLen,
        lines,
        nodes: 0,
        type: 'Invalid',
        hasLargeInteger: false,
      }
    }

    const val = parsedData.value
    let count = 0
    function countNodes(obj) {
      count++
      if (obj && typeof obj === 'object') {
        if (Array.isArray(obj)) {
          for (const item of obj) countNodes(item)
        } else {
          for (const k in obj) countNodes(obj[k])
        }
      }
    }
    countNodes(val)

    const rootType = val === null ? 'null' : Array.isArray(val) ? `Array(${val.length})` : typeof val === 'object' ? `Object(${Object.keys(val).length})` : typeof val

    return {
      bytes: byteLen,
      lines,
      nodes: count,
      type: rootType,
      hasLargeInteger: hasLargeInteger.value,
    }
  })

  // 搜索属性与键名匹配集
  const searchMatches = computed(() => {
    const query = searchQuery.value.trim().toLowerCase()
    if (!query || !isValid.value || !parsedData.value) return []
    const matches = []

    function traverse(obj, curPath, keyName) {
      let isMatch = false
      if (keyName !== undefined && String(keyName).toLowerCase().includes(query)) {
        isMatch = true
      } else if (obj !== null && typeof obj !== 'object' && String(obj).toLowerCase().includes(query)) {
        isMatch = true
      }

      if (isMatch) {
        matches.push(curPath)
      }

      if (obj && typeof obj === 'object') {
        if (Array.isArray(obj)) {
          obj.forEach((item, idx) => {
            traverse(item, joinJsonPath(curPath, idx), idx)
          })
        } else {
          Object.entries(obj).forEach(([k, v]) => {
            traverse(v, joinJsonPath(curPath, k), k)
          })
        }
      }
    }

    traverse(parsedData.value, '$', undefined)
    return matches
  })

  const activeMatchPath = computed(() => {
    if (searchMatches.value.length === 0) return ''
    const idx = Math.min(Math.max(0, currentMatchIndex.value), searchMatches.value.length - 1)
    return searchMatches.value[idx] || ''
  })

  let jumpTimer = null

  onUnmounted(() => {
    if (jumpTimer) {
      clearTimeout(jumpTimer)
      jumpTimer = null
    }
  })

  // 自动展开目标节点的父层并平滑滚动定位
  function jumpToActiveMatch() {
    const target = activeMatchPath.value
    if (!target) return

    // 1. 确保所有父层折叠路径被展开，使目标节点能够被渲染在 DOM 中
    const ancestors = getJsonPathAncestors(target)
    if (ancestors.length > 0 && collapsedPaths.value.size > 0) {
      const next = new Set(collapsedPaths.value)
      let changed = false
      ancestors.forEach((anc) => {
        if (next.has(anc)) {
          next.delete(anc)
          changed = true
        }
      })
      if (changed) {
        collapsedPaths.value = next
      }
    }

    // 2. 在 DOM 更新后自动平滑滚动并居中聚焦
    nextTick(() => {
      if (jumpTimer) clearTimeout(jumpTimer)
      jumpTimer = setTimeout(() => {
        jumpTimer = null
        try {
          const el = document.querySelector(`[data-node-path="${CSS.escape(target)}"]`)
          if (el) {
            el.scrollIntoView({ behavior: 'smooth', block: 'center' })
          }
        } catch {
          // 容错处理
        }
      }, 60)
    })
  }

  function nextMatch() {
    if (searchMatches.value.length <= 1) return
    currentMatchIndex.value = (currentMatchIndex.value + 1) % searchMatches.value.length
    jumpToActiveMatch()
  }

  function prevMatch() {
    if (searchMatches.value.length <= 1) return
    currentMatchIndex.value = (currentMatchIndex.value - 1 + searchMatches.value.length) % searchMatches.value.length
    jumpToActiveMatch()
  }

  watch(searchQuery, (newVal) => {
    currentMatchIndex.value = 0
    if (newVal.trim()) {
      jumpToActiveMatch()
    }
  })

  // 路径展开与折叠控制
  function togglePath(path) {
    const next = new Set(collapsedPaths.value)
    if (next.has(path)) {
      next.delete(path)
    } else {
      next.add(path)
    }
    collapsedPaths.value = next
  }

  function expandAll() {
    collapsedPaths.value = new Set()
    showToast('已展开全部节点', 'info', 1500)
  }

  function collapseAll() {
    if (!isValid.value || !parsedData.value) return
    const paths = new Set()

    function collectPaths(obj, curPath) {
      if (obj && typeof obj === 'object') {
        paths.add(curPath)
        if (Array.isArray(obj)) {
          obj.forEach((item, idx) => {
            collectPaths(item, joinJsonPath(curPath, idx))
          })
        } else {
          Object.entries(obj).forEach(([k, v]) => {
            collectPaths(v, joinJsonPath(curPath, k))
          })
        }
      }
    }

    collectPaths(parsedData.value, '$')
    collapsedPaths.value = paths
    showToast('已折叠全部复合节点', 'info', 1500)
  }

  /**
   * 统一调用 Go 后端执行无损格式化/压缩/Key排序/宽松修复，无桌面后端时自动降级前端处理
   */
  async function transformViaBackendOrLocal({ mode = 'format', sortKeys = false, successText = '操作成功', silent = false }) {
    if (!inputText.value.trim()) {
      if (!silent) showToast('输入内容为空', 'warning', 1800)
      return false
    }

    const hasDesktopBackend = Boolean(globalThis.window?.go?.main?.App?.RunTool)
    if (hasDesktopBackend) {
      const res = await run({
        input: inputText.value,
        indent: Number(indent.value),
        mode,
        sortKeys,
      })
      if (res && typeof res.output === 'string') {
        inputText.value = res.output
        if (!silent) {
          const msg = mode === 'compact' ? `压缩成功，当前 ${res.output.length} 字符` : successText
          showToast(msg, 'success', 1500)
        }
        return true
      }
      if (!silent) {
        showToast(runner.error || parseError.value || '处理失败', 'error')
      }
      return false
    }

    // 浏览器预览降级路径
    try {
      const source = mode === 'repair' ? repairLooseJSON(inputText.value) : inputText.value
      let data = JSON.parse(source)
      if (sortKeys) {
        data = sortJsonValue(data)
      }
      const spaces = mode === 'compact' ? 0 : Number(indent.value)
      const output = JSON.stringify(data, null, spaces)
      inputText.value = output
      if (!silent) {
        const msg = mode === 'compact' ? `压缩成功，当前 ${output.length} 字符` : successText
        showToast(msg, 'success', 1500)
      }
      return true
    } catch (e) {
      if (!silent) showToast(`处理失败: ${e.message}`, 'error')
      return false
    }
  }

  async function formatCode(spaces = null, options = {}) {
    if (spaces) indent.value = spaces
    await transformViaBackendOrLocal({
      mode: 'format',
      sortKeys: false,
      successText: '格式化成功',
      silent: Boolean(options.silent),
    })
  }

  async function compactCode() {
    await transformViaBackendOrLocal({
      mode: 'compact',
      sortKeys: false,
      successText: '压缩成功',
    })
  }

  async function sortKeysCode() {
    await transformViaBackendOrLocal({
      mode: 'format',
      sortKeys: true,
      successText: '已完成 Key 字典序排序并格式化',
    })
  }

  async function repairCode() {
    const ok = await transformViaBackendOrLocal({
      mode: 'repair',
      sortKeys: false,
      successText: '已自动修复非标准语法并格式化',
    })
    if (ok) {
      collapsedPaths.value = new Set()
    }
  }

  watch(indent, (nextIndent, prevIndent) => {
    saveJsonPrefs({ indent: nextIndent })
    if (nextIndent !== prevIndent && isValid.value && inputText.value.includes('\n')) {
      formatCode(nextIndent, { silent: true })
    }
  })

  // 转义 / 去除转义（如解包后本身是 JSON 则顺带按当前缩进展开）
  function escapeString() {
    if (!inputText.value.trim()) return
    try {
      inputText.value = JSON.stringify(inputText.value)
      showToast('已完成字符串转义', 'success', 1500)
    } catch (e) {
      showToast(`转义失败: ${e.message}`, 'error')
    }
  }

  async function unescapeString() {
    const raw = inputText.value.trim()
    if (!raw) return
    const { text } = unescapeJsonText(raw)
    inputText.value = text
    try {
      const inner = JSON.parse(text)
      if (inner && typeof inner === 'object') {
        await transformViaBackendOrLocal({
          mode: 'format',
          sortKeys: false,
          successText: '已去转义并展开为格式化 JSON',
        })
        return
      }
    } catch {
      // 普通纯文本去转义，无需继续格式化
    }
    showToast('已去除反斜杠转义', 'success', 1500)
  }

  function fillSample() {
    inputText.value = SAMPLE_JSON
    collapsedPaths.value = new Set()
    showToast('已载入测试示例数据', 'info', 1500)
  }

  function clearAll() {
    inputText.value = ''
    searchQuery.value = ''
    currentMatchIndex.value = 0
    collapsedPaths.value = new Set()
    runner.result = null
    runner.status = 'idle'
    runner.statusText = '就绪'
    runner.error = ''
  }

  return {
    runner,
    inputText,
    indent,
    viewMode,
    searchQuery,
    currentMatchIndex,
    searchMatches,
    activeMatchPath,
    nextMatch,
    prevMatch,
    collapsedPaths,
    parsedResult,
    isValid,
    parsedData,
    parseError,
    hasLargeInteger,
    formattedText,
    stats,
    togglePath,
    expandAll,
    collapseAll,
    formatCode,
    compactCode,
    sortKeysCode,
    repairCode,
    escapeString,
    unescapeString,
    fillSample,
    clearAll,
  }
}
