<!-- MQTT 顶部连接配置卡片：负责 Broker 协议/地址/端口输入、Client ID 随机生成、高级配置折叠与连接状态控制 -->
<script setup>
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

const emit = defineEmits([
  'toggle-advanced',
  'randomize-client-id',
  'apply-preset',
  'connect',
  'disconnect',
  'refresh-status',
])
</script>

<template>
  <header class="top-card">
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
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="3" width="18" height="18" rx="4" ry="4"/>
            <circle cx="8" cy="8" r="1.6" fill="currentColor"/>
            <circle cx="16" cy="8" r="1.6" fill="currentColor"/>
            <circle cx="12" cy="12" r="1.6" fill="currentColor"/>
            <circle cx="8" cy="16" r="1.6" fill="currentColor"/>
            <circle cx="16" cy="16" r="1.6" fill="currentColor"/>
          </svg>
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
        <span class="arrow-icon">{{ showAdvancedConfig ? '▲' : '▼' }}</span>
      </button>

      <!-- 刷新状态按钮 (按规范第八点支持旋转动画与双重反馈) -->
      <button
        class="btn-secondary btn-refresh-status"
        :disabled="isRefreshing"
        title="刷新当前连接状态与收发统计"
        type="button"
        @click="emit('refresh-status')"
      >
        <svg
          class="tool-svg-icon"
          :class="{ 'spin-rotate': isRefreshing }"
          viewBox="0 0 24 24"
          width="13"
          height="13"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
        >
          <path d="M21.5 2v6h-6M21.34 15.57a10 10 0 1 1-.57-8.38l5.67-5.19" />
        </svg>
        <span>{{ isRefreshing ? '刷新中...' : '刷新' }}</span>
      </button>

      <!-- 连接 / 断开 主按钮 -->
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
      </div>
    </div>

    <!-- 展开的高级连接设置抽屉 -->
    <div v-if="showAdvancedConfig" class="advanced-drawer">
      <div class="advanced-grid">
        <div class="advanced-col">
          <div class="sub-section-title">安全鉴权认证</div>
          <div class="form-row">
            <label class="form-label">Username:</label>
            <input
              v-model="config.username"
              :disabled="isConnected"
              placeholder="留空即匿名访问"
              class="field-input"
            />
          </div>
          <div class="form-row">
            <label class="form-label">Password:</label>
            <input
              v-model="config.password"
              :disabled="isConnected"
              type="password"
              placeholder="访问密码"
              class="field-input"
            />
          </div>
          <div class="checkbox-row">
            <label class="checkbox-label">
              <input
                v-model="config.tlsInsecure"
                :disabled="isConnected"
                type="checkbox"
              />
              <span>忽略 TLS/SSL 证书校验 (InsecureSkipVerify)</span>
            </label>
          </div>
        </div>

        <div class="advanced-col">
          <div class="sub-section-title">连接保持与重连</div>
          <div class="form-row">
            <label class="form-label">Keep Alive:</label>
            <div class="input-with-unit">
              <input
                v-model.number="config.keepAlive"
                :disabled="isConnected"
                type="number"
                class="field-input"
              />
              <span class="unit-text">秒</span>
            </div>
          </div>
          <div class="checkbox-row">
            <label class="checkbox-label">
              <input
                v-model="config.cleanSession"
                :disabled="isConnected"
                type="checkbox"
              />
              <span>清理会话 (Clean Session)</span>
            </label>
            <label class="checkbox-label">
              <input
                v-model="config.autoReconnect"
                :disabled="isConnected"
                type="checkbox"
              />
              <span>断网自动重连 (Auto Reconnect)</span>
            </label>
          </div>
        </div>

        <div class="advanced-col will-col">
          <div class="sub-section-title">
            <label class="checkbox-label title-checkbox">
              <input
                v-model="config.willEnabled"
                :disabled="isConnected"
                type="checkbox"
              />
              <span>启用遗嘱消息 (Last Will & Testament)</span>
            </label>
          </div>
          <div :class="{ disabled: !config.willEnabled }">
            <div class="form-row">
              <label class="form-label">遗嘱主题:</label>
              <input
                v-model="config.willTopic"
                :disabled="isConnected || !config.willEnabled"
                placeholder="如 status/offline"
                class="field-input font-mono"
              />
            </div>
            <div class="form-row">
              <label class="form-label">遗嘱载荷:</label>
              <input
                v-model="config.willPayload"
                :disabled="isConnected || !config.willEnabled"
                placeholder="遗嘱消息内容"
                class="field-input"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 连接状态与统计指标条 -->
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
  </header>
</template>

<style scoped>
.tool-svg-icon {
  flex-shrink: 0;
  display: inline-block;
  vertical-align: middle;
}
.btn-refresh-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
}
</style>
