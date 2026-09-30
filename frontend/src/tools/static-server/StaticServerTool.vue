<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('static-server')
const { copied, copy } = useClipboard()

const state = reactive({
  running: false,
  dir: '',
  port: 8080,
  enableCors: true,
  enableDirList: true,
  enableSpa: false,
  urls: [],
  reqCount: 0,
  logs: [],
  loading: false,
  autoScroll: true,
})

const logsContainerEl = ref(null)
let pollTimer = null

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'static-server'))

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    if (state.running && isActive.value) {
      fetchStatus()
    } else if (!state.running) {
      stopPolling()
    }
  }, 1000)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

watch(isActive, (active) => {
  if (active) {
    fetchStatus()
    if (state.running) {
      startPolling()
    }
  } else {
    stopPolling()
  }
})

onMounted(async () => {
  await fetchStatus()
  if (state.running && isActive.value) {
    startPolling()
  }
})

onUnmounted(() => {
  stopPolling()
})

async function fetchStatus() {
  const res = await silentRun({ action: 'status' })
  if (res) {
    state.running = res.running
    if (state.running || !state.dir) {
      state.dir = res.dir
    }
    state.port = res.port
    state.enableCors = res.enableCors
    state.enableDirList = res.enableDirList
    state.enableSpa = res.enableSpa
    const newUrls = res.urls || []
    if (newUrls.length !== state.urls.length || JSON.stringify(newUrls) !== JSON.stringify(state.urls)) {
      state.urls = newUrls
    }
    state.reqCount = res.reqCount || 0
    const newLogs = res.logs || []
    if (newLogs.length !== state.logs.length) {
      const prevCount = state.logs.length
      state.logs = newLogs
      if (state.autoScroll && newLogs.length > prevCount) {
        scrollToBottom()
      }
    }

    if (state.running && isActive.value) {
      startPolling()
    } else if (!state.running) {
      stopPolling()
    }
  }
}

function scrollToBottom() {
  nextTick(() => {
    if (logsContainerEl.value) {
      logsContainerEl.value.scrollTop = logsContainerEl.value.scrollHeight
    }
  })
}

watch(() => state.autoScroll, (val) => {
  if (val) {
    scrollToBottom()
  }
})

async function startServer() {
  state.loading = true
  const res = await run(
    {
      action: 'start',
      dir: state.dir,
      port: state.port,
      enableCors: state.enableCors,
      enableDirList: state.enableDirList,
      enableSpa: state.enableSpa,
    },
    '启动静态文件服务器'
  )
  state.loading = false
  if (res) {
    state.running = res.running
    state.urls = res.urls || []
    state.logs = res.logs || []
  }
}

async function stopServer() {
  state.loading = true
  const res = await run({ action: 'stop' }, '已停止服务')
  state.loading = false
  if (res) {
    state.running = res.running
    state.urls = []
  }
}

async function selectDirectory() {
  const res = await run({ action: 'select-dir', dir: state.dir }, '选择根目录')
  if (res && res.dir) {
    state.dir = res.dir
  }
}

async function openDirInExplorer() {
  await run({ action: 'open-dir', dir: state.dir }, '打开目录')
}

async function openInBrowser(url) {
  await run({ action: 'open-browser', url: url }, '打开浏览器')
}

async function clearLogs() {
  await run({ action: 'clear-logs' }, '已清空日志')
  state.logs = []
}

function copyUrl(url) {
  copy(url, '服务访问地址已复制到剪贴板')
}

function getStatusBadgeClass(status) {
  if (status >= 200 && status < 300) return 'status-2xx'
  if (status >= 300 && status < 400) return 'status-3xx'
  if (status >= 400 && status < 500) return 'status-4xx'
  return 'status-5xx'
}

function getMethodBadgeClass(method) {
  switch (method) {
    case 'GET':
      return 'method-get'
    case 'POST':
      return 'method-post'
    case 'OPTIONS':
      return 'method-options'
    default:
      return 'method-other'
  }
}
</script>

<template>
  <ToolLayout
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    :tool="tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="static-server-layout">
      <!-- 头部状态指示区 -->
      <div class="status-banner" :class="{ active: state.running }">
        <div class="status-info">
          <div class="status-badge" :class="{ running: state.running }">
            <span class="pulse-dot"></span>
            {{ state.running ? 'HTTP 服务运行中 (Running)' : '服务未启动 (Stopped)' }}
          </div>
          <p class="status-desc">
            {{ state.running ? `已在端口 ${state.port} 监听文件，物理路径: ${state.dir}` : '选择本地包含 html/css/js/图片/视频 的文件夹，一键开启局域网 HTTP 访问' }}
          </p>
        </div>
        <div class="banner-actions">
          <button v-if="!state.running" class="primary-big-btn" :disabled="state.loading" @click="startServer">
            ▶ 启动静态服务
          </button>
          <button v-else class="stop-big-btn" :disabled="state.loading" @click="stopServer">
            ⏹ 停止服务
          </button>
        </div>
      </div>

      <div class="main-grid">
        <!-- 左侧配置与链接面板 -->
        <div class="config-panel">
          <!-- 1. 静态目录配置 -->
          <div class="card-box">
            <h3 class="card-title">📁 静态文件根目录设置</h3>
            <div class="dir-input-group">
              <input
                v-model="state.dir"
                class="dir-input"
                placeholder="请输入或选择包含静态文件的文件夹路径..."
                :disabled="state.running"
                spellcheck="false"
              />
              <button class="ghost" type="button" :disabled="state.running" title="更换要开启服务的文件目录" @click="selectDirectory">
                📁 选择目录
              </button>
              <button class="ghost" type="button" title="在系统资源管理器中定位并打开此文件夹" @click="openDirInExplorer">
                📂 打开
              </button>
            </div>
          </div>

          <!-- 2. 网络参数与高级配置 -->
          <div class="card-box">
            <h3 class="card-title">⚙️ 服务选项配置</h3>
            <div class="options-grid">
              <div class="option-item">
                <label class="option-label">监听端口号 (Port)</label>
                <input
                  v-model.number="state.port"
                  type="number"
                  class="port-input"
                  min="1"
                  max="65535"
                  :disabled="state.running"
                />
              </div>

              <div class="option-item checkbox-item">
                <label class="toggle-label">
                  <input v-model="state.enableCors" type="checkbox" :disabled="state.running" />
                  <span class="toggle-text">🌐 允许 CORS 跨域访问</span>
                </label>
                <span class="toggle-hint">自动设置 Access-Control-Allow-Origin: *，方便前端调用与调试</span>
              </div>

              <div class="option-item checkbox-item">
                <label class="toggle-label">
                  <input v-model="state.enableDirList" type="checkbox" :disabled="state.running" />
                  <span class="toggle-text">📂 允许目录列表 (Directory Listing)</span>
                </label>
                <span class="toggle-hint">无 index.html 时自动显示文件目录树结构，方便文件浏览与下载</span>
              </div>

              <div class="option-item checkbox-item">
                <label class="toggle-label">
                  <input v-model="state.enableSpa" type="checkbox" :disabled="state.running" />
                  <span class="toggle-text">🔄 SPA 单页应用模式</span>
                </label>
                <span class="toggle-hint">Vue / React 路由支持：访问不存在的路径自动回退到 /index.html</span>
              </div>
            </div>
          </div>

          <!-- 3. 本地与局域网访问链接 -->
          <div v-if="state.running" class="card-box access-card">
            <h3 class="card-title">🌐 局域网访问入口链接 (Access URLs)</h3>
            <p class="access-tip">在同局域网手机、平板或其它电脑浏览器中打开以下链接：</p>
            <div class="url-list">
              <div v-for="(url, idx) in state.urls" :key="idx" class="url-item">
                <span class="url-text">{{ url }}</span>
                <div class="url-actions">
                  <button class="ghost micro-btn" type="button" @click="openInBrowser(url)">🌐 打开</button>
                  <button class="ghost micro-btn" type="button" @click="copyUrl(url)">📋 复制</button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 右侧实时 HTTP 访问日志 -->
        <div class="logs-panel">
          <div class="card-box logs-card">
            <div class="logs-header">
              <div class="logs-title-group">
                <h3 class="card-title">📊 实时 HTTP 请求日志</h3>
                <span class="req-count-badge">总请求: {{ state.reqCount }} 次</span>
              </div>
              <div class="logs-header-actions">
                <label class="checkbox-label mini-check">
                  <input v-model="state.autoScroll" type="checkbox" /> 自动滚动
                </label>
                <button class="ghost micro-btn" type="button" @click="clearLogs">🗑️ 清空日志</button>
              </div>
            </div>

            <div v-if="state.logs.length === 0" class="empty-logs">
              <p>暂无 HTTP 访问日志</p>
              <span class="empty-hint">启动服务后，在浏览器访问页面即可在此实时查看请求流</span>
            </div>

            <div v-else ref="logsContainerEl" class="logs-table-wrapper">
              <table class="logs-table">
                <thead>
                  <tr>
                    <th>时间</th>
                    <th>Method</th>
                    <th>请求路径</th>
                    <th>Status</th>
                    <th>客户端 IP</th>
                    <th>耗时</th>
                    <th>大小</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="log in state.logs" :key="log.id">
                    <td class="log-time">{{ log.time }}</td>
                    <td>
                      <span class="method-badge" :class="getMethodBadgeClass(log.method)">
                        {{ log.method }}
                      </span>
                    </td>
                    <td class="log-path" :title="log.path">{{ log.path }}</td>
                    <td>
                      <span class="status-badge-cell" :class="getStatusBadgeClass(log.status)">
                        {{ log.status }}
                      </span>
                    </td>
                    <td class="log-ip">{{ log.ip }}</td>
                    <td class="log-elapsed">{{ log.elapsedMs }} ms</td>
                    <td class="log-size">{{ log.size }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.static-server-layout {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 4px;
  flex: 1;
}

/* 顶部状态横幅 */
.status-banner {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: var(--bg-panel, #223047);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  border-radius: 8px;
  padding: 16px 20px;
  transition: all 0.3s ease;
}

.status-banner.active {
  border-color: rgba(34, 197, 94, 0.4);
  background: linear-gradient(135deg, rgba(34, 197, 94, 0.08) 0%, var(--bg-panel, #223047) 100%);
}

.status-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--text-dim, #93a3b8);
}

.status-badge.running {
  color: #4ade80;
}

.pulse-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background-color: var(--text-dim, #93a3b8);
}

.running .pulse-dot {
  background-color: #22c55e;
  box-shadow: 0 0 0 0 rgba(34, 197, 94, 0.7);
  animation: pulse 1.6s infinite;
}

@keyframes pulse {
  0% {
    box-shadow: 0 0 0 0 rgba(34, 197, 94, 0.7);
  }
  70% {
    box-shadow: 0 0 0 8px rgba(34, 197, 94, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(34, 197, 94, 0);
  }
}

.status-desc {
  margin: 0;
  font-size: 13px;
  color: var(--text-dim, #93a3b8);
}

.primary-big-btn {
  padding: 10px 24px;
  font-size: 14px;
  font-weight: 600;
  border-radius: 6px;
  background-color: #22c55e;
  border-color: #22c55e;
  color: #052e16;
  cursor: pointer;
  transition: all 0.2s ease;
}

.primary-big-btn:hover {
  background-color: #16a34a;
  border-color: #16a34a;
}

.stop-big-btn {
  padding: 10px 24px;
  font-size: 14px;
  font-weight: 600;
  border-radius: 6px;
  background-color: #ef4444;
  border-color: #ef4444;
  color: #ffffff;
  cursor: pointer;
  transition: all 0.2s ease;
}

.stop-big-btn:hover {
  background-color: #dc2626;
  border-color: #dc2626;
}

/* 主网格 */
.main-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  flex: 1;
}

@media (max-width: 1024px) {
  .main-grid {
    grid-template-columns: 1fr;
  }
}

.config-panel, .logs-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.logs-panel {
  flex: 1;
}

.card-box {
  background-color: var(--bg-panel, #223047);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  border-radius: 8px;
  padding: 16px;
}

.card-title {
  margin: 0 0 14px 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--text, #eaf0f7);
}

/* 目录输入 */
.dir-input-group {
  display: flex;
  gap: 8px;
}

.dir-input {
  flex: 1;
  padding: 8px 12px;
  font-size: 13px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  outline: none;
  background-color: var(--bg-elevated, #2a3a53);
  color: var(--text, #eaf0f7);
  font-family: monospace;
}

.dir-input:focus {
  border-color: var(--accent, #5aa9ff);
}

/* 服务选项 */
.options-grid {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.option-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.option-label {
  font-size: 12px;
  color: var(--text-dim, #93a3b8);
}

.port-input {
  width: 120px;
  padding: 6px 10px;
  font-size: 13px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  outline: none;
  background-color: var(--bg-elevated, #2a3a53);
  color: var(--text, #eaf0f7);
}

.checkbox-item {
  gap: 4px;
}

.toggle-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  user-select: none;
}

.toggle-text {
  font-size: 13px;
  font-weight: 500;
  color: var(--text, #eaf0f7);
}

.toggle-hint {
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
  margin-left: 24px;
}

/* 访问链接卡片 */
.access-card {
  background: linear-gradient(135deg, rgba(90, 169, 255, 0.06) 0%, var(--bg-panel, #223047) 100%);
  border-color: rgba(90, 169, 255, 0.2);
}

.access-tip {
  margin: -8px 0 12px 0;
  font-size: 12px;
  color: var(--text-dim, #93a3b8);
}

.url-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.url-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: var(--bg, #1b2636);
  padding: 8px 12px;
  border-radius: 6px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
}

.url-text {
  font-family: monospace;
  font-size: 13px;
  color: var(--accent, #5aa9ff);
  font-weight: 600;
}

.url-actions {
  display: flex;
  gap: 6px;
}

.micro-btn {
  padding: 3px 8px !important;
  font-size: 11px !important;
}

/* 日志卡片 */
.logs-card {
  display: flex;
  flex-direction: column;
  height: 540px;
  max-height: calc(100vh - 220px);
  min-height: 360px;
  overflow: hidden;
}

.logs-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
  flex-shrink: 0;
}

.logs-header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.mini-check {
  font-size: 11.5px;
  color: var(--text-dim, #93a3b8);
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  user-select: none;
}

.logs-title-group {
  display: flex;
  align-items: center;
  gap: 10px;
}

.logs-title-group .card-title {
  margin: 0;
}

.req-count-badge {
  font-size: 11px;
  background: rgba(90, 169, 255, 0.15);
  color: var(--accent, #5aa9ff);
  padding: 2px 8px;
  border-radius: 12px;
}

.empty-logs {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: var(--text-dim, #93a3b8);
  font-size: 13px;
  gap: 6px;
}

.empty-hint {
  font-size: 11px;
  opacity: 0.7;
}

.logs-table-wrapper {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}

.logs-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  text-align: left;
}

.logs-table th {
  padding: 8px;
  color: var(--text-dim, #93a3b8);
  font-weight: 500;
  border-bottom: 1px solid var(--border, rgba(255, 255, 255, 0.1));
  position: sticky;
  top: 0;
  background: var(--bg-panel, #223047);
  z-index: 1;
}

.logs-table td {
  padding: 8px;
  border-bottom: 1px solid var(--border, rgba(255, 255, 255, 0.05));
  font-family: monospace;
}

.log-time {
  color: var(--text-dim, #93a3b8);
  white-space: nowrap;
}

.log-path {
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text, #eaf0f7);
}

.log-ip {
  color: var(--text-dim, #93a3b8);
}

.log-elapsed {
  color: #fbbf24;
}

.log-size {
  color: var(--text-dim, #93a3b8);
}

.method-badge {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 700;
}

.method-get {
  background: rgba(34, 197, 94, 0.2);
  color: #4ade80;
}

.method-post {
  background: rgba(59, 130, 246, 0.2);
  color: #60a5fa;
}

.method-options {
  background: rgba(148, 163, 184, 0.2);
  color: #94a3b8;
}

.method-other {
  background: rgba(245, 158, 11, 0.2);
  color: #fbbf24;
}

.status-badge-cell {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 700;
}

.status-2xx {
  color: #4ade80;
}

.status-3xx {
  color: #38bdf8;
}

.status-4xx {
  color: #f87171;
}

.status-5xx {
  color: #ef4444;
}

.danger-btn {
  background-color: rgba(239, 68, 68, 0.2) !important;
  border-color: rgba(239, 68, 68, 0.4) !important;
  color: #f87171 !important;
}

.danger-btn:hover {
  background-color: #ef4444 !important;
  color: #ffffff !important;
}
</style>
