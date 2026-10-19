<!-- JsonInputPane.vue: 左侧原始 JSON 代码与文本输入面板组件，支持实时语法错误侦测与 Tab 缩进支持 -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  modelValue: {
    type: String,
    default: '',
  },
  isValid: {
    type: Boolean,
    default: false,
  },
  parseError: {
    type: String,
    default: '',
  },
  stats: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['update:modelValue', 'format', 'clear'])
const { showToast } = useToast()

const lineCount = computed(() => {
  if (!props.modelValue) return 1
  return props.modelValue.split('\n').length
})

// Tab 键支持：按 Tab 键自动输入 2 个空格而不是跳出焦点
function handleKeydown(e) {
  if (e.key === 'Tab') {
    e.preventDefault()
    const textarea = e.target
    const start = textarea.selectionStart
    const end = textarea.selectionEnd
    const val = props.modelValue
    const updated = val.substring(0, start) + '  ' + val.substring(end)
    emit('update:modelValue', updated)
    setTimeout(() => {
      textarea.selectionStart = textarea.selectionEnd = start + 2
    }, 0)
  } else if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    emit('format')
  }
}

function copyInput() {
  if (!props.modelValue) return
  navigator.clipboard.writeText(props.modelValue)
  showToast('已复制左侧输入文本', 'success', 1500)
}
</script>

<template>
  <div class="json-pane json-input-pane">
    <!-- 面板标题与状态栏 -->
    <div class="pane-header">
      <div class="pane-title-wrap">
        <IconBase name="file-text" :size="14" class="pane-icon" />
        <span class="pane-title">JSON 原始文本 / 代码输入</span>
        <span class="pane-meta-chip font-mono">{{ lineCount }} 行 | {{ stats.bytes }} 字节</span>
      </div>

      <div class="pane-actions">
        <button
          class="pane-action-btn"
          type="button"
          title="复制当前输入内容"
          :disabled="!modelValue"
          @click="copyInput"
        >
          <IconBase name="copy" :size="12" />
          <span>复制</span>
        </button>
        <button
          class="pane-action-btn"
          type="button"
          title="清空输入框"
          :disabled="!modelValue"
          @click="$emit('clear')"
        >
          <IconBase name="trash" :size="12" />
          <span>清空</span>
        </button>
      </div>
    </div>

    <!-- 文本编辑输入区 -->
    <div class="pane-body">
      <textarea
        :value="modelValue"
        class="json-code-textarea font-mono"
        placeholder="在此粘贴或输入待处理的 JSON 文本...&#10;支持快捷键：Tab 自动插入空格缩进，Ctrl/Cmd + Enter 快速格式化"
        spellcheck="false"
        @input="$emit('update:modelValue', $event.target.value)"
        @keydown="handleKeydown"
      ></textarea>

      <!-- 实时错误悬浮提示条 -->
      <div v-if="parseError && modelValue.trim()" class="input-error-bar">
        <IconBase name="alert" :size="14" class="error-icon" />
        <div class="error-text font-mono">
          <span class="error-label">语法解析异常:</span>
          <span>{{ parseError }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.json-pane {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  background: var(--bg-primary, #ffffff);
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 8px;
  overflow: hidden;
}

.pane-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 14px;
  background: var(--bg-secondary, #f8fafc);
  border-bottom: 1px solid var(--border-color, #e2e8f0);
  flex-shrink: 0;
}

.pane-title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pane-icon {
  color: #3b82f6;
}

.pane-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary, #0f172a);
}

.pane-meta-chip {
  font-size: 11px;
  color: var(--text-dim, #64748b);
  background: var(--bg-hover, rgba(0, 0, 0, 0.04));
  padding: 2px 6px;
  border-radius: 3px;
}

.pane-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.pane-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  background: transparent;
  border: 1px solid var(--border-color, rgba(0, 0, 0, 0.08));
  border-radius: 4px;
  padding: 3px 8px;
  font-size: 11.5px;
  color: var(--text-secondary, #475569);
  cursor: pointer;
  transition: all 0.15s ease;
}

.pane-action-btn:hover:not(:disabled) {
  background: var(--bg-hover, #f1f5f9);
  color: var(--text-primary, #0f172a);
  border-color: #cbd5e1;
}

.pane-action-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.pane-body {
  position: relative;
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.json-code-textarea {
  flex: 1;
  width: 100%;
  height: 100%;
  resize: none;
  border: none;
  outline: none;
  padding: 12px 14px;
  font-size: 13px;
  line-height: 1.6;
  background: transparent;
  color: var(--text-primary, #0f172a);
  box-sizing: border-box;
}

.json-code-textarea::placeholder {
  color: var(--text-dim, #94a3b8);
  font-size: 12.5px;
  line-height: 1.6;
}

.input-error-bar {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(239, 68, 68, 0.95);
  color: #ffffff;
  padding: 8px 14px;
  font-size: 12px;
  backdrop-filter: blur(4px);
  box-shadow: 0 -2px 8px rgba(0, 0, 0, 0.08);
}

.error-icon {
  flex-shrink: 0;
  color: #fee2e2;
}

.error-text {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.error-label {
  font-weight: 600;
  margin-right: 6px;
  color: #fef08a;
}

/* 暗黑模式自适应 */
:global(html[data-theme="dark"] .json-input-pane) {
  background: #0f172a;
  border-color: rgba(255, 255, 255, 0.08);
}

:global(html[data-theme="dark"] .json-input-pane .pane-header) {
  background: #1e293b;
  border-bottom-color: rgba(255, 255, 255, 0.08);
}

:global(html[data-theme="dark"] .json-input-pane .pane-title) {
  color: #f1f5f9;
}

:global(html[data-theme="dark"] .json-input-pane .pane-meta-chip) {
  background: rgba(255, 255, 255, 0.06);
  color: #94a3b8;
}

:global(html[data-theme="dark"] .json-input-pane .pane-action-btn) {
  border-color: rgba(255, 255, 255, 0.12);
  color: #cbd5e1;
}

:global(html[data-theme="dark"] .json-input-pane .pane-action-btn:hover:not(:disabled)) {
  background: rgba(255, 255, 255, 0.08);
  color: #ffffff;
}

:global(html[data-theme="dark"] .json-input-pane .json-code-textarea) {
  color: #f1f5f9;
}

:global(html[data-theme="dark"] .json-input-pane .json-code-textarea::placeholder) {
  color: #64748b;
}

:global(html[data-theme="dark"] .input-error-bar) {
  background: rgba(185, 28, 28, 0.95);
}
</style>
