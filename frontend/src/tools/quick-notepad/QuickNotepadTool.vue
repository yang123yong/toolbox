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

import IconBase from '@/components/IconBase.vue'
import NotepadSidebar from './components/NotepadSidebar.vue'
import NotepadTabs from './components/NotepadTabs.vue'
import NotepadEditor from './components/NotepadEditor.vue'
import NotepadContextMenu from './components/NotepadContextMenu.vue'
import CreateModal from './components/modals/CreateModal.vue'
import RenameModal from './components/modals/RenameModal.vue'
import MoveModal from './components/modals/MoveModal.vue'
import DeleteModal from './components/modals/DeleteModal.vue'
import TrashModal from './components/modals/TrashModal.vue'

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
const fileImportInput = ref(null)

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
function triggerFileImport() {
  if (fileImportInput.value) {
    fileImportInput.value.click()
  }
}

async function onFileImportSelected(e) {
  const files = e.target.files
  if (!files || files.length === 0) return
  for (let i = 0; i < files.length; i++) {
    await importFile(files[i])
  }
  e.target.value = ''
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
      <button class="ghost" type="button" @click="triggerFileImport">
        <IconBase name="upload" :size="14" />
        <span>导入文件</span>
      </button>
      <button class="ghost" type="button" @click="exportZipPackage">
        <IconBase name="package" :size="14" />
        <span>打包导出 Zip</span>
      </button>

      <input
        ref="fileImportInput"
        type="file"
        multiple
        accept=".txt,.md,.json,.csv,.log,.go,.js,.html,.css"
        style="display: none"
        @change="onFileImportSelected"
      />

      <!-- 编辑/分屏/预览 模式切换 -->
      <div class="view-mode-toggle">
        <button
          class="mode-btn"
          :class="{ active: state.viewMode === 'edit' }"
          @click="state.viewMode = 'edit'"
        >
          <IconBase name="edit" :size="13" />
          <span>编辑</span>
        </button>
        <button
          class="mode-btn"
          :class="{ active: state.viewMode === 'split' }"
          @click="state.viewMode = 'split'"
        >
          <IconBase name="split" :size="13" />
          <span>分屏</span>
        </button>
        <button
          class="mode-btn"
          :class="{ active: state.viewMode === 'preview' }"
          @click="state.viewMode = 'preview'"
        >
          <IconBase name="eye" :size="13" />
          <span>预览</span>
        </button>
      </div>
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

    <!-- 新建目录/笔记弹窗 -->
    <CreateModal
      :modal="modals.create"
      @close="modals.create.visible = false"
      @confirm="confirmCreate"
    />

    <!-- 重命名弹窗 -->
    <RenameModal
      :modal="modals.rename"
      @close="modals.rename.visible = false"
      @confirm="saveRename"
    />

    <!-- 移动目录弹窗 -->
    <MoveModal
      :modal="modals.move"
      :folder-options="folderOptions"
      :get-node-display-name="getNodeDisplayName"
      @close="modals.move.visible = false"
      @confirm="saveMove"
    />

    <!-- 删除确认弹窗 -->
    <DeleteModal
      :modal="modals.delete"
      @close="modals.delete.visible = false"
      @confirm="confirmDelete"
    />

    <!-- 回收站管理弹窗 -->
    <TrashModal
      :modal="modals.trash"
      :trash="state.trash"
      @close="modals.trash.visible = false"
      @empty-trash="emptyTrash"
      @restore-item="restoreTrashItem"
    />
  </ToolLayout>
</template>
