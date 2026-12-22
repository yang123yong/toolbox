<!-- EditorFolderTree.vue: 文件夹文件树侧边栏（目录懒加载、点击文件打开、刷新/关闭文件夹） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  folderName: { type: String, default: '' },
  folderPath: { type: String, default: '' },
  nodes: { type: Array, default: () => [] },
  activeFilePath: { type: String, default: '' },
  loading: { type: Boolean, default: false },
})

const emit = defineEmits(['open-file', 'toggle-dir', 'refresh', 'close'])

function normalizePath(path) {
  return String(path || '').replace(/\\/g, '/').replace(/\/+$/, '').toLowerCase()
}

function isActiveFile(node) {
  if (!props.activeFilePath || node.isDir) return false
  return normalizePath(node.path) === normalizePath(props.activeFilePath)
}

function handleRowClick(node) {
  if (node.isDir) {
    emit('toggle-dir', node.path)
  } else {
    emit('open-file', node.path)
  }
}
</script>

<template>
  <aside class="editor-folder-sidebar">
    <header class="folder-sidebar-header">
      <span class="folder-sidebar-title" :title="folderPath">
        <IconBase name="folder-open" :size="14" />
        <span class="folder-sidebar-name">{{ folderName || '文件夹' }}</span>
      </span>
      <span class="folder-sidebar-actions">
        <button
          class="folder-icon-btn"
          type="button"
          title="刷新文件夹"
          :disabled="loading"
          @click="emit('refresh')"
        >
          <IconBase name="refresh" :size="12" />
        </button>
        <button
          class="folder-icon-btn"
          type="button"
          title="关闭文件夹"
          @click="emit('close')"
        >
          <IconBase name="close" :size="12" />
        </button>
      </span>
    </header>

    <div class="folder-tree-scroll" :title="folderPath">
      <div v-if="loading" class="folder-empty">正在加载文件夹...</div>
      <div v-else-if="nodes.length === 0" class="folder-empty">空文件夹</div>
      <template v-else>
        <button
          v-for="node in nodes"
          :key="node.path"
          class="folder-row"
          :class="{ 'is-active': isActiveFile(node), 'is-dir': node.isDir }"
          :style="{ paddingLeft: (10 + node.depth * 14) + 'px' }"
          type="button"
          :title="node.error ? `${node.path}\n${node.error}` : node.path"
          @click="handleRowClick(node)"
        >
          <span class="folder-row-chevron" :class="{ 'is-expanded': node.expanded }">
            <IconBase v-if="node.isDir" :name="node.expanded ? 'chevron-down' : 'chevron'" :size="11" />
          </span>
          <IconBase
            :name="node.isDir ? (node.expanded ? 'folder-open' : 'folder') : 'file'"
            :size="13"
            class="folder-row-icon"
          />
          <span class="folder-row-name">{{ node.name }}</span>
          <span v-if="node.loading" class="folder-row-spinner"></span>
          <span v-else-if="node.error" class="folder-row-warn" title="目录未完整加载">!</span>
        </button>
      </template>
    </div>
  </aside>
</template>
