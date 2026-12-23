// Hash 计算器集中状态管理、防抖计算与哈希一致性比对 Composable
import { computed, onUnmounted, reactive, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { loadHashCalcPrefs, saveHashCalcPrefs } from '../utils/hashCalcPrefs.js'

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
  const { copy } = useClipboard()

  const prefs = loadHashCalcPrefs()
  const activeTab = ref(prefs.activeTab) // 'text' | 'file'
  const isUppercase = ref(prefs.isUppercase)
  const compareInput = ref('')
  const copiedKey = ref('')
  let copiedTimer = null

  // 文本哈希状态
  const textState = reactive({
    input: 'Hello, World!',
    salt: '',
    saltPos: prefs.saltPos, // 'none' | 'prefix' | 'suffix' | 'hmac'
    result: null,
    error: '',
  })

  // 文件哈希状态
  const fileState = reactive({
    filePath: '',
    loading: false,
    result: null,
    error: '',
  })

  watch(activeTab, (val) => saveHashCalcPrefs({ activeTab: val }))
  watch(isUppercase, (val) => saveHashCalcPrefs({ isUppercase: val }))
  watch(
    () => textState.saltPos,
    (val) => saveHashCalcPrefs({ saltPos: val })
  )

  let debounceTimer = null
  let textReqSeq = 0
  let fileReqSeq = 0

  onUnmounted(() => {
    if (debounceTimer) clearTimeout(debounceTimer)
    if (copiedTimer) clearTimeout(copiedTimer)
    textReqSeq++
    fileReqSeq++
  })

  function triggerCalcText() {
    if (debounceTimer) clearTimeout(debounceTimer)
    debounceTimer = setTimeout(async () => {
      const seq = ++textReqSeq
      if (!textState.input) {
        textState.result = null
        textState.error = ''
        if (activeTab.value === 'text') {
          runner.status = 'idle'
          runner.statusText = '就绪'
          runner.error = ''
        }
        return
      }
      const res = await silentRun({
        action: 'calc-text',
        text: textState.input,
        salt: textState.salt,
        saltPos: textState.saltPos,
      })
      if (seq !== textReqSeq) return
      if (res) {
        textState.result = res
        textState.error = ''
      } else {
        textState.result = null
        textState.error = runner.error || '文本哈希计算失败'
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

  function clearTextState() {
    if (debounceTimer) clearTimeout(debounceTimer)
    textReqSeq++
    textState.input = ''
    textState.salt = ''
    textState.result = null
    textState.error = ''
    runner.status = 'idle'
    runner.statusText = '就绪'
    runner.error = ''
  }

  async function selectLocalFile() {
    const res = await run({ action: 'select-file', filePath: fileState.filePath }, '选择本地文件')
    if (res && !res.cancelled && res.filePath) {
      fileState.filePath = res.filePath
      await calcFileHash()
    }
  }

  async function calcFileHash() {
    if (!fileState.filePath.trim()) return
    const seq = ++fileReqSeq
    fileState.loading = true
    fileState.error = ''
    fileState.result = null

    try {
      const res = await run({ action: 'calc-file', filePath: fileState.filePath }, '计算文件哈希')
      if (seq !== fileReqSeq) return
      if (res) {
        fileState.result = res
      } else {
        fileState.error = runner.error || '计算文件摘要失败'
      }
    } finally {
      if (seq === fileReqSeq) {
        fileState.loading = false
      }
    }
  }

  async function calcDroppedFile(file) {
    if (!file) return
    activeTab.value = 'file'
    fileState.error = ''
    // 先递增序号并复位 loading，避免上一次计算的结果覆盖本次校验错误
    const seq = ++fileReqSeq
    fileState.loading = false
    // 拖拽文件走 Base64 内存通道，限制 50 MB；更大的文件请用「选择文件」流式计算
    const MAX_DROP_SIZE = 50 * 1024 * 1024
    if (file.size > MAX_DROP_SIZE) {
      fileState.result = null
      fileState.error = `文件超过 50 MB（${(file.size / 1024 / 1024).toFixed(1)} MB），请点击「选择文件」进行流式计算`
      return
    }
    fileState.filePath = ''
    fileState.loading = true
    fileState.result = null
    try {
      const buffer = await file.arrayBuffer()
      const dataBase64 = arrayBufferToBase64(buffer)
      const res = await run(
        { action: 'calc-bytes', dataBase64, fileName: file.name },
        '计算文件哈希'
      )
      if (seq !== fileReqSeq) return
      if (res) {
        fileState.result = res
      } else {
        fileState.error = runner.error || '计算文件摘要失败'
      }
    } catch (err) {
      if (seq === fileReqSeq) {
        fileState.error = `读取文件失败: ${err?.message || err}`
      }
    } finally {
      if (seq === fileReqSeq) {
        fileState.loading = false
      }
    }
  }

  function arrayBufferToBase64(buffer) {
    const bytes = new Uint8Array(buffer)
    const chunkSize = 0x8000
    let binary = ''
    for (let i = 0; i < bytes.length; i += chunkSize) {
      binary += String.fromCharCode.apply(null, bytes.subarray(i, i + chunkSize))
    }
    return btoa(binary)
  }

  function clearFileState() {
    fileState.filePath = ''
    fileState.result = null
    fileState.error = ''
    runner.status = 'idle'
    runner.statusText = '就绪'
    runner.error = ''
  }

  async function copyHash(algoKey, hashValue, algoName = '哈希值') {
    if (!hashValue) return
    const ok = await copy(hashValue, `已复制 ${algoName} 到剪贴板`)
    if (ok !== false) {
      copiedKey.value = algoKey
      if (copiedTimer) clearTimeout(copiedTimer)
      copiedTimer = setTimeout(() => {
        copiedKey.value = ''
      }, 1800)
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
    const currentRes = activeTab.value === 'text' ? textState.result : fileState.result
    if (!currentRes) return null

    const items = [
      { name: 'MD5', val: currentRes.md5 },
      { name: 'SHA-1', val: currentRes.sha1 },
      { name: 'SHA-256', val: currentRes.sha256 },
      { name: 'SHA-512', val: currentRes.sha512 },
      { name: 'CRC32', val: currentRes.crc32 },
      { name: 'SHA-224', val: currentRes.sha224 },
      { name: 'SHA-384', val: currentRes.sha384 },
    ]

    for (const item of items) {
      if (item.val && item.val.toLowerCase() === compareTarget.value) {
        return { matched: true, name: item.name }
      }
    }
    return { matched: false }
  })

  // 构造用于 ToolLayout 一键复制的摘要集合字符串
  const allSummaryText = computed(() => {
    const res = activeTab.value === 'text' ? textState.result : fileState.result
    if (!res) return ''
    const modeTag =
      activeTab.value === 'text' && textState.saltPos === 'hmac' ? ' (HMAC)' : ''
    const prefix =
      activeTab.value === 'text'
        ? `[Text: ${res.length} Bytes${modeTag}]`
        : `[File: ${res.fileName} (${res.fileSizeFormatted})]`
    const lines = [
      prefix,
      `MD5:     ${formatHash(res.md5)}`,
      `SHA-1:   ${formatHash(res.sha1)}`,
      `SHA-224: ${formatHash(res.sha224)}`,
      `SHA-256: ${formatHash(res.sha256)}`,
      `SHA-384: ${formatHash(res.sha384)}`,
      `SHA-512: ${formatHash(res.sha512)}`,
    ]
    if (res.crc32) {
      lines.push(`CRC32:   ${formatHash(res.crc32)}`)
    }
    return lines.join('\n')
  })

  const currentResult = computed(() => (activeTab.value === 'text' ? textState.result : fileState.result))

  return {
    runner,
    copiedKey,
    copyHash,
    activeTab,
    isUppercase,
    compareInput,
    textState,
    fileState,
    currentResult,
    matchInfo,
    allSummaryText,
    clearTextState,
    selectLocalFile,
    calcDroppedFile,
    calcFileHash,
    clearFileState,
    formatHash,
    checkMatch,
  }
}
