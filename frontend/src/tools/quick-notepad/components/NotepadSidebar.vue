<!-- 快捷记事本左侧目录树、全局搜索与回收站导航侧边栏组件 -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'
import NotepadTreeNode from './NotepadTreeNode.vue'

const props = defineProps({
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
  'toggle-all-folders',
  'create-file',
  'create-folder',
  'select-file',
  'context-menu',
  'drag-start',
  'drag-over',
  'drag-leave',
  'drop',
  'open-trash',
])

const rootNodes = computed(() => props.getChildren(''))
const hasFolders = computed(() => props.state.nodes.some((n) => n.type === 'folder'))
const hasExpandedFolders = computed(() =>
  props.state.nodes.some((n) => n.type === 'folder' && n.expanded)
)
</script>

<template>
  <aside
    class="tree-sidebar"
    @contextmenu.prevent="emit('context-menu', $event, null)"
    @dragover="emit('drag-over', $event, null)"
    @drop="emit('drop', $event, null)"
  >
    <div class="sidebar-header">
      <div class="search-input-wrapper">
        <IconBase name="search" :size="13" class="search-icon" />
        <input
          v-model="state.searchQuery"
          class="search-input"
          placeholder="搜索文件名及正文内容..."
          spellcheck="false"
        />
        <button
          v-if="state.searchQuery"
          type="button"
          class="search-clear-btn"
          title="清空搜索"
          @click="state.searchQuery = ''"
        >
          <IconBase name="close" :size="11" />
        </button>
      </div>

      <div class="sidebar-quick-actions">
        <button
          type="button"
          class="quick-action-btn"
          title="在根目录新建笔记"
          @click="emit('create-file', '')"
        >
          <IconBase name="plus" :size="12" />
          <span>新建笔记</span>
        </button>
        <button
          type="button"
          class="quick-action-btn"
          title="在根目录新建目录"
          @click="emit('create-folder', '')"
        >
          <IconBase name="folder" :size="12" />
          <span>新建目录</span>
        </button>
        <button
          v-if="hasFolders"
          type="button"
          class="quick-action-btn icon-only"
          :title="hasExpandedFolders ? '折叠全部目录' : '展开全部目录'"
          @click="emit('toggle-all-folders', !hasExpandedFolders)"
        >
          <IconBase :name="hasExpandedFolders ? 'chevron-up' : 'chevron-down'" :size="12" />
        </button>
      </div>
    </div>

    <div class="tree-body">
      <ul v-if="rootNodes.length" class="tree-node-list">
        <NotepadTreeNode
          v-for="node in rootNodes"
          :key="node.id"
          :node="node"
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
      <div v-else class="tree-empty">
        {{ state.searchQuery.trim() ? '未找到匹配的笔记' : '暂无笔记，点击上方「新建笔记」开始记录' }}
      </div>
    </div>

    <!-- 底部回收站入口 -->
    <div class="sidebar-footer">
      <button class="trash-btn" type="button" @click="emit('open-trash')">
        <IconBase name="trash" :size="13" />
        <span>回收站</span>
        <span v-if="state.trash.length" class="trash-count">({{ state.trash.length }})</span>
      </button>
    </div>
  </aside>
</template>
