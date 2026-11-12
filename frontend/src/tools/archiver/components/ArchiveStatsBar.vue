<!-- ArchiveStatsBar.vue: 压缩包统计与状态信息栏 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { formatBytes } from '../composables/useArchiver.js'

defineProps({
  inspectData: { type: Object, default: () => null },
  selectedCount: { type: Number, default: 0 },
  statusMessage: { type: String, default: '' },
})
</script>

<template>
  <div class="archiver-stats-bar">
    <div class="stats-left">
      <span class="status-msg-text" :title="statusMessage">
        <IconBase name="activity" :size="12" class="status-dot-icon" />
        {{ statusMessage }}
      </span>
    </div>

    <div v-if="inspectData" class="stats-right mono">
      <span class="format-badge">{{ inspectData.format }}</span>
      <span class="stat-item">文件: {{ inspectData.totalFiles }}</span>
      <span class="stat-item">目录: {{ inspectData.totalDirs }}</span>
      <span class="stat-item">总原始: {{ formatBytes(inspectData.uncompressedSize) }}</span>
      <span class="stat-item">总压缩: {{ formatBytes(inspectData.compressedSize) }}</span>
      <span class="stat-item highlight">压缩比: {{ inspectData.ratio }}</span>
      <span v-if="selectedCount > 0" class="stat-item selected-tag">
        已选中: {{ selectedCount }} 项
      </span>
    </div>
  </div>
</template>

