<script setup>
import { onMounted, reactive, ref } from 'vue'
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

const { state: runner, run } = useToolRunner('uuid-gen')
const { copied, copy } = useClipboard()

const options = reactive({
  version: 'v4', // 'v4' | 'v7' | 'v1'
  count: 5,
  hyphens: true,
  uppercase: false,
  braces: false,
})

const viewMode = ref('list') // 'list' | 'text'
const generatedList = ref([])
const generatedText = ref('')
const copyToast = ref('')

function showToast(tip = '已复制') {
  copyToast.value = tip
  setTimeout(() => {
    copyToast.value = ''
  }, 1800)
}

async function handleCopy(text, tip = '已复制') {
  if (!text) return
  const ok = await copy(text)
  if (ok) showToast(tip)
}

async function generate() {
  const res = await run({
    action: 'generate',
    version: options.version,
    count: Number(options.count) || 5,
    hyphens: options.hyphens,
    uppercase: options.uppercase,
    braces: options.braces,
  }, '生成 UUID')

  if (res) {
    generatedList.value = res.list || []
    generatedText.value = res.text || ''
  }
}

function setCount(val) {
  options.count = val
  generate()
}

onMounted(() => {
  generate()
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.status"
    :status-level="runner.statusLevel"
    :elapsed="runner.elapsed"
    :output-text="generatedText"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <template #toolbar>
      <div class="tab-nav">
        <button
          type="button"
          class="tab-btn"
          :class="{ active: options.version === 'v4' }"
          @click="options.version = 'v4'; generate()"
        >
          <span>UUID v4 (随机)</span>
        </button>
        <button
          type="button"
          class="tab-btn"
          :class="{ active: options.version === 'v7' }"
          @click="options.version = 'v7'; generate()"
        >
          <span>UUID v7 (时间序)</span>
        </button>
        <button
          type="button"
          class="tab-btn"
          :class="{ active: options.version === 'v1' }"
          @click="options.version = 'v1'; generate()"
        >
          <span>UUID v1 (节点)</span>
        </button>
      </div>

      <div class="toolbar-right">
        <button
          class="ghost small"
          type="button"
          :disabled="!generatedText"
          @click="handleCopy(generatedText, '已复制全部 UUID')"
        >
          <IconBase :name="copied ? 'check' : 'copy'" :size="13" />
          <span>{{ copied ? '已全部复制' : '复制全部' }}</span>
        </button>
        <button class="primary-btn small" type="button" @click="generate">
          <IconBase name="sparkle" :size="13" />
          <span>重新生成</span>
        </button>
      </div>
    </template>

    <div class="uuid-tool-layout">
      <!-- 复制 Toast 提示框 -->
      <transition name="toast-fade">
        <div v-if="copyToast" class="copy-toast-tip">
          ✓ {{ copyToast }}
        </div>
      </transition>

      <!-- 参数配置卡片 -->
      <div class="card-box">
        <div class="card-head">
          <div class="card-title">
            <span class="card-icon">⚙️</span>
            <span>格式定制与数量控制</span>
          </div>
          <div class="quick-counts">
            <span class="quick-label">常用数量:</span>
            <button
              v-for="c in [1, 5, 10, 20, 50, 100]"
              :key="c"
              type="button"
              class="count-badge-btn"
              :class="{ active: options.count === c }"
              @click="setCount(c)"
            >
              {{ c }}
            </button>
          </div>
        </div>

        <div class="card-body">
          <div class="config-grid">
            <div class="config-col">
              <label class="config-label">格式开关</label>
              <div class="checkbox-group">
                <label class="check-item">
                  <input type="checkbox" v-model="options.hyphens" @change="generate" />
                  <span>保留连字符 (Hyphen <code>-</code>)</span>
                </label>
                <label class="check-item">
                  <input type="checkbox" v-model="options.uppercase" @change="generate" />
                  <span>大写字母 (HEX Uppercase)</span>
                </label>
                <label class="check-item">
                  <input type="checkbox" v-model="options.braces" @change="generate" />
                  <span>包裹花括号 (<code>{...}</code>)</span>
                </label>
              </div>
            </div>

            <div class="config-col count-col">
              <label class="config-label">自定义生成数量</label>
              <div class="custom-count-wrap">
                <input
                  v-model.number="options.count"
                  type="number"
                  min="1"
                  max="1000"
                  class="styled-input count-input"
                  title="生成数量 (1~1000)"
                  @keyup.enter="generate"
                />
                <span class="unit-text">条</span>
                <button class="primary-btn inline-btn" type="button" @click="generate">
                  生成
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 结果展示卡片 -->
      <div class="card-box">
        <div class="card-head">
          <div class="card-title">
            <span class="card-icon">📋</span>
            <span>生成结果</span>
            <span class="tag-badge">共 {{ generatedList.length }} 条</span>
          </div>

          <div class="head-actions">
            <div class="view-switch">
              <button
                type="button"
                class="switch-btn"
                :class="{ active: viewMode === 'list' }"
                title="条目卡片列表"
                @click="viewMode = 'list'"
              >
                条目列表
              </button>
              <button
                type="button"
                class="switch-btn"
                :class="{ active: viewMode === 'text' }"
                title="纯文本多行"
                @click="viewMode = 'text'"
              >
                纯文本
              </button>
            </div>
          </div>
        </div>

        <div class="card-body">
          <!-- 1. 列表模式 -->
          <div v-if="viewMode === 'list'" class="uuid-list-viewport custom-scroll">
            <div
              v-for="(item, idx) in generatedList"
              :key="idx"
              class="uuid-item-row"
            >
              <span class="item-index">{{ String(idx + 1).padStart(2, '0') }}</span>
              <span class="item-value font-mono">{{ item }}</span>
              <button
                class="copy-btn"
                type="button"
                title="复制单条 UUID"
                @click="handleCopy(item, '已复制此条 UUID')"
              >
                复制
              </button>
            </div>
          </div>

          <!-- 2. 纯文本多行模式 -->
          <div v-else class="uuid-text-viewport">
            <textarea
              :value="generatedText"
              readonly
              class="styled-textarea font-mono"
              rows="12"
              spellcheck="false"
              @click="$event.target.select()"
            ></textarea>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* 顶栏 Tab 导航：保持全工具一致 */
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

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-left: auto;
}

.primary-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 16px;
  background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
  color: #ffffff;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
  box-shadow: 0 2px 6px rgba(24, 144, 255, 0.25);
}

.primary-btn:hover {
  background: linear-gradient(135deg, #40a9ff 0%, #1890ff 100%);
}

.primary-btn.small {
  padding: 4px 12px;
  font-size: 12px;
}

.primary-btn.inline-btn {
  padding: 4px 14px;
  font-size: 12.5px;
  height: 32px;
}

/* 主体卡片容器 */
.uuid-tool-layout {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin-top: 10px;
  position: relative;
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

.tag-badge {
  background: var(--code-bg);
  border: 1px solid var(--border);
  color: var(--text-dim);
  padding: 1px 8px;
  border-radius: 10px;
  font-size: 11.5px;
  font-weight: 500;
}

.card-body {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.config-grid {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 20px;
  align-items: center;
}

.config-col {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.config-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-dim);
}

.checkbox-group {
  display: flex;
  gap: 18px;
  flex-wrap: wrap;
}

.check-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
  user-select: none;
}

.check-item code {
  font-size: 11.5px;
  padding: 1px 4px;
  background: var(--code-bg);
  border: 1px solid var(--border);
  border-radius: 3px;
}

.quick-counts {
  display: flex;
  align-items: center;
  gap: 6px;
}

.quick-label {
  font-size: 12px;
  color: var(--text-dim);
  margin-right: 2px;
}

.count-badge-btn {
  padding: 2px 8px;
  font-size: 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
}

.count-badge-btn:hover {
  color: var(--text);
  border-color: var(--accent);
}

.count-badge-btn.active {
  background: #1890ff;
  border-color: #1890ff;
  color: #ffffff;
  font-weight: 600;
}

.custom-count-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
}

.styled-input {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 6px 10px;
  font-size: 13px;
  color: var(--text);
  outline: none;
  box-sizing: border-box;
}

.styled-input:focus {
  border-color: var(--accent);
}

.count-input {
  width: 72px;
  height: 32px;
  text-align: center;
}

.unit-text {
  font-size: 12.5px;
  color: var(--text-dim);
}

.head-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.view-switch {
  display: flex;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
}

.switch-btn {
  padding: 3px 10px;
  font-size: 12px;
  background: transparent;
  border: none;
  border-radius: 4px;
  color: var(--text-dim);
  cursor: pointer;
}

.switch-btn.active {
  background: #1890ff;
  color: #ffffff;
  font-weight: 600;
}

.uuid-list-viewport {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 480px;
  overflow-y: auto;
}

.uuid-item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px 14px;
  transition: all 0.15s ease;
}

.uuid-item-row:hover {
  background: var(--bg-elevated);
  border-color: var(--accent);
}

.item-index {
  font-size: 12px;
  color: var(--text-dim);
  width: 24px;
  font-family: var(--font-mono, monospace);
  flex-shrink: 0;
}

.item-value {
  flex: 1;
  font-size: 13.5px;
  color: var(--hex-color, var(--text));
  user-select: all;
}

.copy-btn {
  background: transparent;
  border: 1px solid var(--border);
  color: var(--accent);
  padding: 3px 10px;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.15s ease;
  flex-shrink: 0;
}

.copy-btn:hover {
  background: var(--btn-active-bg, rgba(24, 144, 255, 0.1));
  border-color: var(--accent);
}

.styled-textarea {
  width: 100%;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 10px 12px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--text);
  outline: none;
  resize: vertical;
  box-sizing: border-box;
}

.styled-textarea:focus {
  border-color: var(--accent);
}

.font-mono {
  font-family: Consolas, Monaco, monospace;
}

.copy-toast-tip {
  position: absolute;
  top: -6px;
  right: 12px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.4);
  z-index: 2500;
}

.toast-fade-enter-active, .toast-fade-leave-active {
  transition: all 0.3s ease;
}
.toast-fade-enter-from, .toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-12px);
}

/* 浅色模式专属微调 */
:global(html[data-theme="light"]) .card-box {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.12);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.03);
}

:global(html[data-theme="light"]) .card-head {
  background: #f8fafc;
  border-bottom-color: rgba(15, 23, 42, 0.12);
}

:global(html[data-theme="light"]) .uuid-item-row {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.1);
}

:global(html[data-theme="light"]) .uuid-item-row:hover {
  background: #f8fafc;
  border-color: #1d4ed8;
}

:global(html[data-theme="light"]) .item-value {
  color: #0369a1;
  font-weight: 600;
}

:global(html[data-theme="light"]) .count-badge-btn {
  background: #f1f5f9;
  border-color: rgba(15, 23, 42, 0.12);
  color: #334155;
}

:global(html[data-theme="light"]) .count-badge-btn.active {
  background: #1d4ed8;
  border-color: #1d4ed8;
  color: #ffffff;
}

:global(html[data-theme="light"]) .styled-input,
:global(html[data-theme="light"]) .styled-textarea {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.16);
  color: #090d16;
}

:global(html[data-theme="light"]) .view-switch {
  background: #f1f5f9;
  border-color: rgba(15, 23, 42, 0.12);
}

:global(html[data-theme="light"]) .switch-btn.active {
  background: #1d4ed8;
  color: #ffffff;
}
</style>
