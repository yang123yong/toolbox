<!-- 核心指标概览卡片组件：实时展示最新时延、平均时延、极值区间、抖动及丢包率等 5 项核心指标 -->
<script setup>
defineProps({
  stats: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="kpi-grid">
    <!-- 最新延迟 (Last) -->
    <div class="kpi-card highlight">
      <div class="kpi-header">
        <span class="kpi-title">最新延迟 (Last)</span>
        <span
          :class="['kpi-status-badge', {
            ok: stats.lastStatus === 'ok' && stats.lastRTT <= 60,
            medium: stats.lastStatus === 'ok' && stats.lastRTT > 60 && stats.lastRTT <= 150,
            bad: stats.lastStatus === 'ok' && stats.lastRTT > 150,
            loss: stats.lastStatus === 'timeout'
          }]"
        >
          {{ stats.lastStatus === 'timeout' ? '超时' : stats.lastRTT <= 60 ? '极佳' : stats.lastRTT <= 150 ? '良好' : '偏高' }}
        </span>
      </div>
      <div class="kpi-val font-mono">
        <span class="val-num">{{ stats.lastStatus === 'timeout' ? '-' : stats.lastRTT }}</span>
        <span class="val-unit">ms</span>
      </div>
    </div>

    <!-- 平均延迟 (Avg) -->
    <div class="kpi-card">
      <div class="kpi-header">
        <span class="kpi-title">平均延迟 (Avg)</span>
      </div>
      <div class="kpi-val font-mono">
        <span class="val-num">{{ stats.avgRTT }}</span>
        <span class="val-unit">ms</span>
      </div>
    </div>

    <!-- 极值区间 (Min / Max) -->
    <div class="kpi-card">
      <div class="kpi-header">
        <span class="kpi-title">极值区间 (Min / Max)</span>
      </div>
      <div class="kpi-val font-mono">
        <span class="val-sub">{{ stats.minRTT }}ms</span>
        <span class="val-sep">/</span>
        <span class="val-sub">{{ stats.maxRTT }}ms</span>
      </div>
    </div>

    <!-- 网络抖动 (Jitter) -->
    <div class="kpi-card">
      <div class="kpi-header">
        <span class="kpi-title">网络抖动 (Jitter)</span>
      </div>
      <div class="kpi-val font-mono">
        <span class="val-num">{{ stats.jitter }}</span>
        <span class="val-unit">ms</span>
      </div>
    </div>

    <!-- 丢包率 (Packet Loss) -->
    <div class="kpi-card" :class="{ danger: Number(stats.lossRate) > 0 }">
      <div class="kpi-header">
        <span class="kpi-title">丢包率 (Packet Loss)</span>
        <span class="kpi-count-hint">{{ stats.received }}/{{ stats.sent }}</span>
      </div>
      <div class="kpi-val font-mono">
        <span class="val-num">{{ stats.lossRate }}</span>
        <span class="val-unit">%</span>
      </div>
    </div>
  </div>
</template>
