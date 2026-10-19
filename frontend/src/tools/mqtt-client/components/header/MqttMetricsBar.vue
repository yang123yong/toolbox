<!-- MQTT 客户端在线状态、运行时长与收发统计指标条组件 -->
<script setup>
defineProps({
  isConnected: {
    type: Boolean,
    default: false,
  },
  brokerURL: {
    type: String,
    default: '',
  },
  serverUptimeSec: {
    type: Number,
    default: 0,
  },
  subscriptionsCount: {
    type: Number,
    default: 0,
  },
  stats: {
    type: Object,
    required: true,
  },
  formatUptime: {
    type: Function,
    required: true,
  },
  formatBytes: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="metrics-bar">
    <div class="status-indicator-pill" :class="{ online: isConnected }">
      <span class="status-dot"></span>
      <span class="status-text">{{ isConnected ? '已连入 Broker' : '未连接' }}</span>
      <span v-if="isConnected && brokerURL" class="broker-badge font-mono">{{ brokerURL }}</span>
    </div>

    <div class="metrics-group">
      <div class="metric-item">
        <span class="metric-label">运行时间</span>
        <span class="metric-val font-mono">{{ formatUptime(serverUptimeSec) }}</span>
      </div>
      <div class="metric-divider"></div>
      <div class="metric-item">
        <span class="metric-label">订阅主题</span>
        <span class="metric-val font-mono">{{ subscriptionsCount }} 个</span>
      </div>
      <div class="metric-divider"></div>
      <div class="metric-item">
        <span class="metric-label">已接收 (RX)</span>
        <span class="metric-val rx font-mono">{{ stats.rxCount }} 包 / {{ formatBytes(stats.rxBytes) }}</span>
      </div>
      <div class="metric-divider"></div>
      <div class="metric-item">
        <span class="metric-label">已发布 (TX)</span>
        <span class="metric-val tx font-mono">{{ stats.txCount }} 包 / {{ formatBytes(stats.txBytes) }}</span>
      </div>
    </div>
  </div>
</template>
