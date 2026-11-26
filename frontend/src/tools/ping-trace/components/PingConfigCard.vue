<!-- 顶部配置与控制卡片组件：负责目标主机输入、协议端口选择、探测间隔/超时设置与快捷目标预设 -->
<script setup>
defineProps({
  targetHost: {
    type: String,
    required: true,
  },
  activeTab: {
    type: String,
    required: true,
  },
  protocol: {
    type: String,
    required: true,
  },
  tcpPort: {
    type: [Number, String],
    required: true,
  },
  pingInterval: {
    type: Number,
    required: true,
  },
  timeoutMs: {
    type: Number,
    required: true,
  },
  isPingRunning: {
    type: Boolean,
    default: false,
  },
  isTraceRunning: {
    type: Boolean,
    default: false,
  },
  pingHistoryLength: {
    type: Number,
    default: 0,
  },
  quickPresets: {
    type: Array,
    default: () => [],
  },
})

defineEmits([
  'update:targetHost',
  'update:activeTab',
  'update:protocol',
  'update:tcpPort',
  'update:pingInterval',
  'update:timeoutMs',
  'toggle-ping',
  'clear-ping',
  'copy-ping-report',
  'export-ping-csv',
  'start-trace',
  'stop-trace',
  'apply-preset',
])
</script>

<template>
  <section class="control-panel">
    <div class="control-row">
      <!-- 目标主机输入 -->
      <div class="host-input-wrap">
        <span class="input-prefix">目标主机:</span>
        <input
          :value="targetHost"
          type="text"
          placeholder="输入 IP 或域名，如 223.5.5.5 或 baidu.com"
          class="host-input font-mono"
          @input="$emit('update:targetHost', $event.target.value)"
          @keydown.enter="activeTab === 'ping' ? $emit('toggle-ping') : $emit('start-trace')"
        />
      </div>

      <!-- 模式切换：Ping / Traceroute -->
      <div class="tab-pill-group">
        <button
          type="button"
          :class="['tab-pill-btn', { active: activeTab === 'ping' }]"
          @click="$emit('update:activeTab', 'ping')"
        >
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M22 12h-4l-3 9L9 3l-3 9H2"></path>
          </svg>
          <span>Ping</span>
        </button>
        <button
          type="button"
          :class="['tab-pill-btn', { active: activeTab === 'trace' }]"
          @click="$emit('update:activeTab', 'trace')"
        >
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="10"></circle>
            <polygon points="16.24 7.76 14.12 14.12 7.76 16.24 9.88 9.88 16.24 7.76"></polygon>
          </svg>
          <span>路由追踪</span>
        </button>
      </div>

      <!-- 协议选择 -->
      <div class="segment-group">
        <button
          type="button"
          :class="['segment-btn', { active: protocol === 'icmp' }]"
          title="ICMP 原生 Ping 探测"
          @click="$emit('update:protocol', 'icmp')"
        >
          ICMP
        </button>
        <button
          type="button"
          :class="['segment-btn', { active: protocol === 'tcp' }]"
          title="TCP 端口连接时延探测（适用于主机禁 ping 场景）"
          @click="$emit('update:protocol', 'tcp')"
        >
          TCP
        </button>
      </div>

      <!-- TCP 端口输入 -->
      <div v-if="protocol === 'tcp'" class="port-input-wrap">
        <span class="sub-label">端口:</span>
        <input
          :value="tcpPort"
          type="number"
          min="1"
          max="65535"
          placeholder="80"
          class="port-input font-mono"
          @input="($event.target.value !== '' && $emit('update:tcpPort', Math.min(65535, Math.max(1, Number($event.target.value) || 80))))"
          @change="$emit('update:tcpPort', Math.min(65535, Math.max(1, Number($event.target.value) || 80)))"
        />
      </div>

      <!-- Ping 间隔选择 -->
      <div v-if="activeTab === 'ping'" class="option-select-wrap">
        <span class="sub-label">间隔:</span>
        <select
          :value="pingInterval"
          class="option-select"
          @change="$emit('update:pingInterval', Number($event.target.value))"
        >
          <option :value="500">0.5秒</option>
          <option :value="1000">1.0秒</option>
          <option :value="2000">2.0秒</option>
          <option :value="3000">3.0秒</option>
        </select>
      </div>

      <!-- 超时设置 -->
      <div class="option-select-wrap">
        <span class="sub-label">超时:</span>
        <select
          :value="timeoutMs"
          class="option-select"
          @change="$emit('update:timeoutMs', Number($event.target.value))"
        >
          <option :value="800">800ms</option>
          <option :value="1200">1.2s</option>
          <option :value="2000">2.0s</option>
          <option :value="3000">3.0s</option>
        </select>
      </div>

      <!-- 操作按钮组 -->
      <div class="action-buttons">
        <!-- Ping 模式按钮 -->
        <template v-if="activeTab === 'ping'">
          <button
            type="button"
            :class="['btn-action-primary', { running: isPingRunning }]"
            @click="$emit('toggle-ping')"
          >
            <span v-if="isPingRunning" class="btn-pulse-dot"></span>
            <span>{{ isPingRunning ? '暂停探测' : '开始探测' }}</span>
          </button>
          <button
            type="button"
            class="btn-action-ghost"
            title="清空历史探测数据"
            @click="$emit('clear-ping')"
          >
            清空
          </button>
          <button
            type="button"
            class="btn-action-ghost"
            title="复制诊断报告到剪贴板"
            :disabled="pingHistoryLength === 0"
            @click="$emit('copy-ping-report')"
          >
            复制
          </button>
          <button
            type="button"
            class="btn-action-ghost"
            title="导出 CSV 文件"
            :disabled="pingHistoryLength === 0"
            @click="$emit('export-ping-csv')"
          >
            导出
          </button>
        </template>

        <!-- Traceroute 模式按钮 -->
        <template v-else>
          <button
            v-if="!isTraceRunning"
            type="button"
            class="btn-action-primary"
            @click="$emit('start-trace')"
          >
            发起追踪
          </button>
          <button
            v-else
            type="button"
            class="btn-action-danger"
            @click="$emit('stop-trace')"
          >
            停止追踪
          </button>
        </template>
      </div>
    </div>

    <!-- 常用预设目标快速点击行 -->
    <div class="presets-row">
      <span class="preset-label">快捷目标:</span>
      <div class="preset-chips">
        <button
          v-for="p in quickPresets"
          :key="p.host"
          type="button"
          :class="['preset-chip', { active: targetHost.trim() === p.host }]"
          @click="$emit('apply-preset', p)"
        >
          {{ p.label }} ({{ p.host }})
        </button>
      </div>
    </div>
  </section>
</template>
