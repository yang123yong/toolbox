// 文本差异比对 (Text Diff) 响应式状态管理与防抖对比调度 Composable
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import {
  buildUnifiedPatch,
  computeLocalDiff,
  loadTextDiffPrefs,
  saveTextDiffPrefs,
} from '../utils/textDiffHelpers.js'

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
  const { state: runner, silentRun } = useToolRunner('text-diff')
  const { copy } = useClipboard()

  const prefs = loadTextDiffPrefs()
  const viewMode = ref(prefs.viewMode) // 'split' | 'unified'
  const showInput = ref(prefs.showInput) // 是否展开输入区
  const onlyDiff = ref(prefs.onlyDiff) // 是否仅看差异行及上下文
  const diffError = ref('')

  const state = reactive({
    original: '',
    modified: '',
    ignoreWhitespace: prefs.ignoreWhitespace,
    ignoreCase: prefs.ignoreCase,
    result: null,
  })

  watch(viewMode, (v) => saveTextDiffPrefs({ viewMode: v }))
  watch(showInput, (v) => saveTextDiffPrefs({ showInput: v }))
  watch(onlyDiff, (v) => saveTextDiffPrefs({ onlyDiff: v }))
  watch(
    () => [state.ignoreWhitespace, state.ignoreCase],
    ([ignoreWhitespace, ignoreCase]) => saveTextDiffPrefs({ ignoreWhitespace, ignoreCase })
  )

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

  let debounceTimer = null
  let reqSeq = 0

  function clearAll() {
    if (debounceTimer) clearTimeout(debounceTimer)
    reqSeq++
    state.original = ''
    state.modified = ''
    state.result = null
    diffError.value = ''
    runner.status = 'idle'
    runner.statusText = '就绪'
    runner.error = ''
  }

  function triggerDiff() {
    if (debounceTimer) clearTimeout(debounceTimer)
    debounceTimer = setTimeout(async () => {
      const seq = ++reqSeq
      diffError.value = ''

      if (!state.original && !state.modified) {
        state.result = null
        runner.status = 'idle'
        runner.statusText = '就绪'
        return
      }

      if (globalThis.window?.go?.main?.App?.RunTool) {
        const res = await silentRun({
          action: 'diff',
          original: state.original,
          modified: state.modified,
          ignoreWhitespace: state.ignoreWhitespace,
          ignoreCase: state.ignoreCase,
        })
        if (seq !== reqSeq) return
        if (res) {
          state.result = res
          const s = res.stats
          runner.status = 'ok'
          runner.statusText = `对比完成：+${s.additions} / -${s.deletions} / 相同 ${s.unchanged}`
        } else {
          state.result = null
          diffError.value = runner.error || '文本对比执行失败'
        }
      } else {
        try {
          const res = computeLocalDiff(state.original, state.modified, {
            ignoreWhitespace: state.ignoreWhitespace,
            ignoreCase: state.ignoreCase,
          })
          if (seq !== reqSeq) return
          state.result = res
          const s = res.stats
          runner.status = 'ok'
          runner.statusText = `对比完成（纯前端）：+${s.additions} / -${s.deletions}`
        } catch (err) {
          if (seq !== reqSeq) return
          state.result = null
          diffError.value = err?.message || String(err)
          runner.status = 'error'
          runner.statusText = diffError.value
        }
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

  onUnmounted(() => {
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    reqSeq++
  })

  const diffSummaryText = computed(() => {
    if (!state.result) return ''
    const s = state.result.stats
    return `Diff 统计: 新增 +${s.additions} 行, 删除 -${s.deletions} 行, 相同 ${s.unchanged} 行`
  })

  const unifiedPatchText = computed(() => {
    if (!state.result?.unified) return ''
    return buildUnifiedPatch(state.result.unified)
  })

  async function copyUnifiedPatch() {
    if (!unifiedPatchText.value) return
    await copy(unifiedPatchText.value, '已复制标准 Unified Diff 补丁到剪贴板')
  }

  return {
    runner,
    viewMode,
    showInput,
    onlyDiff,
    diffError,
    state,
    diffSummaryText,
    unifiedPatchText,
    loadSample,
    swapTexts,
    clearAll,
    triggerDiff,
    copyUnifiedPatch,
  }
}
