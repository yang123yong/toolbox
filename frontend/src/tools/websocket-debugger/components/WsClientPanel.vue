<!-- WsClientPanel.vue: WebSocket 客户端连接控制条与数据发送面板 -->
<script setup>
import { computed, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  config: { type: Object, required: true },
  client: { type: Object, required: true },
  sendState: { type: Object, required: true },
  presets: { type: Array, required: true },
  isConnecting: { type: Boolean, default: false },
  isSending: { type: Boolean, default: false },
})

const emit = defineEmits([
  'connect',
  'disconnect',
  'send',
  'send-ping',
  'apply-preset',
  'format-json',
  'compact-json',
  'open-settings',
])

function handleKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    emit('send')
  }
}
</script>

<template>
  <div class="ws-client-panel">
    <!-- 顶部连接配置卡片 -->
    <div class="ws-conn-card">
      <div class="conn-main-row">
        <!-- 预设选择器 -->
        <div class="preset-dropdown-wrap">
          <select
            :disabled="client.connected"
            class="ws-select preset-select"
            @change="emit('apply-preset', presets[$event.target.selectedIndex - 1])"
          >
            <option value="" disabled selected>快速预设...</option>
            <option v-for="(p, idx) in presets" :key="idx" :value="p.url">
              {{ p.label }}
            </option>
          </select>
        </div>

        <!-- 目标 URL 输入框 -->
        <div class="url-input-wrap">
          <input
            v-model="config.url"
            :disabled="client.connected"
            class="ws-input url-input"
            placeholder="输入 WebSocket 服务端地址 (如 ws://127.0.0.1:8080/ws 或 wss://...)"
          />
        </div>

        <!-- 高级设置按钮 (Headers/Heartbeat) -->
        <button
          class="ws-btn-subtle"
          :class="{ active: config.headers?.length > 0 || config.heartbeatType !== 'none' }"
          type="button"
          title="握手头与心跳高级设置"
          @click="emit('open-settings')"
        >
          <IconBase name="settings" :size="15" />
          <span>高级设置</span>
          <span v-if="config.headers?.length > 0" class="badge-dot"></span>
        </button>

        <!-- 连接 / 断开 控制按钮 -->
        <button
          v-if="!client.connected"
          class="ws-btn-primary connect-btn"
          type="button"
          :disabled="isConnecting || !config.url.trim()"
          @click="emit('connect')"
        >
          <IconBase :name="isConnecting ? 'refresh' : 'play'" :size="15" :class="{ spinning: isConnecting }" />
          <span>{{ isConnecting ? '正在连接...' : '建立连接' }}</span>
        </button>

        <button
          v-else
          class="ws-btn-danger disconnect-btn"
          type="button"
          @click="emit('disconnect')"
        >
          <IconBase name="close" :size="15" />
          <span>断开连接</span>
        </button>
      </div>

      <!-- 连接状态与统计横条 -->
      <div class="conn-status-bar">
        <div class="status-indicator">
          <span class="status-dot" :class="{ online: client.connected }"></span>
          <span class="status-label">
            {{ client.connected ? '已连接' : '未连接' }}
          </span>
          <span v-if="client.connected && client.handshakeLatencyMs" class="latency-tag">
            握手 {{ client.handshakeLatencyMs }}ms
          </span>
          <span v-if="client.connected && client.localAddr" class="local-addr-tag">
            本机: {{ client.localAddr }}
          </span>
        </div>

        <div v-if="client.lastError" class="error-strip" :title="client.lastError">
          <IconBase name="alert" :size="14" />
          <span>{{ client.lastError }}</span>
        </div>

        <div class="stats-group">
          <div class="stat-pill tx">
            <span class="stat-k">发送 TX:</span>
            <span class="stat-v">{{ client.txCount }} 次</span>
          </div>
          <div class="stat-pill rx">
            <span class="stat-k">接收 RX:</span>
            <span class="stat-v">{{ client.rxCount }} 次</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 发送区卡片 -->
    <div class="ws-send-card">
      <div class="send-toolbar">
        <div class="toolbar-left">
          <span class="toolbar-label">发送载荷</span>
          <div class="data-type-toggle">
            <label class="type-radio" :class="{ active: sendState.dataType === 'text' }">
              <input v-model="sendState.dataType" type="radio" value="text" />
              <span>文本 / JSON</span>
            </label>
            <label class="type-radio" :class="{ active: sendState.dataType === 'hex' }">
              <input v-model="sendState.dataType" type="radio" value="hex" />
              <span>十六进制 (Hex)</span>
            </label>
          </div>

          <button
            v-if="sendState.dataType === 'text'"
            class="ws-btn-mini"
            type="button"
            title="美化 JSON 格式"
            @click="emit('format-json')"
          >
            <span>美化 JSON</span>
          </button>
          <button
            v-if="sendState.dataType === 'text'"
            class="ws-btn-mini"
            type="button"
            title="压缩单行"
            @click="emit('compact-json')"
          >
            <span>压缩</span>
          </button>
        </div>

        <div class="toolbar-right">
          <label class="auto-clear-toggle">
            <input v-model="sendState.autoClearOnSend" type="checkbox" />
            <span>发送后清空</span>
          </label>
          <button
            class="ws-btn-subtle mini-ping-btn"
            type="button"
            :disabled="!client.connected"
            title="发送底层标准 Ping 帧检测存活"
            @click="emit('send-ping')"
          >
            <IconBase name="activity" :size="13" />
            <span>发送 Ping 帧</span>
          </button>
        </div>
      </div>

      <div class="send-input-wrap">
        <textarea
          v-model="sendState.data"
          class="ws-textarea send-textarea"
          :placeholder="sendState.dataType === 'hex' ? '输入 Hex 字节流，空格分隔 (如: 01 03 00 00 00 02 C4 0B)' : '输入要发送的文本或 JSON 数据...'"
          rows="4"
          @keydown="handleKeydown"
        ></textarea>
      </div>

      <div class="send-footer-bar">
        <span class="shortcut-tip">提示：按 Ctrl+Enter 快速发送</span>

        <button
          class="ws-btn-primary send-submit-btn"
          type="button"
          :disabled="!client.connected || isSending || !sendState.data.trim()"
          @click="emit('send')"
        >
          <IconBase :name="isSending ? 'refresh' : 'send'" :size="14" :class="{ spinning: isSending }" />
          <span>{{ isSending ? '发送中...' : '发送数据' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

