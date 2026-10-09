<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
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

const { state: runner, run, silentRun } = useToolRunner('text-diff')
const { copied, copy } = useClipboard()

const viewMode = ref('split') // 'split' | 'unified'
const showInput = ref(true) // 是否展开输入区

const state = reactive({
  original: '',
  modified: '',
  ignoreWhitespace: false,
  ignoreCase: false,
  result: null,
})

const sampleOriginal = `{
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

const sampleModified = `{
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
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.status"
    :status-level="runner.statusLevel"
    :elapsed="runner.elapsed"
    :output-text="diffSummaryText"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <template #toolbar>
      <div class="tab-nav">
        <button
          type="button"
          class="tab-btn"
          :class="{ active: viewMode === 'split' }"
          @click="viewMode = 'split'"
        >
          <span>分栏并排 (Split)</span>
        </button>
        <button
          type="button"
          class="tab-btn"
          :class="{ active: viewMode === 'unified' }"
          @click="viewMode = 'unified'"
        >
          <span>统一行内 (Unified)</span>
        </button>
      </div>

      <div class="filter-options">
        <label class="check-opt">
          <input type="checkbox" v-model="state.ignoreWhitespace" />
          <span>忽略首尾空白</span>
        </label>
        <label class="check-opt">
          <input type="checkbox" v-model="state.ignoreCase" />
          <span>忽略大小写</span>
        </label>
      </div>

      <div class="toolbar-right">
        <button class="ghost small" type="button" @click="showInput = !showInput">
          <IconBase :name="showInput ? 'chevron-down' : 'chevron'" :size="13" />
          <span>{{ showInput ? '折叠输入' : '展开输入' }}</span>
        </button>
        <button class="ghost small" type="button" @click="swapTexts" title="左右文本互换">
          <IconBase name="shuffle" :size="13" />
          <span>互换</span>
        </button>
        <button class="ghost small" type="button" @click="loadSample">
          <span>示例</span>
        </button>
        <button class="ghost small" type="button" @click="clearAll">
          <IconBase name="trash" :size="13" />
          <span>清空</span>
        </button>
      </div>
    </template>

    <div class="diff-tool-layout">
      <!-- 双栏文本输入区（可折叠） -->
      <div v-show="showInput" class="diff-inputs-grid">
        <div class="card-box input-card">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">📄</span>
              <span>原始文本 (Original)</span>
            </div>
            <span class="len-badge">{{ state.original.length }} 字符</span>
          </div>
          <div class="card-body">
            <textarea
              v-model="state.original"
              class="styled-textarea font-mono"
              placeholder="粘贴待比对的原始文本..."
              rows="6"
              spellcheck="false"
            ></textarea>
          </div>
        </div>

        <div class="card-box input-card">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">📝</span>
              <span>修改文本 (Modified)</span>
            </div>
            <span class="len-badge">{{ state.modified.length }} 字符</span>
          </div>
          <div class="card-body">
            <textarea
              v-model="state.modified"
              class="styled-textarea font-mono"
              placeholder="粘贴修改后的对比文本..."
              rows="6"
              spellcheck="false"
            ></textarea>
          </div>
        </div>
      </div>

      <!-- 统计指标与差异视窗卡片 -->
      <div class="card-box results-card">
        <div class="card-head">
          <div class="card-title">
            <span class="card-icon">📊</span>
            <span>差异对比视图</span>
          </div>

          <div v-if="state.result" class="stats-badges">
            <span class="stat-badge add">+ {{ state.result.stats.additions }} 行新增</span>
            <span class="stat-badge del">- {{ state.result.stats.deletions }} 行删除</span>
            <span class="stat-badge same">{{ state.result.stats.unchanged }} 行相同</span>
          </div>
          <div v-else class="stats-badges">
            <span class="text-dim">输入两段文本后自动实时计算差异</span>
          </div>
        </div>

        <div class="diff-body">
          <div v-if="state.result && (state.result.unified.length > 0 || state.result.sideBySide.length > 0)" class="diff-viewport custom-scroll">
            <!-- 1. 并排视图 (Side-by-Side) -->
            <div v-if="viewMode === 'split'" class="split-diff-table">
              <div class="split-diff-header">
                <div class="split-col-head left">原始文本 (Original)</div>
                <div class="split-col-head right">修改后文本 (Modified)</div>
              </div>

              <div
                v-for="(row, idx) in state.result.sideBySide"
                :key="idx"
                class="split-diff-row"
              >
                <!-- 左侧 -->
                <div class="split-half left" :class="row.leftType">
                  <span class="line-num">{{ row.leftNum || '' }}</span>
                  <span class="line-sign">{{ row.leftType === 'delete' ? '-' : ' ' }}</span>
                  <span class="line-code font-mono">{{ row.leftText }}</span>
                </div>
                <!-- 右侧 -->
                <div class="split-half right" :class="row.rightType">
                  <span class="line-num">{{ row.rightNum || '' }}</span>
                  <span class="line-sign">{{ row.rightType === 'insert' ? '+' : ' ' }}</span>
                  <span class="line-code font-mono">{{ row.rightText }}</span>
                </div>
              </div>
            </div>

            <!-- 2. 行内视图 (Unified) -->
            <div v-else class="unified-diff-table">
              <div
                v-for="(line, idx) in state.result.unified"
                :key="idx"
                class="unified-diff-row"
                :class="line.type"
              >
                <span class="line-num old">{{ line.oldLine || '' }}</span>
                <span class="line-num new">{{ line.newLine || '' }}</span>
                <span class="line-sign">{{ line.type === 'insert' ? '+' : (line.type === 'delete' ? '-' : ' ') }}</span>
                <span class="line-code font-mono">{{ line.text }}</span>
              </div>
            </div>
          </div>

          <div v-else class="empty-diff">
            <p>暂无差异对比内容，请在上方输入或点击“示例”按钮快速体验。</p>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* 顶栏 Tab 导航：与项目保持一致 */
.tab-nav {
  display: flex;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
}

.tab-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: transparent;
  border: none;
  color: var(--text-dim);
  padding: 5px 14px;
  font-size: 13px;
  cursor: pointer;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.tab-btn:hover {
  color: var(--text);
}

.tab-btn.active {
  background: #1890ff;
  color: #ffffff;
  font-weight: 600;
}

.filter-options {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-left: 12px;
}

.check-opt {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--text-dim);
  cursor: pointer;
  user-select: none;
}

.check-opt:hover {
  color: var(--text);
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}

/* 主体卡片容器 */
.diff-tool-layout {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin-top: 10px;
}

.diff-inputs-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.card-box {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.card-head {
  padding: 10px 16px;
  background: var(--bg-header);
  border-bottom: 1px solid var(--border);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text);
}

.card-icon {
  font-size: 15px;
}

.len-badge {
  font-size: 11.5px;
  color: var(--text-dim);
  font-family: var(--font-mono, monospace);
  background: var(--code-bg);
  padding: 1px 8px;
  border-radius: 10px;
  border: 1px solid var(--border);
}

.card-body {
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
}

.styled-textarea {
  width: 100%;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px 12px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--text);
  outline: none;
  resize: vertical;
  box-sizing: border-box;
}

.styled-textarea:focus {
  border-color: var(--accent);
}

.stats-badges {
  display: flex;
  align-items: center;
  gap: 8px;
}

.stat-badge {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 4px;
}

.stat-badge.add {
  background: rgba(34, 197, 94, 0.15);
  color: #22c55e;
  border: 1px solid rgba(34, 197, 94, 0.3);
}

.stat-badge.del {
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
  border: 1px solid rgba(239, 68, 68, 0.3);
}

.stat-badge.same {
  background: var(--code-bg);
  color: var(--text-dim);
  border: 1px solid var(--border);
}

.diff-body {
  display: flex;
  flex-direction: column;
}

.diff-viewport {
  max-height: 520px;
  overflow-y: auto;
  overflow-x: auto;
  background: var(--bg-panel);
}

/* 并排视图样式 */
.split-diff-table {
  display: flex;
  flex-direction: column;
  font-size: 12.5px;
  line-height: 1.5;
}

.split-diff-header {
  display: flex;
  background: var(--bg-header);
  border-bottom: 1px solid var(--border);
  font-weight: 600;
  font-size: 12px;
  color: var(--text-dim);
}

.split-col-head {
  flex: 1;
  padding: 6px 14px;
}

.split-col-head.left {
  border-right: 1px solid var(--border);
}

.split-diff-row {
  display: flex;
  border-bottom: 1px solid var(--border);
}

.split-half {
  flex: 1;
  display: flex;
  align-items: flex-start;
  min-width: 0;
  white-space: pre-wrap;
  word-break: break-all;
}

.split-half.left {
  border-right: 1px solid var(--border);
}

.line-num {
  width: 44px;
  padding: 2px 8px;
  text-align: right;
  color: var(--text-dim);
  user-select: none;
  flex-shrink: 0;
  background: var(--bg-header);
  border-right: 1px solid var(--border);
  font-size: 11.5px;
  font-family: var(--font-mono, monospace);
}

.line-sign {
  width: 20px;
  text-align: center;
  user-select: none;
  font-weight: bold;
  flex-shrink: 0;
}

.line-code {
  flex: 1;
  padding: 2px 8px;
  user-select: text;
}

/* 差异高亮颜色 - 深色模式 */
.split-half.delete,
.unified-diff-row.delete {
  background: rgba(239, 68, 68, 0.15);
  color: #fca5a5;
}

.split-half.delete .line-sign,
.unified-diff-row.delete .line-sign {
  color: #ef4444;
}

.split-half.insert,
.unified-diff-row.insert {
  background: rgba(34, 197, 94, 0.15);
  color: #86efac;
}

.split-half.insert .line-sign,
.unified-diff-row.insert .line-sign {
  color: #22c55e;
}

.split-half.empty {
  background: rgba(0, 0, 0, 0.08);
}

/* 统一视图样式 */
.unified-diff-table {
  display: flex;
  flex-direction: column;
  font-size: 12.5px;
  line-height: 1.5;
}

.unified-diff-row {
  display: flex;
  align-items: flex-start;
  border-bottom: 1px solid var(--border);
}

.unified-diff-row .line-num {
  width: 44px;
}

.unified-diff-row .line-num.old {
  border-right: none;
}

.unified-diff-row .line-num.new {
  border-right: 1px solid var(--border);
}

.empty-diff {
  padding: 40px 20px;
  text-align: center;
  color: var(--text-dim);
  font-size: 13.5px;
}

.font-mono {
  font-family: Consolas, Monaco, monospace;
}

/* 浅色模式适配 - 保证高清晰度与对比度 */
:global(html[data-theme="light"]) .card-box {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.12);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.03);
}

:global(html[data-theme="light"]) .card-head,
:global(html[data-theme="light"]) .split-diff-header,
:global(html[data-theme="light"]) .line-num {
  background: #f8fafc;
  border-color: rgba(15, 23, 42, 0.12);
}

:global(html[data-theme="light"]) .diff-viewport {
  background: #ffffff;
}

:global(html[data-theme="light"]) .split-diff-row,
:global(html[data-theme="light"]) .unified-diff-row {
  border-bottom-color: rgba(15, 23, 42, 0.06);
}

:global(html[data-theme="light"]) .styled-textarea {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.16);
  color: #090d16;
}

:global(html[data-theme="light"]) .stat-badge.add {
  background: #dcfce7;
  color: #15803d;
  border-color: #86efac;
}

:global(html[data-theme="light"]) .stat-badge.del {
  background: #fee2e2;
  color: #991b1b;
  border-color: #fca5a5;
}

:global(html[data-theme="light"]) .split-half.delete,
:global(html[data-theme="light"]) .unified-diff-row.delete {
  background: #fee2e2;
  color: #991b1b;
}

:global(html[data-theme="light"]) .split-half.delete .line-sign,
:global(html[data-theme="light"]) .unified-diff-row.delete .line-sign {
  color: #dc2626;
}

:global(html[data-theme="light"]) .split-half.insert,
:global(html[data-theme="light"]) .unified-diff-row.insert {
  background: #dcfce7;
  color: #166534;
}

:global(html[data-theme="light"]) .split-half.insert .line-sign,
:global(html[data-theme="light"]) .unified-diff-row.insert .line-sign {
  color: #16a34a;
}

:global(html[data-theme="light"]) .split-half.empty {
  background: #f1f5f9;
}
</style>
