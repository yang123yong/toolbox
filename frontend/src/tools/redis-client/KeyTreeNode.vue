<!-- Redis Key 树节点组件：递归渲染键前缀目录层级、数据类型徽章、TTL 倒计时与右键快捷操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
defineProps({
  node: {
    type: Object,
    required: true,
  },
  depth: {
    type: Number,
    default: 0,
  },
  expandedNodes: {
    type: Object, // Set
    required: true,
  },
  activeKeyName: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['toggle-node', 'select-key'])
</script>

<template>
  <div class="tree-node-wrapper">
    <!-- 文件夹行 -->
    <div
      class="tree-dir-row"
      :style="{ paddingLeft: `${depth * 12 + 6}px` }"
      @click="emit('toggle-node', node.path)"
    >
      <span class="dir-arrow-ico">
        {{ expandedNodes.has(node.path) ? '▾' : '▸' }}
      </span>
      <span class="dir-folder-ico">
        <IconBase name="folder" :size="13" />
      </span>
      <span class="dir-title-text font-mono" :title="node.name">
        {{ node.name }}
      </span>
      <span class="dir-count-badge font-mono">
        ({{ node.totalCount }})
      </span>
    </div>

    <!-- 展开子层级 -->
    <div v-if="expandedNodes.has(node.path)" class="tree-dir-children">
      <!-- 递归渲染子文件夹 -->
      <KeyTreeNode
        v-for="(childNode, childName) in node.children"
        :key="childNode.path"
        :node="childNode"
        :depth="depth + 1"
        :expanded-nodes="expandedNodes"
        :active-key-name="activeKeyName"
        @toggle-node="(p) => emit('toggle-node', p)"
        @select-key="(k) => emit('select-key', k)"
      />

      <!-- 渲染当前文件夹下的直属 Key -->
      <div
        v-for="k in node.keys"
        :key="k.key"
        :class="['tree-key-leaf-row', { active: activeKeyName === k.key }]"
        :style="{ paddingLeft: `${(depth + 1) * 12 + 10}px` }"
        @click="emit('select-key', k.key)"
      >
        <span class="tree-key-text font-mono" :title="k.key">
          {{ k.key }}
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tree-node-wrapper {
  user-select: none;
}

.tree-dir-row {
  display: flex;
  align-items: center;
  gap: 4px;
  padding-top: 3px;
  padding-bottom: 3px;
  padding-right: 8px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  color: #303133;
  transition: background 0.1s;
}
.tree-dir-row:hover {
  background: #f5f7fa;
}

.dir-arrow-ico {
  font-size: 10px;
  color: #909399;
  width: 10px;
  flex-shrink: 0;
  text-align: center;
}

.dir-folder-ico {
  font-size: 12px;
  flex-shrink: 0;
}

.dir-title-text {
  font-weight: 500;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}

.dir-count-badge {
  font-size: 11px;
  color: #909399;
  flex-shrink: 0;
  margin-left: auto;
}

/* 叶子 Key 条目 (对齐 ARDM 原版) */
.tree-key-leaf-row {
  display: flex;
  align-items: center;
  padding-top: 4px;
  padding-bottom: 4px;
  padding-right: 8px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  color: #606266;
  transition: background 0.1s;
}
.tree-key-leaf-row:hover {
  background: #f0f2f5;
  color: #303133;
}
.tree-key-leaf-row.active {
  background: #e4e7ed;
  color: #1a1a1a;
  font-weight: 500;
}

.tree-key-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  width: 100%;
}

/* 暗黑主题适配 */
:global(html[data-theme="dark"] .tree-dir-row) {
  color: #e2e8f0;
}
:global(html[data-theme="dark"] .tree-dir-row:hover) {
  background: rgba(255, 255, 255, 0.06);
}
:global(html[data-theme="dark"] .dir-title-text) {
  color: #e2e8f0;
}
:global(html[data-theme="dark"] .dir-count-badge) {
  color: #94a3b8;
}
:global(html[data-theme="dark"] .tree-key-leaf-row) {
  color: #cbd5e1;
}
:global(html[data-theme="dark"] .tree-key-leaf-row:hover) {
  background: rgba(255, 255, 255, 0.08);
  color: #f8fafc;
}
:global(html[data-theme="dark"] .tree-key-leaf-row.active) {
  background: rgba(90, 169, 255, 0.22);
  color: #5aa9ff;
}
</style>
