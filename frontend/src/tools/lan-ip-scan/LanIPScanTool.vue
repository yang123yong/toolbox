<script setup>
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { RunTool } from '@wailsjs/go/main/App'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('lan-ip-scan')
const { copy } = useClipboard()

const state = reactive({
  interfaces: [],
  selectedIface: '',
  prefix: '192.168.11',
  viewMode: 'grid', // 'grid' | 'list'
  isScanning: false,   // 是否处于单次扫描进行中
  showOnline: false,   // [ ] 上线（复选框状态，默认取消勾选为基准全显）
  showOffline: false,  // [ ] 下线（复选框状态，默认取消勾选为基准全显）
  isMonitoring: false, // 是否处于实时持续监测状态
  intervalSec: 5,      // 实时监测轮询间隔 (秒)，默认 5s
  round: 0,            // 监测轮次
  searchQuery: '',
  activeHost: null,
  timeoutMs: 300,
})

let pollTimer = null

// 初始化 1~254 网格节点
const items = ref(
  Array.from({ length: 254 }, (_, i) => ({
    host: i + 1,
    ip: `192.168.11.${i + 1}`,
    status: 'unscanned', // 'unscanned' | 'online' | 'offline'
    rttMs: -1,
    mac: '',
    changed: false, // 是否刚发生状态变动（用于局部高亮动画）
  }))
)

// 统计数量
const totalOnline = computed(() => items.value.filter(i => i.status === 'online').length)
const totalOffline = computed(() => items.value.filter(i => i.status === 'offline').length)
const totalUnscanned = computed(() => items.value.filter(i => i.status === 'unscanned').length)
const scannedCount = computed(() => 254 - totalUnscanned.value)

// 判断是否为基准监测状态（即未过滤模式：两者均未勾选 或 两者均勾选）
const isBaseline = computed(() => (!state.showOnline && !state.showOffline) || (state.showOnline && state.showOffline))

// 重置为基准监测（恢复全量 254 个 IP 显示）
function resetBaseline() {
  state.showOnline = false
  state.showOffline = false
}

// 判断主机在网格/列表中是否符合“上线”/“下线”状态筛选
function isItemVisible(item) {
  if (isBaseline.value) {
    return true
  }
  if (state.showOnline && !state.showOffline) {
    return item.status === 'online'
  }
  if (!state.showOnline && state.showOffline) {
    return item.status === 'offline'
  }
  return true
}

// 列表过滤
const filteredItems = computed(() => {
  return items.value.filter(item => {
    if (!isItemVisible(item)) return false

    if (state.searchQuery.trim()) {
      const q = state.searchQuery.trim().toLowerCase()
      const matchIp = item.ip.toLowerCase().includes(q)
      const matchMac = item.mac.toLowerCase().includes(q)
      const matchHost = String(item.host) === q
      return matchIp || matchMac || matchHost
    }

    return true
  })
})

// 获取本机网卡
async function loadInterfaces() {
  const res = await run({ action: 'get-interfaces' })
  if (Array.isArray(res) && res.length > 0) {
    state.interfaces = res
    const physical = res.find(i => !i.virtual)
    const defaultIface = physical || res[0]
    state.selectedIface = defaultIface.name
    state.prefix = defaultIface.prefix || '192.168.1'
    updateGridPrefix(state.prefix)
  }
}

// 选择网卡变更
function onIfaceChange() {
  const found = state.interfaces.find(i => i.name === state.selectedIface)
  if (found && found.prefix) {
    state.prefix = found.prefix
    updateGridPrefix(found.prefix)
  }
}

// 修改网段前缀更新 IP 列表
function updateGridPrefix(newPrefix) {
  const cleanPrefix = newPrefix.replace(/\.+$/, '').trim()
  items.value = Array.from({ length: 254 }, (_, i) => ({
    host: i + 1,
    ip: `${cleanPrefix}.${i + 1}`,
    status: 'unscanned',
    rttMs: -1,
    mac: '',
    changed: false,
  }))
  state.round = 0
}

// 停止轮询
function clearPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

// 单次基准扫描（扫描一次）
async function startSingleScan() {
  if (state.isScanning || runner.running || state.isMonitoring) return
  await runScanTask(false)
}

// 开关实时监测（点击按钮开启/关闭实时监测）
async function toggleRealtimeMonitor() {
  if (state.isMonitoring) {
    await stopScan()
  } else {
    if (state.isScanning || runner.running) return
    state.isMonitoring = true
    await runScanTask(true)
  }
}

// 执行后台扫描/实时监测任务
async function runScanTask(isContinuous) {
  if (!state.prefix.trim()) {
    runner.statusText = '请输入有效的网段前缀'
    return
  }

  clearPoll()
  const cleanPrefix = state.prefix.replace(/\.+$/, '').trim()

  // 如果是从未探测状态，先初始化网格
  if (totalUnscanned.value === 254) {
    updateGridPrefix(cleanPrefix)
  }

  if (!isContinuous) {
    state.isScanning = true
  }
  runner.running = true
  runner.status = 'running'
  runner.statusText = isContinuous ? '正在开启实时持续监测...' : '正在进行单次极速扫描...'

  // 1. 发起后台扫描/实时监测 (使用 silentRun 避免 run() 的 finally 将 running 提前置为 false)
  await silentRun({
    action: 'start-scan',
    prefix: cleanPrefix,
    timeoutMs: Number(state.timeoutMs) || 300,
    intervalMs: Math.max(100, Math.round((Number(state.intervalSec) || 5) * 1000)),
    continuous: isContinuous,
  })

  // 2. 开启高频轮询，使用增量 Diff 只更新状态发生变化的 IP 格子
  pollTimer = setInterval(async () => {
    try {
      const raw = await RunTool('lan-ip-scan', JSON.stringify({ action: 'get-progress' }))
      if (raw && Array.isArray(raw.items)) {
        const currentList = items.value
        state.round = raw.round || 0

        // 增量 Diff：只刷新有变动的 IP 格子，并高亮闪烁
        raw.items.forEach((newItem, idx) => {
          const oldItem = currentList[idx]
          if (!oldItem) return

          // 仅当 IP 状态发生改变（如 上线 -> 下线 或 下线 -> 上线）
          if (oldItem.status !== newItem.status) {
            if (oldItem.status !== 'unscanned') {
              oldItem.changed = true
              setTimeout(() => {
                oldItem.changed = false
              }, 2500)
            }
            oldItem.status = newItem.status
            oldItem.rttMs = newItem.rttMs
            oldItem.mac = newItem.mac || oldItem.mac
          } else {
            // 状态不变，仅更新延迟与 MAC，不重绘格子
            oldItem.rttMs = newItem.rttMs
            if (newItem.mac) oldItem.mac = newItem.mac
          }
        })

        if (raw.scanning) {
          if (!state.isMonitoring) {
            state.isScanning = true
          }
          runner.running = true
          runner.status = 'running'
          if (state.isMonitoring) {
            runner.statusText = `实时监测中 (第 ${raw.round || 1} 轮) · 上线 ${raw.totalOnline}，下线 ${raw.totalOffline}`
          } else {
            runner.statusText = `扫描中 (${raw.scannedCount}/254) · 上线 ${raw.totalOnline}，下线 ${raw.totalOffline}`
          }
        } else {
          // 扫描完成（单次模式）
          clearPoll()
          state.isScanning = false
          runner.running = false
          runner.status = 'ok'
          runner.statusText = `扫描完成：上线 ${raw.totalOnline} 个，下线 ${raw.totalOffline} 个`
        }
      }
    } catch (e) {
      clearPoll()
      state.isScanning = false
      runner.running = false
      state.isMonitoring = false
      runner.status = 'error'
      runner.statusText = String(e?.message || e)
    }
  }, 60)
}

// 停止/中断扫描或监测
async function stopScan() {
  clearPoll()
  await silentRun({ action: 'stop-scan' })
  state.isScanning = false
  runner.running = false
  state.isMonitoring = false
  runner.status = 'idle'
  runner.statusText = `已停止监测 (已完成 ${state.round || 1} 轮监测)`
}

// 导出 CSV
async function exportData() {
  const csvContent = await run({
    action: 'export',
    prefix: state.prefix,
    items: items.value,
  })

  if (csvContent) {
    const blob = new Blob(['\ufeff' + csvContent], { type: 'text/csv;charset=utf-8;' })
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `LAN_IP_Scan_${state.prefix}_${Date.now()}.csv`
    link.click()
    URL.revokeObjectURL(link.href)
  }
}

const copyToast = ref('')
const copyKey = ref('')

const contextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  item: null,
})

// 右键点击 IP 格子弹出上下文菜单
function onGridRightClick(event, item) {
  event.preventDefault()
  contextMenu.item = item

  const mouseX = event.clientX
  const mouseY = event.clientY
  const winWidth = window.innerWidth
  const winHeight = window.innerHeight

  contextMenu.x = mouseX + 200 > winWidth ? winWidth - 210 : mouseX
  contextMenu.y = mouseY + 360 > winHeight ? winHeight - 365 : mouseY
  contextMenu.visible = true
}

function closeContextMenu() {
  contextMenu.visible = false
}

function onWindowContextMenu(e) {
  if (!e.target.closest('.grid-item')) {
    closeContextMenu()
  }
}

// 呼出原生系统终端/服务命令
async function execCmd(cmdType) {
  if (!contextMenu.item || !contextMenu.item.ip) return
  const ip = contextMenu.item.ip
  closeContextMenu()

  if (cmdType === 'portscan') {
    openPortScanModal(ip)
    return
  }

  try {
    await run({
      action: 'exec-cmd',
      cmdType: cmdType,
      targetIp: ip,
    })
  } catch (e) {
    runner.statusText = `执行失败: ${e.message || e}`
  }
}

// 端口扫描 Modal 状态
const portScanModal = reactive({
  visible: false,
  targetIp: '192.168.11.92',
  singleStartPort: 1,
  singleEndPort: 65535,
  singlePortsList: '80, 443',
  tcpTimeoutMs: 50,
  rangeSubnet: '127.0.0.',
  rangeStart: 1,
  rangeEnd: 254,
  rangePorts: '25, 80, 443',
  ip1: 192,
  ip2: 168,
  ip3: 0,
  ip4: 1,
  cidrPrefix: 24,
  resultsText: '',
  isScanning: false,
  activeMode: '',
})

let portScanPollTimer = null

function openPortScanModal(ip) {
  const target = ip || state.prefix + '.1'
  portScanModal.targetIp = target

  // 拆解 IP 到网段与掩码控件
  const parts = target.split('.').map(n => parseInt(n, 10))
  if (parts.length === 4 && !parts.some(isNaN)) {
    portScanModal.ip1 = parts[0]
    portScanModal.ip2 = parts[1]
    portScanModal.ip3 = parts[2]
    portScanModal.ip4 = parts[3]
    portScanModal.rangeSubnet = `${parts[0]}.${parts[1]}.${parts[2]}.`
  }

  portScanModal.visible = true
}

function closePortScanModal() {
  clearPortScanPoll()
  stopPortScan()
  portScanModal.visible = false
}

function clearPortScanPoll() {
  if (portScanPollTimer) {
    clearInterval(portScanPollTimer)
    portScanPollTimer = null
  }
}

async function startPortScan(mode) {
  clearPortScanPoll()
  portScanModal.isScanning = true
  portScanModal.activeMode = mode
  portScanModal.resultsText = `[${new Date().toLocaleTimeString()}] 开始端口扫描...\n`

  let payload = {
    action: 'port-scan',
    mode: mode,
    timeoutMs: Number(portScanModal.tcpTimeoutMs) || 50,
  }

  if (mode === 'single-range') {
    payload.targetIp = portScanModal.targetIp
    payload.startPort = Number(portScanModal.singleStartPort) || 1
    payload.endPort = Number(portScanModal.singleEndPort) || 65535
  } else if (mode === 'single-list') {
    payload.targetIp = portScanModal.targetIp
    payload.portsList = portScanModal.singlePortsList
  } else if (mode === 'subnet-list') {
    payload.subnet = portScanModal.rangeSubnet
    payload.rangeStart = Number(portScanModal.rangeStart) || 1
    payload.rangeEnd = Number(portScanModal.rangeEnd) || 254
    payload.portsList = portScanModal.rangePorts
  } else if (mode === 'cidr-list') {
    payload.subnet = `${portScanModal.ip1}.${portScanModal.ip2}.${portScanModal.ip3}.${portScanModal.ip4}/${portScanModal.cidrPrefix}`
    payload.portsList = portScanModal.rangePorts
  }

  try {
    await run(payload)

    portScanPollTimer = setInterval(async () => {
      try {
        const res = await RunTool('lan-ip-scan', JSON.stringify({ action: 'get-port-progress' }))
        if (res) {
          if (Array.isArray(res.logs)) {
            portScanModal.resultsText = res.logs.join('\n')
            const textarea = document.getElementById('port-scan-textarea')
            if (textarea) {
              textarea.scrollTop = textarea.scrollHeight
            }
          }
          if (!res.scanning) {
            clearPortScanPoll()
            portScanModal.isScanning = false
          }
        }
      } catch (e) {
        clearPortScanPoll()
        portScanModal.isScanning = false
      }
    }, 100)
  } catch (e) {
    portScanModal.isScanning = false
    portScanModal.resultsText += `启动失败: ${e.message || e}\n`
  }
}

async function stopPortScan() {
  clearPortScanPoll()
  try {
    await run({ action: 'stop-port-scan' })
  } catch (e) {}
  portScanModal.isScanning = false
  portScanModal.resultsText += `[${new Date().toLocaleTimeString()}] 已停止扫描。\n`
}

// 带强实时 UI 反馈的复制处理
async function handleCopy(text, key, label = '内容') {
  if (!text) return
  const success = await copy(text)
  if (success) {
    copyKey.value = key
    copyToast.value = `已成功复制 ${label} 到剪贴板`
    setTimeout(() => {
      if (copyKey.value === key) {
        copyKey.value = ''
        copyToast.value = ''
      }
    }, 1600)
  }
}

function inspectHost(item) {
  state.activeHost = item
}

onMounted(() => {
  loadInterfaces()
  window.addEventListener('click', closeContextMenu)
  window.addEventListener('contextmenu', onWindowContextMenu)
})

onUnmounted(() => {
  clearPoll()
  window.removeEventListener('click', closeContextMenu)
  window.removeEventListener('contextmenu', onWindowContextMenu)
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    @run="startSingleScan"
  >
    <template #toolbar>
      <div class="scan-toolbar">
        <div class="toolbar-group">
          <!-- 网卡下拉选择 -->
          <label class="inline-field">
            <span>网卡：</span>
            <select v-model="state.selectedIface" @change="onIfaceChange">
              <option v-for="iface in state.interfaces" :key="iface.name" :value="iface.name">
                {{ iface.name }} ({{ iface.ip }})
              </option>
            </select>
          </label>

          <!-- 网段前缀 -->
          <label class="inline-field">
            <span>网段：</span>
            <input
              v-model="state.prefix"
              type="text"
              class="prefix-input"
              placeholder="如 192.168.11"
              @change="updateGridPrefix(state.prefix)"
            />
          </label>

          <!-- 单次扫描按钮 -->
          <button
            class="btn-start"
            :disabled="state.isScanning || runner.running || state.isMonitoring"
            type="button"
            @click="startSingleScan"
          >
            {{ (state.isScanning || runner.running) && !state.isMonitoring ? '扫描中...' : '开始扫描' }}
          </button>

          <!-- 监测间隔 (支持手动自由输入秒数，默认 5 秒) -->
          <label class="inline-field">
            <span>间隔：</span>
            <div class="interval-input-wrapper">
              <input
                v-model.number="state.intervalSec"
                type="number"
                class="interval-input"
                min="0.1"
                step="1"
                placeholder="5"
                :disabled="(state.isScanning || runner.running) && !state.isMonitoring"
              />
              <span class="interval-unit">秒</span>
            </div>
          </label>

          <!-- 实时监测控制按钮 -->
          <button
            :class="['btn-monitor', { active: state.isMonitoring }]"
            type="button"
            :disabled="(state.isScanning || runner.running) && !state.isMonitoring"
            @click="toggleRealtimeMonitor"
          >
            <span class="monitor-dot" v-if="state.isMonitoring"></span>
            {{ state.isMonitoring ? '停止实时监测' : '开启实时监测' }}
          </button>
        </div>

        <div class="toolbar-group meta-group">
          <!-- 图例 -->
          <div class="legend-bar">
            <span>图例：</span>
            <span class="legend-tag tag-offline"><i class="box-dot red"></i> 下线</span>
            <span class="legend-tag tag-online"><i class="box-dot green"></i> 上线</span>
            <span class="legend-tag tag-changed"><i class="box-dot yellow"></i> 状态变动</span>
          </div>

          <!-- 视图切换 -->
          <div class="view-toggle">
            <button
              :class="['toggle-btn', { active: state.viewMode === 'grid' }]"
              type="button"
              @click="state.viewMode = 'grid'"
            >
              网格显示
            </button>
            <button
              :class="['toggle-btn', { active: state.viewMode === 'list' }]"
              type="button"
              @click="state.viewMode = 'list'"
            >
              列表展示
            </button>
          </div>

          <!-- 导出按钮 -->
          <button class="ghost small" type="button" @click="exportData">
            导出 CSV
          </button>

          <!-- 数量统计 -->
          <div class="summary-counter">
            数量合计：<span class="txt-green">上线 {{ totalOnline }}</span>，<span class="txt-red">下线 {{ totalOffline }}</span>
          </div>
        </div>
      </div>
    </template>

    <!-- 主体区域 -->
    <div class="scan-container">
      <!-- 网段标题与复选框筛选栏（匹配参考截图 UX） -->
      <div class="scan-header">
        <div class="subnet-title">
          <h3>扫描结果</h3>
        </div>

        <!-- 参考截图结构：基准监测  已监测43个(第X轮)  [ ] 上线  [ ] 下线  未监测/监测中 -->
        <div class="filter-check-group">
          <button
            :class="['link-btn', { active: isBaseline }]"
            type="button"
            @click="resetBaseline"
          >
            基准监测
          </button>

          <span v-if="scannedCount > 0" class="scanned-tag">
            已监测{{ scannedCount }}个<template v-if="state.isMonitoring"> (第{{ state.round || 1 }}轮)</template>
          </span>

          <label class="checkbox-label">
            <input type="checkbox" v-model="state.showOnline" />
            <span>上线 <small v-if="totalOnline > 0">({{ totalOnline }})</small></span>
          </label>

          <label class="checkbox-label">
            <input type="checkbox" v-model="state.showOffline" />
            <span>下线 <small v-if="totalOffline > 0">({{ totalOffline }})</small></span>
          </label>

          <span :class="['status-text-badge', runner.running || state.isMonitoring ? 'running' : 'idle']">
            {{ state.isMonitoring ? '实时监测中' : (runner.running ? '扫描中' : (scannedCount === 0 ? '未监测' : '已完成')) }}
          </span>
        </div>
      </div>

      <!-- 网格矩阵视图 -->
      <div v-if="state.viewMode === 'grid'" class="grid-matrix-wrapper">
        <div class="grid-matrix">
          <div
            v-for="item in items"
            :key="item.host"
            v-show="isItemVisible(item)"
            :class="['grid-item', item.status, { changed: item.changed }]"
            :title="`${item.ip}\n状态: ${item.status === 'online' ? '上线' : item.status === 'offline' ? '下线' : '未监测'}\n延迟: ${item.rttMs >= 0 ? item.rttMs + ' ms' : '-'}\nMAC: ${item.mac || '-'}`"
            @click="inspectHost(item)"
            @contextmenu.prevent="onGridRightClick($event, item)"
          >
            <span class="host-num">{{ item.host }}</span>
          </div>
        </div>
      </div>

      <!-- 右键 IP 上下文菜单（对齐参考截图） -->
      <div
        v-if="contextMenu.visible && contextMenu.item"
        class="ip-context-menu"
        :style="{ top: contextMenu.y + 'px', left: contextMenu.x + 'px' }"
        @click.stop
      >
        <div class="menu-header">
          IP: {{ contextMenu.item.ip }}
        </div>
        <div class="menu-divider"></div>

        <div class="menu-item" @click="execCmd('portscan')">
          <span>端口扫描(S)</span>
        </div>
        <div class="menu-item" @click="execCmd('share')">
          <span>访问共享目录</span>
        </div>
        <div class="menu-item" @click="execCmd('browser')">
          <span>浏览网页(V)</span>
        </div>
        <div class="menu-item" @click="execCmd('ping')">
          <span>调用Ping命令</span>
        </div>
        <div class="menu-item" @click="execCmd('tracert')">
          <span>调用Tracert(R)</span>
        </div>
        <div class="menu-item" @click="execCmd('telnet')">
          <span>调用Telnet(T)</span>
        </div>
        <div class="menu-item" @click="execCmd('netstat')">
          <span>调用netstat(N)</span>
        </div>
        <div class="menu-item" @click="execCmd('arp')">
          <span>调用ARP(A)</span>
        </div>

        <div class="menu-divider"></div>
        <div class="menu-item" @click="handleCopy(contextMenu.item.ip, contextMenu.item.ip, 'IP 地址'); closeContextMenu()">
          <span>复制 IP 地址</span>
        </div>
        <div class="menu-item" @click="inspectHost(contextMenu.item); closeContextMenu()">
          <span>查看主机详情</span>
        </div>
      </div>

      <!-- 列表展示视图 -->
      <div v-else-if="state.viewMode === 'list'" class="list-view-wrapper">
        <div class="list-search-bar">
          <input
            v-model="state.searchQuery"
            type="text"
            placeholder="搜索 IP 地址 / MAC 地址 / 主机号..."
            class="search-input"
          />
        </div>

        <table class="data-table">
          <thead>
            <tr>
              <th style="width: 80px">主机号</th>
              <th>IP 地址</th>
              <th style="width: 120px">状态</th>
              <th style="width: 120px">响应延迟</th>
              <th>MAC 地址</th>
              <th style="width: 100px">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in filteredItems" :key="item.host">
              <td class="td-center">{{ item.host }}</td>
              <td class="td-mono">{{ item.ip }}</td>
              <td>
                <span v-if="item.status === 'online'" class="status-badge online">上线</span>
                <span v-else-if="item.status === 'offline'" class="status-badge offline">下线</span>
                <span v-else class="status-badge unscanned">未监测</span>
              </td>
              <td class="td-mono">
                {{ item.rttMs >= 0 ? item.rttMs + ' ms' : '-' }}
              </td>
              <td class="td-mono">{{ item.mac || '-' }}</td>
              <td>
                <button
                  :class="['ghost small', { 'btn-copied': copyKey === item.ip }]"
                  type="button"
                  @click="handleCopy(item.ip, item.ip, 'IP 地址')"
                >
                  {{ copyKey === item.ip ? '✓ 已复制' : '复制 IP' }}
                </button>
              </td>
            </tr>
            <tr v-if="filteredItems.length === 0">
              <td colspan="6" class="empty-tip">未找到匹配的主机记录</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 复制成功 Toast 浮动提示框 -->
    <transition name="toast-fade">
      <div v-if="copyToast" class="copy-toast-tip">
        <span class="toast-icon">✓</span> {{ copyToast }}
      </div>
    </transition>

    <!-- 弹窗：主机详情 -->
    <div v-if="state.activeHost" class="modal-overlay" @click.self="state.activeHost = null">
      <div class="modal-card">
        <header class="modal-head">
          <h4>主机详情：{{ state.activeHost.ip }}</h4>
          <button class="icon-btn" type="button" @click="state.activeHost = null">✕</button>
        </header>
        <div class="modal-body">
          <div class="detail-row">
            <span class="label">主机号：</span>
            <span class="val">{{ state.activeHost.host }}</span>
          </div>
          <div class="detail-row">
            <span class="label">IP 地址：</span>
            <span class="val font-mono">{{ state.activeHost.ip }}</span>
          </div>
          <div class="detail-row">
            <span class="label">监测状态：</span>
            <span :class="['val', state.activeHost.status === 'online' ? 'txt-green' : 'txt-red']">
              {{ state.activeHost.status === 'online' ? '上线' : state.activeHost.status === 'offline' ? '下线' : '未监测' }}
            </span>
          </div>
          <div class="detail-row">
            <span class="label">响应延迟：</span>
            <span class="val font-mono">{{ state.activeHost.rttMs >= 0 ? state.activeHost.rttMs + ' ms' : '无响应 / 超时' }}</span>
          </div>
          <div class="detail-row">
            <span class="label">MAC 地址：</span>
            <span class="val font-mono">{{ state.activeHost.mac || '未查到 / 无缓存' }}</span>
          </div>
        </div>
        <footer class="modal-foot">
          <button
            :class="['ghost', { 'btn-copied': copyKey === 'ip' }]"
            type="button"
            @click="handleCopy(state.activeHost.ip, 'ip', 'IP 地址')"
          >
            {{ copyKey === 'ip' ? '✓ 已复制 IP' : '复制 IP' }}
          </button>
          <button
            :class="['ghost', { 'btn-copied': copyKey === 'json' }]"
            type="button"
            @click="handleCopy(JSON.stringify(state.activeHost, null, 2), 'json', 'JSON 详情')"
          >
            {{ copyKey === 'json' ? '✓ 已复制 JSON' : '复制 JSON' }}
          </button>
          <button type="button" @click="state.activeHost = null">关闭</button>
        </footer>
      </div>
    </div>

    <!-- 弹窗：端口扫描 (统一现代暗色 UI 风格) -->
    <div v-if="portScanModal.visible" class="port-scan-modal-overlay" @click.self="closePortScanModal">
      <div class="port-scan-win">
        <header class="port-scan-win-head">
          <div class="win-title">
            <span class="win-icon">📡</span>
            <span>端口扫描</span>
          </div>
          <button class="win-btn-close" type="button" title="关闭" @click="closePortScanModal">✕</button>
        </header>

        <div class="port-scan-win-body">
          <!-- 区域 1：单个IP批量端口扫描 -->
          <div class="ps-section">
            <div class="ps-section-title">单个IP批量端口扫描</div>
            <div class="ps-row">
              <span class="ps-label">IP或域名</span>
              <input v-model="portScanModal.targetIp" type="text" class="ps-input ip-domain-input" />
              
              <span class="ps-label">端口:</span>
              <input v-model.number="portScanModal.singleStartPort" type="number" class="ps-input num-input" min="1" max="65535" />
              <span class="ps-sep">-</span>
              <input v-model.number="portScanModal.singleEndPort" type="number" class="ps-input num-input" min="1" max="65535" />

              <button class="ps-btn btn-scan" type="button" :disabled="portScanModal.isScanning" @click="startPortScan('single-range')">扫描</button>
              <button class="ps-btn btn-stop" type="button" :disabled="!portScanModal.isScanning" @click="stopPortScan">停止</button>

              <span class="ps-label tcp-timeout-label">TCP超时毫秒:</span>
              <input v-model.number="portScanModal.tcpTimeoutMs" type="number" class="ps-input timeout-input" min="10" max="10000" />
            </div>

            <div class="ps-row">
              <span class="ps-label">多个端口范围</span>
              <input v-model="portScanModal.singlePortsList" type="text" class="ps-input ports-list-input" placeholder="如 80, 443, 8080-8090" />
              <button class="ps-btn btn-scan" type="button" :disabled="portScanModal.isScanning" @click="startPortScan('single-list')">扫描</button>
              <button class="ps-btn btn-stop" type="button" :disabled="!portScanModal.isScanning" @click="stopPortScan">停止</button>
            </div>
          </div>

          <!-- 区域 2：IP段多个端口扫描（结束值可为空） -->
          <div class="ps-section">
            <div class="ps-section-title">IP段多个端口扫描（结束值可为空）</div>
            <div class="ps-row">
              <span class="ps-label">IP网段:</span>
              <input v-model="portScanModal.rangeSubnet" type="text" class="ps-input subnet-input" placeholder="127.0.0." />

              <span class="ps-label">开始:</span>
              <input v-model.number="portScanModal.rangeStart" type="number" class="ps-input num-input-small" min="1" max="255" />

              <span class="ps-label">结束:</span>
              <input v-model.number="portScanModal.rangeEnd" type="number" class="ps-input num-input-small" min="1" max="255" />

              <span class="ps-label">端口:</span>
              <input v-model="portScanModal.rangePorts" type="text" class="ps-input ports-short-input" placeholder="25, 80, 443" />

              <button class="ps-btn btn-scan" type="button" :disabled="portScanModal.isScanning" @click="startPortScan('subnet-list')">扫描</button>
              <button class="ps-btn btn-stop" type="button" :disabled="!portScanModal.isScanning" @click="stopPortScan">停止</button>
            </div>

            <div class="ps-row">
              <span class="ps-label">IP/掩码位</span>
              <div class="ip-cidr-group">
                <input v-model.number="portScanModal.ip1" type="number" class="ps-input octet-input" min="0" max="255" />
                <input v-model.number="portScanModal.ip2" type="number" class="ps-input octet-input" min="0" max="255" />
                <input v-model.number="portScanModal.ip3" type="number" class="ps-input octet-input" min="0" max="255" />
                <input v-model.number="portScanModal.ip4" type="number" class="ps-input octet-input" min="0" max="255" />
                <span class="ps-sep">/</span>
                <input v-model.number="portScanModal.cidrPrefix" type="number" class="ps-input octet-input" min="1" max="32" />
              </div>

              <button class="ps-btn btn-scan" type="button" :disabled="portScanModal.isScanning" @click="startPortScan('cidr-list')">扫描</button>
              <button class="ps-btn btn-stop" type="button" :disabled="!portScanModal.isScanning" @click="stopPortScan">停止</button>
            </div>
          </div>

          <!-- 区域 3：端口扫描结果展示区 -->
          <div class="ps-results-section">
            <div class="ps-results-header">
              <span>端口扫描结果</span>
              <button
                type="button"
                class="ps-copy-btn"
                @click="handleCopy(portScanModal.resultsText, 'portscan-logs', '端口扫描结果')"
              >
                复制结果
              </button>
            </div>
            <textarea
              id="port-scan-textarea"
              class="ps-results-textarea"
              readonly
              :value="portScanModal.resultsText"
              placeholder="扫描结果将在此处实时打印..."
            ></textarea>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.scan-toolbar {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
}

.toolbar-group {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.meta-group {
  justify-content: space-between;
  border-top: 1px dashed var(--border-color, #2a384b);
  padding-top: 8px;
}

.inline-field {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text);
  font-weight: 500;
}

.prefix-input {
  width: 130px;
  padding: 4px 8px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #34485e);
  background: var(--bg-input, #1c2836);
  color: var(--text, #e1e7ed);
}

.inline-field select {
  padding: 4px 8px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #34485e);
  background: var(--bg-input, #1c2836);
  color: var(--text, #e1e7ed);
  outline: none;
  font-size: 13px;
}

.btn-start {
  background: #1890ff;
  color: #fff;
  border: none;
  padding: 5px 16px;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}
.btn-start:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-stop {
  background: #f5222d;
  color: #fff;
  border: none;
  padding: 5px 16px;
  border-radius: 4px;
  cursor: pointer;
}
.btn-stop:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.btn-monitor {
  background: #059669;
  color: #fff;
  border: none;
  padding: 5px 14px;
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
  transition: all 0.3s ease;
}
.btn-monitor:hover {
  background: #10b981;
}
.btn-monitor:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  pointer-events: none;
}
.btn-monitor.active {
  background: #dc2626;
  animation: pulse-monitor-btn 1.5s infinite alternate;
}

@keyframes pulse-monitor-btn {
  0% { box-shadow: 0 0 0 0 rgba(220, 38, 38, 0.4); }
  100% { box-shadow: 0 0 8px 3px rgba(220, 38, 38, 0.8); }
}

.monitor-dot {
  width: 8px;
  height: 8px;
  background: #ffffff;
  border-radius: 50%;
  display: inline-block;
  animation: blink-dot 0.8s infinite alternate;
}

@keyframes blink-dot {
  0% { opacity: 0.3; }
  100% { opacity: 1; }
}

.legend-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
  color: var(--text);
  font-weight: 500;
}

.box-dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 2px;
  margin-right: 4px;
}
.box-dot.green { background: #10b981; }
.box-dot.red { background: #ef4444; }
.box-dot.yellow { background: #f59e0b; }

.view-toggle {
  display: flex;
  border: 1px solid var(--border-color, #34485e);
  border-radius: 4px;
  overflow: hidden;
}

.toggle-btn {
  background: transparent;
  border: none;
  color: var(--text-dim, #a0aec0);
  padding: 4px 12px;
  font-size: 12px;
  cursor: pointer;
  font-weight: 500;
}
.toggle-btn.active {
  background: var(--accent, #2b3e55);
  color: #fff;
  font-weight: bold;
}

.summary-counter {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
}

.txt-green { color: #10b981; }
.txt-red { color: #ef4444; }

.scan-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 12px;
}

.scan-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid var(--border-color, #2a384b);
  padding-bottom: 8px;
}

.subnet-title h3 {
  margin: 0;
  font-size: 16px;
  color: var(--accent, #40a9ff);
  font-weight: 700;
}

/* 匹配参考截图的监测状态筛选栏 CSS */
.filter-check-group {
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 13px;
  color: var(--text);
}

.link-btn {
  background: transparent;
  border: none;
  color: var(--accent, #1890ff);
  text-decoration: underline;
  cursor: pointer;
  padding: 0;
  font-size: 13px;
  font-weight: 600;
}
.link-btn.active {
  font-weight: bold;
}

.scanned-tag {
  color: var(--accent, #40a9ff);
  font-size: 12px;
  font-weight: 600;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  user-select: none;
  color: var(--text);
  font-weight: 500;
}
.checkbox-label input[type="checkbox"] {
  cursor: pointer;
  accent-color: #1890ff;
}

.status-text-badge {
  font-size: 12px;
  padding: 2px 6px;
  border-radius: 4px;
}
.status-text-badge.running {
  color: var(--accent, #40a9ff);
  font-weight: 600;
  animation: pulse-text 1s infinite alternate;
}
.status-text-badge.idle {
  color: var(--text-dim, #64748b);
  font-weight: 500;
}

@keyframes pulse-text {
  0% { opacity: 0.6; }
  100% { opacity: 1; }
}

/* 矩阵网格 css */
.grid-matrix-wrapper {
  background: var(--bg-card, #16202c);
  padding: 12px;
  border-radius: 8px;
  border: 1px solid var(--border-color, #2a384b);
}

.grid-matrix {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(38px, 1fr));
  gap: 5px;
}

.grid-item {
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  border-radius: 4px;
  border: 1px solid rgba(0, 0, 0, 0.4);
  cursor: pointer;
  user-select: none;
  transition: background 0.3s ease, border-color 0.3s ease, transform 0.2s ease;
}

.grid-item:hover {
  transform: translateY(-2px) scale(1.18);
  z-index: 10;
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.6);
}

.grid-item.changed {
  animation: pulse-changed-box 1.2s ease-in-out 2 alternate;
  z-index: 20;
}

@keyframes pulse-changed-box {
  0% {
    transform: scale(1);
    box-shadow: 0 0 0 0 rgba(245, 158, 11, 0.9);
  }
  50% {
    transform: scale(1.22);
    box-shadow: 0 0 18px 6px rgba(245, 158, 11, 1);
    border-color: #f59e0b;
  }
  100% {
    transform: scale(1);
    box-shadow: 0 0 0 0 rgba(245, 158, 11, 0.9);
  }
}

.grid-item.online {
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  border-color: #34d399;
  box-shadow: 0 2px 6px rgba(16, 185, 129, 0.25);
}

.grid-item.offline {
  background: linear-gradient(135deg, #ef4444 0%, #b91c1c 100%);
  color: #ffffff;
  border-color: #f87171;
  box-shadow: 0 2px 6px rgba(239, 68, 68, 0.2);
}

.grid-item.unscanned {
  background: #1e293b;
  color: #64748b;
  border-color: #334155;
}

.host-num {
  font-size: 11px;
}

/* 列表视图 */
.list-view-wrapper {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.search-input {
  width: 100%;
  max-width: 360px;
  padding: 6px 12px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #34485e);
  background: var(--bg-input, #1c2836);
  color: var(--text, #fff);
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  background: var(--bg-card, #16202c);
  border-radius: 6px;
  overflow: hidden;
  font-size: 13px;
}

.data-table th, .data-table td {
  padding: 8px 12px;
  border-bottom: 1px solid var(--border-color, #2a384b);
  text-align: left;
}

.data-table th {
  background: var(--bg-header, #1f2d3d);
  color: var(--text-dim, #a0aec0);
  font-weight: 600;
}

.td-center { text-align: center; }
.td-mono { font-family: monospace; }

.status-badge {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 11px;
}
.status-badge.online { background: rgba(16, 185, 129, 0.2); color: #10b981; }
.status-badge.offline { background: rgba(239, 68, 68, 0.2); color: #ef4444; }
.status-badge.unscanned { background: rgba(100, 116, 139, 0.2); color: #64748b; }

.empty-tip {
  text-align: center;
  color: var(--text-dim, #718096);
  padding: 24px;
}

/* 弹窗样式 */
.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(2px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-card {
  background: var(--bg-panel, #1a2634);
  border-radius: 8px;
  width: 380px;
  border: 1px solid var(--border-strong, #34485e);
  overflow: hidden;
  box-shadow: var(--shadow, 0 10px 25px rgba(0, 0, 0, 0.5));
}

.modal-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background: var(--bg-elevated, #223246);
  border-bottom: 1px solid var(--border, #34485e);
}
.modal-head h4 { margin: 0; font-size: 15px; color: var(--text, #fff); font-weight: 700; }

.modal-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  font-size: 13px;
  background: var(--bg-panel, #1a2634);
}

.detail-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.detail-row .label { color: var(--text-dim, #a0aec0); font-weight: 500; }
.detail-row .val { color: var(--text, #fff); font-weight: 600; }
.font-mono { font-family: monospace; }

.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 12px 16px;
  background: var(--bg-panel, #1a2634);
  border-top: 1px solid var(--border, #34485e);
}

/* 右键上下文菜单样式（对齐参考截图） */
.ip-context-menu {
  position: fixed;
  z-index: 3000;
  width: 195px;
  background: var(--bg-panel, #1c2836);
  border: 1px solid var(--border-strong, #34485e);
  border-radius: 6px;
  box-shadow: var(--shadow, 0 8px 24px rgba(0, 0, 0, 0.5));
  padding: 4px 0;
  font-size: 13px;
  color: var(--text, #e2e8f0);
  user-select: none;
  animation: menu-fade-in 0.15s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes menu-fade-in {
  from { opacity: 0; transform: scale(0.95); }
  to { opacity: 1; transform: scale(1); }
}

.menu-header {
  padding: 6px 14px;
  font-weight: bold;
  color: var(--accent, #40a9ff);
  font-family: monospace;
  font-size: 13px;
}

.menu-divider {
  height: 1px;
  background: var(--border, #2a384b);
  margin: 4px 0;
}

.menu-item {
  padding: 6px 14px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--text, #cbd5e1);
  transition: background 0.15s ease, color 0.15s ease;
}

.menu-item:hover {
  background: var(--accent, #1890ff);
  color: #ffffff;
}

.btn-copied {
  background: rgba(16, 185, 129, 0.25) !important;
  color: #10b981 !important;
  border-color: #10b981 !important;
  font-weight: 600 !important;
}

.copy-toast-tip {
  position: fixed;
  top: 70px;
  right: 28px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.4);
  z-index: 2500;
  display: flex;
  align-items: center;
  gap: 8px;
}

.toast-icon {
  font-weight: bold;
}

.toast-fade-enter-active, .toast-fade-leave-active {
  transition: all 0.3s ease;
}
.toast-fade-enter-from, .toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-12px);
}

/* 统一 UI 风格的端口扫描弹窗样式 */
.port-scan-modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.65);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 3500;
  font-family: inherit;
}

.port-scan-win {
  width: 740px;
  background: var(--bg-panel, #1e293b);
  border: 1px solid var(--border-strong, rgba(255, 255, 255, 0.12));
  box-shadow: var(--shadow, 0 20px 40px rgba(0, 0, 0, 0.6));
  border-radius: 10px;
  overflow: hidden;
  color: var(--text, #eaf0f7);
  display: flex;
  flex-direction: column;
}

.port-scan-win-head {
  height: 44px;
  background: var(--bg-elevated, #16202c);
  border-bottom: 1px solid var(--border, #2a384b);
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 16px;
  user-select: none;
}

.win-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--accent, #40a9ff);
}

.win-icon {
  font-size: 16px;
}

.win-btn-close {
  width: 28px;
  height: 28px;
  background: transparent;
  border: none;
  font-size: 14px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-dim, #94a3b8);
  border-radius: 4px;
  transition: all 0.2s ease;
}

.win-btn-close:hover {
  background: rgba(239, 68, 68, 0.2);
  color: #ef4444;
}

.port-scan-win-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  background: var(--bg-panel, #16202c);
  font-size: 13px;
}

.ps-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
  background: var(--bg-card, rgba(255, 255, 255, 0.025));
  border: 1px solid var(--border, #243447);
  padding: 12px;
  border-radius: 8px;
}

.ps-section-title {
  font-weight: 600;
  font-size: 13px;
  color: var(--accent, #38bdf8);
  display: flex;
  align-items: center;
  gap: 6px;
}

.ps-section-title::before {
  content: "";
  display: inline-block;
  width: 3px;
  height: 12px;
  background: var(--accent, #38bdf8);
  border-radius: 2px;
}

.ps-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: nowrap;
}

.ps-label {
  font-size: 13px;
  color: var(--text-dim, #94a3b8);
  white-space: nowrap;
  flex-shrink: 0;
}

.ps-sep {
  font-size: 13px;
  color: var(--text-dim, #64748b);
  margin: 0 2px;
  flex-shrink: 0;
}

.ps-input {
  background: var(--bg-input, #0f172a);
  border: 1px solid var(--border, #2d3e52);
  color: var(--text, #f1f5f9);
  font-size: 13px;
  padding: 4px 8px;
  height: 28px;
  border-radius: 4px;
  box-sizing: border-box;
  font-family: monospace, sans-serif;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
  outline: none;
  flex-shrink: 0;
}

.ps-input:focus {
  border-color: #38bdf8;
  box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.2);
}

/* 隐藏数字输入框默认的上下箭头，保证数字清晰居中显示 */
.ps-input::-webkit-outer-spin-button,
.ps-input::-webkit-inner-spin-button,
.interval-input::-webkit-outer-spin-button,
.interval-input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}
.ps-input[type="number"],
.interval-input[type="number"] {
  -moz-appearance: textfield;
}

.interval-input-wrapper {
  display: flex;
  align-items: center;
  gap: 4px;
}

.interval-input {
  width: 52px;
  padding: 4px 6px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #34485e);
  background: var(--bg-input, #1c2836);
  color: var(--text-color, #e1e7ed);
  text-align: center;
  font-size: 13px;
  outline: none;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.interval-input:focus {
  border-color: #38bdf8;
  box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.2);
}

.interval-unit {
  font-size: 13px;
  color: var(--text-dim, #94a3b8);
}

.ip-domain-input { width: 130px; }
.num-input { width: 62px; }
.timeout-input { width: 52px; }
.ports-list-input { width: 150px; }
.subnet-input { width: 115px; }
.num-input-small { width: 52px; }
.ports-short-input { width: 120px; }

.ip-cidr-group {
  display: flex;
  align-items: center;
  gap: 3px;
  flex-shrink: 0;
}

.octet-input {
  width: 50px;
  padding: 4px 2px;
  text-align: center;
}

.tcp-timeout-label {
  margin-left: 6px;
}

/* 统一现代风格按钮：绿色 [扫描]，红色 [停止] */
.ps-btn {
  border: none;
  height: 28px;
  padding: 0 14px;
  min-width: 58px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
  white-space: nowrap;
  flex-shrink: 0;
}

.ps-btn.btn-scan {
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  box-shadow: 0 2px 6px rgba(16, 185, 129, 0.3);
}
.ps-btn.btn-scan:hover:not(:disabled) {
  background: linear-gradient(135deg, #34d399 0%, #10b981 100%);
  box-shadow: 0 4px 10px rgba(16, 185, 129, 0.4);
}

.ps-btn.btn-stop {
  background: linear-gradient(135deg, #ef4444 0%, #dc2626 100%);
  color: #ffffff;
  box-shadow: 0 2px 6px rgba(239, 68, 68, 0.3);
}
.ps-btn.btn-stop:hover:not(:disabled) {
  background: linear-gradient(135deg, #f87171 0%, #ef4444 100%);
  box-shadow: 0 4px 10px rgba(239, 68, 68, 0.4);
}

.ps-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
  box-shadow: none;
}

.ps-results-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ps-results-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 600;
  color: var(--text, #e2e8f0);
}

.ps-copy-btn {
  background: transparent;
  border: 1px solid var(--border-color, #334155);
  color: #38bdf8;
  padding: 2px 10px;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s ease;
}
.ps-copy-btn:hover {
  background: rgba(56, 189, 248, 0.15);
  border-color: #38bdf8;
}

.ps-results-textarea {
  width: 100%;
  height: 240px;
  background: #090d14;
  border: 1px solid var(--border-color, #243447);
  color: #4ade80;
  font-family: Consolas, Monaco, "Courier New", monospace;
  font-size: 12.5px;
  padding: 10px;
  border-radius: 6px;
  box-sizing: border-box;
  resize: vertical;
  line-height: 1.5;
  outline: none;
}

.ps-results-textarea::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}
.ps-results-textarea::-webkit-scrollbar-thumb {
  background: #334155;
  border-radius: 3px;
}
.ps-results-textarea::-webkit-scrollbar-track {
  background: #0f172a;
}
</style>
