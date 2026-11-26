<!-- WsServerPanel.vue: WebSocket 本地 Mock 服务端控制条、客户端列表与广播发送面板 -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  config: { type: Object, required: true },
  server: { type: Object, required: true },
  sendState: { type: Object, required: true },
  isStarting: { type: Boolean, default: false },
  isSending: { type: Boolean, default: false },
})

const emit = defineEmits([
  'start',
  'stop',
  'send',
  'kick',
  'format-json',
  'compact-json',
])

function handleKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    emit('send')
  }
}
</script>

<template>
  <div class="ws-server-panel">
    <!-- 服务端配置卡片 -->
    <div class="ws-conn-card">
      <div class="server-fields-row">
        <!-- 监听 Host -->
        <div class="field-item host-field">
          <span class="field-prefix">主机</span>
          <input
            v-model="config.host"
            :disabled="server.running"
            class="ws-input"
            placeholder="0.0.0.0"
          />
        </div>

        <!-- 监听 端口 -->
        <div class="field-item port-field">
          <span class="field-prefix">端口</span>
          <input
            v-model.number="config.port"
            :disabled="server.running"
            type="number"
            min="1"
            max="65535"
            class="ws-input"
            placeholder="8080"
          />
        </div>

        <!-- 挂载路径 -->
        <div class="field-item path-field">
          <span class="field-prefix">路径</span>
          <input
            v-model="config.path"
            :disabled="server.running"
            class="ws-input"
            placeholder="/ws"
          />
        </div>
      </div>

      <!-- 启动 / 停止 满宽对齐操作栏（对齐 TcpServerPanel 视觉规范） -->
      <div class="server-action-row">
        <button
          v-if="!server.running"
          class="ws-btn-primary start-btn"
          type="button"
          :disabled="isStarting || !config.port"
          @click="emit('start')"
        >
          <IconBase :name="isStarting ? 'refresh' : 'play'" :size="15" :class="{ spinning: isStarting }" />
          <span>{{ isStarting ? '启动中...' : '启动 WebSocket 服务' }}</span>
        </button>

        <button
          v-else
          class="ws-btn-danger stop-btn"
          type="button"
          @click="emit('stop')"
        >
          <IconBase name="square" :size="15" />
          <span>停止 WebSocket 服务</span>
        </button>
      </div>

      <!-- 服务端状态横条 -->
      <div class="conn-status-bar">
        <div class="status-indicator">
          <span class="status-dot" :class="{ online: server.running }"></span>
          <span class="status-label">
            {{ server.running ? '运行中' : '未启动' }}
          </span>
          <span v-if="server.running" class="listen-tag">
            监听: ws://{{ server.listenAddr }}{{ server.path }}
          </span>
          <span v-if="server.running" class="clients-tag">
            当前在线: {{ server.clientCount }} 个客户端
          </span>
        </div>

        <div v-if="server.lastError" class="error-strip" :title="server.lastError">
          <IconBase name="alert" :size="14" />
          <span>{{ server.lastError }}</span>
        </div>

        <div class="stats-group">
          <div class="stat-pill tx">
            <span class="stat-k">发送 TX:</span>
            <span class="stat-v">{{ server.txCount }} 次</span>
          </div>
          <div class="stat-pill rx">
            <span class="stat-k">接收 RX:</span>
            <span class="stat-v">{{ server.rxCount }} 次</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 客户端在线列表横向展示条 (当有客户端时) -->
    <div v-if="server.running && server.clients.length > 0" class="server-clients-strip">
      <div class="strip-header">
        <span class="strip-title">已连客户端列表 ({{ server.clients.length }})</span>
      </div>
      <div class="client-cards-scroll">
        <div v-for="c in server.clients" :key="c.id" class="client-card">
          <div class="client-card-info">
            <span class="client-id-badge">{{ c.id }}</span>
            <span class="client-addr" :title="c.remoteAddr">{{ c.remoteAddr }}</span>
            <span class="client-time">连入 {{ (c.connectedAt || '').split(' ')[1] || c.connectedAt }}</span>
          </div>
          <button
            class="ws-btn-icon-square kick-btn"
            type="button"
            title="断开此客户端"
            @click="emit('kick', c.id)"
          >
            <IconBase name="close" :size="12" />
          </button>
        </div>
      </div>
    </div>

    <!-- 发送区卡片 -->
    <div class="ws-send-card">
      <div class="send-toolbar">
        <div class="toolbar-left">
          <!-- 广播目标下拉选择 -->
          <span class="toolbar-label">推送目标:</span>
          <select v-model="sendState.targetClient" class="ws-select target-select">
            <option value="all">所有在线客户端 (广播群发)</option>
            <option v-for="c in server.clients" :key="c.id" :value="c.id">
              {{ c.id }} ({{ c.remoteAddr }})
            </option>
          </select>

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
        </div>
      </div>

      <div class="send-input-wrap">
        <textarea
          v-model="sendState.data"
          class="ws-textarea send-textarea"
          :placeholder="sendState.dataType === 'hex' ? '输入 Hex 字节流，空格分隔 (如: 01 03 00 00 00 02 C4 0B)' : '输入要推送给客户端的文本或 JSON 报文...'"
          rows="4"
          @keydown="handleKeydown"
        ></textarea>
      </div>

      <div class="send-footer-bar">
        <span class="shortcut-tip">提示：按 Ctrl+Enter 快速发送</span>

        <button
          class="ws-btn-primary send-submit-btn"
          type="button"
          :disabled="!server.running || isSending || !sendState.data.trim() || (sendState.targetClient !== 'all' && !server.clients.some(c => c.id === sendState.targetClient))"
          @click="emit('send')"
        >
          <IconBase :name="isSending ? 'refresh' : 'send'" :size="14" :class="{ spinning: isSending }" />
          <span>{{ isSending ? '推送中...' : (sendState.targetClient === 'all' ? '广播发送' : '单播推送') }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

