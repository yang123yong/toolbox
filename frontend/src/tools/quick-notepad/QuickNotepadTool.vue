<!-- 快捷记事本主视图容器组件，负责协调目录树、标签页、编辑器与模态弹窗系统 -->
<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { consumeToolLink, pendingLink } from '@/composables/useToolLink.js'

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
  feedback,
  activeFile,
  hasUnsavedChanges,
  openTabFiles,
  getChildren,
  getNodeDisplayName,
  getMatchSnippet,
  loadData,
  triggerSave,
  flushSave,
  toggleFolder,
  setAllFoldersExpanded,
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
  flushSave,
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
  openConfirmModal,
  handleConfirmOk,
  handleConfirmCancel,
  onContextMenu,
  closeContextMenu,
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

async function handleManualSave() {
  if (feedback.saveState === 'error') {
    openConfirmModal({
      title: '解决保存版本冲突',
      message: '检测到当前笔记库存在版本冲突（外部程序或另一窗口修改了文件）。\n\n点击【强制覆盖保存】将以当前界面的内容为准，强制写入磁盘并生成新版本；\n点击【取消】可先点击“导出当前内容”备份或点击“重新加载”。',
      icon: 'alert',
      confirmText: '强制覆盖保存',
      cancelText: '取消',
      isDanger: false,
      onConfirm: async () => {
        await flushSave(true)
      },
    })
    return
  }
  await flushSave(false)
}

function handleReload() {
  if (hasUnsavedChanges()) {
    openConfirmModal({
      title: '重新加载笔记',
      message: '当前有未保存的编辑内容。重新加载将从磁盘重新读取，未保存的修改将被放弃。\n\n如需保留当前内容，请点击【取消】并点击“保存 / 重试”或“导出当前内容”。\n\n确定要放弃未保存修改并重新加载吗？',
      icon: 'alert',
      confirmText: '放弃修改并重新加载',
      cancelText: '取消',
      isDanger: true,
      onConfirm: () => {
        loadData()
      },
    })
    return
  }
  loadData()
}

function handleEmptyTrash() {
  openConfirmModal({
    title: '清空回收站',
    message: '确定要永久清空回收站中的所有项目吗？此操作将物理删除文件，不可撤销！',
    icon: 'flame',
    confirmText: '永久清空',
    cancelText: '取消',
    isDanger: true,
    onConfirm: () => {
      emptyTrash()
    },
  })
}

const saveStatusMeta = computed(() => {
  switch (feedback.saveState) {
    case 'saving':
      return { cls: 'saving', text: '保存中…', title: '正在同步写入磁盘' }
    case 'dirty':
      return { cls: 'dirty', text: '未保存', title: '存在待保存修改，按 Ctrl+S 立即保存' }
    case 'error':
      return { cls: 'error', text: '保存异常', title: feedback.saveError || '保存失败，请点击保存重试或解决冲突' }
    default:
      return { cls: 'saved', text: '已保存', title: '本地笔记已与磁盘同步' }
  }
})

// 接收其他工具「发送到」的文本：新建笔记并立即保存
function buildLinkedNoteName(label) {
  const now = new Date()
  const pad = (n) => String(n).padStart(2, '0')
  const stamp = `${pad(now.getMonth() + 1)}${pad(now.getDate())}-${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
  const safeLabel = String(label || '工具箱').replace(/[\\/:*?"<>|]/g, '_').slice(0, 20)
  const base = `来自${safeLabel}-${stamp}`
  let name = `${base}.txt`
  let i = 2
  while (state.nodes.some((n) => n.name === name)) {
    name = `${base}-${i}.txt`
    i++
  }
  return name
}

async function receiveToolLink(link) {
  if (!link || !link.text) return
  const now = new Date().toLocaleString('zh-CN', { hour12: false })
  const newId = 'file-' + Date.now()
  state.nodes.push({
    id: newId,
    parentId: '',
    type: 'file',
    name: buildLinkedNoteName(link.label),
    content: link.text,
    expanded: true,
    pinned: false,
    createdAt: now,
    updatedAt: now,
  })
  state.activeId = newId
  triggerSave()
  await flushSave(false)
}

function tryConsumeToolLink() {
  if (state.loading) return
  const link = consumeToolLink('quick-notepad')
  if (link) receiveToolLink(link)
}

watch(pendingLink, (link) => {
  if (link?.toolId === 'quick-notepad') tryConsumeToolLink()
})

watch(
  () => state.loading,
  (loading) => {
    if (!loading) tryConsumeToolLink()
  }
)

onMounted(() => {
  loadData()
  tryConsumeToolLink()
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
      <span class="save-state-pill" :class="saveStatusMeta.cls" :title="saveStatusMeta.title">
        <span class="save-dot"></span>
        <span>{{ saveStatusMeta.text }}</span>
      </span>
      <button type="button" class="ghost" @click="handleManualSave">保存 / 重试</button>
      <button type="button" class="ghost" @click="handleReload">重新加载</button>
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
        @toggle-all-folders="setAllFoldersExpanded"
        @create-file="openCreateModal('file', $event)"
        @create-folder="openCreateModal('folder', $event)"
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
        @flush-save="flushSave(false)"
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
      @open-folder="closeContextMenu(); openStorageFolder($event)"
      @toggle-pin="closeContextMenu(); togglePin($event)"
      @rename="openRenameModal"
      @move="openMoveModal"
      @duplicate="closeContextMenu(); duplicateNode($event)"
      @delete-soft="openDeleteModal($event, 'soft')"
      @delete-hard="openDeleteModal($event, 'hard')"
      @close="closeContextMenu"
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
      @empty-trash="handleEmptyTrash"
      @restore-item="restoreTrashItem"
      @confirm-ok="handleConfirmOk"
      @confirm-cancel="handleConfirmCancel"
    />
  </ToolLayout>
</template>
