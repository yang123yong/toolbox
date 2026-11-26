<!-- TcpServerPanel.vue: TCP 服务端监听配置、服务启停、连入客户端连接管理及数据单发广播 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  server: {
    type: Object,
    required: true,
  },
  serverError: {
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
  'start',
  'stop',
  'send',
  'kick',
  'clear-error',
])
</script>

<template>
  <div class="card-box tcp-server-card">
    <h3 class="card-title">
      <IconBase name="server" :size="16" />
      <span>TCP 服务端监听配置</span>
    </h3>
    <div class="form-row">
      <div class="form-item flex-2">
        <label class="form-label">监听地址 (Host)</label>
        <select v-model="server.host" class="styled-select" :disabled="server.running || runnerRunning">
          <option value="0.0.0.0">0.0.0.0 (所有局域网网卡)</option>
          <option value="127.0.0.1">127.0.0.1 (仅本机 Loopback)</option>
        </select>
      </div>
      <div class="form-item flex-1">
        <label class="form-label">端口号 (Port)</label>
        <input
          v-model.number="server.port"
          type="number"
          class="styled-input"
          placeholder="9000"
          min="1"
          max="65535"
          :disabled="server.running || runnerRunning"
        />
      </div>
    </div>

    <div class="action-btn-row">
      <button
        v-if="!server.running"
        class="primary-btn flex-1"
        :disabled="runnerRunning"
        @click="$emit('start')"
      >
        <span v-if="actionType === 'start-server'" class="btn-inline-content">
          <span class="spin-ring-sm"></span>
          <span>正在开启监听...</span>
        </span>
        <span v-else class="btn-inline-content">
          <IconBase name="plug" :size="14" />
          <span>开启 TCP 监听服务</span>
        </span>
      </button>
      <button
        v-else
        class="danger-btn flex-1"
        :disabled="runnerRunning"
        @click="$emit('stop')"
      >
        <span v-if="actionType === 'stop-server'" class="btn-inline-content">
          <span class="spin-ring-sm"></span>
          <span>正在停止服务...</span>
        </span>
        <span v-else class="btn-inline-content">
          <IconBase name="close" :size="13" />
          <span>停止 TCP 监听服务</span>
        </span>
      </button>
    </div>

    <!-- 即时错误反馈条 -->
    <div v-if="serverError" class="alert-box error-alert">
      <IconBase name="close" :size="14" class="alert-icon" />
      <span class="alert-msg">{{ serverError }}</span>
      <button class="alert-close" @click="$emit('clear-error')">
        <IconBase name="close" :size="12" />
      </button>
    </div>

    <!-- 已连接客户端列表 -->
    <div class="clients-section">
      <div class="clients-header">
        <span>连入客户端列表 ({{ server.clients.length }} 个)</span>
        <span class="info-tag">RX: {{ formatBytes(server.rxBytes) }} / TX: {{ formatBytes(server.txBytes) }}</span>
      </div>

      <div v-if="server.clients.length === 0" class="empty-clients">
        {{ server.running ? '服务在 ' + (server.localAddr || server.port) + ' 监听中，暂无连入客户端' : '服务未启动' }}
      </div>

      <div v-else class="clients-table-wrapper">
        <table class="clients-table">
          <thead>
            <tr>
              <th>远程 IP 与端口</th>
              <th>连接时间</th>
              <th>接收 / 发送</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in server.clients" :key="c.id">
              <td class="font-mono">{{ c.remoteAddr }}</td>
              <td>{{ c.connTime }}</td>
              <td class="font-mono text-dim">
                {{ formatBytes(c.rxBytes) }} / {{ formatBytes(c.txBytes) }}
              </td>
              <td>
                <button class="ghost micro-btn text-danger" @click="$emit('kick', c.id)">剔除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <hr class="divider" />

    <!-- 服务端发送配置 -->
    <h3 class="card-title">
      <IconBase name="send" :size="16" />
      <span>向客户端推送数据</span>
    </h3>

    <div class="form-item">
      <label class="form-label">发送目标客户端</label>
      <select v-model="server.targetClientId" class="styled-select" :disabled="!server.running || runnerRunning">
        <option value="all">广播发送至所有客户端 (Broadcast All)</option>
        <option v-for="c in server.clients" :key="c.id" :value="c.id">
          仅发送给: {{ c.remoteAddr }}
        </option>
      </select>
    </div>

    <div class="send-options-bar mar-t">
      <div class="format-radios">
        <label class="radio-label">
          <input v-model="server.dataType" type="radio" value="text" /> UTF-8 文本
        </label>
        <label class="radio-label">
          <input v-model="server.dataType" type="radio" value="hex" /> HEX 十六进制
        </label>
      </div>

      <label v-if="server.dataType !== 'hex'" class="checkbox-label">
        <input v-model="server.appendCrlf" type="checkbox" /> 追加 \r\n
      </label>
    </div>

    <textarea
      v-model="server.sendText"
      class="styled-textarea"
      rows="3"
      placeholder="请输入推送数据..."
    ></textarea>

    <div class="send-bottom-bar">
      <div></div>
      <button
        class="accent-btn"
        :disabled="!server.running || server.clients.length === 0 || runnerRunning"
        @click="$emit('send')"
      >
        <span class="btn-inline-content">
          <IconBase name="send" :size="13" />
          <span>推送数据</span>
        </span>
      </button>
    </div>
  </div>
</template>
