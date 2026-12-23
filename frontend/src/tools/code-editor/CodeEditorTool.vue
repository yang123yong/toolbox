<!-- CodeEditorTool.vue: 代码与文件编辑器主组件 -->
<script setup>
import { ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useToolActive } from '@/composables/useToolActive.js'
import { useCodeEditor } from './composables/useCodeEditor.js'
import { useCodeMirror } from './composables/useCodeMirror.js'
import { getAndClearPendingOpenFile } from './composables/codeEditorBridge.js'
import EditorTabBar from './components/EditorTabBar.vue'
import EditorToolbar from './components/EditorToolbar.vue'
import EditorStatusBar from './components/EditorStatusBar.vue'
import EditorDropZone from './components/EditorDropZone.vue'
import EditorFolderTree from './components/EditorFolderTree.vue'
import EditorSearchModal from './components/EditorSearchModal.vue'
import UnsavedModal from './components/UnsavedModal.vue'
import './styles/code-editor.css'

const props = defineProps({
  tool: { type: Object, required: true },
})

defineEmits(['back', 'open-doc'])

const runner = useToolRunner('code-editor')
const editor = useCodeEditor(runner)

// 主窗口标签用 v-show 保活，非激活时需忽略本工具的全局快捷键
const isToolActive = useToolActive('code-editor')
const {
  tabs,
  activeTabId,
  activeTab,
  isDragging,
  unsavedModal,
  isContextMenuRegistered,
  newTab,
  openFileDialog,
  openFile,
  openFiles,
  saveActiveFile,
  saveActiveFileAs,
  reloadActiveFile,
  requestCloseTab,
  closeOtherTabs,
  closeTabsToRight,
  closeAllTabs,
  handleUnsavedModalChoice,
  updateTabContent,
  setTabEncoding,
  setTabLineEnding,
  setTabLanguage,
  toggleActiveTabReadOnly,
  checkContextMenuStatus,
  toggleContextMenuRegistration,
  hasFolder,
  folderName,
  folderRoot,
  folderLoading,
  visibleFolderNodes,
  activeFilePath,
  openFolderDialog,
  toggleFolder,
  refreshFolder,
  closeFolder,
} = editor

// 存在未保存的编辑标签时禁止后台冷标签卸载，避免丢失未保存内容
useTabDiscardGuard(props.tool?.id || 'code-editor', () => tabs.value.some((tab) => tab.isDirty))

const editorContainerRef = ref(null)

// 浮动查找替换状态
const isSearchVisible = ref(false)
const searchStats = ref({ current: 0, total: 0 })

function handleOpenSearch() {
  isSearchVisible.value = true
}

function handleCloseSearch() {
  isSearchVisible.value = false
  cm.clearSearch()
}

function handleUpdateSearchQuery(queryOpts) {
  searchStats.value = cm.updateSearch(queryOpts)
}

function handleFindNext() {
  searchStats.value = cm.findNextMatch()
}

function handleFindPrev() {
  searchStats.value = cm.findPrevMatch()
}

function handleReplace() {
  searchStats.value = cm.replaceCurrentMatch()
}

function handleReplaceAll() {
  searchStats.value = cm.replaceAllMatches()
}

// 检测暗色模式
function checkIsDark() {
  return document.documentElement.getAttribute('data-theme') === 'dark'
}

// 初始化 CodeMirror 组合式逻辑
const cm = useCodeMirror({
  onDocChange: (newContent, totalLines) => {
    if (activeTabId.value) {
      updateTabContent(activeTabId.value, newContent, totalLines)
    }
  },
  onCursorChange: (cursorData) => {
    if (activeTab.value) {
      activeTab.value.cursor = cursorData
    }
  },
  onSave: () => {
    saveActiveFile()
  },
  onOpen: () => {
    openFileDialog()
  },
  onNew: () => {
    newTab()
  },
  onSearch: () => {
    handleOpenSearch()
  },
})

// 监听活动标签页切换，同步刷新 CodeMirror 文档与只读状态，并记住每个标签各自的滚动位置
watch(
  () => activeTabId.value,
  (newId, oldId) => {
    if (oldId) {
      const prevTab = tabs.value.find((t) => t.id === oldId)
      if (prevTab) {
        prevTab.scrollState = cm.captureScrollState()
        prevTab.cursorState = cm.captureCursorState()
      }
    }
    const tab = tabs.value.find((t) => t.id === newId)
    if (tab) {
      nextTick(() => {
        cm.setDoc(tab.content || '', tab.language, {
          scrollState: tab.scrollState || null,
          cursor: tab.cursorState || null,
        })
        cm.setReadOnly(Boolean(tab.readOnly))
        searchStats.value = cm.refreshSearchStats()
        cm.focus()
      })
    }
  }
)

// 监听当前标签页只读属性变化
watch(
  () => activeTab.value?.readOnly,
  (val) => {
    cm.setReadOnly(Boolean(val))
  }
)

// 监听从磁盘重载：标签内容被外部刷新后同步到 CodeMirror 视图
watch(
  () => activeTab.value?.reloadVersion,
  () => {
    const tab = activeTab.value
    if (!tab) return
    nextTick(() => {
      // 重载保持当前滚动位置（位于底部时继续贴底）
      cm.setDoc(tab.content || '', tab.language, { preserveScroll: true })
      cm.setReadOnly(Boolean(tab.readOnly))
      searchStats.value = cm.refreshSearchStats()
      // 重建状态后光标回到文档开头，同步状态栏显示
      tab.cursor = { line: 1, col: 1, selectedLength: 0 }
      cm.focus()
    })
  }
)

// 监听语言属性变化
watch(
  () => activeTab.value?.language,
  (newLang) => {
    if (newLang) {
      cm.setLanguage(newLang)
    }
  }
)

// 全局主题与事件监听器
let themeObserver = null
let offIncomingFile = null

// 全局快捷键调度
function handleKeyDown(e) {
  // 工具标签处于后台（保活但隐藏）时不响应本工具快捷键
  if (!isToolActive.value) return

  // Esc 优先关闭查找替换面板
  if (e.key === 'Escape' && isSearchVisible.value) {
    e.preventDefault()
    handleCloseSearch()
    return
  }

  // 必须按住 Ctrl 或 Meta (Cmd)
  if (!e.ctrlKey && !e.metaKey) return

  // 如果事件已经被 CodeMirror 内部 keymap 处理过 (e.defaultPrevented)，避免重复触发
  if (e.defaultPrevented) return

  const key = e.key.toLowerCase()
  if (key === 's') {
    e.preventDefault()
    saveActiveFile()
  } else if (key === 'o') {
    e.preventDefault()
    openFileDialog()
  } else if (key === 'n') {
    e.preventDefault()
    newTab()
  } else if (key === 'w') {
    e.preventDefault()
    if (activeTabId.value) {
      requestCloseTab(activeTabId.value)
    }
  } else if (key === 'f') {
    e.preventDefault()
    handleOpenSearch()
  }
}

// 拖拽文件进入窗口
let dragCounter = 0

function handleDragEnter(e) {
  e.preventDefault()
  dragCounter++
  if (e.dataTransfer && e.dataTransfer.types && e.dataTransfer.types.includes('Files')) {
    isDragging.value = true
  }
}

function handleDragOver(e) {
  e.preventDefault()
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = 'copy'
  }
}

function handleDragLeave(e) {
  e.preventDefault()
  dragCounter--
  if (dragCounter <= 0) {
    isDragging.value = false
    dragCounter = 0
  }
}

async function handleDrop(e) {
  e.preventDefault()
  isDragging.value = false
  dragCounter = 0

  if (!e.dataTransfer || !e.dataTransfer.files || e.dataTransfer.files.length === 0) return

  const paths = []
  for (let i = 0; i < e.dataTransfer.files.length; i++) {
    const f = e.dataTransfer.files[i]
    if (f.path) {
      paths.push(f.path)
    }
  }

  if (paths.length > 0) {
    await openFiles(paths)
  }
}

// Wails 文件拖放回调（WebView2 的 HTML5 drop 拿不到绝对路径，由全局 toolbox:file-drop 事件提供）
function handleWailsFileDrop(e) {
  if (!isToolActive.value) return
  const paths = Array.isArray(e.detail?.paths) ? e.detail.paths : []
  if (paths.length === 0) return
  isDragging.value = false
  dragCounter = 0
  openFiles(paths)
}

onMounted(() => {
  // 1. 初始化 CodeMirror 编辑器
  nextTick(() => {
    if (editorContainerRef.value) {
      const initialTab = activeTab.value || {}
      cm.init(editorContainerRef.value, initialTab.content || '', {
        language: initialTab.language || 'plaintext',
        readOnly: initialTab.readOnly || false,
        isDark: checkIsDark(),
      })
    }
  })

  // 2. 挂载快捷键
  window.addEventListener('keydown', handleKeyDown)

  // 3. 监听全局 data-theme 主题切换
  themeObserver = new MutationObserver(() => {
    cm.setTheme(checkIsDark())
  })
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['data-theme'],
  })

  // 4. 检查 Windows 资源管理器右键菜单状态
  checkContextMenuStatus()

  // 5. 检查跨工具调度或启动时传入的文件路径 (支持右键多选批量打开)
  const pending = getAndClearPendingOpenFile()
  if (pending) {
    openFile(pending)
  } else if (window?.go?.main?.App?.GetStartupParams) {
    window.go.main.App.GetStartupParams().then((params) => {
      const files = (params?.files && params.files.length > 0)
        ? params.files
        : (params?.file ? [params.file] : [])
      if (files.length > 0) {
        openFiles(files)
      }
    })
  } else if (window?.go?.main?.App?.GetStartupFile) {
    window.go.main.App.GetStartupFile().then((filePath) => {
      if (filePath) {
        openFile(filePath)
      }
    })
  }

  // 6. 监听跨工具即时打开文件通知及 IPC 并发转发文件
  window.addEventListener('toolbox:code-editor-open-file', handleExternalOpenFile)
  window.addEventListener('toolbox:file-drop', handleWailsFileDrop)
  if (window.runtime?.EventsOn) {
    offIncomingFile = window.runtime.EventsOn('toolbox:incoming-file', (payload) => {
      if (payload && payload.tool === 'code-editor' && payload.file) {
        openFile(payload.file)
      }
    })
  }
})

function handleExternalOpenFile(e) {
  if (e.detail?.filePath) {
    openFile(e.detail.filePath)
  }
}

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('toolbox:code-editor-open-file', handleExternalOpenFile)
  window.removeEventListener('toolbox:file-drop', handleWailsFileDrop)
  if (typeof offIncomingFile === 'function') {
    offIncomingFile()
    offIncomingFile = null
  }
  if (themeObserver) {
    themeObserver.disconnect()
    themeObserver = null
  }
  cm.destroy()
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.state.statusText"
    :status-level="runner.state.status"
    :elapsed="runner.state.elapsed"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <div
      class="code-editor-layout"
      @dragenter="handleDragEnter"
      @dragover="handleDragOver"
      @dragleave="handleDragLeave"
      @drop="handleDrop"
    >
      <!-- 1. 多标签页管理导航栏 -->
      <EditorTabBar
        :tabs="tabs"
        :active-tab-id="activeTabId"
        @select-tab="activeTabId = $event"
        @close-tab="requestCloseTab"
        @close-other-tabs="closeOtherTabs"
        @close-tabs-to-right="closeTabsToRight"
        @close-all-tabs="closeAllTabs"
        @new-tab="newTab"
      />

      <!-- 2. 顶部工具栏 -->
      <EditorToolbar
        :active-tab="activeTab"
        :is-line-wrapping="cm.isLineWrapping.value"
        :is-read-only="cm.isReadOnly.value"
        :is-context-menu-registered="isContextMenuRegistered"
        @open-file="openFileDialog"
        @open-folder="openFolderDialog"
        @save-file="saveActiveFile"
        @save-as="saveActiveFileAs"
        @new-file="newTab"
        @reload-file="reloadActiveFile"
        @undo="cm.triggerUndo"
        @redo="cm.triggerRedo"
        @search="handleOpenSearch"
        @toggle-wrap="cm.toggleLineWrap"
        @toggle-readonly="toggleActiveTabReadOnly"
        @toggle-context-menu="toggleContextMenuRegistration"
        @scroll-bottom="cm.scrollToBottom"
        @scroll-top="cm.scrollToTop"
      />

      <!-- 3. 文件树侧边栏 + CodeMirror 6 代码编辑主区域 -->
      <div class="editor-body-row">
        <EditorFolderTree
          v-if="hasFolder"
          :folder-name="folderName"
          :folder-path="folderRoot"
          :nodes="visibleFolderNodes"
          :active-file-path="activeFilePath"
          :loading="folderLoading"
          @open-file="openFile"
          @toggle-dir="toggleFolder"
          @refresh="refreshFolder"
          @close="closeFolder"
        />
        <div class="editor-main-wrapper">
          <!-- 现代化浮动查找与替换面板 -->
          <EditorSearchModal
            :visible="isSearchVisible"
            :stats="searchStats"
            @close="handleCloseSearch"
            @find-next="handleFindNext"
            @find-prev="handleFindPrev"
            @replace="handleReplace"
            @replace-all="handleReplaceAll"
            @update-query="handleUpdateSearchQuery"
          />

          <div ref="editorContainerRef" class="editor-cm-container"></div>
        </div>
      </div>

      <!-- 4. 底部实时状态栏 -->
      <EditorStatusBar
        :active-tab="activeTab"
        :is-read-only="cm.isReadOnly.value"
        @change-encoding="setTabEncoding(activeTabId, $event)"
        @change-line-ending="setTabLineEnding(activeTabId, $event)"
        @change-language="setTabLanguage(activeTabId, $event)"
      />

      <!-- 5. 拖拽全屏提示蒙层 -->
      <EditorDropZone :visible="isDragging" />

      <!-- 6. 未保存更改确认弹窗 -->
      <UnsavedModal
        :visible="unsavedModal.visible"
        :tab="unsavedModal.tab"
        @choice="handleUnsavedModalChoice"
      />
    </div>
  </ToolLayout>
</template>
