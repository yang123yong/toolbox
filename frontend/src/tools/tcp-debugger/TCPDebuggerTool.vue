<!-- TCP 调试工具：主容器，负责组装模式切换头、客户端控制面板、服务端控制面板与通信日志流 -->
<script setup>
import { computed, inject, onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'
import './styles/tcp-debugger.css'

import { useTcpStatus } from './composables/useTcpStatus.js'
import { useTcpClient } from './composables/useTcpClient.js'
import { useTcpServer } from './composables/useTcpServer.js'
import { useTcpLogs } from './composables/useTcpLogs.js'
import { loadTcpDebuggerPrefs, saveTcpDebuggerPrefs } from './utils/tcpDebuggerPrefs.js'

import TcpModeHeader from './components/TcpModeHeader.vue'
import TcpClientPanel from './components/TcpClientPanel.vue'
import TcpServerPanel from './components/TcpServerPanel.vue'
import TcpLogsStream from './components/TcpLogsStream.vue'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('tcp-debugger')
const { copy } = useClipboard()

const subMode = inject('subMode', ref(''))
const isStandalone = inject('isStandalone', ref(false))
const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'tcp-debugger'))

// 视图切换: 'client' (客户端) | 'server' (服务端)
const activeMode = ref(loadTcpDebuggerPrefs().activeMode)
const showModeTabs = computed(() => !subMode.value)
const logsStreamRef = ref(null)

watch(
  subMode,
  (val) => {
    if (val === 'client' || val === 'server') {
      activeMode.value = val
    }
  },
  { immediate: true }
)

watch(activeMode, (mode) => {
  if (!subMode.value && (mode === 'client' || mode === 'server')) {
    saveTcpDebuggerPrefs({ activeMode: mode })
  }
})

const { isLaunching, launchTool } = useStandaloneLauncher()

async function popOutClient() {
  await launchTool('tcp-debugger:client', 'TCP 客户端')
}

async function popOutServer() {
  await launchTool('tcp-debugger:server', 'TCP 服务端')
}

function triggerQuickSync() {
  statusManager?.triggerQuickSync()
}

// 组合式状态：客户端操作
const {
  client,
  clientError,
  actionType: clientActionType,
  connectClient,
  disconnectClient,
  sendClientData,
  toggleAutoSend,
  stopAutoSend,
  loadTemplate: loadClientTemplate,
} = useTcpClient({
  run,
  silentRun,
  runner,
  subMode,
  applyStatus: (res) => statusManager.applyStatus(res),
  triggerQuickSync,
})

// 组合式状态：服务端操作
const {
  server,
  serverError,
  actionType: serverActionType,
  startServer,
  stopServer,
  sendServerData,
  kickClient,
} = useTcpServer({
  run,
  silentRun,
  runner,
  subMode,
  applyStatus: (res) => statusManager.applyStatus(res),
  triggerQuickSync,
})

// 客户端已连接或服务端运行/启动中时保留实例，避免冷标签卸载触发断开
useTabDiscardGuard(props.tool?.id || 'tcp-debugger', () =>
  Boolean(
    client.connected ||
      server.running ||
      clientActionType.value === 'connect' ||
      serverActionType.value === 'start-server'
  )
)

// 组合式状态：交互日志流（客户端与服务端日志独立分流）
const {
  logs,
  activeModeLogs,
  filteredLogs,
  displayFormat,
  directionFilter,
  autoScroll,
  clearLogs,
  exportLogs,
  getLogText,
  getLogHex,
  copyLog,
} = useTcpLogs({
  activeMode,
  run,
  copy,
  applyStatus: (res) => statusManager.applyStatus(res),
  stringToHex: (str) => statusManager.stringToHex(str),
  hexToString: (hex) => statusManager.hexToString(hex),
})

// 组合式状态：轮询调度与数据同步
const statusManager = useTcpStatus({
  tool: props.tool,
  runner,
  silentRun,
  client,
  server,
  logs,
  autoScroll,
  scrollToBottom: () => logsStreamRef.value?.scrollToBottom?.(),
})

watch(isActive, (active) => {
  if (active) {
    statusManager.fetchStatus()
    statusManager.startPolling(isActive)
  } else {
    statusManager.stopPolling()
  }
})

// 监听客户端连接状态，若服务端关闭或被剔除导致断开，自动中止循环发送
watch(
  () => client.connected,
  (connected) => {
    if (!connected && client.autoSend) {
      stopAutoSend()
    }
  }
)

onMounted(async () => {
  if (subMode.value === 'client') {
    activeMode.value = 'client'
  } else if (subMode.value === 'server') {
    activeMode.value = 'server'
  }
  await statusManager.fetchStatus()
  if (isActive.value) {
    statusManager.startPolling(isActive)
  }
})

onUnmounted(() => {
  statusManager.stopPolling()
  stopAutoSend()
})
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
    <div class="tcp-debugger-layout">
      <!-- 头部模式选择器 -->
      <TcpModeHeader
        :show-mode-tabs="showModeTabs"
        :active-mode="activeMode"
        :client-connected="client.connected"
        :server-running="server.running"
        :is-standalone="isStandalone"
        :sub-mode="subMode"
        :is-launching="isLaunching"
        @switch-mode="activeMode = $event"
        @popout-client="popOutClient"
        @popout-server="popOutServer"
      />

      <div class="main-body-grid">
        <!-- 左侧操作配置控制面板 -->
        <div class="control-panel">
          <!-- 1. 客户端模式配置卡片 -->
          <TcpClientPanel
            v-if="activeMode === 'client'"
            :client="client"
            :client-error="clientError"
            :action-type="clientActionType"
            :runner-running="runner.running"
            :format-bytes="statusManager.formatBytes"
            @connect="connectClient"
            @disconnect="disconnectClient"
            @send="sendClientData"
            @toggle-auto-send="toggleAutoSend"
            @load-template="loadClientTemplate"
            @clear-error="clientError = ''"
          />

          <!-- 2. 服务端模式配置卡片 -->
          <TcpServerPanel
            v-else
            :server="server"
            :server-error="serverError"
            :action-type="serverActionType"
            :runner-running="runner.running"
            :format-bytes="statusManager.formatBytes"
            @start="startServer"
            @stop="stopServer"
            @send="sendServerData"
            @kick="kickClient"
            @clear-error="serverError = ''"
          />
        </div>

        <!-- 右侧日志与流数据通信记录面板 -->
        <div class="logs-panel">
          <TcpLogsStream
            ref="logsStreamRef"
            v-model:display-format="displayFormat"
            v-model:direction-filter="directionFilter"
            v-model:auto-scroll="autoScroll"
            :active-mode="activeMode"
            :logs="filteredLogs"
            :total-count="activeModeLogs.length"
            :get-log-text="getLogText"
            :get-log-hex="getLogHex"
            @clear-logs="clearLogs"
            @export-logs="exportLogs"
            @copy-log="copyLog"
          />
        </div>
      </div>
    </div>
  </ToolLayout>
</template>
