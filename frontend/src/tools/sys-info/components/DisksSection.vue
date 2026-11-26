<!-- 磁盘分区容量占用、挂载点与使用率面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  disks: {
    type: Array,
    default: () => [],
  },
  getMemoryStatusColor: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="tab-pane">
    <div class="disk-cards-grid">
      <div v-for="disk in disks" :key="disk.drive" class="disk-card">
        <div class="disk-card-head">
          <div class="disk-drive-name">
            <span class="disk-icon">
              <IconBase name="server" :size="16" />
            </span>
            <span>{{ disk.driveType || '本地磁盘' }} ({{ disk.drive }})</span>
          </div>
          <span
            class="disk-percent-tag"
            :style="{ background: getMemoryStatusColor(disk.usedPercent) }"
          >
            已用 {{ disk.usedPercent }}%
          </span>
        </div>

        <div class="disk-progress">
          <div
            class="disk-progress-fill"
            :style="{
              width: disk.usedPercent + '%',
              background: getMemoryStatusColor(disk.usedPercent)
            }"
          ></div>
        </div>

        <div class="disk-stats">
          <div class="stat-col">
            <span class="stat-label">已用空间</span>
            <span class="stat-val font-mono">{{ disk.usedGB }} GB</span>
          </div>
          <div class="stat-col">
            <span class="stat-label">可用空间</span>
            <span class="stat-val font-mono green">{{ disk.freeGB }} GB</span>
          </div>
          <div class="stat-col">
            <span class="stat-label">总容量</span>
            <span class="stat-val font-mono">{{ disk.totalGB }} GB</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
