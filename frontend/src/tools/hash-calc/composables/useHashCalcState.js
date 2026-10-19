// Hash 计算器集中状态管理、防抖计算与哈希一致性比对 Composable
import { computed, reactive, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

// 支持的哈希算法配置
export const HASH_ALGORITHMS = [
  { key: 'md5', name: 'MD5', bits: '128-bit' },
  { key: 'sha1', name: 'SHA-1', bits: '160-bit' },
  { key: 'sha256', name: 'SHA-256', bits: '256-bit' },
  { key: 'sha512', name: 'SHA-512', bits: '512-bit' },
  { key: 'crc32', name: 'CRC32', bits: '32-bit (IEEE)' },
  { key: 'sha224', name: 'SHA-224', bits: '224-bit' },
  { key: 'sha384', name: 'SHA-384', bits: '384-bit' },
]

export function useHashCalcState() {
  const { state: runner, run, silentRun } = useToolRunner('hash-calc')
  const { copied, copy } = useClipboard()

  const activeTab = ref('text') // 'text' | 'file'
  const isUppercase = ref(false)
  const compareInput = ref('')

  // 文本哈希状态
  const textState = reactive({
    input: 'Hello, World!',
    salt: '',
    saltPos: 'none', // 'none' | 'prefix' | 'suffix'
    result: null,
  })

  // 文件哈希状态
  const fileState = reactive({
    filePath: '',
    loading: false,
    result: null,
    error: '',
  })

  let debounceTimer = null

  function triggerCalcText() {
    if (debounceTimer) clearTimeout(debounceTimer)
    debounceTimer = setTimeout(async () => {
      if (!textState.input) {
        textState.result = null
        return
      }
      const res = await silentRun({
        action: 'calc-text',
        text: textState.input,
        salt: textState.salt,
        saltPos: textState.saltPos,
      })
      if (res) {
        textState.result = res
      }
    }, 150)
  }

  watch(
    () => [textState.input, textState.salt, textState.saltPos],
    () => {
      triggerCalcText()
    },
    { immediate: true }
  )

  async function selectLocalFile() {
    const res = await run({ action: 'select-file', filePath: fileState.filePath }, '选择本地文件')
    if (res && res.filePath) {
      fileState.filePath = res.filePath
      calcFileHash()
    }
  }

  async function calcFileHash() {
    if (!fileState.filePath.trim()) return
    fileState.loading = true
    fileState.error = ''
    fileState.result = null

    try {
      const res = await run({ action: 'calc-file', filePath: fileState.filePath }, '计算文件哈希')
      if (res) {
        fileState.result = res
      }
    } catch (err) {
      fileState.error = String(err?.message || err || '计算文件摘要失败')
    } finally {
      fileState.loading = false
    }
  }

  // 格式化输出值（大写/小写）
  function formatHash(val) {
    if (!val) return ''
    return isUppercase.value ? val.toUpperCase() : val.toLowerCase()
  }

  // 哈希比对逻辑
  const compareTarget = computed(() => compareInput.value.trim().toLowerCase())

  function checkMatch(hashVal) {
    if (!compareTarget.value || !hashVal) return false
    return hashVal.toLowerCase() === compareTarget.value
  }

  const matchInfo = computed(() => {
    if (!compareTarget.value) return null
    const currentResult = activeTab.value === 'text' ? textState.result : fileState.result
    if (!currentResult) return null

    const items = [
      { name: 'MD5', val: currentResult.md5 },
      { name: 'SHA-1', val: currentResult.sha1 },
      { name: 'SHA-256', val: currentResult.sha256 },
      { name: 'SHA-512', val: currentResult.sha512 },
      { name: 'CRC32', val: currentResult.crc32 },
      { name: 'SHA-224', val: currentResult.sha224 },
      { name: 'SHA-384', val: currentResult.sha384 },
    ]

    for (const item of items) {
      if (item.val && item.val.toLowerCase() === compareTarget.value) {
        return { matched: true, name: item.name }
      }
    }
    return { matched: false }
  })

  // 构造用于 ToolLayout 复制的摘要集合字符串
  const allSummaryText = computed(() => {
    const res = activeTab.value === 'text' ? textState.result : fileState.result
    if (!res) return ''
    const prefix = activeTab.value === 'text' ? `[Text: ${res.length} Bytes]` : `[File: ${res.fileName} (${res.fileSizeFormatted})]`
    return `${prefix}
MD5:     ${formatHash(res.md5)}
SHA-1:   ${formatHash(res.sha1)}
SHA-256: ${formatHash(res.sha256)}
SHA-512: ${formatHash(res.sha512)}
CRC32:   ${formatHash(res.crc32)}`
  })

  const currentResult = computed(() => (activeTab.value === 'text' ? textState.result : fileState.result))

  return {
    runner,
    copied,
    copy,
    activeTab,
    isUppercase,
    compareInput,
    textState,
    fileState,
    currentResult,
    matchInfo,
    allSummaryText,
    selectLocalFile,
    calcFileHash,
    formatHash,
    checkMatch,
  }
}
