<!-- ArchiverTool.vue: 压缩与解压归档管理器主页面 -->
<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useToolActive } from '@/composables/useToolActive.js'
import { useArchiver } from './composables/useArchiver.js'
import { isSupportedArchiveFilename } from './utils/archiverPrefs.js'

import ArchiverToolbar from './components/ArchiverToolbar.vue'
import ArchiverBreadcrumbs from './components/ArchiverBreadcrumbs.vue'
import ArchiveFileList from './components/ArchiveFileList.vue'
import ArchiveStatsBar from './components/ArchiveStatsBar.vue'
import ExtractModal from './components/ExtractModal.vue'
import CompressModal from './components/CompressModal.vue'
import ArchivePreviewModal from './components/ArchivePreviewModal.vue'

import './styles/archiver.css'

const props = defineProps({
  tool: {
    type: Object,
    default: () => ({
      id: 'archiver',
      name: '压缩与解压',
      description: '通用归档管理器：支持 ZIP/TAR/GZ/BZ2 快速免解压检视、层级目录树浏览、防 Zip-Slip 越权解压、多格式批量打包与内容即时预览',
      category: 'system',
      tags: ['解压', '压缩', 'ZIP', 'TAR', 'GZ', '归档'],
    }),
  },
})

defineEmits(['back', 'open-doc'])

const runner = useToolRunner('archiver')
// 主窗口标签用 v-show 保活，非激活时忽略全局拖放与快捷键
const isToolActive = useToolActive('archiver')
let offIncomingFile = null

const {
  archivePath,
  inspectData,
  currentDir,
  searchKeyword,
  selectedPaths,
  loading,
  statusMessage,
  breadcrumbs,
  currentEntries,
  isAllSelected,
  isSearching,
  extractModal,
  compressModal,
  previewModal,
  enterDir,
  navigateUp,
  navigateTo,
  toggleSelect,
  toggleSelectAll,
  openArchive,
  selectAndOpenArchive,
  reloadCurrentArchive,
  promptExtract,
  setExtractOverwrite,
  executeExtract,
  selectExtractTargetDir,
  promptCompress,
  selectCompressSources,
  selectCompressFolder,
  setCompressFormat,
  setCompressionLevel,
  selectSaveArchive,
  executeCompress,
  openPreview,
  closePreview,
  openInEditor,
  isContextMenuRegistered,
  checkContextMenuStatus,
  toggleContextMenuRegistration,
} = useArchiver({
  runTool: (payload) => runner.silentRun(payload, { throwOnError: true }),
})

// 压缩/解压/预览进行中时保留实例，避免冷标签卸载中断任务
useTabDiscardGuard(props.tool?.id || 'archiver', () =>
  Boolean(
    loading.value ||
      extractModal.value.loading ||
      compressModal.value.loading ||
      previewModal.value.loading
  )
)

onMounted(async () => {
  // 1. 检查 Windows 资源管理器右键菜单注册状态
  checkContextMenuStatus()

  // 2. 检查启动参数（如右键菜单多选传入的文件或文件夹及对应动作）
  if (window?.go?.main?.App?.GetStartupParams) {
    try {
      const params = await window.go.main.App.GetStartupParams()
      const files = (params?.files && params.files.length > 0)
        ? params.files
        : (params?.file ? [params.file] : [])
      const action = params?.action
      if (files.length > 0) {
        if (action === 'compress') {
          promptCompress(files)
        } else if (action === 'extract') {
          await openArchive(files[0])
          promptExtract({ selectedOnly: false })
        } else {
          await openArchive(files[0])
        }
      }
    } catch (err) {
      console.warn('获取 Archiver 启动参数失败:', err)
    }
  } else if (window?.go?.main?.App?.GetStartupFile) {
    try {
      const filePath = await window.go.main.App.GetStartupFile()
      if (filePath) {
        await openArchive(filePath)
      }
    } catch (err) {
      console.warn('获取启动文件失败:', err)
    }
  }

  // 3. 实时监听并发或后续传入的 IPC 文件
  if (window.runtime?.EventsOn) {
    offIncomingFile = window.runtime.EventsOn('toolbox:incoming-file', (payload) => {
      if (!payload || payload.tool !== 'archiver') return
      const file = payload.file
      if (!file) return

      if (payload.action === 'compress') {
        if (compressModal.value.visible) {
          if (!compressModal.value.sourcePaths.includes(file)) {
            compressModal.value.sourcePaths.push(file)
          }
        } else {
          promptCompress([file])
        }
      } else {
        openArchive(file)
      }
    })
  }

  // 4. Wails 文件拖放（WebView2 的 HTML5 drop 拿不到绝对路径）
  window.addEventListener('toolbox:file-drop', handleWailsFileDrop)
})

onUnmounted(() => {
  window.removeEventListener('toolbox:file-drop', handleWailsFileDrop)
  if (typeof offIncomingFile === 'function') {
    offIncomingFile()
    offIncomingFile = null
  } else {
    window.runtime?.EventsOff?.('toolbox:incoming-file')
  }
})

// Wails 拖放回调：拖入归档文件直接打开，拖入多个/非归档文件进入压缩队列
function handleWailsFileDrop(e) {
  if (!isToolActive.value) return
  const paths = Array.isArray(e.detail?.paths) ? e.detail.paths : []
  if (paths.length === 0) return
  isDragging.value = false
  if (paths.length === 1 && isSupportedArchiveFilename(paths[0])) {
    openArchive(paths[0])
    return
  }
  promptCompress(paths)
}

// 拖拽归档文件直接打开，或拖入多个/非归档文件进入压缩队列
const isDragging = ref(false)

function handleDragOver(e) {
  e.preventDefault()
  isDragging.value = true
}

function handleDragLeave(e) {
  e.preventDefault()
  isDragging.value = false
}

async function handleDrop(e) {
  e.preventDefault()
  isDragging.value = false
  if (!e.dataTransfer || !e.dataTransfer.files || e.dataTransfer.files.length === 0) return
  const paths = Array.from(e.dataTransfer.files)
    .map((f) => f.path)
    .filter(Boolean)
  if (paths.length === 0) return

  if (paths.length === 1 && isSupportedArchiveFilename(paths[0])) {
    await openArchive(paths[0])
    return
  }
  promptCompress(paths)
}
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
      class="archiver-layout"
      @dragover="handleDragOver"
      @dragleave="handleDragLeave"
      @drop="handleDrop"
    >
      <!-- 1. 顶部操作栏 -->
      <ArchiverToolbar
        :has-archive="Boolean(archivePath)"
        :selected-count="selectedPaths.size"
        :can-go-up="Boolean(currentDir)"
        :search-keyword="searchKeyword"
        :is-context-menu-registered="isContextMenuRegistered"
        @open-archive="selectAndOpenArchive"
        @new-compress="promptCompress"
        @extract-all="promptExtract({ selectedOnly: false })"
        @extract-selected="promptExtract({ selectedOnly: true })"
        @go-up="navigateUp"
        @refresh="reloadCurrentArchive"
        @toggle-context-menu="toggleContextMenuRegistration"
        @update:search-keyword="searchKeyword = $event"
      />

      <!-- 2. 面包屑路径条 -->
      <ArchiverBreadcrumbs
        v-if="archivePath"
        :archive-path="archivePath"
        :breadcrumbs="breadcrumbs"
        @navigate="navigateTo"
      />

      <!-- 3. 文件明细表格 -->
      <ArchiveFileList
        :entries="currentEntries"
        :selected-paths="selectedPaths"
        :is-all-selected="isAllSelected"
        :is-searching="isSearching"
        :has-archive="Boolean(archivePath)"
        :loading="loading"
        @enter-dir="enterDir"
        @preview-file="openPreview"
        @open-in-editor="openInEditor"
        @toggle-select="toggleSelect"
        @toggle-select-all="toggleSelectAll"
        @open-archive="selectAndOpenArchive"
      />

      <!-- 4. 底部统计条 -->
      <ArchiveStatsBar
        :inspect-data="inspectData"
        :selected-count="selectedPaths.size"
        :status-message="statusMessage"
      />

      <!-- 5. 解压确认弹窗 -->
      <ExtractModal
        :visible="extractModal.visible"
        :target-dir="extractModal.targetDir"
        :overwrite="extractModal.overwrite"
        :selected-only="extractModal.selectedOnly"
        :selected-count="selectedPaths.size"
        :loading="extractModal.loading"
        :error="extractModal.error"
        @close="extractModal.visible = false"
        @browse-target="selectExtractTargetDir"
        @confirm-extract="executeExtract"
        @update:target-dir="extractModal.targetDir = $event; extractModal.error = ''"
        @update:overwrite="setExtractOverwrite"
      />

      <!-- 6. 新建压缩弹窗 -->
      <CompressModal
        :visible="compressModal.visible"
        :source-paths="compressModal.sourcePaths"
        :archive-path="compressModal.archivePath"
        :format="compressModal.format"
        :compression-level="compressModal.compressionLevel"
        :loading="compressModal.loading"
        :error="compressModal.error"
        @close="compressModal.visible = false"
        @add-sources="selectCompressSources"
        @add-dir="selectCompressFolder"
        @browse-save-path="selectSaveArchive"
        @confirm-compress="executeCompress"
        @remove-source="compressModal.sourcePaths.splice($event, 1)"
        @update:format="setCompressFormat"
        @update:compression-level="setCompressionLevel"
        @update:archive-path="compressModal.archivePath = $event; compressModal.error = ''"
      />

      <!-- 7. 文件免解压即时预览弹窗 -->
      <ArchivePreviewModal
        :visible="previewModal.visible"
        :entry="previewModal.entry"
        :preview="previewModal.preview"
        :loading="previewModal.loading"
        :error="previewModal.error"
        @close="closePreview"
        @open-in-editor="openInEditor"
      />
    </div>
  </ToolLayout>
</template>

