<!-- SFTPDrawer.vue: SFTP 远程文件分栏管理器 (支持单/多文件与文件夹递归上传及拖拽上传) -->
<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  sessionId: { type: String, required: true },
  sftp: { type: Object, required: true },
})

const emit = defineEmits(['close'])

const showUploadDropdown = ref(false)
const isDraggingOver = ref(false)
let dragCounter = 0

const newFolderName = ref('')
const showNewFolderModal = ref(false)
const renameTarget = ref(null)
const newRenameName = ref('')
const showRenameModal = ref(false)
const deleteConfirmTarget = ref(null)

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

// 递归遍历通过拖拽拖入的文件/目录树
async function getFilesFromDataTransfer(dataTransfer) {
  const items = dataTransfer.items
  if (!items || !items.length) {
    return Array.from(dataTransfer.files || [])
  }

  const result = []

  async function traverseEntry(entry, path = '') {
    if (!entry) return
    const currentPath = path ? `${path}/${entry.name}` : entry.name

    if (entry.isFile) {
      return new Promise((resolve) => {
        entry.file(
          (file) => {
            Object.defineProperty(file, 'relativePath', {
              value: currentPath,
              writable: true,
              configurable: true,
            })
            result.push(file)
            resolve()
          },
          (err) => {
            console.error('读取拖拽文件失败:', err)
            resolve()
          }
        )
      })
    } else if (entry.isDirectory) {
      const dirReader = entry.createReader()
      let hasEntries = false

      const readAllEntries = () => {
        return new Promise((resolve) => {
          dirReader.readEntries(
            async (entries) => {
              if (!entries || entries.length === 0) {
                resolve()
              } else {
                hasEntries = true
                for (const child of entries) {
                  await traverseEntry(child, currentPath)
                }
                await readAllEntries()
                resolve()
              }
            },
            (err) => {
              console.error('读取拖拽目录失败:', err)
              resolve()
            }
          )
        })
      }

      await readAllEntries()

      // 若为空文件夹，则记录空文件夹标记以确保在远端自动创建
      if (!hasEntries) {
        result.push({
          isEmptyDir: true,
          name: entry.name,
          relativePath: currentPath,
        })
      }
    }
  }

  const entriesToProcess = []
  for (let i = 0; i < items.length; i++) {
    const item = items[i]
    if (typeof item.webkitGetAsEntry === 'function') {
      const entry = item.webkitGetAsEntry()
      if (entry) entriesToProcess.push(entry)
    }
  }

  if (entriesToProcess.length > 0) {
    for (const entry of entriesToProcess) {
      await traverseEntry(entry)
    }
    return result
  }

  return Array.from(dataTransfer.files || [])
}

function onDragEnter(e) {
  e.preventDefault()
  dragCounter++
  if (e.dataTransfer && e.dataTransfer.types && Array.from(e.dataTransfer.types).includes('Files')) {
    isDraggingOver.value = true
  }
}

function onDragOver(e) {
  e.preventDefault()
}

function onDragLeave(e) {
  e.preventDefault()
  dragCounter--
  if (dragCounter <= 0) {
    isDraggingOver.value = false
    dragCounter = 0
  }
}

async function onDrop(e) {
  e.preventDefault()
  isDraggingOver.value = false
  dragCounter = 0

  if (!e.dataTransfer) return
  const files = await getFilesFromDataTransfer(e.dataTransfer)
  if (files && files.length > 0) {
    props.sftp.uploadFiles(props.sessionId, files)
  }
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

    <!-- 新建文件夹弹窗 -->
    <div v-if="showNewFolderModal" class="ssh-modal-backdrop" @click.self="showNewFolderModal = false">
      <div class="ssh-mini-modal" @click.stop>
        <h4 class="mini-modal-title">新建文件夹</h4>
        <input
          v-model="newFolderName"
          type="text"
          class="ssh-input mini-input"
          placeholder="请输入文件夹名称"
          autofocus
          @keydown.enter="confirmCreateFolder"
        />
        <div class="mini-modal-footer">
          <button class="ssh-btn cancel-btn" type="button" @click="showNewFolderModal = false">取消</button>
          <button class="ssh-btn primary-btn" type="button" @click="confirmCreateFolder">确认创建</button>
        </div>
      </div>
    </div>

    <!-- 重命名弹窗 -->
    <div v-if="showRenameModal" class="ssh-modal-backdrop" @click.self="showRenameModal = false">
      <div class="ssh-mini-modal" @click.stop>
        <h4 class="mini-modal-title">重命名</h4>
        <input
          v-model="newRenameName"
          type="text"
          class="ssh-input mini-input"
          placeholder="请输入新名称"
          autofocus
          @keydown.enter="confirmRename"
        />
        <div class="mini-modal-footer">
          <button class="ssh-btn cancel-btn" type="button" @click="showRenameModal = false">取消</button>
          <button class="ssh-btn primary-btn" type="button" @click="confirmRename">确认修改</button>
        </div>
      </div>
    </div>

    <!-- 删除确认弹窗 (UI 原生卡片风格，替代浏览器默认 window.confirm) -->
    <div v-if="deleteConfirmTarget" class="ssh-modal-backdrop" @click.self="deleteConfirmTarget = null">
      <div class="ssh-mini-modal delete-confirm-modal" @click.stop>
        <div class="confirm-modal-header">
          <div class="confirm-modal-icon danger">
            <IconBase name="trash" :size="16" />
          </div>
          <h4 class="mini-modal-title">删除确认</h4>
        </div>
        <p class="confirm-modal-desc">
          确定要彻底删除{{ deleteConfirmTarget.isDir ? '文件夹' : '文件' }}
          <span class="delete-target-name">「{{ deleteConfirmTarget.name }}」</span>
          {{ deleteConfirmTarget.isDir ? '及其内部所有文件' : '' }}吗？<br />
          <span class="confirm-warning">此操作不可撤销，请谨慎操作。</span>
        </p>
        <div class="mini-modal-footer">
          <button class="ssh-btn cancel-btn" type="button" @click="deleteConfirmTarget = null">取消</button>
          <button class="ssh-btn danger-btn" type="button" @click="confirmDelete">确认删除</button>
        </div>
      </div>
    </div>
  </div>
</template>
