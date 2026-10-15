<!-- 路由跳点追踪 (Traceroute) 组件：展示探测进度条、逐跳链路诊断表格、节点复制与一键快捷 Ping 探测 -->
<script setup>
defineProps({
  targetHost: {
    type: String,
    required: true,
  },
  traceTargetIP: {
    type: String,
    default: '',
  },
  mtrHops: {
    type: Array,
    required: true,
  },
  isTraceRunning: {
    type: Boolean,
    default: false,
  },
  traceProgress: {
    type: Number,
    default: 0,
  },
})

defineEmits(['switch-to-ping', 'copy-ip'])
</script>

<template>
  <section class="trace-view-section">
    <!-- 进度与摘要条 -->
    <div class="trace-status-bar">
      <div class="trace-summary-info">
        <span>目标主机: <strong class="font-mono text-highlight">{{ targetHost }}</strong></span>
        <span v-if="traceTargetIP">目标解析 IP: <strong class="font-mono text-accent">{{ traceTargetIP }}</strong></span>
        <span>已探测跳数: <strong>{{ mtrHops.length }}</strong> 跳</span>
      </div>

      <!-- 进度条 -->
      <div v-if="isTraceRunning" class="trace-progress-wrap">
        <div class="progress-bar-bg">
          <div class="progress-bar-fill" :style="{ width: `${traceProgress}%` }"></div>
        </div>
        <span class="progress-text font-mono">{{ traceProgress }}% 探测中...</span>
      </div>
    </div>

    <!-- MTR 跳点表格 -->
    <div class="trace-table-card">
      <div class="trace-table-wrap">
        <table class="mtr-table">
          <thead>
            <tr>
              <th style="width: 70px; text-align: center;">跳数</th>
              <th style="width: 220px;">节点 IP 地址</th>
              <th style="width: 200px;">反查主机名 / 域名</th>
              <th style="width: 110px; text-align: center;">丢包率 (Loss)</th>
              <th style="width: 100px;">当前延时</th>
              <th style="width: 90px;">最优 (Min)</th>
              <th style="width: 90px;">最差 (Max)</th>
              <th style="width: 100px; text-align: center;">状态</th>
              <th style="width: 130px; text-align: center;">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="mtrHops.length === 0">
              <td colspan="9" class="empty-table-cell">
                {{ isTraceRunning ? '正在逐跳探测网络路径节点...' : '点击上方「发起路由追踪」开始检测各跳节点时延与丢包率' }}
              </td>
            </tr>
            <tr
              v-for="hop in mtrHops"
              :key="hop.hop"
              :class="['mtr-row', { final: hop.isFinal, timeout: hop.status === 'TIMEOUT' }]"
            >
              <!-- 跳数 -->
              <td style="text-align: center;">
                <span class="hop-badge font-mono">{{ hop.hop }}</span>
              </td>

              <!-- IP 地址 -->
              <td>
                <div class="ip-cell font-mono">
                  <span :class="{ 'text-danger': hop.ip === '*', 'text-highlight': hop.ip !== '*' }">
                    {{ hop.ip === '*' ? '* (节点无响应/禁ICMP)' : hop.ip }}
                  </span>
                </div>
              </td>

              <!-- 主机名 -->
              <td class="hostname-cell text-dim font-mono">
                {{ hop.hostname || '-' }}
              </td>

              <!-- 丢包率 -->
              <td style="text-align: center;">
                <div class="loss-cell font-mono">
                  <span :class="['loss-text', { danger: Number(hop.lossRate) > 0 }]">
                    {{ hop.lossRate }}%
                  </span>
                </div>
              </td>

              <!-- 当前延时 -->
              <td class="font-mono">
                <span
                  v-if="hop.rttMs > 0"
                  :class="['rtt-chip', {
                    fast: hop.rttMs <= 50,
                    normal: hop.rttMs > 50 && hop.rttMs <= 150,
                    slow: hop.rttMs > 150
                  }]"
                >
                  {{ hop.rttMs }}ms
                </span>
                <span v-else class="text-dim">-</span>
              </td>

              <!-- 最优 -->
              <td class="font-mono text-dim">{{ hop.best }}</td>

              <!-- 最差 -->
              <td class="font-mono text-dim">{{ hop.worst }}</td>

              <!-- 状态徽章 -->
              <td style="text-align: center;">
                <span v-if="hop.isFinal" class="status-chip final">目标节点</span>
                <span v-else-if="hop.status === 'TIMEOUT'" class="status-chip timeout">节点超时</span>
                <span v-else class="status-chip ok">正常路由</span>
              </td>

              <!-- 快捷操作 -->
              <td style="text-align: center;">
                <div class="action-btn-row">
                  <button
                    v-if="hop.ip !== '*'"
                    type="button"
                    class="btn-icon-sub"
                    title="复制该节点 IP"
                    @click="$emit('copy-ip', hop.ip)"
                  >
                    复制
                  </button>
                  <button
                    v-if="hop.ip !== '*'"
                    type="button"
                    class="btn-icon-sub ping"
                    title="针对该中间跳点开启连续 Ping"
                    @click="$emit('switch-to-ping', hop.ip)"
                  >
                    Ping该点
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>
