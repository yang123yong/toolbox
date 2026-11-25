<!-- JsonEditorCanvas.vue: JSON 格式化工具单框画布组件，支持代码文本编辑与树状交互视图同屏无缝切换 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import JsonTreeNode from './JsonTreeNode.vue'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  modelValue: {
    type: String,
    default: '',
  },
  viewMode: {
    type: String,
    default: 'code',
  },
  indent: {
    type: Number,
    default: 2,
  },
  parsedData: {
    type: [Object, Array, String, Number, Boolean, null],
    default: null,
  },
  isValid: {
    type: Boolean,
    default: false,
  },
  parseError: {
    type: String,
    default: '',
  },
  hasLargeInteger: {
    type: Boolean,
    default: false,
  },
  collapsedPaths: {
    type: Object,
    default: () => new Set(),
  },
  searchQuery: {
    type: String,
    default: '',
  },
  activeMatchPath: {
    type: String,
    default: '',
  },
  hasInput: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'update:modelValue',
  'update:viewMode',
  'toggle-path',
  'copy',
  'sample',
  'format',
  'repair',
])

const { showToast } = useToast()

// Tab 键与快捷键支持（使用原生 insertText 保留浏览器 Ctrl+Z 撤销历史）
function handleKeydown(e) {
  if (e.key === 'Tab') {
    e.preventDefault()
    const textarea = e.target
    const spaces = ' '.repeat(Math.max(1, Number(props.indent) || 2))
    const inserted = typeof document !== 'undefined' && document.execCommand
      ? document.execCommand('insertText', false, spaces)
      : false
    if (!inserted) {
      const start = textarea.selectionStart
      const end = textarea.selectionEnd
      if (typeof textarea.setRangeText === 'function') {
        textarea.setRangeText(spaces, start, end, 'end')
      } else {
        textarea.value = textarea.value.substring(0, start) + spaces + textarea.value.substring(end)
        textarea.selectionStart = textarea.selectionEnd = start + spaces.length
      }
      emit('update:modelValue', textarea.value)
    }
  } else if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    emit('format')
  }
}
</script>

<template>
  <div class="json-editor-canvas">
    <!-- ================= 模式 1: 代码/文本编辑模式 ================= -->
    <div v-if="viewMode === 'code'" class="canvas-code-wrapper">
      <textarea
        :value="modelValue"
        class="canvas-textarea font-mono"
        placeholder="在此粘贴或输入待处理的 JSON 文本...&#10;支持快捷键：Tab 自动插入空格缩进，Ctrl/Cmd + Enter 快速格式化"
        spellcheck="false"
        @input="$emit('update:modelValue', $event.target.value)"
        @keydown="handleKeydown"
      ></textarea>

      <!-- 语法错误即时浮动警告条 -->
      <div v-if="parseError && modelValue.trim()" class="canvas-error-bar">
        <IconBase name="alert" :size="14" class="error-icon" />
        <div class="error-msg font-mono">
          <span class="error-title">JSON 语法错误:</span>
          <span>{{ parseError }}</span>
        </div>
        <button type="button" class="btn-bar-repair" @click="$emit('repair')">
          尝试宽松修复
        </button>
      </div>
    </div>

    <!-- ================= 模式 2: 树状交互结构视图 (仿 Redis 设计) ================= -->
    <div v-else class="canvas-tree-wrapper">
      <!-- 1. 未输入任何内容：空状态引导卡片 -->
      <div v-if="!hasInput" class="canvas-empty-state">
        <div class="empty-icon-circle">
          <IconBase name="braces" :size="38" />
        </div>
        <h3 class="empty-heading">等待输入 JSON 文本</h3>
        <p class="empty-subtext">
          直接输入或粘贴 JSON，即可在此呈现可交互折叠的键值树状图；亦可随时在上方切换为代码编辑模式。
        </p>
        <button class="empty-action-btn" type="button" @click="$emit('sample')">
          <IconBase name="sparkle" :size="13" />
          <span>填入体验示例数据</span>
        </button>
      </div>

      <!-- 2. JSON 语法解析失败：指引切换至代码视图修改或一键宽松修复 -->
      <div v-else-if="!isValid" class="canvas-error-state">
        <div class="error-circle-icon">
          <IconBase name="alert" :size="28" />
        </div>
        <h4 class="error-heading">当前内容存在语法错误，无法解析为树状图</h4>
        <div class="error-banner-box font-mono">
          {{ parseError || 'Unexpected token in JSON' }}
        </div>
        <div class="error-guide-actions">
          <button class="btn-switch-code" type="button" @click="$emit('update:viewMode', 'code')">
            <IconBase name="code" :size="13" />
            <span>切换至代码视图排查修改</span>
          </button>
          <button class="btn-repair-tree" type="button" @click="$emit('repair')">
            <span>尝试宽松修复</span>
          </button>
        </div>
      </div>

      <!-- 3. 有效 JSON：高质感可交互树形节点视图 -->
      <div v-else class="canvas-tree-scroll">
        <div v-if="hasLargeInteger" class="tree-precision-hint">
          提示：检测到超 53 位大整数，树状预览受 JS 数值精度限制可能四舍五入；代码编辑与 Go 格式化/压缩/Key 排序均为无损保真。
        </div>
        <div class="tree-content-root">
          <JsonTreeNode
            :value="parsedData"
            :collapsed-paths="collapsedPaths"
            path="$"
            :search-query="searchQuery"
            :active-match-path="activeMatchPath"
            @toggle-path="$emit('toggle-path', $event)"
            @copy="(val, msg) => $emit('copy', val, msg)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.json-editor-canvas {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  background: var(--bg-primary, #ffffff);
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 8px;
  overflow: hidden;
  position: relative;
}

/* 代码模式 */
.canvas-code-wrapper {
  position: relative;
  flex: 1;
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}

.canvas-textarea {
  flex: 1;
  width: 100%;
  height: 100%;
  resize: none;
  border: none;
  outline: none;
  padding: 16px 18px;
  font-size: 13.5px;
  line-height: 1.65;
  background: transparent;
  color: var(--text-primary, #0f172a);
  box-sizing: border-box;
}

.canvas-textarea::placeholder {
  color: var(--text-dim, #94a3b8);
  font-size: 13px;
  line-height: 1.6;
}

.canvas-error-bar {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(239, 68, 68, 0.95);
  color: #ffffff;
  padding: 9px 16px;
  font-size: 12.5px;
  backdrop-filter: blur(4px);
  box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.1);
  z-index: 10;
}

.error-icon {
  flex-shrink: 0;
  color: #fee2e2;
}

.error-msg {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.error-title {
  font-weight: 600;
  margin-right: 6px;
  color: #fef08a;
}

/* 树状模式 */
.canvas-tree-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  background: var(--bg-primary, #ffffff);
}

.canvas-tree-scroll {
  flex: 1;
  overflow: auto;
  padding: 16px 20px;
  box-sizing: border-box;
}

.tree-content-root {
  min-width: fit-content;
}

/* 空状态卡片 */
.canvas-empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  margin: auto;
  padding: 48px 24px;
  text-align: center;
  max-width: 480px;
}

.empty-icon-circle {
  width: 72px;
  height: 72px;
  border-radius: 50%;
  background: rgba(59, 130, 246, 0.1);
  color: #3b82f6;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 18px;
}

.empty-heading {
  margin: 0 0 10px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary, #0f172a);
}

.empty-subtext {
  margin: 0 0 24px 0;
  font-size: 13px;
  color: var(--text-secondary, #64748b);
  line-height: 1.6;
}

.empty-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  background: #3b82f6;
  color: #ffffff;
  border: none;
  padding: 9px 20px;
  border-radius: 6px;
  font-size: 13.5px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s ease;
  box-shadow: 0 2px 6px rgba(59, 130, 246, 0.25);
}

.empty-action-btn:hover {
  background: #2563eb;
  transform: translateY(-1px);
  box-shadow: 0 4px 10px rgba(59, 130, 246, 0.35);
}

/* 语法错误状态引导 */
.canvas-error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  margin: auto;
  padding: 36px 24px;
  text-align: center;
  max-width: 560px;
}

.error-circle-icon {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: rgba(239, 68, 68, 0.12);
  color: #ef4444;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 16px;
}

.error-heading {
  margin: 0 0 12px 0;
  font-size: 15px;
  font-weight: 600;
  color: #dc2626;
}

.error-banner-box {
  background: rgba(239, 68, 68, 0.08);
  border: 1px solid rgba(239, 68, 68, 0.25);
  border-radius: 6px;
  padding: 10px 16px;
  font-size: 12.5px;
  color: #b91c1c;
  word-break: break-all;
  margin-bottom: 20px;
  width: 100%;
  box-sizing: border-box;
}

.btn-switch-code {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: #ef4444;
  color: #ffffff;
  border: none;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn-switch-code:hover {
  background: #dc2626;
}

.error-guide-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  justify-content: center;
}

.btn-bar-repair {
  flex-shrink: 0;
  padding: 3px 10px;
  border-radius: 4px;
  border: 1px solid rgba(255, 255, 255, 0.45);
  background: rgba(255, 255, 255, 0.16);
  color: #ffffff;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.btn-bar-repair:hover {
  background: rgba(255, 255, 255, 0.28);
}

.btn-repair-tree {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: transparent;
  color: #3b82f6;
  border: 1px solid #3b82f6;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn-repair-tree:hover {
  background: rgba(59, 130, 246, 0.1);
}

.tree-precision-hint {
  margin-bottom: 10px;
  padding: 6px 10px;
  border-radius: 5px;
  font-size: 12px;
  color: #b45309;
  background: rgba(245, 158, 11, 0.12);
  border: 1px solid rgba(245, 158, 11, 0.3);
}

:global(html[data-theme="dark"] .tree-precision-hint) {
  color: #fbbf24;
}

/* 暗黑模式自适应 */
:global(html[data-theme="dark"] .json-editor-canvas) {
  background: #0f172a;
  border-color: rgba(255, 255, 255, 0.08);
}

:global(html[data-theme="dark"] .canvas-tree-wrapper) {
  background: #0f172a;
}

:global(html[data-theme="dark"] .canvas-textarea) {
  color: #f1f5f9;
}

:global(html[data-theme="dark"] .canvas-textarea::placeholder) {
  color: #64748b;
}

:global(html[data-theme="dark"] .empty-heading) {
  color: #f1f5f9;
}

:global(html[data-theme="dark"] .empty-subtext) {
  color: #94a3b8;
}

:global(html[data-theme="dark"] .error-heading) {
  color: #f87171;
}

:global(html[data-theme="dark"] .error-banner-box) {
  background: rgba(239, 68, 68, 0.15);
  color: #fca5a5;
  border-color: rgba(239, 68, 68, 0.3);
}
</style>
