<!-- NotepadTreeNode.vue: 随手记递归树节点组件，支持任意层级目录展开/折叠、拖拽与右键菜单 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineOptions({
  name: 'NotepadTreeNode',
})

defineProps({
  node: {
    type: Object,
    required: true,
  },
  state: {
    type: Object,
    required: true,
  },
  getChildren: {
    type: Function,
    required: true,
  },
  getNodeDisplayName: {
    type: Function,
    required: true,
  },
  getMatchSnippet: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'toggle-folder',
  'select-file',
  'context-menu',
  'drag-start',
  'drag-over',
  'drag-leave',
  'drop',
])
</script>

<template>
  <!-- 文件夹节点（递归渲染任意深度） -->
  <li
    v-if="node.type === 'folder'"
    class="tree-item folder-item"
    :class="{ 'drag-over': state.dragOverNodeId === node.id }"
    draggable="true"
    @dragstart.stop="emit('drag-start', $event, node)"
    @dragover.stop="emit('drag-over', $event, node)"
    @dragleave.stop="emit('drag-leave', $event)"
    @drop.stop="emit('drop', $event, node)"
  >
    <div
      class="node-label"
      @click="emit('toggle-folder', node)"
      @contextmenu.stop.prevent="emit('context-menu', $event, node)"
    >
      <span class="arrow">
        <IconBase :name="node.expanded ? 'chevron-down' : 'chevron'" :size="10" />
      </span>
      <span class="icon">
        <IconBase :name="node.expanded ? 'folder-open' : 'folder'" :size="14" />
      </span>
      <span class="name" :title="getNodeDisplayName(node)">{{ getNodeDisplayName(node) }}</span>
      <span v-if="node.pinned" class="pin-tag" title="已置顶">
        <IconBase name="star-on" :size="12" />
      </span>
    </div>

    <ul v-if="node.expanded" class="tree-node-list sub-list">
      <NotepadTreeNode
        v-for="child in getChildren(node.id)"
        :key="child.id"
        :node="child"
        :state="state"
        :get-children="getChildren"
        :get-node-display-name="getNodeDisplayName"
        :get-match-snippet="getMatchSnippet"
        @toggle-folder="emit('toggle-folder', $event)"
        @select-file="emit('select-file', $event)"
        @context-menu="(e, n) => emit('context-menu', e, n)"
        @drag-start="(e, n) => emit('drag-start', e, n)"
        @drag-over="(e, n) => emit('drag-over', e, n)"
        @drag-leave="emit('drag-leave', $event)"
        @drop="(e, n) => emit('drop', e, n)"
      />
    </ul>
  </li>

  <!-- 笔记文件节点 -->
  <li
    v-else
    class="tree-item file-item"
    :class="{ active: node.id === state.activeId }"
    draggable="true"
    @dragstart.stop="emit('drag-start', $event, node)"
    @click="emit('select-file', node)"
    @contextmenu.stop.prevent="emit('context-menu', $event, node)"
  >
    <span class="icon">
      <IconBase name="file" :size="14" />
    </span>
    <span class="name" :title="node.name">{{ getNodeDisplayName(node) }}</span>
    <span v-if="node.pinned" class="pin-tag" title="已置顶">
      <IconBase name="star-on" :size="12" />
    </span>
    <span v-if="getMatchSnippet(node)" class="search-snippet" :title="getMatchSnippet(node)">
      {{ getMatchSnippet(node) }}
    </span>
  </li>
</template>
