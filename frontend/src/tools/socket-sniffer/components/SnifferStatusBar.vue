<!-- 抓包状态指示与封包收发吞吐量实时统计栏组件 -->
<script setup>
defineProps({
  status: {
    type: Object,
    required: true,
  },
  chosenNicIP: {
    type: String,
    default: '',
  },
  filteredCount: {
    type: Number,
    default: 0,
  },
  activeFilterCount: {
    type: Number,
    default: 0,
  },
  formatBytes: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="iptool-statusbar">
    <div class="status-left">
      <span :class="['status-indicator', { active: status.running }]">●</span>
      <span class="status-text">
        {{ status.running ? `正在捕包: ${status.selectedNic || chosenNicIP}` : '就绪' }}
      </span>
      <span v-if="chosenNicIP" class="status-nic-tag">IP: {{ chosenNicIP }}</span>
    </div>

    <div class="status-right">
      <span class="stat-item">包总数: <b>{{ status.totalPackets }}</b></span>
      <span class="stat-item">当前已展示: <b>{{ filteredCount }}</b></span>
      <span class="stat-item">总流量占用: <b>{{ formatBytes(status.totalBytes) }}</b></span>
      <span class="stat-item filter-stat">
        过滤规则: <b>{{ activeFilterCount }} 条生效</b>
      </span>
    </div>
  </div>
</template>
