<script setup>
defineProps({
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
  'open-trash',
])
</script>

<template>
  <aside
    class="tree-sidebar"
    @contextmenu.prevent="emit('context-menu', $event, null)"
    @dragover="emit('drag-over', $event, null)"
    @drop="emit('drop', $event, null)"
  >
    <div class="sidebar-header">
      <input
        v-model="state.searchQuery"
        class="search-input"
        placeholder="🔍 搜索文件名及正文内容..."
        spellcheck="false"
      />
    </div>

    <div class="tree-body">
      <ul class="tree-node-list">
        <template v-for="node in getChildren('')" :key="node.id">
          <!-- 文件夹节点 -->
          <li
            v-if="node.type === 'folder'"
            class="tree-item folder-item"
            :class="{ 'drag-over': state.dragOverNodeId === node.id }"
            draggable="true"
            @dragstart="emit('drag-start', $event, node)"
            @dragover="emit('drag-over', $event, node)"
            @dragleave="emit('drag-leave', $event)"
            @drop="emit('drop', $event, node)"
          >
            <div
              class="node-label"
              @click="emit('toggle-folder', node)"
              @contextmenu="emit('context-menu', $event, node)"
            >
              <span class="arrow">{{ node.expanded ? '▼' : '▶' }}</span>
              <span class="icon">📁</span>
              <span class="name">{{ getNodeDisplayName(node) }}</span>
              <span v-if="node.pinned" class="pin-tag">⭐</span>
            </div>

            <ul v-if="node.expanded" class="tree-node-list sub-list">
              <template v-for="sub in getChildren(node.id)" :key="sub.id">
                <li
                  v-if="sub.type === 'folder'"
                  class="tree-item folder-item"
                  :class="{ 'drag-over': state.dragOverNodeId === sub.id }"
                  draggable="true"
                  @dragstart="emit('drag-start', $event, sub)"
                  @dragover="emit('drag-over', $event, sub)"
                  @dragleave="emit('drag-leave', $event)"
                  @drop="emit('drop', $event, sub)"
                >
                  <div
                    class="node-label"
                    @click="emit('toggle-folder', sub)"
                    @contextmenu="emit('context-menu', $event, sub)"
                  >
                    <span class="arrow">{{ sub.expanded ? '▼' : '▶' }}</span>
                    <span class="icon">📁</span>
                    <span class="name">{{ getNodeDisplayName(sub) }}</span>
                    <span v-if="sub.pinned" class="pin-tag">⭐</span>
                  </div>
                  <ul v-if="sub.expanded" class="tree-node-list sub-list">
                    <li
                      v-for="childFile in getChildren(sub.id)"
                      :key="childFile.id"
                      class="tree-item file-item"
                      :class="{ active: childFile.id === state.activeId }"
                      draggable="true"
                      @dragstart="emit('drag-start', $event, childFile)"
                      @click="emit('select-file', childFile)"
                      @contextmenu="emit('context-menu', $event, childFile)"
                    >
                      <span class="icon">📄</span>
                      <span class="name">{{ getNodeDisplayName(childFile) }}</span>
                      <span v-if="childFile.pinned" class="pin-tag">⭐</span>
                      <span v-if="getMatchSnippet(childFile)" class="search-snippet">{{ getMatchSnippet(childFile) }}</span>
                    </li>
                  </ul>
                </li>

                <li
                  v-else
                  class="tree-item file-item"
                  :class="{ active: sub.id === state.activeId }"
                  draggable="true"
                  @dragstart="emit('drag-start', $event, sub)"
                  @click="emit('select-file', sub)"
                  @contextmenu="emit('context-menu', $event, sub)"
                >
                  <span class="icon">📄</span>
                  <span class="name">{{ getNodeDisplayName(sub) }}</span>
                  <span v-if="sub.pinned" class="pin-tag">⭐</span>
                  <span v-if="getMatchSnippet(sub)" class="search-snippet">{{ getMatchSnippet(sub) }}</span>
                </li>
              </template>
            </ul>
          </li>

          <!-- 根文件节点 -->
          <li
            v-else
            class="tree-item file-item"
            :class="{ active: node.id === state.activeId }"
            draggable="true"
            @dragstart="emit('drag-start', $event, node)"
            @click="emit('select-file', node)"
            @contextmenu="emit('context-menu', $event, node)"
          >
            <span class="icon">📄</span>
            <span class="name">{{ getNodeDisplayName(node) }}</span>
            <span v-if="node.pinned" class="pin-tag">⭐</span>
            <span v-if="getMatchSnippet(node)" class="search-snippet">{{ getMatchSnippet(node) }}</span>
          </li>
        </template>
      </ul>
    </div>

    <!-- 底部回收站入口 -->
    <div class="sidebar-footer">
      <button class="trash-btn" @click="emit('open-trash')">
        🗑️ 回收站 <span v-if="state.trash.length" class="trash-count">({{ state.trash.length }})</span>
      </button>
    </div>
  </aside>
</template>
