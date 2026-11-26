<!-- ArchiveFileList.vue: 压缩包文件树形明细列表 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { formatBytes } from '../composables/useArchiver.js'

const props = defineProps({
  entries: { type: Array, default: () => [] },
  selectedPaths: { type: Object, default: () => new Set() },
  isAllSelected: { type: Boolean, default: false },
  isSearching: { type: Boolean, default: false },
  hasArchive: { type: Boolean, default: false },
  loading: { type: Boolean, default: false },
})

const emit = defineEmits([
  'enter-dir',
  'preview-file',
  'open-in-editor',
  'toggle-select',
  'toggle-select-all',
  'open-archive',
])

function isImageEntry(entry) {
  if (!entry || entry.isDir) return false
  const name = (entry.name || '').toLowerCase()
  return (
    name.endsWith('.png') ||
    name.endsWith('.jpg') ||
    name.endsWith('.jpeg') ||
    name.endsWith('.svg') ||
    name.endsWith('.gif') ||
    name.endsWith('.webp') ||
    name.endsWith('.bmp') ||
    name.endsWith('.ico')
  )
}

function handleRowDoubleClick(entry) {
  if (entry.isDir) {
    emit('enter-dir', entry.path)
  } else {
    // 图片默认触发流式预览弹窗，其余代码/SQL/文本等直接提取并进入代码与文件编辑器
    if (isImageEntry(entry)) {
      emit('preview-file', entry)
    } else {
      emit('open-in-editor', entry)
    }
  }
}

function getFileIcon(entry) {
  if (entry.isDir) return 'folder'
  const name = entry.name.toLowerCase()
  if (name.endsWith('.png') || name.endsWith('.jpg') || name.endsWith('.jpeg') || name.endsWith('.svg') || name.endsWith('.gif')) {
    return 'image'
  }
  if (name.endsWith('.zip') || name.endsWith('.tar') || name.endsWith('.gz') || name.endsWith('.7z')) {
    return 'archive'
  }
  if (name.endsWith('.js') || name.endsWith('.ts') || name.endsWith('.vue') || name.endsWith('.go') || name.endsWith('.py') || name.endsWith('.json')) {
    return 'code'
  }
  return 'file'
}
</script>

<template>
  <div class="archive-file-list-container">
    <!-- 未打开压缩包时的引导占位区 -->
    <div v-if="!hasArchive" class="archiver-empty-state">
      <div class="empty-card">
        <div class="empty-icon-wrap">
          <IconBase name="archive" :size="36" />
        </div>
        <h3 class="empty-title">极速归档管理器</h3>
        <p class="empty-desc">
          支持免解压快速浏览 ZIP, TAR.GZ, TGZ, TAR.BZ2 结构与校验码，防 Zip-Slip 越权穿透，双击即时预览文件。
        </p>
        <div class="empty-actions">
          <button class="arch-btn primary lg" type="button" @click="emit('open-archive')">
            <IconBase name="folder-open" :size="16" />
            <span>选择本地压缩包打开</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 加载中指示 -->
    <div v-else-if="loading" class="archiver-loading-state">
      <div class="loading-spinner"></div>
      <span>正在分析归档内容...</span>
    </div>

    <!-- 列表表格主体 -->
    <div v-else class="archive-table-wrapper">
      <table class="archive-table">
        <thead>
          <tr>
            <th class="col-checkbox">
              <input
                type="checkbox"
                class="arch-checkbox"
                :checked="isAllSelected"
                @change="emit('toggle-select-all')"
              />
            </th>
            <th class="col-name">名称</th>
            <th class="col-size">原始大小</th>
            <th class="col-packed">压缩后大小</th>
            <th class="col-ratio">压缩率</th>
            <th class="col-time">修改日期</th>
            <th class="col-crc">CRC32</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="entries.length === 0" class="empty-row">
            <td colspan="7" class="empty-cell">当前文件夹为空或无匹配项</td>
          </tr>
          <tr
            v-for="entry in entries"
            :key="entry.path"
            class="entry-row"
            :class="{ 'is-selected': selectedPaths.has(entry.path), 'is-dir': entry.isDir }"
            @dblclick="handleRowDoubleClick(entry)"
          >
            <!-- 勾选框 -->
            <td class="col-checkbox" @click.stop>
              <input
                type="checkbox"
                class="arch-checkbox"
                :checked="selectedPaths.has(entry.path)"
                @change="emit('toggle-select', entry.path)"
              />
            </td>

            <!-- 文件/文件夹名称 -->
            <td class="col-name">
              <div class="name-cell-wrap">
                <IconBase
                  :name="getFileIcon(entry)"
                  :size="15"
                  class="entry-type-icon"
                  :class="{ 'icon-dir': entry.isDir }"
                />
                <span class="entry-name-text" :title="entry.path">{{ entry.name }}</span>
                <span v-if="isSearching && entry.parentDir" class="entry-parent-badge mono" :title="entry.parentDir">
                  {{ entry.parentDir }}
                </span>
                <div v-if="!entry.isDir" class="row-actions" @click.stop>
                  <button
                    class="row-action-btn"
                    type="button"
                    title="解压并在代码编辑器中打开"
                    @click="emit('open-in-editor', entry)"
                  >
                    <IconBase name="code" :size="12" />
                  </button>
                  <button
                    class="row-action-btn"
                    type="button"
                    title="即时预览"
                    @click="emit('preview-file', entry)"
                  >
                    <IconBase name="eye" :size="12" />
                  </button>
                </div>
              </div>
            </td>

            <!-- 原始大小 -->
            <td class="col-size mono">
              {{ entry.isDir ? '' : formatBytes(entry.size) }}
            </td>

            <!-- 压缩后大小 -->
            <td class="col-packed mono">
              {{ entry.isDir ? '' : (entry.packedSize ? formatBytes(entry.packedSize) : '-') }}
            </td>

            <!-- 压缩率 -->
            <td class="col-ratio mono">
              {{ entry.isDir ? '' : (entry.size > 0 && entry.packedSize ? `${((1 - entry.packedSize / entry.size) * 100).toFixed(1)}%` : '-') }}
            </td>

            <!-- 修改日期 -->
            <td class="col-time mono">
              {{ entry.modTime || '-' }}
            </td>

            <!-- CRC32 校验 -->
            <td class="col-crc mono">
              {{ entry.crc32 || '-' }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

