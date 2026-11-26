<!-- TcpClientPanel.vue: TCP 客户端连接参数配置、建立/断开连接、数据发送与定时循环发送器 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  client: {
    type: Object,
    required: true,
  },
  clientError: {
    type: String,
    default: '',
  },
  actionType: {
    type: String,
    default: '',
  },
  runnerRunning: {
    type: Boolean,
    default: false,
  },
  formatBytes: {
    type: Function,
    required: true,
  },
})

defineEmits([
  'connect',
  'disconnect',
  'send',
  'toggle-auto-send',
  'load-template',
  'clear-error',
])
</script>

<template>
  <div class="card-box tcp-client-card">
    <h3 class="card-title">
      <IconBase name="globe" :size="16" />
      <span>远程 Socket 连接参数</span>
    </h3>
    <div class="form-row">
      <div class="form-item flex-2">
        <label class="form-label">远程主机 (Host)</label>
        <input
          v-model="client.host"
          class="styled-input"
          placeholder="如 127.0.0.1 或 domain.com"
          :disabled="client.connected || runnerRunning"
        />
      </div>
      <div class="form-item flex-1">
        <label class="form-label">端口号 (Port)</label>
        <input
          v-model.number="client.port"
          type="number"
          class="styled-input"
          placeholder="8080"
          min="1"
          max="65535"
          :disabled="client.connected || runnerRunning"
        />
      </div>
    </div>

    <div class="action-btn-row">
      <button
        v-if="!client.connected"
        class="primary-btn flex-1"
        :disabled="runnerRunning"
        @click="$emit('connect')"
      >
        <span v-if="actionType === 'connect'" class="btn-inline-content">
          <span class="spin-ring-sm"></span>
          <span>正在建立连接...</span>
        </span>
        <span v-else class="btn-inline-content">
          <IconBase name="plug" :size="14" />
          <span>建立 TCP 连接</span>
        </span>
      </button>
      <button
        v-else
        class="danger-btn flex-1"
        :disabled="runnerRunning"
        @click="$emit('disconnect')"
      >
        <span v-if="actionType === 'disconnect'" class="btn-inline-content">
          <span class="spin-ring-sm"></span>
          <span>正在断开连接...</span>
        </span>
        <span v-else class="btn-inline-content">
          <IconBase name="close" :size="13" />
          <span>断开 TCP 连接</span>
        </span>
      </button>
    </div>

    <!-- 即时错误反馈条 -->
    <div v-if="clientError" class="alert-box error-alert">
      <IconBase name="close" :size="14" class="alert-icon" />
      <span class="alert-msg">{{ clientError }}</span>
      <button class="alert-close" @click="$emit('clear-error')">
        <IconBase name="close" :size="12" />
      </button>
    </div>

    <!-- 提示条 -->
    <div v-if="!client.connected && !clientError" class="tip-box">
      <IconBase name="sparkle" :size="13" class="tip-icon" />
      <span>提示：测试本地 TCP 通信时，可先切换到「TCP 服务端」标签开启监听，再发起连接。</span>
    </div>

    <div v-if="client.connected" class="conn-info-bar">
      <span>状态: <strong class="text-online">已建立连接</strong></span>
      <span class="info-tag">本地端口: {{ client.localAddr.split(':').pop() }}</span>
      <span class="info-tag">RX: {{ formatBytes(client.rxBytes) }} / TX: {{ formatBytes(client.txBytes) }}</span>
    </div>

    <hr class="divider" />

    <!-- 发送参数配置 -->
    <h3 class="card-title">
      <IconBase name="send" :size="16" />
      <span>客户端数据发送</span>
    </h3>

    <div class="send-options-bar">
      <div class="format-radios">
        <label class="radio-label">
          <input v-model="client.dataType" type="radio" value="text" /> UTF-8 文本
        </label>
        <label class="radio-label">
          <input v-model="client.dataType" type="radio" value="hex" /> HEX 十六进制
        </label>
      </div>

      <label v-if="client.dataType !== 'hex'" class="checkbox-label">
        <input v-model="client.appendCrlf" type="checkbox" /> 追加 \r\n
      </label>
    </div>

    <div class="template-chips">
      <span class="chip-title">快捷模版:</span>
      <button class="ghost micro-btn" @click="$emit('load-template', 'text', 'Ping')">Ping</button>
      <button class="ghost micro-btn" @click="$emit('load-template', 'text', 'GET / HTTP/1.1\r\nHost: localhost\r\n\r\n')">HTTP GET</button>
      <button class="ghost micro-btn" @click="$emit('load-template', 'hex', '01 03 00 00 00 02 C4 0B')">Modbus HEX</button>
    </div>

    <textarea
      v-model="client.sendText"
      class="styled-textarea"
      rows="4"
      placeholder="请输入要发送的内容... (HEX模式下格式如: 48 65 6c 6c 6f)"
    ></textarea>

    <div class="send-bottom-bar">
      <div class="auto-send-group">
        <label class="checkbox-label">
          <input :checked="client.autoSend" type="checkbox" @change="$emit('toggle-auto-send')" />
          定时循环发送
        </label>
        <input
          v-model.number="client.autoSendInterval"
          type="number"
          class="number-input"
          min="100"
          step="100"
          :disabled="client.autoSend"
        />
        <span class="unit-text">ms</span>
      </div>

      <button
        class="accent-btn"
        :disabled="!client.connected || runnerRunning"
        @click="$emit('send')"
      >
        <span class="btn-inline-content">
          <IconBase name="send" :size="13" />
          <span>发送数据</span>
        </span>
      </button>
    </div>
  </div>
</template>
