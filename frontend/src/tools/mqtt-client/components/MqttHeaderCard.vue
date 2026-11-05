<!-- MQTT 顶部连接配置卡片：负责 Broker 协议/地址/端口输入、Client ID 随机生成、高级配置折叠与连接状态控制 -->
<script setup>
import MqttConnectionBar from './header/MqttConnectionBar.vue'
import MqttAdvancedDrawer from './header/MqttAdvancedDrawer.vue'
import MqttMetricsBar from './header/MqttMetricsBar.vue'

defineProps({
  config: {
    type: Object,
    required: true,
  },
  brokerPresets: {
    type: Array,
    required: true,
  },
  showAdvancedConfig: {
    type: Boolean,
    default: false,
  },
  isConnecting: {
    type: Boolean,
    default: false,
  },
  isConnected: {
    type: Boolean,
    default: false,
  },
  isRefreshing: {
    type: Boolean,
    default: false,
  },
  brokerURL: {
    type: String,
    required: true,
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

const emit = defineEmits([
  'toggle-advanced',
  'randomize-client-id',
  'apply-preset',
  'connect',
  'disconnect',
  'refresh-status',
  'open-server',
])
</script>

<template>
  <header class="top-card">
    <!-- 主连接配置行 -->
    <MqttConnectionBar
      :config="config"
      :broker-presets="brokerPresets"
      :show-advanced-config="showAdvancedConfig"
      :is-connecting="isConnecting"
      :is-connected="isConnected"
      :is-refreshing="isRefreshing"
      @toggle-advanced="emit('toggle-advanced')"
      @randomize-client-id="emit('randomize-client-id')"
      @apply-preset="(p) => emit('apply-preset', p)"
      @connect="emit('connect')"
      @disconnect="emit('disconnect')"
      @refresh-status="emit('refresh-status')"
      @open-server="emit('open-server')"
    />

    <!-- 展开的高级连接设置抽屉 -->
    <MqttAdvancedDrawer
      v-if="showAdvancedConfig"
      :config="config"
      :is-connected="isConnected"
    />

    <!-- 连接状态与统计指标条 -->
    <MqttMetricsBar
      :is-connected="isConnected"
      :broker-u-r-l="brokerURL"
      :server-uptime-sec="serverUptimeSec"
      :subscriptions-count="subscriptionsCount"
      :stats="stats"
      :format-uptime="formatUptime"
      :format-bytes="formatBytes"
    />
  </header>
</template>
