<!-- ArchiverTool.vue: 压缩与解压归档管理器主页面 -->
<script setup>
import { onMounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useArchiver } from './composables/useArchiver.js'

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
  executeExtract,
  selectExtractTargetDir,
  promptCompress,
  selectCompressSources,
  selectSaveArchive,
  executeCompress,
  openPreview,
  openInEditor,
  isContextMenuRegistered,
  checkContextMenuStatus,
  toggleContextMenuRegistration,
} = useArchiver({
  runTool: (payload) => runner.run(payload),
})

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
    window.runtime.EventsOn('toolbox:incoming-file', (payload) => {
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
})

// 拖拽归档文件直接打开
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
  const file = e.dataTransfer.files[0]
  if (file && file.path) {
    await openArchive(file.path)
  }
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
        @close="extractModal.visible = false"
        @browse-target="selectExtractTargetDir"
        @confirm-extract="executeExtract"
        @update:target-dir="extractModal.targetDir = $event"
        @update:overwrite="extractModal.overwrite = $event"
      />

      <!-- 6. 新建压缩弹窗 -->
      <CompressModal
        :visible="compressModal.visible"
        :source-paths="compressModal.sourcePaths"
        :archive-path="compressModal.archivePath"
        :format="compressModal.format"
        :compression-level="compressModal.compressionLevel"
        :loading="compressModal.loading"
        @close="compressModal.visible = false"
        @add-sources="selectCompressSources"
        @browse-save-path="selectSaveArchive"
        @confirm-compress="executeCompress"
        @remove-source="compressModal.sourcePaths.splice($event, 1)"
        @update:format="compressModal.format = $event"
        @update:compression-level="compressModal.compressionLevel = $event"
        @update:archive-path="compressModal.archivePath = $event"
      />

      <!-- 7. 文件免解压即时预览弹窗 -->
      <ArchivePreviewModal
        :visible="previewModal.visible"
        :entry="previewModal.entry"
        :preview="previewModal.preview"
        :loading="previewModal.loading"
        :error="previewModal.error"
        @close="previewModal.visible = false"
        @open-in-editor="openInEditor"
      />
    </div>
  </ToolLayout>
</template>

