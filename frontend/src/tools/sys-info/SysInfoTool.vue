<script setup>
import { onMounted, reactive, ref } from 'vue'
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

const { state: runner, run } = useToolRunner('sys-info')
const { copy } = useClipboard()

const sysData = ref(null)
const activeTab = ref('overview') // 'overview' | 'disks' | 'net' | 'env'
const copyToast = ref('')

async function fetchSysInfo() {
  runner.running = true
  runner.status = 'running'
  runner.statusText = '正在采集本地系统硬件与运行信息...'

  try {
    const res = await run({ action: 'get-sys-info' })
    if (res && res.os) {
      sysData.value = res
      runner.running = false
      runner.status = 'ok'
      runner.statusText = `系统信息已更新 · ${res.timeNow}`
    } else {
      runner.running = false
      runner.status = 'error'
      runner.statusText = '采集系统信息失败'
    }
  } catch (e) {
    runner.running = false
    runner.status = 'error'
    runner.statusText = `采集异常: ${e?.message || e}`
  }
}

function getMemoryStatusColor(pct) {
  if (pct >= 85) return '#ef4444' // red
  if (pct >= 70) return '#f59e0b' // yellow
  return '#10b981' // green
}

async function copyReport() {
  if (!sysData.value) return
  const d = sysData.value
  const diskLines = d.disks
    ? d.disks.map(disk => `  - ${disk.drive} 总计 ${disk.totalGB} GB / 已用 ${disk.usedGB} GB (${disk.usedPercent}%)`).join('\n')
    : '无'

  const netLines = d.netIfs
    ? d.netIfs.map(ni => `  - ${ni.name}: MAC [${ni.mac}] IPv4 [${ni.ipv4 ? ni.ipv4.join(', ') : '无'}]`).join('\n')
    : '无'

  const report = `================ 系统报告 ================
采集时间: ${d.timeNow}
操作系统: ${d.os.caption} (${d.os.goarch})
主机名称: ${d.os.hostname}
登录用户: ${d.os.username}
开机时间: ${d.os.bootTimeText}
持续运行: ${d.os.uptimeText}

[ 处理器 & 内存 ]
CPU 型号: ${d.cpu.model} (${d.cpu.logicalCores} 逻辑核心)
RAM 内存: ${d.memory.totalMB} MB (已用 ${d.memory.usedMB} MB / ${d.memory.usedPercent}%)

[ 磁盘挂载 ]
${diskLines}

[ 网络网卡 ]
${netLines}
==========================================`

  const ok = await copy(report)
  if (ok) {
    copyToast.value = '系统报告已成功复制到剪贴板！'
    setTimeout(() => {
      copyToast.value = ''
    }, 2000)
  }
}

onMounted(() => {
  fetchSysInfo()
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
    @run="fetchSysInfo"
  >
    <template #toolbar>
      <div class="sys-toolbar">
        <div class="toolbar-left">
          <button class="btn-refresh" type="button" :disabled="runner.running" @click="fetchSysInfo">
            <span :class="['refresh-icon', { spinning: runner.running }]">🔄</span>
            刷新系统信息
          </button>
          <button class="ghost small" type="button" :disabled="!sysData" @click="copyReport">
            复制系统报告
          </button>
        </div>

        <div class="tab-nav" v-if="sysData">
          <button
            :class="['tab-btn', { active: activeTab === 'overview' }]"
            type="button"
            @click="activeTab = 'overview'"
          >
            系统与硬件
          </button>
          <button
            :class="['tab-btn', { active: activeTab === 'disks' }]"
            type="button"
            @click="activeTab = 'disks'"
          >
            磁盘存储 ({{ sysData.disks ? sysData.disks.length : 0 }})
          </button>
          <button
            :class="['tab-btn', { active: activeTab === 'net' }]"
            type="button"
            @click="activeTab = 'net'"
          >
            网卡设备 ({{ sysData.netIfs ? sysData.netIfs.length : 0 }})
          </button>
        </div>
      </div>
    </template>

    <div class="sys-container">
      <!-- 复制 Toast 提示 -->
      <transition name="toast-fade">
        <div v-if="copyToast" class="copy-toast-tip">
          ✓ {{ copyToast }}
        </div>
      </transition>

      <div v-if="!sysData && runner.running" class="loading-state">
        <div class="spinner"></div>
        <span>正在读取本地硬件及系统配置...</span>
      </div>

      <template v-else-if="sysData">
        <!-- 顶部核心指标速览面板 -->
        <div class="metrics-grid">
          <!-- 卡片 1：操作系统 -->
          <div class="metric-card">
            <div class="metric-header">
              <span class="metric-icon">💻</span>
              <span class="metric-title">操作系统</span>
            </div>
            <div class="metric-value font-mono">{{ sysData.os.caption }}</div>
            <div class="metric-sub">
              <span>主机: {{ sysData.os.hostname }}</span>
              <span>架构: {{ sysData.os.goarch }}</span>
            </div>
          </div>

          <!-- 卡片 2：CPU 处理器 -->
          <div class="metric-card">
            <div class="metric-header">
              <span class="metric-icon">⚡</span>
              <span class="metric-title">处理器 (CPU)</span>
            </div>
            <div class="metric-value font-mono">{{ sysData.cpu.logicalCores }} 逻辑核心</div>
            <div class="metric-sub truncate" :title="sysData.cpu.model">
              {{ sysData.cpu.model }}
            </div>
          </div>

          <!-- 卡片 3：内存使用 -->
          <div class="metric-card">
            <div class="metric-header">
              <span class="metric-icon">🧠</span>
              <span class="metric-title">RAM 内存使用率</span>
              <span class="metric-badge" :style="{ background: getMemoryStatusColor(sysData.memory.usedPercent) }">
                {{ sysData.memory.usedPercent }}%
              </span>
            </div>
            <div class="metric-progress-bar">
              <div
                class="progress-fill"
                :style="{
                  width: sysData.memory.usedPercent + '%',
                  background: getMemoryStatusColor(sysData.memory.usedPercent)
                }"
              ></div>
            </div>
            <div class="metric-sub">
              <span>已用: {{ sysData.memory.usedMB }} MB</span>
              <span>总量: {{ sysData.memory.totalMB }} MB</span>
            </div>
          </div>

          <!-- 卡片 4：运行时间 -->
          <div class="metric-card">
            <div class="metric-header">
              <span class="metric-icon">⏱</span>
              <span class="metric-title">系统持续运行时间</span>
            </div>
            <div class="metric-value text-green">{{ sysData.os.uptimeText }}</div>
            <div class="metric-sub">
              <span>本次开机: {{ sysData.os.bootTimeText }}</span>
            </div>
          </div>
        </div>

        <!-- TAB 1: 系统与硬件 -->
        <div v-if="activeTab === 'overview'" class="tab-pane">
          <div class="info-section">
            <div class="section-head">
              <h3>基本环境与用户</h3>
            </div>
            <div class="info-grid">
              <div class="info-row">
                <span class="info-label">操作系统</span>
                <span class="info-val font-mono">{{ sysData.os.caption }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">主机名称 (Hostname)</span>
                <span class="info-val font-mono">{{ sysData.os.hostname }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">计算机名 (COMPUTERNAME)</span>
                <span class="info-val font-mono">{{ sysData.env.computerName || '-' }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">当前登录用户</span>
                <span class="info-val font-mono">{{ sysData.os.username }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">系统内核/架构</span>
                <span class="info-val font-mono">{{ sysData.os.goos }} / {{ sysData.os.goarch }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">Go 运行环境</span>
                <span class="info-val font-mono">{{ sysData.os.goVersion }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">系统目录 (SystemRoot)</span>
                <span class="info-val font-mono">{{ sysData.env.systemRoot || '-' }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">临时目录 (TempDir)</span>
                <span class="info-val font-mono">{{ sysData.env.tempDir }}</span>
              </div>
            </div>
          </div>

          <div class="info-section">
            <div class="section-head">
              <h3>处理器与物理内存</h3>
            </div>
            <div class="info-grid">
              <div class="info-row">
                <span class="info-label">CPU 完整型号</span>
                <span class="info-val font-mono">{{ sysData.cpu.model }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">逻辑 CPU 核心数</span>
                <span class="info-val font-mono">{{ sysData.cpu.logicalCores }} 核心</span>
              </div>
              <div class="info-row">
                <span class="info-label">物理内存总量</span>
                <span class="info-val font-mono">{{ sysData.memory.totalMB }} MB ({{ (sysData.memory.totalBytes / (1024*1024*1024)).toFixed(2) }} GB)</span>
              </div>
              <div class="info-row">
                <span class="info-label">已用内存</span>
                <span class="info-val font-mono">{{ sysData.memory.usedMB }} MB ({{ sysData.memory.usedPercent }}%)</span>
              </div>
              <div class="info-row">
                <span class="info-label">可用物理内存</span>
                <span class="info-val font-mono">{{ sysData.memory.availMB }} MB</span>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 2: 磁盘存储 -->
        <div v-else-if="activeTab === 'disks'" class="tab-pane">
          <div class="disk-cards-grid">
            <div v-for="disk in sysData.disks" :key="disk.drive" class="disk-card">
              <div class="disk-card-head">
                <div class="disk-drive-name">
                  <span class="disk-icon">💽</span>
                  <span>本地磁盘 ({{ disk.drive }})</span>
                </div>
                <span class="disk-percent-tag" :style="{ background: getMemoryStatusColor(disk.usedPercent) }">
                  已用 {{ disk.usedPercent }}%
                </span>
              </div>

              <div class="disk-progress">
                <div
                  class="disk-progress-fill"
                  :style="{
                    width: disk.usedPercent + '%',
                    background: getMemoryStatusColor(disk.usedPercent)
                  }"
                ></div>
              </div>

              <div class="disk-stats">
                <div class="stat-col">
                  <span class="stat-label">已用空间</span>
                  <span class="stat-val font-mono">{{ disk.usedGB }} GB</span>
                </div>
                <div class="stat-col">
                  <span class="stat-label">可用空间</span>
                  <span class="stat-val font-mono green">{{ disk.freeGB }} GB</span>
                </div>
                <div class="stat-col">
                  <span class="stat-label">总容量</span>
                  <span class="stat-val font-mono">{{ disk.totalGB }} GB</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 3: 网卡设备 -->
        <div v-else-if="activeTab === 'net'" class="tab-pane">
          <div class="net-cards-grid">
            <div v-for="netIf in sysData.netIfs" :key="netIf.name" class="net-card">
              <div class="net-card-head">
                <span class="net-icon">🌐</span>
                <span class="net-name">{{ netIf.name }}</span>
              </div>

              <div class="net-details">
                <div class="net-row">
                  <span class="net-label">MAC 地址：</span>
                  <span class="net-val font-mono">{{ netIf.mac || '无 MAC / 虚拟设备' }}</span>
                </div>

                <div class="net-row" v-if="netIf.ipv4 && netIf.ipv4.length">
                  <span class="net-label">IPv4 地址：</span>
                  <div class="ip-tags">
                    <span v-for="ip in netIf.ipv4" :key="ip" class="ip-tag ipv4">{{ ip }}</span>
                  </div>
                </div>

                <div class="net-row" v-if="netIf.ipv6 && netIf.ipv6.length">
                  <span class="net-label">IPv6 地址：</span>
                  <div class="ip-tags">
                    <span v-for="ip in netIf.ipv6" :key="ip" class="ip-tag ipv6">{{ ip }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </ToolLayout>
</template>

<style scoped>
.sys-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.btn-refresh {
  background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
  color: #fff;
  border: none;
  padding: 6px 16px;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 6px;
  box-shadow: 0 2px 6px rgba(24, 144, 255, 0.3);
  transition: all 0.2s ease;
}

.btn-refresh:hover:not(:disabled) {
  background: linear-gradient(135deg, #40a9ff 0%, #1890ff 100%);
}

.refresh-icon.spinning {
  display: inline-block;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  100% { transform: rotate(360deg); }
}

.tab-nav {
  display: flex;
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border-color, #2a384b);
  border-radius: 6px;
  padding: 2px;
}

.tab-btn {
  background: transparent;
  border: none;
  color: var(--text-dim, #94a3b8);
  padding: 5px 14px;
  font-size: 13px;
  cursor: pointer;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.tab-btn.active {
  background: #1890ff;
  color: #ffffff;
  font-weight: 600;
}

.sys-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 12px;
  position: relative;
}

.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 0;
  gap: 14px;
  color: var(--text-dim, #94a3b8);
}

.spinner {
  width: 32px;
  height: 32px;
  border: 3px solid rgba(255, 255, 255, 0.1);
  border-top-color: #1890ff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

/* 4 格核心指标面板 */
.metrics-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 12px;
}

.metric-card {
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border-color, #2a384b);
  border-radius: 8px;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.metric-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.metric-icon { font-size: 16px; }

.metric-title {
  font-size: 13px;
  color: var(--text-dim, #94a3b8);
  font-weight: 500;
  flex: 1;
  margin-left: 6px;
}

.metric-badge {
  font-size: 11px;
  color: #fff;
  padding: 1px 6px;
  border-radius: 4px;
  font-weight: 600;
}

.metric-value {
  font-size: 16px;
  font-weight: 700;
  color: var(--text, #f1f5f9);
}

.metric-value.text-green { color: #10b981; }

.metric-progress-bar {
  height: 6px;
  background: #0f172a;
  border-radius: 3px;
  overflow: hidden;
  margin: 2px 0;
}

.progress-fill {
  height: 100%;
  transition: width 0.4s ease;
}

.metric-sub {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #64748b;
}

.truncate {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* Tab 页面通用面板 */
.tab-pane {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.info-section {
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border-color, #2a384b);
  border-radius: 8px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.section-head h3 {
  margin: 0;
  font-size: 14px;
  color: #38bdf8;
  font-weight: 600;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 10px;
}

.info-row {
  display: flex;
  flex-direction: column;
  gap: 2px;
  background: var(--bg-elevated, rgba(255, 255, 255, 0.02));
  padding: 8px 12px;
  border-radius: 6px;
  border: 1px solid var(--border, #243447);
}

.info-label {
  font-size: 12px;
  color: var(--text-dim, #64748b);
}

.info-val {
  font-size: 13px;
  color: var(--text, #f1f5f9);
  word-break: break-all;
}

.font-mono {
  font-family: Consolas, Monaco, monospace;
}

/* 磁盘卡片视图 */
.disk-cards-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 12px;
}

.disk-card {
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border, #2a384b);
  border-radius: 8px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.disk-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.disk-drive-name {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 15px;
  font-weight: 600;
  color: var(--text, #f1f5f9);
}

.disk-percent-tag {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
  color: #fff;
  font-weight: 600;
}

.disk-progress {
  height: 8px;
  background: var(--bg-input, #0f172a);
  border-radius: 4px;
  overflow: hidden;
}

.disk-progress-fill {
  height: 100%;
  transition: width 0.4s ease;
}

.disk-stats {
  display: flex;
  justify-content: space-between;
}

.stat-col {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.stat-label {
  font-size: 11px;
  color: var(--text-dim, #64748b);
}

.stat-val {
  font-size: 13px;
  color: var(--text, #f1f5f9);
  font-weight: 600;
}
.stat-val.green { color: #10b981; }

/* 网卡卡片 */
.net-cards-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 12px;
}

.net-card {
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border, #2a384b);
  border-radius: 8px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.net-card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--accent, #40a9ff);
  border-bottom: 1px dashed var(--border, #2a384b);
  padding-bottom: 8px;
}

.net-details {
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 13px;
}

.net-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.net-label {
  color: var(--text-dim, #64748b);
  font-size: 12px;
}

.net-val {
  color: var(--text, #f1f5f9);
}

.ip-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.ip-tag {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-family: monospace;
}
.ip-tag.ipv4 { background: rgba(56, 189, 248, 0.15); color: #38bdf8; border: 1px solid rgba(56, 189, 248, 0.3); }
.ip-tag.ipv6 { background: rgba(168, 85, 247, 0.15); color: #c084fc; border: 1px solid rgba(168, 85, 247, 0.3); }

.copy-toast-tip {
  position: absolute;
  top: 0;
  right: 12px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.4);
  z-index: 2500;
}

.toast-fade-enter-active, .toast-fade-leave-active {
  transition: all 0.3s ease;
}
.toast-fade-enter-from, .toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-12px);
}
</style>
