<script setup>
import { computed, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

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
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.status"
    :status-level="runner.statusLevel"
    :elapsed="runner.elapsed"
    :output-text="allSummaryText"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <!-- 工具栏插槽：与图片Base64、HJ212保持一致的顶栏切换 -->
    <template #toolbar>
      <div class="tab-nav">
        <button
          type="button"
          class="tab-btn"
          :class="{ active: activeTab === 'text' }"
          @click="activeTab = 'text'"
        >
          <IconBase name="text" :size="14" />
          <span>文本哈希</span>
        </button>
        <button
          type="button"
          class="tab-btn"
          :class="{ active: activeTab === 'file' }"
          @click="activeTab = 'file'"
        >
          <IconBase name="file" :size="14" />
          <span>文件哈希</span>
        </button>
      </div>

      <div class="toolbar-right">
        <label class="toggle-label" title="切换十六进制大写或小写字母显示">
          <input type="checkbox" v-model="isUppercase" />
          <span>大写 Hex</span>
        </label>
      </div>
    </template>

    <div class="hash-calc-content">
      <!-- 1. 文本哈希面板 -->
      <section v-if="activeTab === 'text'" class="card-box">
        <div class="card-head">
          <span class="head-title">待计算文本</span>
          <span class="char-count">{{ textState.input.length }} 字符</span>
        </div>
        <textarea
          v-model="textState.input"
          class="styled-textarea"
          placeholder="在此输入需要计算摘要的文本..."
          rows="4"
          spellcheck="false"
        ></textarea>

        <!-- 加盐配置栏 -->
        <div class="salt-bar">
          <span class="salt-label">加盐 (Salt):</span>
          <input
            v-model="textState.salt"
            type="text"
            class="styled-input salt-input"
            placeholder="可选盐值/密钥字符串"
            spellcheck="false"
          />
          <select v-model="textState.saltPos" class="styled-select">
            <option value="none">不加盐</option>
            <option value="prefix">前缀 (Salt + Text)</option>
            <option value="suffix">后缀 (Text + Salt)</option>
          </select>
        </div>
      </section>

      <!-- 2. 文件哈希面板 -->
      <section v-else class="card-box">
        <div class="card-head">
          <span class="head-title">选择本地文件</span>
          <span v-if="fileState.result" class="file-size-badge">
            {{ fileState.result.fileSizeFormatted }} ({{ fileState.result.fileSize.toLocaleString() }} 字节)
          </span>
        </div>

        <div class="file-pick-bar">
          <input
            v-model="fileState.filePath"
            type="text"
            class="styled-input file-path-input"
            placeholder="输入或选择要计算摘要的文件路径..."
            spellcheck="false"
            @keyup.enter="calcFileHash"
          />
          <button class="ghost" type="button" @click="selectLocalFile">
            <IconBase name="file" :size="14" />
            <span>选择文件</span>
          </button>
          <button
            class="primary-btn"
            type="button"
            :disabled="fileState.loading || !fileState.filePath.trim()"
            @click="calcFileHash"
          >
            <span v-if="fileState.loading" class="spinner-small"></span>
            <IconBase v-else name="lock" :size="14" />
            <span>{{ fileState.loading ? '正在计算...' : '计算哈希' }}</span>
          </button>
        </div>

        <div v-if="fileState.error" class="error-banner">
          {{ fileState.error }}
        </div>
      </section>

      <!-- 哈希一致性校验比对栏 -->
      <div class="compare-bar">
        <div class="compare-input-wrap">
          <IconBase name="search" :size="14" class="compare-icon" />
          <input
            v-model="compareInput"
            type="text"
            class="styled-input compare-input"
            placeholder="粘贴待比对的哈希值或校验码（自动比对一致性）..."
            spellcheck="false"
          />
          <button v-if="compareInput" class="clear-icon-btn" type="button" @click="compareInput = ''">✕</button>
        </div>

        <div v-if="matchInfo" class="compare-result" :class="{ success: matchInfo.matched, fail: !matchInfo.matched }">
          <span v-if="matchInfo.matched">✔ 与 {{ matchInfo.name }} 完全一致</span>
          <span v-else>✖ 未匹配任何当前计算结果</span>
        </div>
      </div>

      <!-- 哈希结果展示列表 -->
      <div v-if="activeTab === 'text' ? textState.result : fileState.result" class="hash-results-list">
        <div
          v-for="algo in [
            { key: 'md5', name: 'MD5', bits: '128-bit' },
            { key: 'sha1', name: 'SHA-1', bits: '160-bit' },
            { key: 'sha256', name: 'SHA-256', bits: '256-bit' },
            { key: 'sha512', name: 'SHA-512', bits: '512-bit' },
            { key: 'crc32', name: 'CRC32', bits: '32-bit (IEEE)' },
            { key: 'sha224', name: 'SHA-224', bits: '224-bit' },
            { key: 'sha384', name: 'SHA-384', bits: '384-bit' },
          ]"
          :key="algo.key"
          class="hash-item-row"
          :class="{ matched: checkMatch((activeTab === 'text' ? textState.result : fileState.result)[algo.key]) }"
        >
          <div class="algo-col">
            <span class="algo-name">{{ algo.name }}</span>
            <span class="algo-bits">{{ algo.bits }}</span>
          </div>

          <div class="value-col">
            <span class="hash-mono">
              {{ formatHash((activeTab === 'text' ? textState.result : fileState.result)[algo.key]) }}
            </span>
          </div>

          <div class="action-col">
            <button
              class="ghost small"
              type="button"
              title="复制此哈希值"
              @click="copy(formatHash((activeTab === 'text' ? textState.result : fileState.result)[algo.key]))"
            >
              <IconBase :name="copied ? 'check' : 'copy'" :size="13" />
              <span>{{ copied ? '已复制' : '复制' }}</span>
            </button>
          </div>
        </div>
      </div>

      <div v-else class="empty-placeholder">
        <p v-if="activeTab === 'file' && !fileState.loading">请选择本地文件并点击“计算哈希”</p>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* 顶栏 Tab 与公共控制 */
.tab-nav {
  display: flex;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
}

.tab-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 14px;
  font-size: 13px;
  font-weight: 500;
  border-radius: 4px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
}

.tab-btn:hover {
  color: var(--text);
}

.tab-btn.active {
  background: var(--accent);
  color: #ffffff;
  font-weight: 600;
}

.toolbar-right {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 12px;
}

.toggle-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--text);
  cursor: pointer;
  user-select: none;
}

.hash-calc-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
  width: 100%;
}

/* 卡片容器 */
.card-box {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 14px 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12.5px;
  color: var(--text-dim);
}

.head-title {
  font-weight: 600;
  color: var(--text);
}

.char-count,
.file-size-badge {
  font-size: 12px;
  color: var(--text-dim);
  font-family: var(--font-mono, monospace);
}

/* 统一输入框与文本域 */
.styled-textarea {
  width: 100%;
  background: var(--bg-input, var(--bg-panel));
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 10px 12px;
  font-size: 13.5px;
  line-height: 1.5;
  color: var(--text);
  font-family: var(--font-mono, monospace);
  outline: none;
  resize: vertical;
  transition: border-color 0.15s ease;
}

.styled-textarea:focus {
  border-color: var(--accent);
}

.styled-input {
  background: var(--bg-input, var(--bg-panel));
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 6px 12px;
  font-size: 13px;
  color: var(--text);
  outline: none;
  transition: border-color 0.15s ease;
}

.styled-input:focus {
  border-color: var(--accent);
}

.styled-select {
  background: var(--bg-input, var(--bg-panel));
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 6px 10px;
  font-size: 12.5px;
  color: var(--text);
  outline: none;
}

.styled-select:focus {
  border-color: var(--accent);
}

.salt-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12.5px;
}

.salt-label {
  color: var(--text-dim);
  flex-shrink: 0;
}

.salt-input {
  flex: 1;
}

.file-pick-bar {
  display: flex;
  gap: 10px;
  align-items: center;
}

.file-path-input {
  flex: 1;
  font-family: var(--font-mono, monospace);
}

.primary-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 18px;
  background: var(--accent);
  color: #ffffff;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: opacity 0.15s ease;
}

.primary-btn:hover:not(:disabled) {
  opacity: 0.9;
}

.primary-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.spinner-small {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.4);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.error-banner {
  padding: 8px 12px;
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: var(--danger, #f87171);
  border-radius: 6px;
  font-size: 12.5px;
}

/* 比对栏 */
.compare-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 16px;
}

.compare-input-wrap {
  position: relative;
  flex: 1;
  display: flex;
  align-items: center;
}

.compare-icon {
  position: absolute;
  left: 10px;
  color: var(--text-dim);
  pointer-events: none;
}

.compare-input {
  width: 100%;
  padding-left: 32px;
  padding-right: 28px;
  font-family: var(--font-mono, monospace);
}

.clear-icon-btn {
  position: absolute;
  right: 8px;
  background: transparent;
  border: none;
  color: var(--text-dim);
  cursor: pointer;
  font-size: 11px;
}

.compare-result {
  font-size: 12.5px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 4px;
  flex-shrink: 0;
}

.compare-result.success {
  background: rgba(34, 197, 94, 0.15);
  color: #16a34a;
  border: 1px solid rgba(34, 197, 94, 0.3);
}

.compare-result.fail {
  background: rgba(239, 68, 68, 0.12);
  color: #dc2626;
  border: 1px solid rgba(239, 68, 68, 0.25);
}

/* 结果行列表 */
.hash-results-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.hash-item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 16px;
  transition: all 0.15s ease;
}

.hash-item-row:hover {
  background: var(--bg-elevated);
  border-color: var(--accent);
}

.hash-item-row.matched {
  border-color: #16a34a;
  background: rgba(34, 197, 94, 0.08);
}

.algo-col {
  width: 90px;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.algo-name {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--text);
}

.algo-bits {
  font-size: 11px;
  color: var(--text-dim);
}

.value-col {
  flex: 1;
  min-width: 0;
  overflow: hidden;
}

.hash-mono {
  display: block;
  font-family: var(--font-mono, monospace);
  font-size: 13px;
  color: var(--hex-color, var(--text));
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  user-select: all;
}

.action-col {
  flex-shrink: 0;
}

.empty-placeholder {
  text-align: center;
  padding: 40px 20px;
  color: var(--text-dim);
  font-size: 13.5px;
}

/* 浅色模式适配 */
:global(html[data-theme="light"]) .card-box,
:global(html[data-theme="light"]) .compare-bar,
:global(html[data-theme="light"]) .hash-item-row {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.12);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.03);
}

:global(html[data-theme="light"]) .card-head {
  background: #f8fafc;
  border-bottom-color: rgba(15, 23, 42, 0.12);
}

:global(html[data-theme="light"]) .styled-textarea,
:global(html[data-theme="light"]) .styled-input,
:global(html[data-theme="light"]) .styled-select {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.16);
  color: #090d16;
}

:global(html[data-theme="light"]) .styled-textarea:focus,
:global(html[data-theme="light"]) .styled-input:focus {
  border-color: #1d4ed8;
}

:global(html[data-theme="light"]) .hash-mono {
  color: #0369a1;
  font-weight: 600;
}

:global(html[data-theme="light"]) .hash-item-row:hover {
  background: #f8fafc;
}

:global(html[data-theme="light"]) .hash-item-row.matched {
  background: #f0fdf4;
  border-color: #16a34a;
}

:global(html[data-theme="light"]) .compare-result.success {
  background: #dcfce7;
  color: #15803d;
  border-color: #86efac;
}

:global(html[data-theme="light"]) .compare-result.fail {
  background: #fee2e2;
  color: #991b1b;
  border-color: #fca5a5;
}
</style>
