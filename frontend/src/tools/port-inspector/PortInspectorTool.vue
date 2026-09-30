<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  tool: {
    type: Object,
    default: () => ({}),
  },
})

defineEmits(['back', 'open-doc'])

const { showToast } = useToast()

const loading = ref(false)
const portItems = ref([])
const stats = ref({ total: 0, listening: 0, established: 0 })

// 过滤筛选状态
const keyword = ref('')
const protocolFilter = ref('ALL') // ALL | TCP | UDP
const stateFilter = ref('ALL')    // ALL | LISTENING | ESTABLISHED
const autoRefresh = ref(false)
let timer = null

// 确认终止弹窗状态
const confirmModalOpen = ref(false)
const pendingKillItem = ref(null)
const killing = ref(false)

async function fetchPorts(isSilent = false) {
  if (!isSilent) {
    loading.value = true
  }
  try {
    const payload = JSON.stringify({
      action: 'list-ports',
      protocol: protocolFilter.value,
      state: stateFilter.value,
      keyword: keyword.value.trim(),
    })
    const res = await RunTool('port-inspector', payload)
    if (res) {
      portItems.value = res.items || []
      stats.value = {
        total: res.total || 0,
        listening: res.listening || 0,
        established: res.established || 0,
      }
    }
  } catch (err) {
    showToast(`获取端口信息失败: ${err?.message || err}`, 'error')
  } finally {
    if (!isSilent) {
      loading.value = false
    }
  }
}

watch([protocolFilter, stateFilter], () => {
  fetchPorts()
})

let searchDebounce = null
watch(keyword, () => {
  if (searchDebounce) clearTimeout(searchDebounce)
  searchDebounce = setTimeout(() => {
    fetchPorts()
  }, 250)
})

watch(autoRefresh, (enabled) => {
  if (timer) clearInterval(timer)
  if (enabled) {
    timer = setInterval(() => {
      fetchPorts(true)
    }, 3000)
    showToast('已开启 3 秒自动刷新', 'info')
  } else {
    showToast('已停止自动刷新', 'info')
  }
})

onMounted(() => {
  fetchPorts()
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
  if (searchDebounce) clearTimeout(searchDebounce)
})

function copyInfo(item) {
  const text = `${item.localAddr} (${item.protocol}) -> ${item.processName} [PID: ${item.pid}]`
  navigator.clipboard.writeText(text).then(() => {
    showToast('已复制端口与进程信息')
  }).catch(() => {
    showToast('复制失败', 'error')
  })
}

function promptKill(item) {
  if (item.isSystem || item.pid <= 4) {
    showToast('受保护的系统核心进程，禁止终止', 'warn')
    return
  }
  pendingKillItem.value = item
  confirmModalOpen.value = true
}

async function executeKill() {
  if (!pendingKillItem.value) return
  killing.value = true
  try {
    const payload = JSON.stringify({
      action: 'kill-process',
      pid: pendingKillItem.value.pid,
    })
    const res = await RunTool('port-inspector', payload)
    if (res && res.success) {
      showToast(res.message || '进程已成功终止', 'success')
      confirmModalOpen.value = false
      pendingKillItem.value = null
      await fetchPorts()
    } else {
      showToast(res?.message || '终止进程失败', 'error')
    }
  } catch (err) {
    showToast(`终止进程失败: ${err?.message || err}`, 'error')
  } finally {
    killing.value = false
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <div class="port-inspector-container">
      <!-- 顶部控制与筛选栏 -->
      <section class="filter-card">
        <div class="filter-row">
          <!-- 关键词搜索 -->
          <div class="search-input-wrap">
            <svg class="search-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              v-model="keyword"
              type="text"
              placeholder="搜索端口号 (如 8080)、进程名 (如 node) 或 PID..."
              class="search-input"
            />
            <button v-if="keyword" class="clear-btn" type="button" @click="keyword = ''">✕</button>
          </div>

          <!-- 协议筛选 -->
          <div class="segment-group">
            <button
              v-for="p in ['ALL', 'TCP', 'UDP']"
              :key="p"
              type="button"
              class="segment-btn"
              :class="{ active: protocolFilter === p }"
              @click="protocolFilter = p"
            >
              {{ p === 'ALL' ? '全部协议' : p }}
            </button>
          </div>

          <!-- 状态筛选 -->
          <div class="segment-group">
            <button
              v-for="s in ['ALL', 'LISTENING', 'ESTABLISHED']"
              :key="s"
              type="button"
              class="segment-btn"
              :class="{ active: stateFilter === s }"
              @click="stateFilter = s"
            >
              {{ s === 'ALL' ? '全部状态' : s === 'LISTENING' ? '仅监听' : '已连接' }}
            </button>
          </div>

          <!-- 刷新与操作 -->
          <div class="action-wrap">
            <label class="auto-refresh-toggle">
              <input v-model="autoRefresh" type="checkbox" />
              <span class="toggle-text">自动刷新 (3s)</span>
            </label>

            <button
              type="button"
              class="refresh-btn"
              :disabled="loading"
              @click="fetchPorts(false)"
            >
              <svg :class="{ spinning: loading }" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <polyline points="23 4 23 10 17 10"></polyline>
                <polyline points="1 20 1 14 7 14"></polyline>
                <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
              </svg>
              <span>刷新</span>
            </button>
          </div>
        </div>

        <!-- 统计摘要行 -->
        <div class="stats-bar">
          <span class="stat-tag">匹配结果: <strong>{{ portItems.length }}</strong> 项</span>
          <span class="stat-tag listening">监听中 (LISTENING): <strong>{{ stats.listening }}</strong></span>
          <span class="stat-tag established">已建立连接 (ESTABLISHED): <strong>{{ stats.established }}</strong></span>
        </div>
      </section>

      <!-- 端口表格展示区 -->
      <section class="table-card">
        <div class="table-responsive">
          <table class="port-table">
            <thead>
              <tr>
                <th style="width: 80px;">协议</th>
                <th style="width: 220px;">本地地址与端口</th>
                <th style="width: 180px;">外部地址</th>
                <th style="width: 130px;">状态</th>
                <th style="width: 90px;">PID</th>
                <th>占用进程名称</th>
                <th style="width: 140px; text-align: center;">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="loading && portItems.length === 0">
                <td colspan="7" class="empty-cell">
                  <div class="loading-box">
                    <svg class="spinning" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <line x1="12" y1="2" x2="12" y2="6"></line>
                      <line x1="12" y1="18" x2="12" y2="22"></line>
                      <line x1="4.93" y1="4.93" x2="7.76" y2="7.76"></line>
                      <line x1="16.24" y1="16.24" x2="19.07" y2="19.07"></line>
                      <line x1="2" y1="12" x2="6" y2="12"></line>
                      <line x1="18" y1="12" x2="22" y2="12"></line>
                      <line x1="4.93" y1="19.07" x2="7.76" y2="16.24"></line>
                      <line x1="16.24" y1="7.76" x2="19.07" y2="4.93"></line>
                    </svg>
                    <span>正在扫描本机网络端口...</span>
                  </div>
                </td>
              </tr>
              <tr v-else-if="portItems.length === 0">
                <td colspan="7" class="empty-cell">
                  未发现匹配的网络端口占用记录
                </td>
              </tr>
              <tr
                v-for="item in portItems"
                :key="`${item.protocol}-${item.localAddr}-${item.pid}`"
                class="port-row"
              >
                <!-- 协议 -->
                <td>
                  <span
                    class="proto-badge"
                    :class="item.protocol.toLowerCase()"
                  >
                    {{ item.protocol }}
                  </span>
                </td>

                <!-- 本地端口与地址 -->
                <td>
                  <div class="local-addr-cell">
                    <span class="port-num">:{{ item.localPort }}</span>
                    <span class="addr-sub">{{ item.localAddr }}</span>
                  </div>
                </td>

                <!-- 外部地址 -->
                <td class="foreign-addr-cell">
                  {{ item.foreignAddr }}
                </td>

                <!-- 状态 -->
                <td>
                  <span
                    class="state-badge"
                    :class="{
                      listening: item.state === 'LISTENING',
                      established: item.state === 'ESTABLISHED',
                      other: item.state !== 'LISTENING' && item.state !== 'ESTABLISHED',
                    }"
                  >
                    {{ item.state }}
                  </span>
                </td>

                <!-- PID -->
                <td>
                  <code class="pid-badge">{{ item.pid }}</code>
                </td>

                <!-- 进程名 -->
                <td>
                  <div class="proc-cell">
                    <span class="proc-name" :title="item.processName">{{ item.processName }}</span>
                    <span v-if="item.isSystem" class="sys-tag">系统内核</span>
                  </div>
                </td>

                <!-- 操作按钮 -->
                <td style="text-align: center;">
                  <div class="btn-group-row">
                    <button
                      type="button"
                      class="btn-icon"
                      title="复制详细信息"
                      @click="copyInfo(item)"
                    >
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                        <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                      </svg>
                    </button>

                    <button
                      type="button"
                      class="btn-kill"
                      :disabled="item.isSystem || item.pid <= 4"
                      :title="item.isSystem ? '系统核心进程受保护' : '强制结束该进程'"
                      @click="promptKill(item)"
                    >
                      结束进程
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>

    <!-- 确认结束进程对话框 -->
    <transition name="modal-fade">
      <div v-if="confirmModalOpen" class="confirm-modal-overlay" @click.self="confirmModalOpen = false">
        <div class="confirm-modal-box">
          <div class="modal-header">
            <div class="warning-icon-wrap">
              <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
                <line x1="12" y1="9" x2="12" y2="13"></line>
                <line x1="12" y1="17" x2="12.01" y2="17"></line>
              </svg>
            </div>
            <h3>确认终止占用进程？</h3>
          </div>

          <div class="modal-body" v-if="pendingKillItem">
            <p class="modal-desc">
              即将强制终止以下进程。未保存的程序数据可能会丢失，请核实后继续操作：
            </p>
            <div class="kill-details-card">
              <div class="detail-row">
                <span class="label">进程名称:</span>
                <span class="val highlight">{{ pendingKillItem.processName }}</span>
              </div>
              <div class="detail-row">
                <span class="label">进程 PID:</span>
                <span class="val">{{ pendingKillItem.pid }}</span>
              </div>
              <div class="detail-row">
                <span class="label">占用端口:</span>
                <span class="val port-val">{{ pendingKillItem.localAddr }} ({{ pendingKillItem.protocol }})</span>
              </div>
            </div>
          </div>

          <div class="modal-footer">
            <button
              type="button"
              class="btn-cancel"
              :disabled="killing"
              @click="confirmModalOpen = false"
            >
              取消
            </button>
            <button
              type="button"
              class="btn-confirm-kill"
              :disabled="killing"
              @click="executeKill"
            >
              <span v-if="killing">正在终止...</span>
              <span v-else>确认终止</span>
            </button>
          </div>
        </div>
      </div>
    </transition>
  </ToolLayout>
</template>

<style scoped>
.port-inspector-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 12px;
  overflow: hidden;
  padding: 4px;
}

/* 顶部筛选卡片 */
.filter-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  background-color: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
}

.filter-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.search-input-wrap {
  position: relative;
  flex: 1;
  min-width: 240px;
  display: flex;
  align-items: center;
}

.search-icon {
  position: absolute;
  left: 10px;
  color: var(--text-dim);
  pointer-events: none;
}

.search-input {
  width: 100%;
  height: 34px;
  padding: 0 32px 0 32px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background-color: var(--bg-card);
  color: var(--text);
  font-size: 13px;
  outline: none;
  transition: border-color 0.15s;
}

.search-input:focus {
  border-color: var(--accent);
}

.clear-btn {
  position: absolute;
  right: 8px;
  background: transparent;
  border: none;
  color: var(--text-dim);
  font-size: 13px;
  cursor: pointer;
  padding: 2px 4px;
}

.clear-btn:hover {
  color: var(--text);
}

/* 分段按钮组 */
.segment-group {
  display: inline-flex;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
}

.segment-btn {
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.15s;
}

.segment-btn:hover {
  color: var(--text);
}

.segment-btn.active {
  background: var(--accent);
  color: #ffffff;
  font-weight: 500;
}

/* 刷新与操作 */
.action-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-left: auto;
}

.auto-refresh-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--text-dim);
  cursor: pointer;
  user-select: none;
}

.auto-refresh-toggle input {
  cursor: pointer;
}

.refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 12px;
  border: 1px solid var(--border);
  background-color: var(--bg-card);
  color: var(--text);
  border-radius: 6px;
  font-size: 12.5px;
  cursor: pointer;
  transition: all 0.15s;
}

.refresh-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.refresh-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* 统计条 */
.stats-bar {
  display: flex;
  align-items: center;
  gap: 16px;
  font-size: 12px;
  color: var(--text-dim);
  border-top: 1px dashed var(--border);
  padding-top: 8px;
}

.stat-tag strong {
  color: var(--text);
  margin-left: 2px;
}

.stat-tag.listening strong {
  color: #3fb950;
}

.stat-tag.established strong {
  color: #58a6ff;
}

/* 表格区域 */
.table-card {
  flex: 1;
  background-color: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.table-responsive {
  flex: 1;
  overflow-y: auto;
}

.port-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 12.5px;
}

.port-table th {
  position: sticky;
  top: 0;
  background-color: var(--bg-card);
  color: var(--text-dim);
  font-weight: 500;
  padding: 9px 12px;
  border-bottom: 1px solid var(--border);
  z-index: 2;
  white-space: nowrap;
}

.port-table td {
  padding: 9px 12px;
  border-bottom: 1px solid var(--border);
  color: var(--text);
  vertical-align: middle;
}

.port-row:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

html[data-theme="light"] .port-row:hover {
  background-color: rgba(0, 0, 0, 0.02);
}

/* 协议标识徽章 */
.proto-badge {
  display: inline-block;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
}

.proto-badge.tcp {
  background: rgba(88, 166, 255, 0.15);
  color: #58a6ff;
  border: 1px solid rgba(88, 166, 255, 0.3);
}

.proto-badge.udp {
  background: rgba(188, 140, 255, 0.15);
  color: #bc8cff;
  border: 1px solid rgba(188, 140, 255, 0.3);
}

/* 本地地址与端口号 */
.local-addr-cell {
  display: flex;
  flex-direction: column;
}

.port-num {
  font-family: Consolas, monospace;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--accent);
}

.addr-sub {
  font-size: 11px;
  color: var(--text-dim);
  font-family: Consolas, monospace;
}

.foreign-addr-cell {
  font-family: Consolas, monospace;
  font-size: 12px;
  color: var(--text-dim);
}

/* 状态徽章 */
.state-badge {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 500;
}

.state-badge.listening {
  background: rgba(63, 185, 80, 0.15);
  color: #3fb950;
  border: 1px solid rgba(63, 185, 80, 0.3);
}

.state-badge.established {
  background: rgba(88, 166, 255, 0.15);
  color: #58a6ff;
  border: 1px solid rgba(88, 166, 255, 0.3);
}

.state-badge.other {
  background: var(--code-bg);
  color: var(--text-dim);
  border: 1px solid var(--border);
}

/* PID */
.pid-badge {
  font-family: Consolas, monospace;
  background: var(--code-bg);
  padding: 2px 5px;
  border-radius: 4px;
  border: 1px solid var(--border);
  color: var(--text);
}

/* 进程名 */
.proc-cell {
  display: flex;
  align-items: center;
  gap: 6px;
}

.proc-name {
  font-weight: 500;
  color: var(--text);
  word-break: break-all;
}

.sys-tag {
  font-size: 10.5px;
  padding: 1px 5px;
  border-radius: 3px;
  background: rgba(210, 153, 34, 0.15);
  color: #d29922;
  border: 1px solid rgba(210, 153, 34, 0.3);
}

/* 操作按钮 */
.btn-group-row {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.btn-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s;
}

.btn-icon:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.btn-kill {
  display: inline-flex;
  align-items: center;
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid rgba(248, 81, 73, 0.3);
  background: rgba(248, 81, 73, 0.1);
  color: #f85149;
  font-size: 11.5px;
  cursor: pointer;
  transition: all 0.15s;
}

.btn-kill:hover:not(:disabled) {
  background: #f85149;
  color: #ffffff;
}

.btn-kill:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.empty-cell {
  text-align: center;
  padding: 40px !important;
  color: var(--text-dim);
}

.loading-box {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* 确认结束进程弹窗 */
.confirm-modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.65);
  backdrop-filter: blur(4px);
  z-index: 10000;
  display: flex;
  align-items: center;
  justify-content: center;
}

.confirm-modal-box {
  width: 440px;
  max-width: 90vw;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: 0 16px 36px rgba(0, 0, 0, 0.4);
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.modal-header {
  display: flex;
  align-items: center;
  gap: 12px;
}

.warning-icon-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: rgba(248, 81, 73, 0.15);
  color: #f85149;
}

.modal-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text);
}

.modal-desc {
  margin: 0 0 12px 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--text-dim);
}

.kill-details-card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.detail-row {
  display: flex;
  font-size: 12.5px;
}

.detail-row .label {
  width: 80px;
  color: var(--text-dim);
}

.detail-row .val {
  font-family: Consolas, monospace;
  color: var(--text);
  font-weight: 500;
}

.detail-row .val.highlight {
  color: #f85149;
  font-weight: 600;
}

.detail-row .val.port-val {
  color: var(--accent);
}

.modal-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
}

.btn-cancel {
  padding: 6px 14px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text);
  font-size: 13px;
  cursor: pointer;
}

.btn-cancel:hover {
  background: var(--border);
}

.btn-confirm-kill {
  padding: 6px 16px;
  border-radius: 6px;
  border: none;
  background: #f85149;
  color: #ffffff;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: opacity 0.15s;
}

.btn-confirm-kill:hover:not(:disabled) {
  opacity: 0.9;
}

.btn-confirm-kill:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.modal-fade-enter-active,
.modal-fade-leave-active {
  transition: opacity 0.18s ease;
}

.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}
</style>
