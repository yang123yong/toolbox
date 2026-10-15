<!-- Redis JSON 可视化树节点组件：支持 JSON 键值折叠展开、类型高亮与就地复制 -->
<script setup>
import { computed, ref } from 'vue'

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
  defaultExpanded: {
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

function toggleCollapse() {
  if (!isCollapsible.value) return
  emit('toggle-path', props.path)
}

function getValueType(val) {
  if (val === null) return 'null'
  if (Array.isArray(val)) return 'array'
  return typeof val
}
</script>

<template>
  <div class="json-tree-node font-mono">
    <!-- 当前行：箭头 + Key + 冒号 + 简短值或括号 -->
    <div
      :class="['node-row', { collapsible: isCollapsible }]"
      :style="{ paddingLeft: `${depth * 18}px` }"
      @click="toggleCollapse"
    >
      <!-- 折叠/展开箭头 -->
      <span class="tree-arrow">
        <template v-if="isCollapsible">
          {{ isCollapsed ? '▸' : '▾' }}
        </template>
        <span v-else class="arrow-spacer"></span>
      </span>

      <!-- 属性名 / 数组索引 -->
      <span v-if="nodeKey !== ''" class="node-key">
        <span v-if="typeof nodeKey === 'number'" class="array-idx">[{{ nodeKey }}]</span>
        <span v-else class="object-key">"{{ nodeKey }}"</span>
        <span class="colon">: </span>
      </span>

      <!-- 复合类型：展开时显示前括号，折叠时显示摘要 -->
      <template v-if="isCollapsible">
        <span v-if="isCollapsed" class="collapsed-summary">
          {{ isArray ? '[' : '{' }}
          <span class="summary-badge">{{ itemSummary }}</span>
          {{ isArray ? ']' : '}' }}
          <span v-if="!isLast" class="comma">,</span>
        </span>
        <span v-else class="open-bracket">
          {{ isArray ? '[' : '{' }}
        </span>
      </template>

      <!-- 基础类型：直接着色展示 -->
      <template v-else>
        <span :class="['node-val', `type-${getValueType(value)}`]">
          {{ getValueType(value) === 'string' ? `"${value}"` : String(value) }}
        </span>
        <span v-if="!isLast" class="comma">,</span>
      </template>

      <!-- 行悬停操作区 (Copy) -->
      <div class="row-actions" @click.stop>
        <button
          class="btn-row-copy"
          title="复制当前值"
          @click="emit('copy', typeof value === 'object' ? JSON.stringify(value, null, 2) : String(value))"
        >
          copy
        </button>
      </div>
    </div>

    <!-- 递归子节点 (未折叠时展开) -->
    <div v-if="isCollapsible && !isCollapsed" class="node-children">
      <JsonTreeNode
        v-for="([childKey, childVal], idx) in entries"
        :key="childKey"
        :node-key="childKey"
        :value="childVal"
        :depth="depth + 1"
        :is-last="idx === entries.length - 1"
        :collapsed-paths="collapsedPaths"
        :path="`${path}.${childKey}`"
        @toggle-path="$emit('toggle-path', $event)"
        @copy="$emit('copy', $event)"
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
  border-radius: 3px;
  padding-right: 8px;
  position: relative;
  transition: background 0.1s;
}
.node-row:hover {
  background: #f5f7fa;
}
.node-row.collapsible {
  cursor: pointer;
}

.tree-arrow {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 14px;
  height: 14px;
  font-size: 11px;
  color: #909399;
  user-select: none;
  flex-shrink: 0;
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
  color: #881391;
  font-weight: 500;
}
.array-idx {
  color: #909399;
}
.colon {
  color: #606266;
}

.open-bracket, .close-bracket {
  color: #303133;
  font-weight: 600;
}

.collapsed-summary {
  color: #909399;
  font-style: italic;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.summary-badge {
  background: #f0f2f5;
  border: 1px solid #dcdfe6;
  border-radius: 3px;
  padding: 0 4px;
  font-size: 11px;
  color: #606266;
  font-style: normal;
}

.comma {
  color: #909399;
  margin-left: 1px;
}

.node-val {
  word-break: break-all;
}
.type-string {
  color: #0b8235;
}
.type-number {
  color: #1a56db;
}
.type-boolean {
  color: #d03050;
  font-weight: 600;
}
.type-null {
  color: #71717a;
  font-style: italic;
}

.row-actions {
  margin-left: auto;
  opacity: 0;
  transition: opacity 0.15s;
  padding-left: 8px;
}
.node-row:hover .row-actions {
  opacity: 1;
}

.btn-row-copy {
  background: none;
  border: none;
  color: #409eff;
  font-size: 11px;
  cursor: pointer;
  padding: 1px 4px;
  border-radius: 2px;
}
.btn-row-copy:hover {
  background: #ecf5ff;
}

.close-bracket-row {
  line-height: 20px;
}

/* 暗黑主题适配 */
:global(html[data-theme="dark"] .json-tree-node .node-row:hover) {
  background: rgba(255, 255, 255, 0.06);
}
:global(html[data-theme="dark"] .json-tree-node .object-key) {
  color: #d2a8ff;
}
:global(html[data-theme="dark"] .json-tree-node .array-idx) {
  color: #8b949e;
}
:global(html[data-theme="dark"] .json-tree-node .colon) {
  color: #c9d1d9;
}
:global(html[data-theme="dark"] .json-tree-node .open-bracket),
:global(html[data-theme="dark"] .json-tree-node .close-bracket) {
  color: #f0f6fc;
}
:global(html[data-theme="dark"] .json-tree-node .type-string) {
  color: #7ee787;
}
:global(html[data-theme="dark"] .json-tree-node .type-number) {
  color: #79c0ff;
}
:global(html[data-theme="dark"] .json-tree-node .type-boolean) {
  color: #ff7b72;
}
:global(html[data-theme="dark"] .json-tree-node .type-null) {
  color: #8b949e;
}
:global(html[data-theme="dark"] .json-tree-node .summary-badge) {
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(255, 255, 255, 0.12);
  color: #c9d1d9;
}
:global(html[data-theme="dark"] .json-tree-node .btn-row-copy:hover) {
  background: rgba(90, 169, 255, 0.15);
}
</style>
