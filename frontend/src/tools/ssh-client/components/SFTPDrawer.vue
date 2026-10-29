<!-- SFTPDrawer.vue: SFTP 远程文件分栏管理器 -->
<script setup>
import { onMounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  sessionId: { type: String, required: true },
  sftp: { type: Object, required: true },
})

const emit = defineEmits(['close'])

const fileInputRef = ref(null)
const newFolderName = ref('')
const showNewFolderModal = ref(false)
const renameTarget = ref(null)
const newRenameName = ref('')
const showRenameModal = ref(false)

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

function handleFileInputChange(e) {
  const files = e.target.files
  if (files && files.length > 0) {
    props.sftp.uploadFiles(props.sessionId, Array.from(files))
  }
  // 清空选择器以便重复选择同一文件
  e.target.value = ''
}

function triggerUpload() {
  fileInputRef.value?.click()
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

// 会话就绪时初次加载当前目录
onMounted(() => {
  if (props.sessionId) {
    props.sftp.loadDir(props.sessionId, props.sftp.currentPath || '.')
  }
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

        <button
          class="sftp-icon-btn upload-btn"
          title="上传本地文件到当前目录"
          type="button"
          @click="triggerUpload"
        >
          <IconBase name="file" :size="13" />
          <span>上传</span>
        </button>
        <input
          ref="fileInputRef"
          type="file"
          multiple
          style="display: none;"
          @change="handleFileInputChange"
        />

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

    <!-- 文件列表表格 -->
    <div class="sftp-file-table-wrap">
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
              @click.stop="sftp.removeEntry(sessionId, entry)"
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
  </div>
</template>
