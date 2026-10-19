<!-- 核心指标速览 4 格看板卡片组件（操作系统、CPU、RAM 内存与运行时间） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  sysData: {
    type: Object,
    required: true,
  },
  getMemoryStatusColor: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="metrics-grid">
    <!-- 卡片 1：操作系统 -->
    <div class="metric-card">
      <div class="metric-header">
        <div class="metric-title-wrap">
          <span class="metric-icon">
            <IconBase name="monitor" :size="16" />
          </span>
          <span class="metric-title">操作系统</span>
        </div>
      </div>
      <div class="metric-value font-mono">{{ sysData.os.caption }}</div>
      <div class="metric-sub">
        <span>主机: {{ sysData.os.hostname }}</span>
        <span>架构: {{ sysData.os.goarch }}</span>
      </div>
    </div>

    <!-- 卡片 2：CPU 处理器 -->
    <div class="metric-card">
      <div class="metric-header">
        <div class="metric-title-wrap">
          <span class="metric-icon">
            <IconBase name="cpu" :size="16" />
          </span>
          <span class="metric-title">处理器 (CPU)</span>
        </div>
      </div>
      <div class="metric-value font-mono">{{ sysData.cpu.logicalCores }} 逻辑核心</div>
      <div class="metric-sub truncate" :title="sysData.cpu.model">
        {{ sysData.cpu.model }}
      </div>
    </div>

    <!-- 卡片 3：内存使用 -->
    <div class="metric-card">
      <div class="metric-header">
        <div class="metric-title-wrap">
          <span class="metric-icon">
            <IconBase name="activity" :size="16" />
          </span>
          <span class="metric-title">RAM 内存使用率</span>
        </div>
        <span
          class="metric-badge"
          :style="{ background: getMemoryStatusColor(sysData.memory.usedPercent) }"
        >
          {{ sysData.memory.usedPercent }}%
        </span>
      </div>
      <div class="metric-progress-bar">
        <div
          class="progress-fill"
          :style="{
            width: sysData.memory.usedPercent + '%',
            background: getMemoryStatusColor(sysData.memory.usedPercent)
          }"
        ></div>
      </div>
      <div class="metric-sub">
        <span>已用: {{ sysData.memory.usedMB }} MB</span>
        <span>总量: {{ sysData.memory.totalMB }} MB</span>
      </div>
    </div>

    <!-- 卡片 4：运行时间 -->
    <div class="metric-card">
      <div class="metric-header">
        <div class="metric-title-wrap">
          <span class="metric-icon">
            <IconBase name="clock" :size="16" />
          </span>
          <span class="metric-title">系统持续运行时间</span>
        </div>
      </div>
      <div class="metric-value text-green">{{ sysData.os.uptimeText }}</div>
      <div class="metric-sub">
        <span>本次开机: {{ sysData.os.bootTimeText }}</span>
      </div>
    </div>
  </div>
</template>
