<!-- JsonTreeNode.vue: 仿 Redis 交互式 JSON 树状节点递归组件，支持层级折叠展开、类型徽标与路径复制 -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { joinJsonPath } from '../utils/jsonHelpers.js'

const props = defineProps({
  nodeKey: {
    type: [String, Number],
    default: '',
  },
  value: {
    type: [Object, Array, String, Number, Boolean, null],
    default: null,
  },
  depth: {
    type: Number,
    default: 0,
  },
  isLast: {
    type: Boolean,
    default: true,
  },
  collapsedPaths: {
    type: Object, // Set<string>
    default: () => new Set(),
  },
  path: {
    type: String,
    default: '$',
  },
  searchQuery: {
    type: String,
    default: '',
  },
  activeMatchPath: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['toggle-path', 'copy'])

const isObject = computed(() => props.value !== null && typeof props.value === 'object' && !Array.isArray(props.value))
const isArray = computed(() => Array.isArray(props.value))
const isCollapsible = computed(() => isObject.value || isArray.value)

const isCollapsed = computed(() => {
  return props.collapsedPaths.has(props.path)
})

const entries = computed(() => {
  if (isObject.value) {
    return Object.entries(props.value || {})
  }
  if (isArray.value) {
    return (props.value || []).map((val, idx) => [idx, val])
  }
  return []
})

const itemSummary = computed(() => {
  if (isObject.value) {
    const len = Object.keys(props.value || {}).length
    return `{ ${len} keys }`
  }
  if (isArray.value) {
    const len = (props.value || []).length
    return `[ ${len} items ]`
  }
  return ''
})

// 搜索匹配判定（高亮行）
const isMatchSearch = computed(() => {
  const query = props.searchQuery.trim().toLowerCase()
  if (!query) return false
  const keyStr = String(props.nodeKey).toLowerCase()
  if (keyStr.includes(query)) return true
  if (!isCollapsible.value) {
    const valStr = String(props.value).toLowerCase()
    return valStr.includes(query)
  }
  return false
})

// 当前聚焦的高亮匹配节点
const isActiveMatch = computed(() => {
  return Boolean(props.path && props.path === props.activeMatchPath)
})

function toggleCollapse() {
  if (!isCollapsible.value) return
  emit('toggle-path', props.path)
}

function getValueType(val) {
  if (val === null) return 'null'
  if (Array.isArray(val)) return 'array'
  return typeof val
}

function copyValue() {
  const text = typeof props.value === 'object' ? JSON.stringify(props.value, null, 2) : String(props.value)
  emit('copy', text, '已复制值到剪贴板')
}

function copyPath() {
  emit('copy', props.path, `已复制路径「${props.path}」`)
}
</script>

<template>
  <div class="json-tree-node font-mono">
    <!-- 当前节点行 -->
    <div
      :class="[
        'node-row',
        {
          collapsible: isCollapsible,
          'is-highlight': isMatchSearch,
          'is-active-match': isActiveMatch,
        }
      ]"
      :data-node-path="path"
      :style="{ paddingLeft: `${depth * 18}px` }"
      @click="toggleCollapse"
    >
      <!-- 折叠/展开箭头 -->
      <span class="tree-arrow">
        <template v-if="isCollapsible">
          <span class="arrow-symbol">{{ isCollapsed ? '▸' : '▾' }}</span>
        </template>
        <span v-else class="arrow-spacer"></span>
      </span>

      <!-- 属性名 / 数组索引 -->
      <span v-if="nodeKey !== ''" class="node-key">
        <span v-if="typeof nodeKey === 'number'" class="array-idx">[{{ nodeKey }}]</span>
        <span v-else class="object-key">"{{ nodeKey }}"</span>
        <span class="colon">: </span>
      </span>

      <!-- 复合对象/数组：展开显示括号，折叠显示徽标 -->
      <template v-if="isCollapsible">
        <span v-if="isCollapsed" class="collapsed-summary">
          <span class="bracket">{{ isArray ? '[' : '{' }}</span>
          <span class="summary-badge">{{ itemSummary }}</span>
          <span class="bracket">{{ isArray ? ']' : '}' }}</span>
          <span v-if="!isLast" class="comma">,</span>
        </span>
        <span v-else class="open-bracket">
          {{ isArray ? '[' : '{' }}
        </span>
      </template>

      <!-- 基础类型值展示 -->
      <template v-else>
        <span :class="['node-val', `type-${getValueType(value)}`]">
          {{ getValueType(value) === 'string' ? `"${value}"` : String(value) }}
        </span>
        <span v-if="!isLast" class="comma">,</span>
      </template>

      <!-- 悬浮操作区：复制值、复制 JSONPath -->
      <div class="row-actions" @click.stop>
        <button
          class="btn-row-action"
          type="button"
          title="复制当前值或子树"
          @click="copyValue"
        >
          <IconBase name="copy" :size="11" />
          <span>复制</span>
        </button>

        <button
          class="btn-row-action"
          type="button"
          :title="`复制完整路径: ${path}`"
          @click="copyPath"
        >
          <IconBase name="split" :size="11" />
          <span>路径</span>
        </button>
      </div>
    </div>

    <!-- 递归子节点 (展开状态) -->
    <div v-if="isCollapsible && !isCollapsed" class="node-children">
      <JsonTreeNode
        v-for="([childKey, childVal], idx) in entries"
        :key="childKey"
        :node-key="childKey"
        :value="childVal"
        :depth="depth + 1"
        :is-last="idx === entries.length - 1"
        :collapsed-paths="collapsedPaths"
        :path="joinJsonPath(path, childKey)"
        :search-query="searchQuery"
        :active-match-path="activeMatchPath"
        @toggle-path="$emit('toggle-path', $event)"
        @copy="(val, msg) => $emit('copy', val, msg)"
      />

      <!-- 闭括号 -->
      <div
        class="close-bracket-row"
        :style="{ paddingLeft: `${depth * 18 + 14}px` }"
      >
        <span class="close-bracket">{{ isArray ? ']' : '}' }}</span>
        <span v-if="!isLast" class="comma">,</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.json-tree-node {
  font-size: 12.5px;
  line-height: 22px;
  user-select: text;
}

.node-row {
  display: flex;
  align-items: center;
  border-radius: 4px;
  padding-right: 8px;
  position: relative;
  transition: background 0.12s ease;
}

.node-row:hover {
  background: var(--bg-hover, #f1f5f9);
}

.node-row.collapsible {
  cursor: pointer;
}

.node-row.is-highlight {
  background: rgba(245, 158, 11, 0.16) !important;
  outline: 1px dashed rgba(245, 158, 11, 0.4);
}

.node-row.is-active-match {
  background: rgba(245, 158, 11, 0.28) !important;
  outline: 1.5px solid #f59e0b !important;
  box-shadow: 0 0 10px rgba(245, 158, 11, 0.45);
  border-radius: 4px;
}

.tree-arrow {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 14px;
  height: 14px;
  font-size: 11px;
  color: var(--text-dim, #94a3b8);
  user-select: none;
  flex-shrink: 0;
  margin-right: 2px;
}

.arrow-symbol {
  display: inline-block;
  line-height: 1;
}

.arrow-spacer {
  display: inline-block;
  width: 14px;
}

.node-key {
  margin-right: 4px;
  flex-shrink: 0;
}

.object-key {
  color: #7c3aed;
  font-weight: 500;
}

.array-idx {
  color: #64748b;
}

.colon {
  color: var(--text-dim, #94a3b8);
}

.open-bracket,
.close-bracket,
.bracket {
  color: var(--text-primary, #334155);
  font-weight: 600;
}

.collapsed-summary {
  color: var(--text-dim, #94a3b8);
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.summary-badge {
  background: var(--bg-tag, #e2e8f0);
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 3px;
  padding: 0 5px;
  font-size: 11px;
  color: var(--text-secondary, #475569);
  line-height: 16px;
}

.comma {
  color: var(--text-dim, #94a3b8);
  margin-left: 1px;
}

.node-val {
  word-break: break-all;
}

.node-val.type-string {
  color: #16a34a;
}

.node-val.type-number {
  color: #2563eb;
}

.node-val.type-boolean {
  color: #d97706;
  font-weight: 600;
}

.node-val.type-null {
  color: #94a3b8;
  font-style: italic;
}

/* 悬浮操作小工具组 */
.row-actions {
  display: none;
  align-items: center;
  gap: 4px;
  margin-left: auto;
  padding-left: 12px;
}

.node-row:hover .row-actions {
  display: inline-flex;
}

.btn-row-action {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  background: var(--bg-primary, #ffffff);
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 3px;
  padding: 1px 6px;
  font-size: 11px;
  color: var(--text-secondary, #64748b);
  cursor: pointer;
  transition: all 0.15s ease;
  line-height: 16px;
}

.btn-row-action:hover {
  background: #3b82f6;
  border-color: #3b82f6;
  color: #ffffff;
}

.close-bracket-row {
  line-height: 20px;
}

/* 暗黑模式自适应 */
:global(html[data-theme="dark"] .json-tree-node .node-row:hover) {
  background: rgba(255, 255, 255, 0.06);
}

:global(html[data-theme="dark"] .json-tree-node .object-key) {
  color: #c084fc;
}

:global(html[data-theme="dark"] .json-tree-node .array-idx) {
  color: #94a3b8;
}

:global(html[data-theme="dark"] .json-tree-node .open-bracket),
:global(html[data-theme="dark"] .json-tree-node .close-bracket),
:global(html[data-theme="dark"] .json-tree-node .bracket) {
  color: #f1f5f9;
}

:global(html[data-theme="dark"] .json-tree-node .type-string) {
  color: #4ade80;
}

:global(html[data-theme="dark"] .json-tree-node .type-number) {
  color: #60a5fa;
}

:global(html[data-theme="dark"] .json-tree-node .type-boolean) {
  color: #fb923c;
}

:global(html[data-theme="dark"] .json-tree-node .type-null) {
  color: #94a3b8;
}

:global(html[data-theme="dark"] .json-tree-node .summary-badge) {
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(255, 255, 255, 0.12);
  color: #cbd5e1;
}

:global(html[data-theme="dark"] .json-tree-node .btn-row-action) {
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(255, 255, 255, 0.12);
  color: #cbd5e1;
}

:global(html[data-theme="dark"] .json-tree-node .btn-row-action:hover) {
  background: #3b82f6;
  border-color: #3b82f6;
  color: #ffffff;
}

:global(html[data-theme="dark"] .json-tree-node .node-row.is-highlight) {
  background: rgba(234, 179, 8, 0.2) !important;
  outline-color: rgba(234, 179, 8, 0.5);
}

:global(html[data-theme="dark"] .json-tree-node .node-row.is-active-match) {
  background: rgba(245, 158, 11, 0.35) !important;
  outline-color: #f59e0b !important;
  box-shadow: 0 0 12px rgba(245, 158, 11, 0.6);
}
</style>
