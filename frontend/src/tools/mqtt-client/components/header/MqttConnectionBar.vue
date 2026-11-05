<!-- MQTT 连接配置栏：Broker 地址/端口输入、快速预设下拉、Client ID 生成与连接控制按钮 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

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
  <div class="header-main-row">
    <!-- Broker 地址与协议 -->
    <div class="broker-input-group">
      <div class="protocol-select-wrap">
        <select v-model="config.protocol" :disabled="isConnected" class="field-select">
          <option value="tcp">tcp://</option>
          <option value="ssl">ssl://</option>
          <option value="ws">ws://</option>
          <option value="wss">wss://</option>
        </select>
      </div>
      <input
        v-model="config.broker"
        :disabled="isConnected"
        placeholder="Broker 主机名或 IP (如 broker.emqx.io)"
        class="field-input broker-host-input"
      />
      <span class="port-sep">:</span>
      <input
        v-model.number="config.port"
        :disabled="isConnected"
        placeholder="端口"
        class="field-input broker-port-input"
      />
    </div>

    <!-- 快速预设下拉 -->
    <div class="presets-dropdown-wrap">
      <select
        :disabled="isConnected"
        class="field-select preset-select"
        @change="(e) => {
          const p = brokerPresets.find(item => item.broker === e.target.value);
          if (p) emit('apply-preset', p);
          e.target.value = '';
        }"
      >
        <option value="" disabled selected>快捷预设 Broker</option>
        <option v-for="p in brokerPresets" :key="p.name" :value="p.broker">
          {{ p.name }} ({{ p.broker }}:{{ p.port }})
        </option>
      </select>
    </div>

    <!-- Client ID -->
    <div class="client-id-group">
      <span class="field-label">Client ID</span>
      <input
        v-model="config.clientId"
        :disabled="isConnected"
        placeholder="客户端唯一 ID"
        class="field-input client-id-input font-mono"
      />
      <button
        :disabled="isConnected"
        title="生成随机 Client ID"
        class="btn-random-id"
        type="button"
        @click="emit('randomize-client-id')"
      >
        <IconBase name="shuffle" :size="14" />
      </button>
    </div>

    <!-- 高级配置切换按钮 -->
    <button
      class="btn-secondary btn-advanced-toggle"
      :class="{ active: showAdvancedConfig }"
      type="button"
      @click="emit('toggle-advanced')"
    >
      <span>高级选项</span>
      <span class="arrow-icon">
        <IconBase :name="showAdvancedConfig ? 'chevron-up' : 'chevron-down'" :size="12" />
      </span>
    </button>

    <!-- 刷新状态按钮 (支持旋转动画与双重反馈) -->
    <button
      class="btn-secondary btn-refresh-status"
      :disabled="isRefreshing"
      title="刷新当前连接状态与收发统计"
      type="button"
      @click="emit('refresh-status')"
    >
      <IconBase
        name="refresh"
        :size="13"
        :class="{ 'spin-rotate': isRefreshing }"
      />
      <span>{{ isRefreshing ? '刷新中...' : '刷新' }}</span>
    </button>

    <!-- 连接 / 断开 主按钮与打开服务端按钮 -->
    <div class="action-buttons">
      <button
        v-if="!isConnected"
        :disabled="isConnecting"
        class="btn-primary btn-connect"
        type="button"
        @click="emit('connect')"
      >
        <span v-if="isConnecting" class="loading-spinner"></span>
        <span>{{ isConnecting ? '连接中...' : '连接 Broker' }}</span>
      </button>
      <button
        v-else
        class="btn-danger btn-disconnect"
        type="button"
        @click="emit('disconnect')"
      >
        断开连接
      </button>

      <button
        class="btn-secondary btn-open-server"
        title="拉起「MQTT 服务端」独立小窗口，便于与客户端并排分屏测试"
        type="button"
        @click="emit('open-server')"
      >
        <IconBase name="external-link" :size="13" />
        <span>打开服务端</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.action-buttons {
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn-open-server {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
}

.btn-refresh-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
}

.spin-rotate {
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
