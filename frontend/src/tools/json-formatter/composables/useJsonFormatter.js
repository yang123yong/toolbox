// useJsonFormatter.js: JSON 格式化与双栏交互状态管理，提供实时解析校验、树形路径展开折叠、搜索过滤与压缩转义
import { ref, computed } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useToast } from '@/composables/useToast.js'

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

  // 编辑器核心状态
  const inputText = ref('')
  const indent = ref(2)
  const viewMode = ref('tree') // 'tree' | 'code'
  const searchQuery = ref('')
  const collapsedPaths = ref(new Set())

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

  // 格式化文本输出（只读预览与复制源）
  const formattedText = computed(() => {
    if (!isValid.value || parsedData.value === null) return ''
    try {
      return JSON.stringify(parsedData.value, null, indent.value)
    } catch {
      return ''
    }
  })

  // 统计信息（字节、节点数、数据类型）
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
            collectPaths(item, `${curPath}[${idx}]`)
          })
        } else {
          Object.entries(obj).forEach(([k, v]) => {
            collectPaths(v, `${curPath}.${k}`)
          })
        }
      }
    }

    collectPaths(parsedData.value, '$')
    collapsedPaths.value = paths
    showToast('已折叠全部复合节点', 'info', 1500)
  }

  // 格式化与压缩动作
  async function formatCode(spaces = null) {
    if (spaces) indent.value = spaces
    if (!inputText.value.trim()) {
      showToast('输入内容为空', 'warning', 1800)
      return
    }

    // 后端执行（记录执行耗时与日志）
    run({
      input: inputText.value,
      indent: Number(indent.value),
      mode: 'format',
    })

    if (!isValid.value) {
      showToast(`格式化失败：${parseError.value}`, 'error')
      return
    }

    try {
      const formatted = JSON.stringify(parsedData.value, null, indent.value)
      inputText.value = formatted
      showToast('格式化成功', 'success', 1500)
    } catch (e) {
      showToast(`格式化失败: ${e.message}`, 'error')
    }
  }

  async function compactCode() {
    if (!inputText.value.trim()) {
      showToast('输入内容为空', 'warning', 1800)
      return
    }

    run({
      input: inputText.value,
      indent: 0,
      mode: 'compact',
    })

    if (!isValid.value) {
      showToast(`压缩失败：${parseError.value}`, 'error')
      return
    }

    try {
      const compacted = JSON.stringify(parsedData.value)
      inputText.value = compacted
      showToast(`压缩成功，当前 ${compacted.length} 字符`, 'success', 1500)
    } catch (e) {
      showToast(`压缩失败: ${e.message}`, 'error')
    }
  }

  // 转义 / 去除转义
  function escapeString() {
    if (!inputText.value.trim()) return
    try {
      inputText.value = JSON.stringify(inputText.value)
      showToast('已完成字符串转义', 'success', 1500)
    } catch (e) {
      showToast(`转义失败: ${e.message}`, 'error')
    }
  }

  function unescapeString() {
    const raw = inputText.value.trim()
    if (!raw) return
    try {
      // 若包含外层引号则直接 parse，否则包裹后再 parse
      const candidate = raw.startsWith('"') && raw.endsWith('"') ? raw : `"${raw}"`
      const unescaped = JSON.parse(candidate)
      inputText.value = unescaped
      showToast('已去除反斜杠转义', 'success', 1500)
    } catch {
      // 备用基础正则反转义
      const replaced = raw
        .replace(/\\"/g, '"')
        .replace(/\\\\/g, '\\')
        .replace(/\\n/g, '\n')
        .replace(/\\r/g, '\r')
        .replace(/\\t/g, '\t')
      inputText.value = replaced
      showToast('已执行常规去除转义', 'success', 1500)
    }
  }

  function fillSample() {
    inputText.value = SAMPLE_JSON
    collapsedPaths.value = new Set()
    showToast('已载入测试示例数据', 'info', 1500)
  }

  function clearAll() {
    inputText.value = ''
    searchQuery.value = ''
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
    collapsedPaths,
    parsedResult,
    isValid,
    parsedData,
    parseError,
    formattedText,
    stats,
    togglePath,
    expandAll,
    collapseAll,
    formatCode,
    compactCode,
    escapeString,
    unescapeString,
    fillSample,
    clearAll,
  }
}
