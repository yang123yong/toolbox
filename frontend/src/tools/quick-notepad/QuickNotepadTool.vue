<!-- 快捷记事本主视图容器组件，负责协调目录树、标签页、编辑器与模态弹窗系统 -->
<script setup>
import { onMounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'

import './styles/quick-notepad.css'

import { useNotepadState } from './composables/useNotepadState.js'
import { useNotepadEditor } from './composables/useNotepadEditor.js'
import { useNotepadModals } from './composables/useNotepadModals.js'

import NotepadToolbar from './components/NotepadToolbar.vue'
import NotepadSidebar from './components/NotepadSidebar.vue'
import NotepadTabs from './components/NotepadTabs.vue'
import NotepadEditor from './components/NotepadEditor.vue'
import NotepadContextMenu from './components/NotepadContextMenu.vue'
import NotepadModals from './components/modals/NotepadModals.vue'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc', 'switch-tool'])

const runner = useToolRunner('quick-notepad')
const { copied, copy } = useClipboard()
const { theme } = usePreferences()

// 1. 核心状态与持久化
const notepadState = useNotepadState(runner)
const {
  state,
  activeFile,
  openTabFiles,
  getChildren,
  getNodeDisplayName,
  getMatchSnippet,
  loadData,
  triggerSave,
  flushSave,
  toggleFolder,
  selectFile,
  closeTab,
  closeOtherTabs,
  closeTabsToRight,
  closeAllTabs,
  togglePin,
  duplicateNode,
  onDragStart,
  onDragOver,
  onDragLeave,
  onDrop,
  openStorageFolder,
  restoreTrashItem,
  emptyTrash,
  exportZipPackage,
  importFile,
} = notepadState

// 2. 编辑器 DOM 引用与逻辑
const editorTextarea = ref(null)
const lineNumbersEl = ref(null)
const previewContainerEl = ref(null)

const notepadEditor = useNotepadEditor({
  state,
  activeFile,
  getNodeDisplayName,
  triggerSave,
  flushSave,
  editorTextarea,
  lineNumbersEl,
})
const {
  lineCount,
  lineNumbersText,
  breadcrumbPath,
  canUndo,
  canRedo,
  undo,
  redo,
  onEditorKeyDown,
  onEditorInput,
  insertSnippet,
  syncScroll,
  exportFile,
  parsedMarkdownHtml,
  onPreviewClick,
} = notepadEditor

// 3. 模态框与右键菜单调度
const notepadModals = useNotepadModals({
  state,
  activeFile,
  getNodeDisplayName,
  runner,
  triggerSave,
})
const {
  modals,
  folderOptions,
  openCreateModal,
  confirmCreate,
  openRenameModal,
  saveRename,
  openMoveModal,
  saveMove,
  openDeleteModal,
  confirmDelete,
  openTrashModal,
  onContextMenu,
} = notepadModals

// 4. 文件导入触发
async function handleImportFiles(files) {
  for (let i = 0; i < files.length; i++) {
    await importFile(files[i])
  }
}

function copyContent() {
  if (activeFile.value) {
    copy(activeFile.value.content || '')
  }
}

onMounted(() => {
  loadData()
})
</script>

<template>
  <ToolLayout
    :elapsed="runner.state.elapsed"
    :status="runner.state.statusText"
    :status-level="runner.state.status"
    :tool="tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <template #toolbar>
      <button type="button" class="ghost" @click="flushSave">保存 / 重试</button>
      <button type="button" class="ghost" @click="loadData">重新加载</button>
      <button type="button" class="ghost" @click="exportFile('txt')">导出当前内容</button>
      <NotepadToolbar
        v-model:view-mode="state.viewMode"
        @export-zip="exportZipPackage"
        @import-files="handleImportFiles"
      />
    </template>

    <div :class="['notepad-tree-layout', { 'theme-light': theme === 'light' }]">
      <!-- 左侧目录树侧边栏 -->
      <NotepadSidebar
        :state="state"
        :get-children="getChildren"
        :get-node-display-name="getNodeDisplayName"
        :get-match-snippet="getMatchSnippet"
        @toggle-folder="toggleFolder"
        @select-file="selectFile"
        @context-menu="onContextMenu"
        @drag-start="onDragStart"
        @drag-over="onDragOver"
        @drag-leave="onDragLeave"
        @drop="onDrop"
        @open-trash="openTrashModal"
      />

      <!-- 右侧工作区 -->
      <NotepadEditor
        v-model:editor-textarea="editorTextarea"
        v-model:line-numbers-el="lineNumbersEl"
        v-model:preview-container-el="previewContainerEl"
        :active-file="activeFile"
        :view-mode="state.viewMode"
        :breadcrumb-path="breadcrumbPath"
        :line-count="lineCount"
        :line-numbers-text="lineNumbersText"
        :can-undo="canUndo"
        :can-redo="canRedo"
        :copied="copied"
        :parsed-markdown-html="parsedMarkdownHtml"
        @undo="undo"
        @redo="redo"
        @insert-snippet="insertSnippet"
        @editor-input="onEditorInput"
        @editor-keydown="onEditorKeyDown"
        @sync-scroll="syncScroll"
        @flush-save="flushSave"
        @preview-click="onPreviewClick"
        @copy-content="copyContent"
        @export-file="exportFile"
        @open-delete-modal="openDeleteModal"
      >
        <template #tabs>
          <NotepadTabs
            :open-tab-files="openTabFiles"
            :active-id="state.activeId"
            :get-node-display-name="getNodeDisplayName"
            @select-tab="state.activeId = $event"
            @close-tab="closeTab"
            @close-other-tabs="closeOtherTabs"
            @close-tabs-to-right="closeTabsToRight"
            @close-all-tabs="closeAllTabs"
          />
        </template>
      </NotepadEditor>
    </div>

    <!-- 右键上下文菜单 -->
    <NotepadContextMenu
      :visible="modals.contextMenu.visible"
      :x="modals.contextMenu.x"
      :y="modals.contextMenu.y"
      :node="modals.contextMenu.node"
      @create-file="openCreateModal('file', $event)"
      @create-folder="openCreateModal('folder', $event)"
      @open-folder="openStorageFolder"
      @toggle-pin="togglePin"
      @rename="openRenameModal"
      @move="openMoveModal"
      @duplicate="duplicateNode"
      @delete-soft="openDeleteModal($event, 'soft')"
      @delete-hard="openDeleteModal($event, 'hard')"
    />

    <!-- 弹窗组件群聚合 -->
    <NotepadModals
      :modals="modals"
      :folder-options="folderOptions"
      :get-node-display-name="getNodeDisplayName"
      :trash="state.trash"
      @confirm-create="confirmCreate"
      @save-rename="saveRename"
      @save-move="saveMove"
      @confirm-delete="confirmDelete"
      @empty-trash="emptyTrash"
      @restore-item="restoreTrashItem"
    />
  </ToolLayout>
</template>
