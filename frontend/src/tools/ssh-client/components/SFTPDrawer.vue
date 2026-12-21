<!-- SFTPDrawer.vue: SFTP 远程文件分栏管理器 (支持单/多文件与文件夹递归上传及拖拽上传) -->
<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import SFTPActionModals from './SFTPActionModals.vue'
import { useSFTPDragUpload } from '../composables/useSFTPDragUpload.js'

const props = defineProps({
  sessionId: { type: String, required: true },
  sftp: { type: Object, required: true },
})

const emit = defineEmits(['close'])

const showUploadDropdown = ref(false)

const newFolderName = ref('')
const showNewFolderModal = ref(false)
const renameTarget = ref(null)
const newRenameName = ref('')
const showRenameModal = ref(false)
const deleteConfirmTarget = ref(null)

const {
  isDraggingOver,
  onDragEnter,
  onDragOver,
  onDragLeave,
  onDrop,
} = useSFTPDragUpload({
  onDropFiles: (files) => {
    props.sftp.uploadFiles(props.sessionId, files)
  },
})

function openDeleteConfirm(entry) {
  deleteConfirmTarget.value = entry
}

function confirmDelete() {
  if (deleteConfirmTarget.value) {
    props.sftp.removeEntry(props.sessionId, deleteConfirmTarget.value)
    deleteConfirmTarget.value = null
  }
}

function formatFileSize(bytes) {
  if (!bytes || bytes <= 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(k)), sizes.length - 1)
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

function getFileIcon(entry) {
  if (entry.isDir) return 'folder'
  const ext = entry.ext?.toLowerCase()
  if (['.jpg', '.jpeg', '.png', '.gif', '.webp', '.svg', '.ico'].includes(ext)) return 'image'
  if (['.json', '.yaml', '.yml', '.xml', '.toml'].includes(ext)) return 'braces'
  if (['.sh', '.bash', '.zsh', '.bat', '.cmd'].includes(ext)) return 'terminal'
  if (['.go', '.js', '.ts', '.vue', '.py', '.java', '.c', '.cpp', '.h', '.rs'].includes(ext)) return 'code'
  if (['.sql', '.db', '.sqlite'].includes(ext)) return 'database'
  return 'file'
}

function triggerUploadFile() {
  showUploadDropdown.value = false
  props.sftp.uploadNativeFiles(props.sessionId)
}

function triggerUploadFolder() {
  showUploadDropdown.value = false
  props.sftp.uploadNativeDir(props.sessionId)
}

function openCreateFolder() {
  newFolderName.value = ''
  showNewFolderModal.value = true
}

function confirmCreateFolder() {
  if (!newFolderName.value.trim()) return
  props.sftp.createFolder(props.sessionId, newFolderName.value.trim())
  showNewFolderModal.value = false
}

function openRename(entry) {
  renameTarget.value = entry
  newRenameName.value = entry.name
  showRenameModal.value = true
}

function confirmRename() {
  if (!newRenameName.value.trim() || !renameTarget.value) return
  props.sftp.renameEntry(props.sessionId, renameTarget.value, newRenameName.value.trim())
  showRenameModal.value = false
}

function onWindowClick() {
  showUploadDropdown.value = false
}

// 会话就绪时初次加载当前目录与事件监听
onMounted(() => {
  window.addEventListener('click', onWindowClick)
  if (props.sessionId) {
    props.sftp.loadDir(props.sessionId, props.sftp.currentPath || '.')
  }
})

onUnmounted(() => {
  window.removeEventListener('click', onWindowClick)
})

watch(
  () => props.sessionId,
  (val) => {
    if (val) {
      props.sftp.loadDir(val, props.sftp.currentPath || '.')
    }
  }
)
</script>

<template>
  <div class="sftp-drawer">
    <!-- 顶栏：标题与操作 -->
    <div class="sftp-header">
      <div class="sftp-header-title">
        <IconBase name="folder-open" :size="14" />
        <span>SFTP 远程文件管理器</span>
      </div>

      <div class="sftp-header-tools">
        <button
          class="sftp-icon-btn"
          title="刷新目录"
          type="button"
          :disabled="sftp.loading"
          @click="sftp.refresh(sessionId)"
        >
          <IconBase name="refresh" :size="13" :class="{ 'spin-icon': sftp.loading }" />
        </button>

        <button
          class="sftp-icon-btn"
          title="新建文件夹"
          type="button"
          @click="openCreateFolder"
        >
          <IconBase name="plus" :size="13" />
        </button>

        <!-- 上传下拉操作 -->
        <div class="sftp-upload-dropdown-wrap" @click.stop>
          <button
            class="sftp-icon-btn upload-btn"
            title="上传本地文件或文件夹到当前目录"
            type="button"
            @click="showUploadDropdown = !showUploadDropdown"
          >
            <IconBase name="upload" :size="12" />
            <span>上传</span>
            <IconBase name="chevron-down" :size="10" />
          </button>

          <!-- 上传菜单 -->
          <div v-if="showUploadDropdown" class="sftp-upload-menu">
            <button class="upload-menu-item" type="button" @click="triggerUploadFile">
              <IconBase name="file" :size="13" />
              <span>上传文件...</span>
            </button>
            <button class="upload-menu-item" type="button" @click="triggerUploadFolder">
              <IconBase name="folder" :size="13" />
              <span>上传文件夹...</span>
            </button>
          </div>
        </div>

        <button
          class="sftp-icon-btn close-btn"
          title="收起 SFTP 面板"
          type="button"
          @click="emit('close')"
        >
          <IconBase name="close" :size="12" />
        </button>
      </div>
    </div>

    <!-- 路径与导航条 -->
    <div class="sftp-nav-bar">
      <!-- 快速导航操作 -->
      <div class="quick-nav-btns">
        <button
          class="nav-icon-btn"
          title="返回上一级"
          type="button"
          :disabled="sftp.currentPath === '/' || !sftp.currentPath"
          @click="sftp.goUp(sessionId)"
        >
          <IconBase name="back" :size="12" />
        </button>
        <button
          class="nav-icon-btn"
          title="前往用户家目录 (~)"
          type="button"
          @click="sftp.loadDir(sessionId, '~')"
        >
          <IconBase name="server" :size="12" />
        </button>
        <button
          class="nav-icon-btn"
          title="前往系统根目录 (/)"
          type="button"
          @click="sftp.loadDir(sessionId, '/')"
        >
          <span class="root-slash">/</span>
        </button>
      </div>

      <!-- 面包屑路径条 -->
      <div class="breadcrumbs-scroll">
        <span
          v-for="(crumb, idx) in sftp.breadcrumbs"
          :key="crumb.path"
          class="breadcrumb-item"
        >
          <button
            class="crumb-btn"
            type="button"
            :class="{ 'is-current': idx === sftp.breadcrumbs.length - 1 }"
            @click="sftp.loadDir(sessionId, crumb.path)"
          >
            {{ crumb.name }}
          </button>
          <span v-if="idx < sftp.breadcrumbs.length - 1" class="crumb-sep">/</span>
        </span>
      </div>
    </div>

    <!-- 文件搜索快速过滤 -->
    <div class="sftp-search-row">
      <IconBase name="search" :size="12" class="sftp-search-icon" />
      <input
        v-model="sftp.searchQuery"
        type="text"
        class="sftp-search-input"
        placeholder="搜索当前目录下的文件..."
      />
      <span class="file-count-badge">{{ sftp.sortedFiles.length }} 项</span>
    </div>

    <!-- 实时上传进度面板 -->
    <div v-if="sftp.uploadProgress?.active" class="sftp-upload-progress-card">
      <div class="sftp-progress-info">
        <div class="sftp-progress-title">
          <IconBase name="upload" :size="12" class="spin-icon" />
          <span class="uploading-text">上传中 ({{ sftp.uploadProgress.current }}/{{ sftp.uploadProgress.total }})</span>
          <span class="uploading-name" :title="sftp.uploadProgress.currentName">{{ sftp.uploadProgress.currentName }}</span>
        </div>
        <div class="sftp-progress-actions">
          <span class="sftp-progress-percent">{{ sftp.uploadProgress.percent }}%</span>
          <button class="sftp-progress-cancel-btn" type="button" @click="sftp.cancelUpload(sessionId)">取消</button>
        </div>
      </div>
      <div class="sftp-progress-bar-track">
        <div class="sftp-progress-bar-fill" :style="{ width: sftp.uploadProgress.percent + '%' }"></div>
      </div>
    </div>

    <!-- 实时下载进度面板 -->
    <div v-if="sftp.downloadProgress?.active" class="sftp-upload-progress-card">
      <div class="sftp-progress-info">
        <div class="sftp-progress-title">
          <IconBase name="download" :size="12" class="spin-icon" />
          <span class="uploading-text">下载中</span>
          <span class="uploading-name" :title="sftp.downloadProgress.filename">{{ sftp.downloadProgress.filename }}</span>
        </div>
        <div class="sftp-progress-actions">
          <span class="sftp-progress-percent">{{ sftp.downloadProgress.percent }}%</span>
          <button class="sftp-progress-cancel-btn" type="button" @click="sftp.cancelDownload(sessionId)">取消</button>
        </div>
      </div>
      <div class="sftp-progress-bar-track">
        <div class="sftp-progress-bar-fill" :style="{ width: sftp.downloadProgress.percent + '%' }"></div>
      </div>
    </div>

    <!-- 文件列表表格 (支持拖拽文件/文件夹批量上传) -->
    <div
      class="sftp-file-table-wrap"
      :class="{ 'is-drag-over': isDraggingOver }"
      @dragenter="onDragEnter"
      @dragover="onDragOver"
      @dragleave="onDragLeave"
      @drop="onDrop"
    >
      <!-- 拖拽上传遮罩提示 -->
      <div v-if="isDraggingOver" class="sftp-drop-overlay">
        <IconBase name="upload" :size="32" class="drop-overlay-icon" />
        <div class="drop-overlay-title">松开鼠标上传至当前目录</div>
        <div class="drop-overlay-desc">支持单/多文件以及整层文件夹自动递归上传</div>
      </div>

      <div v-if="sftp.loading && sftp.sortedFiles.length === 0" class="sftp-loading-state">
        <IconBase name="refresh" :size="20" class="spin-icon" />
        <span>正在读取目录...</span>
      </div>

      <div v-else-if="sftp.sortedFiles.length === 0" class="sftp-empty-state">
        <span>此目录为空</span>
      </div>

      <div v-else class="sftp-table-header">
        <span class="th-col col-name" @click="sftp.sortBy = 'name'; sftp.sortAsc = !sftp.sortAsc">
          名称 {{ sftp.sortBy === 'name' ? (sftp.sortAsc ? '▲' : '▼') : '' }}
        </span>
        <span class="th-col col-size" @click="sftp.sortBy = 'size'; sftp.sortAsc = !sftp.sortAsc">
          大小 {{ sftp.sortBy === 'size' ? (sftp.sortAsc ? '▲' : '▼') : '' }}
        </span>
        <span class="th-col col-time" @click="sftp.sortBy = 'time'; sftp.sortAsc = !sftp.sortAsc">
          修改时间 {{ sftp.sortBy === 'time' ? (sftp.sortAsc ? '▲' : '▼') : '' }}
        </span>
        <span class="th-col col-actions">操作</span>
      </div>

      <div class="sftp-table-body">
        <div
          v-for="entry in sftp.sortedFiles"
          :key="entry.path"
          class="sftp-row"
          :class="{ 'is-dir': entry.isDir }"
          @click="sftp.handleEntryClick(sessionId, entry)"
          @dblclick="sftp.handleEntryClick(sessionId, entry)"
        >
          <!-- 文件名称 -->
          <div class="td-col col-name" :title="`${entry.name || ''} (${entry.mode || ''})`">
            <IconBase
              :name="getFileIcon(entry)"
              :size="14"
              class="entry-icon"
              :class="{ 'dir-icon': entry.isDir }"
            />
            <span class="entry-name-text">{{ entry.name }}</span>
            <span v-if="entry.isSymlink" class="symlink-badge">link</span>
          </div>

          <!-- 文件大小 -->
          <div class="td-col col-size">
            {{ entry.isDir ? '-' : formatFileSize(entry.size) }}
          </div>

          <!-- 修改时间 -->
          <div class="td-col col-time">
            {{ (entry.modTime && entry.modTime.length > 5) ? entry.modTime.substring(5) : (entry.modTime || '-') }}
          </div>

          <!-- 悬停操作按钮 -->
          <div class="td-col col-actions">
            <!-- 在线查看/编辑文本 -->
            <button
              v-if="!entry.isDir"
              class="row-btn edit-btn"
              title="在线查看与就地编辑"
              type="button"
              @click.stop="sftp.openFileEditor(sessionId, entry.path, entry.name)"
            >
              <IconBase name="code" :size="12" />
            </button>

            <!-- 下载 -->
            <button
              v-if="!entry.isDir"
              class="row-btn download-btn"
              title="下载到本地"
              type="button"
              @click.stop="sftp.downloadEntry(sessionId, entry)"
            >
              <IconBase name="file" :size="12" />
            </button>

            <!-- 重命名 -->
            <button
              class="row-btn"
              title="重命名"
              type="button"
              @click.stop="openRename(entry)"
            >
              <IconBase name="text" :size="12" />
            </button>

            <!-- 删除 -->
            <button
              class="row-btn del-btn"
              title="删除"
              type="button"
              @click.stop="openDeleteConfirm(entry)"
            >
              <IconBase name="trash" :size="12" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 新建文件夹、重命名与删除确认弹窗集合 -->
    <SFTPActionModals
      :show-new-folder-modal="showNewFolderModal"
      :new-folder-name="newFolderName"
      :show-rename-modal="showRenameModal"
      :rename-target="renameTarget"
      :new-rename-name="newRenameName"
      :delete-confirm-target="deleteConfirmTarget"
      @update:show-new-folder-modal="showNewFolderModal = $event"
      @update:new-folder-name="newFolderName = $event"
      @confirm-create-folder="confirmCreateFolder"
      @update:show-rename-modal="showRenameModal = $event"
      @update:new-rename-name="newRenameName = $event"
      @confirm-rename="confirmRename"
      @update:delete-confirm-target="deleteConfirmTarget = $event"
      @confirm-delete="confirmDelete"
    />
  </div>
</template>
