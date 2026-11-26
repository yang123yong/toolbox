<!-- ArchiverToolbar.vue: 归档管理器操作工具栏 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  hasArchive: { type: Boolean, default: false },
  selectedCount: { type: Number, default: 0 },
  canGoUp: { type: Boolean, default: false },
  searchKeyword: { type: String, default: '' },
  isContextMenuRegistered: { type: Boolean, default: false },
})

const emit = defineEmits([
  'open-archive',
  'new-compress',
  'extract-all',
  'extract-selected',
  'go-up',
  'refresh',
  'toggle-context-menu',
  'update:searchKeyword',
])
</script>

<template>
  <div class="archiver-toolbar">
    <!-- 左侧主要操作组 -->
    <div class="toolbar-actions-left">
      <!-- 打开压缩包 -->
      <button
        class="arch-btn primary"
        type="button"
        title="打开本机压缩归档文件 (*.zip, *.tar.gz, *.tgz, *.tar.bz2)"
        @click="emit('open-archive')"
      >
        <IconBase name="folder-open" :size="14" />
        <span>打开压缩包</span>
      </button>

      <!-- 新建压缩 -->
      <button
        class="arch-btn"
        type="button"
        title="将文件或文件夹打包压缩为 Zip / Tar.gz"
        @click="emit('new-compress')"
      >
        <IconBase name="archive" :size="14" />
        <span>新建压缩</span>
      </button>

      <div class="arch-divider"></div>

      <!-- 全部解压 -->
      <button
        class="arch-btn"
        type="button"
        :disabled="!hasArchive"
        title="将整个压缩包完整解压到指定文件夹"
        @click="emit('extract-all')"
      >
        <IconBase name="download" :size="14" />
        <span>全部解压</span>
      </button>

      <!-- 解压选中项 -->
      <button
        class="arch-btn"
        type="button"
        :disabled="!hasArchive || selectedCount === 0"
        :title="selectedCount > 0 ? `仅解压已勾选的 ${selectedCount} 个项目` : '请先在列表中勾选要解压的文件'"
        @click="emit('extract-selected')"
      >
        <IconBase name="check" :size="14" />
        <span>解压选中 ({{ selectedCount }})</span>
      </button>

      <div class="arch-divider"></div>

      <!-- 向上层级 -->
      <button
        class="arch-btn"
        type="button"
        :disabled="!canGoUp"
        title="返回上一级目录"
        @click="emit('go-up')"
      >
        <IconBase name="arrow-up" :size="14" />
        <span>向上</span>
      </button>

      <!-- 刷新 -->
      <button
        class="arch-btn icon-only"
        type="button"
        :disabled="!hasArchive"
        title="重新解析当前压缩包"
        @click="emit('refresh')"
      >
        <IconBase name="refresh" :size="14" />
      </button>

      <div class="arch-divider"></div>

      <!-- Windows 资源管理器右键压缩/解压菜单集成 -->
      <button
        class="arch-btn context-menu-btn"
        :class="{ 'is-active': isContextMenuRegistered }"
        type="button"
        :title="isContextMenuRegistered ? '已添加到 Windows 资源管理器右键菜单 (点击可取消注册)' : '一键添加到 Windows 资源管理器右键菜单 (支持文件/文件夹压缩与压缩包解压，免管理员权限)'"
        @click="emit('toggle-context-menu')"
      >
        <IconBase :name="isContextMenuRegistered ? 'check' : 'external-link'" :size="13" />
        <span>{{ isContextMenuRegistered ? '已加入右键菜单' : '加入右键菜单' }}</span>
      </button>
    </div>

    <!-- 右侧快速过滤搜索框 -->
    <div class="toolbar-actions-right">
      <div class="arch-search-wrap">
        <IconBase name="search" :size="13" class="search-input-icon" />
        <input
          :value="searchKeyword"
          type="text"
          class="arch-search-input"
          placeholder="搜索压缩包内文件 (支持跨目录)..."
          @input="emit('update:searchKeyword', $event.target.value)"
        />
        <button
          v-if="searchKeyword"
          class="search-clear-btn"
          type="button"
          title="清空筛选"
          @click="emit('update:searchKeyword', '')"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>
    </div>
  </div>
</template>

