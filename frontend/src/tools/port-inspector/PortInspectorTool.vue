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
const rawPortItems = ref([])

// 过滤筛选状态
const keyword = ref('')
const protocolFilter = ref('ALL') // ALL | TCP | UDP
const stateFilter = ref('ALL')    // ALL | LISTENING | ESTABLISHED
const autoRefresh = ref(false)
let timer = null

// 统计信息：基于当前筛选匹配结果实时统计
const stats = computed(() => {
  let listening = 0
  let established = 0
  for (const item of portItems.value) {
    if (item.state === 'LISTENING') listening++
    else if (item.state === 'ESTABLISHED') established++
  }
  return {
    total: rawPortItems.value.length,
    listening,
    established,
  }
})

// 排序状态与处理
const sortField = ref('localPort') // 'protocol' | 'localPort' | 'foreignAddr' | 'state' | 'pid' | 'processName'
const sortOrder = ref('asc')       // 'asc' | 'desc'

function handleSort(field) {
  if (sortField.value === field) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortOrder.value = 'asc'
  }
}

// 响应式即时过滤与排序：0ms 延迟过滤并根据用户指定列排序
const portItems = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  const cleanKw = kw.startsWith(':') ? kw.slice(1) : kw
  const proto = protocolFilter.value
  const st = stateFilter.value

  const list = rawPortItems.value.filter((item) => {
    // 协议筛选
    if (proto !== 'ALL' && item.protocol !== proto) return false

    // 状态筛选
    if (st !== 'ALL' && item.state !== st) return false

    // 关键字筛选
    if (kw) {
      const portStr = String(item.localPort)
      const portMatch = portStr === cleanKw || portStr.includes(cleanKw)
      const localMatch = (item.localAddr || '').toLowerCase().includes(kw)
      const foreignMatch = (item.foreignAddr || '').toLowerCase().includes(kw)
      const nameMatch = (item.processName || '').toLowerCase().includes(kw)
      const pidStr = String(item.pid)
      const pidMatch = pidStr === cleanKw || pidStr.includes(cleanKw)

      if (!portMatch && !localMatch && !foreignMatch && !nameMatch && !pidMatch) {
        return false
      }
    }
    return true
  })

  // 列排序
  const field = sortField.value
  const factor = sortOrder.value === 'desc' ? -1 : 1
  return list.sort((a, b) => {
    let valA = a[field]
    let valB = b[field]

    if (field === 'localPort' || field === 'pid') {
      valA = Number(valA) || 0
      valB = Number(valB) || 0
      if (valA === valB) {
        return a.localPort - b.localPort
      }
      return (valA - valB) * factor
    }

    const strA = String(valA || '').toLowerCase()
    const strB = String(valB || '').toLowerCase()
    const cmp = strA.localeCompare(strB)
    if (cmp === 0) {
      return a.localPort - b.localPort
    }
    return cmp * factor
  })
})

// 导出 CSV 功能
function exportCSV() {
  if (portItems.value.length === 0) {
    showToast('当前无匹配的端口数据可导出', 'warn')
    return
  }
  const headers = ['协议', '本地端口', '本地地址', '外部地址', '连接状态', 'PID', '占用进程名称', '系统核心进程']
  const rows = portItems.value.map((item) => [
    `"${item.protocol}"`,
    item.localPort,
    `"${item.localAddr}"`,
    `"${item.foreignAddr}"`,
    `"${item.state}"`,
    item.pid,
    `"${(item.processName || '').replace(/"/g, '""')}"`,
    item.isSystem ? '"是"' : '"否"',
  ])
  const csvContent = '\ufeff' + [headers.join(','), ...rows.map(r => r.join(','))].join('\r\n')
  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  const now = new Date()
  const pad = (n) => String(n).padStart(2, '0')
  const timeStr = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
  a.href = url
  a.download = `端口占用记录_${timeStr}.csv`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  showToast(`已成功导出 ${portItems.value.length} 条端口数据为 CSV`, 'success')
}

// 确认终止弹窗状态
const confirmModalOpen = ref(false)
const pendingKillItem = ref(null)
const killing = ref(false)

async function fetchPorts(isSilent = false) {
  if (!isMounted) return
  if (!isSilent) {
    loading.value = true
  }
  try {
    const payload = JSON.stringify({
      action: 'list-ports',
      protocol: 'ALL',
      state: 'ALL',
      keyword: '',
    })
    const res = await RunTool('port-inspector', payload)
    if (!isMounted) return
    if (res && Array.isArray(res.items)) {
      rawPortItems.value = res.items
    }
  } catch (err) {
    if (!isMounted) return
    showToast(`获取端口信息失败: ${err?.message || err}`, 'error')
  } finally {
    if (isMounted && !isSilent) {
      loading.value = false
    }
  }
}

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

let isMounted = true

onMounted(() => {
  isMounted = true
  fetchPorts()
})

onUnmounted(() => {
  isMounted = false
  if (timer) {
    clearInterval(timer)
    timer = null
  }
})

function isWebPort(port) {
  const common = [80, 443, 3000, 5000, 5173, 8000, 8080, 8081, 8888, 9000, 9527]
  return common.includes(port)
}

// 在外部默认浏览器中快速打开 Web 端口
async function openWeb(item) {
  const port = item.localPort
  const protocol = port === 443 ? 'https' : 'http'
  const url = `${protocol}://localhost:${port}`
  try {
    const payload = JSON.stringify({
      action: 'open-browser',
      url,
    })
    const res = await RunTool('port-inspector', payload)
    if (res && res.success) {
      showToast(`已在浏览器中打开: ${url}`, 'success')
    } else {
      window.open(url, '_blank')
    }
  } catch {
    window.open(url, '_blank')
  }
}

// 在系统资源管理器中定位并选中可执行文件
async function openLocation(item) {
  if (!item.processPath && item.pid <= 4) {
    showToast('系统核心保护进程无独立程序路径', 'warn')
    return
  }
  try {
    const payload = JSON.stringify({
      action: 'open-location',
      pid: item.pid,
      path: item.processPath || '',
    })
    const res = await RunTool('port-inspector', payload)
    if (res && res.success) {
      showToast(`已在资源管理器中定位: ${item.processName}`, 'success')
    } else {
      showToast(res?.message || '未能定位该进程文件位置', 'warn')
    }
  } catch (err) {
    showToast(`定位文件失败: ${err?.message || err}`, 'error')
  }
}

function copyInfo(item) {
  const parts = [
    `${item.localAddr} (${item.protocol})`,
    `外部地址: ${item.foreignAddr}`,
    `状态: ${item.state}`,
    `PID: ${item.pid}`,
    `进程名: ${item.processName}`,
  ]
  if (item.processPath) {
    parts.push(`文件路径: ${item.processPath}`)
  }
  const text = parts.join(' | ')
  navigator.clipboard.writeText(text).then(() => {
    showToast('已复制端口与完整进程信息')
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
              class="export-btn"
              :disabled="portItems.length === 0"
              title="导出当前筛选结果为 CSV 文件"
              @click="exportCSV"
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
                <polyline points="7 10 12 15 17 10"></polyline>
                <line x1="12" y1="15" x2="12" y2="3"></line>
              </svg>
              <span>导出 CSV</span>
            </button>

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
                <th
                  style="width: 70px; text-align: center;"
                  class="sortable-th"
                  :class="{ active: sortField === 'protocol' }"
                  title="按协议排序"
                  @click="handleSort('protocol')"
                >
                  <div class="th-content" style="justify-content: center;">
                    <span>协议</span>
                    <span class="sort-icon" :class="{ active: sortField === 'protocol' }">
                      {{ sortField === 'protocol' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                    </span>
                  </div>
                </th>

                <th
                  style="width: 150px;"
                  class="sortable-th"
                  :class="{ active: sortField === 'localPort' }"
                  title="按本地端口排序"
                  @click="handleSort('localPort')"
                >
                  <div class="th-content">
                    <span>本地地址与端口</span>
                    <span class="sort-icon" :class="{ active: sortField === 'localPort' }">
                      {{ sortField === 'localPort' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                    </span>
                  </div>
                </th>

                <th
                  style="width: 135px;"
                  class="sortable-th"
                  :class="{ active: sortField === 'foreignAddr' }"
                  title="按外部地址排序"
                  @click="handleSort('foreignAddr')"
                >
                  <div class="th-content">
                    <span>外部地址</span>
                    <span class="sort-icon" :class="{ active: sortField === 'foreignAddr' }">
                      {{ sortField === 'foreignAddr' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                    </span>
                  </div>
                </th>

                <th
                  style="width: 105px; text-align: center;"
                  class="sortable-th"
                  :class="{ active: sortField === 'state' }"
                  title="按状态排序"
                  @click="handleSort('state')"
                >
                  <div class="th-content" style="justify-content: center;">
                    <span>状态</span>
                    <span class="sort-icon" :class="{ active: sortField === 'state' }">
                      {{ sortField === 'state' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                    </span>
                  </div>
                </th>

                <th
                  style="width: 75px; text-align: center;"
                  class="sortable-th"
                  :class="{ active: sortField === 'pid' }"
                  title="按 PID 排序"
                  @click="handleSort('pid')"
                >
                  <div class="th-content" style="justify-content: center;">
                    <span>PID</span>
                    <span class="sort-icon" :class="{ active: sortField === 'pid' }">
                      {{ sortField === 'pid' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                    </span>
                  </div>
                </th>

                <th
                  class="sortable-th"
                  :class="{ active: sortField === 'processName' }"
                  title="按进程名称排序"
                  @click="handleSort('processName')"
                >
                  <div class="th-content">
                    <span>占用进程名称</span>
                    <span class="sort-icon" :class="{ active: sortField === 'processName' }">
                      {{ sortField === 'processName' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                    </span>
                  </div>
                </th>

                <th style="width: 165px; text-align: center;">操作</th>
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
                v-for="(item, idx) in portItems"
                :key="`${item.protocol}-${item.localAddr}-${item.foreignAddr}-${item.pid}-${item.state}-${idx}`"
                class="port-row"
              >
                <!-- 协议 -->
                <td style="text-align: center;">
                  <span
                    class="proto-badge"
                    :class="item.protocol.toLowerCase()"
                  >
                    {{ item.protocol }}
                  </span>
                </td>

                <!-- 本地端口与地址 -->
                <td>
                  <div
                    class="local-addr-cell"
                    :title="item.localAddr ? ('本地完整地址: ' + item.localAddr + ' (端口: ' + item.localPort + ')') : ''"
                  >
                    <span class="port-num">:{{ item.localPort }}</span>
                    <span class="addr-sub">{{ item.localAddr }}</span>
                  </div>
                </td>

                <!-- 外部地址 -->
                <td
                  class="foreign-addr-cell"
                  :title="item.foreignAddr ? ('外部完整地址: ' + item.foreignAddr) : ''"
                >
                  <span
                    class="foreign-addr-text"
                    :title="item.foreignAddr ? ('外部完整地址: ' + item.foreignAddr) : ''"
                  >
                    {{ item.foreignAddr }}
                  </span>
                </td>

                <!-- 状态 -->
                <td style="text-align: center;">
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
                <td style="text-align: center;">
                  <code class="pid-badge">{{ item.pid }}</code>
                </td>

                <!-- 进程名与路径 -->
                <td>
                  <div class="proc-cell">
                    <div class="proc-name-row">
                      <span class="proc-name" :title="item.processPath || item.processName">{{ item.processName }}</span>
                      <span v-if="item.isSystem" class="sys-tag">系统内核</span>
                    </div>
                    <span
                      v-if="item.processPath"
                      class="proc-path font-mono"
                      :title="'文件完整路径: ' + item.processPath"
                    >
                      {{ item.processPath }}
                    </span>
                  </div>
                </td>

                <!-- 操作按钮 -->
                <td style="text-align: center;">
                  <div class="btn-group-row">
                    <!-- Web 端口一键外部浏览器打开 -->
                    <button
                      v-if="item.protocol === 'TCP' && (item.state === 'LISTENING' || isWebPort(item.localPort))"
                      type="button"
                      class="btn-icon btn-web"
                      :title="`在默认浏览器中打开 http://localhost:${item.localPort}`"
                      aria-label="在浏览器中打开"
                      @click="openWeb(item)"
                    >
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                        <circle cx="12" cy="12" r="10"></circle>
                        <line x1="2" y1="12" x2="22" y2="12"></line>
                        <path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"></path>
                      </svg>
                    </button>

                    <!-- 在资源管理器中定位可执行文件 -->
                    <button
                      v-if="item.processPath"
                      type="button"
                      class="btn-icon btn-folder"
                      title="在资源管理器中定位该进程文件所在目录"
                      aria-label="定位文件位置"
                      @click="openLocation(item)"
                    >
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path>
                      </svg>
                    </button>

                    <!-- 复制详细信息 -->
                    <button
                      type="button"
                      class="btn-icon"
                      title="复制端口、进程与文件路径信息"
                      aria-label="复制详细信息"
                      @click="copyInfo(item)"
                    >
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                        <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                        <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                      </svg>
                    </button>

                    <!-- 结束进程 -->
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
              <div class="detail-row" v-if="pendingKillItem.processPath">
                <span class="label">程序文件:</span>
                <span class="val font-mono path-val" :title="pendingKillItem.processPath">{{ pendingKillItem.processPath }}</span>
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

.export-btn {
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

.export-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
  background: var(--accent-subtle, rgba(59, 130, 246, 0.1));
}

.export-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

html[data-theme="light"] .export-btn {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.16);
  color: #334155;
}

html[data-theme="light"] .export-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
  background: rgba(29, 78, 216, 0.08);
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
  overflow-x: hidden;
  overflow-y: auto;
  min-height: 0;
}

.port-table {
  width: 100%;
  table-layout: fixed;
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

.sortable-th {
  cursor: pointer;
  user-select: none;
  transition: all 0.15s ease;
}

.sortable-th:hover {
  background-color: var(--bg-hover, rgba(255, 255, 255, 0.05));
  color: var(--text);
}

.sortable-th.active {
  color: var(--accent);
  font-weight: 600;
}

html[data-theme="light"] .sortable-th:hover {
  background-color: rgba(15, 23, 42, 0.04);
  color: #0f172a;
}

html[data-theme="light"] .sortable-th.active {
  color: #1d4ed8;
}

.th-content {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.sort-icon {
  font-size: 11px;
  color: var(--text-dim);
  opacity: 0.4;
  transition: all 0.15s;
  user-select: none;
}

.sort-icon.active {
  opacity: 1;
  color: var(--accent);
  font-weight: 700;
}

html[data-theme="light"] .sort-icon.active {
  color: #1d4ed8;
}

.port-table td {
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
  color: var(--text);
  vertical-align: middle;
  overflow: hidden;
  text-overflow: ellipsis;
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
  overflow: hidden;
  max-width: 100%;
}

.port-num {
  font-family: Consolas, monospace;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--accent);
  white-space: nowrap;
}

.addr-sub {
  font-size: 11px;
  color: var(--text-dim);
  font-family: Consolas, monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.foreign-addr-cell {
  font-family: Consolas, monospace;
  font-size: 12px;
  color: var(--text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.foreign-addr-text {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
  cursor: default;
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

/* 进程名与可执行文件路径 */
.proc-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  width: 100%;
  overflow: hidden;
}

.proc-name-row {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  overflow: hidden;
}

.proc-name {
  font-weight: 600;
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.proc-path {
  font-size: 11px;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
  display: block;
  opacity: 0.85;
}

.sys-tag {
  font-size: 10.5px;
  padding: 1px 5px;
  border-radius: 3px;
  background: rgba(210, 153, 34, 0.15);
  color: #d29922;
  border: 1px solid rgba(210, 153, 34, 0.3);
  flex-shrink: 0;
}

/* 操作按钮 */
.btn-group-row {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  white-space: nowrap;
  flex-shrink: 0;
}

.btn-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  min-width: 26px;
  min-height: 26px;
  padding: 0 !important;
  margin: 0;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.15s;
  box-sizing: border-box;
}

.btn-icon svg {
  width: 14px;
  height: 14px;
  min-width: 14px;
  min-height: 14px;
  stroke: currentColor;
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
  fill: none;
  display: block;
  flex-shrink: 0;
}

.btn-icon:hover {
  border-color: var(--accent);
  color: var(--accent);
  background: var(--accent-subtle, rgba(59, 130, 246, 0.1));
}

.btn-icon.btn-web:hover {
  border-color: #0284c7;
  color: #0284c7;
  background: rgba(2, 132, 199, 0.12);
}

.btn-icon.btn-folder:hover {
  border-color: #d97706;
  color: #d97706;
  background: rgba(217, 119, 6, 0.12);
}

html[data-theme="light"] .btn-icon {
  background: #ffffff;
  border-color: rgba(15, 23, 42, 0.16);
  color: #334155;
}

html[data-theme="light"] .btn-icon:hover {
  background: rgba(29, 78, 216, 0.08);
  border-color: #1d4ed8;
  color: #1d4ed8;
}

html[data-theme="light"] .btn-icon.btn-web:hover {
  border-color: #0284c7;
  color: #0284c7;
  background: rgba(2, 132, 199, 0.1);
}

html[data-theme="light"] .btn-icon.btn-folder:hover {
  border-color: #d97706;
  color: #d97706;
  background: rgba(217, 119, 6, 0.1);
}

.path-val {
  word-break: break-all;
  font-size: 11.5px;
  max-height: 50px;
  overflow-y: auto;
}

.btn-kill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid rgba(248, 81, 73, 0.3);
  background: rgba(248, 81, 73, 0.1);
  color: #f85149;
  font-size: 11.5px;
  cursor: pointer;
  transition: all 0.15s;
  white-space: nowrap;
  flex-shrink: 0;
  line-height: 1.2;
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
