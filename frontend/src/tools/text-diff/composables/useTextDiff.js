// 文本差异比对 (Text Diff) 响应式状态管理与防抖对比调度 Composable
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'

export const sampleOriginal = `{
  "name": "toolbox",
  "version": "1.0.0",
  "port": 8080,
  "debug": false,
  "features": [
    "json-format",
    "net-ip",
    "serial-debugger"
  ]
}`

export const sampleModified = `{
  "name": "toolbox-desktop",
  "version": "1.1.0",
  "port": 8080,
  "debug": true,
  "features": [
    "json-format",
    "net-ip",
    "serial-debugger",
    "hash-calc",
    "mqtt-client",
    "text-diff"
  ]
}`

export function useTextDiff() {
  const { state: runner, run, silentRun } = useToolRunner('text-diff')

  const viewMode = ref('split') // 'split' | 'unified'
  const showInput = ref(true) // 是否展开输入区

  const state = reactive({
    original: '',
    modified: '',
    ignoreWhitespace: false,
    ignoreCase: false,
    result: null,
  })

  function loadSample() {
    state.original = sampleOriginal
    state.modified = sampleModified
    triggerDiff()
  }

  function swapTexts() {
    const temp = state.original
    state.original = state.modified
    state.modified = temp
    triggerDiff()
  }

  function clearAll() {
    state.original = ''
    state.modified = ''
    state.result = null
  }

  let debounceTimer = null
  function triggerDiff() {
    if (debounceTimer) clearTimeout(debounceTimer)
    debounceTimer = setTimeout(async () => {
      if (!state.original && !state.modified) {
        state.result = null
        return
      }

      const res = await silentRun({
        action: 'diff',
        original: state.original,
        modified: state.modified,
        ignoreWhitespace: state.ignoreWhitespace,
        ignoreCase: state.ignoreCase,
      })

      if (res) {
        state.result = res
      }
    }, 160)
  }

  watch(
    () => [state.original, state.modified, state.ignoreWhitespace, state.ignoreCase],
    () => {
      triggerDiff()
    }
  )

  onMounted(() => {
    loadSample()
  })

  const diffSummaryText = computed(() => {
    if (!state.result) return ''
    const s = state.result.stats
    return `Diff 统计: 新增 +${s.additions} 行, 删除 -${s.deletions} 行, 相同 ${s.unchanged} 行`
  })

  return {
    runner,
    viewMode,
    showInput,
    state,
    diffSummaryText,
    loadSample,
    swapTexts,
    clearAll,
    triggerDiff,
  }
}
