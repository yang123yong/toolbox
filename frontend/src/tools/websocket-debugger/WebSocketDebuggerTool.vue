<!-- WebSocketDebuggerTool.vue: WebSocket 调试工具主界面，双模式组装、通信调度与独立窗口弹出 -->
<script setup>
import { computed, inject, onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'

// 样式汇总引入
import './styles/websocket-debugger.css'
import './styles/client-panel.css'
import './styles/server-panel.css'
import './styles/message-stream.css'
import './styles/modals.css'
import './styles/theme.css'

// 领域 Composables 引入
import { useWsClient } from './composables/useWsClient.js'
import { useWsServer } from './composables/useWsServer.js'
import { useWsLogs } from './composables/useWsLogs.js'
import { useWsStatus } from './composables/useWsStatus.js'
import { loadWebSocketDebuggerPrefs, saveWebSocketDebuggerPrefs } from './utils/websocketDebuggerPrefs.js'

// UI 子组件引入
import WsClientPanel from './components/WsClientPanel.vue'
import WsServerPanel from './components/WsServerPanel.vue'
import WsMessageStream from './components/WsMessageStream.vue'
import WsHeaderModal from './components/WsHeaderModal.vue'
import WsMessageDetailModal from './components/WsMessageDetailModal.vue'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('websocket-debugger')

// 工作区多 Tab 与独立小窗环境注入感知
const isStandalone = inject('isStandalone', ref(false))
const subMode = inject('subMode', ref(''))
const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'websocket-debugger'))

// 是否在主窗口中显示模式切换 Tab（在独立小窗模式下隐藏本窗口的模式切换）
const showModeTabs = computed(() => !subMode.value)

// 当前模式: 'client' (客户端) | 'server' (服务端)
const activeMode = ref(subMode.value || loadWebSocketDebuggerPrefs().activeMode)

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
    saveWebSocketDebuggerPrefs({ activeMode: mode })
  }
})

// 独立窗口弹出启动器
const { isLaunching, launchTool, isTargetLaunching } = useStandaloneLauncher()

async function popOutClient() {
  await launchTool('websocket-debugger:client', 'WebSocket 客户端')
}

async function popOutServer() {
  await launchTool('websocket-debugger:server', 'WebSocket 服务端')
}

const streamRef = ref(null)
const isHeaderModalOpen = ref(false)

function scrollToBottom() {
  if (streamRef.value?.scrollToBottom) {
    streamRef.value.scrollToBottom()
  }
}

// 1. 初始化日志管理（客户端与服务端各自独立记录方向与内容类型过滤偏好）
const logsMgr = useWsLogs({
  activeMode,
  run,
  runner,
  onAfterAction: (res) => statusMgr.applyStatus(res),
})

// 2. 初始化客户端控制器
const clientMgr = useWsClient({
  run,
  silentRun,
  runner,
  subMode,
  onAfterAction: (res) => statusMgr.applyStatus(res),
})

// 3. 初始化服务端控制器
const serverMgr = useWsServer({
  run,
  silentRun,
  runner,
  subMode,
  onAfterAction: (res) => statusMgr.applyStatus(res),
})

// 客户端已连接/连接中或服务端运行/启动中时保留实例，避免冷标签卸载触发断开
useTabDiscardGuard(props.tool?.id || 'websocket-debugger', () =>
  Boolean(
    clientMgr.client.connected ||
      clientMgr.isConnecting.value ||
      serverMgr.server.running ||
      serverMgr.isStarting.value
  )
)

// 4. 初始化状态轮询同步器
const statusMgr = useWsStatus({
  silentRun,
  client: clientMgr.client,
  server: serverMgr.server,
  logs: logsMgr.logs,
  autoScroll: logsMgr.autoScroll,
  scrollToBottom,
})

// 当前过滤后的日志列表
const currentFilteredLogs = computed(() => {
  return logsMgr.getFilteredLogs(activeMode.value)
})

// 生命周期感知
onMounted(async () => {
  if (subMode.value === 'client') {
    activeMode.value = 'client'
  } else if (subMode.value === 'server') {
    activeMode.value = 'server'
  }
  await statusMgr.fetchStatus()
  if (isActive.value) {
    statusMgr.startPolling(isActive)
  }
})

onUnmounted(() => {
  statusMgr.stopPolling()
})

watch(isActive, (val) => {
  if (val) {
    statusMgr.fetchStatus()
    statusMgr.startPolling(isActive)
  } else {
    statusMgr.stopPolling()
  }
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="ws-debugger-container">
      <!-- 顶部模式切换栏 (主窗口模式) -->
      <div v-if="showModeTabs" class="ws-top-mode-bar">
        <div class="ws-mode-tabs">
          <button
            class="ws-mode-tab"
            :class="{ active: activeMode === 'client' }"
            type="button"
            @click="activeMode = 'client'"
          >
            <IconBase name="globe" :size="15" />
            <span>WebSocket 客户端 (Client)</span>
            <span class="status-indicator-dot" :class="{ online: clientMgr.client.connected }"></span>
          </button>
          <button
            class="ws-mode-tab"
            :class="{ active: activeMode === 'server' }"
            type="button"
            @click="activeMode = 'server'"
          >
            <IconBase name="server" :size="15" />
            <span>Mock 服务端 (Server)</span>
            <span class="status-indicator-dot" :class="{ online: serverMgr.server.running }"></span>
          </button>
        </div>

        <!-- 独立子窗口快捷弹出按钮 -->
        <div class="ws-top-actions">
          <button
            v-if="!isStandalone || subMode !== 'client'"
            class="popout-btn"
            :class="{ 'is-launching': isTargetLaunching('websocket-debugger:client') }"
            :disabled="isLaunching"
            type="button"
            title="在独立窗口中单独打开 WebSocket 客户端，适合左右分屏联动调试"
            @click="popOutClient"
          >
            <span v-if="isTargetLaunching('websocket-debugger:client')" class="spin-ring-sm"></span>
            <IconBase v-else name="popout" :size="13" />
            <span>{{ isTargetLaunching('websocket-debugger:client') ? '正在打开...' : '独立打开客户端' }}</span>
          </button>

          <button
            v-if="!isStandalone || subMode !== 'server'"
            class="popout-btn"
            :class="{ 'is-launching': isTargetLaunching('websocket-debugger:server') }"
            :disabled="isLaunching"
            type="button"
            title="在独立窗口中单独打开 WebSocket 服务端，适合左右分屏联动调试"
            @click="popOutServer"
          >
            <span v-if="isTargetLaunching('websocket-debugger:server')" class="spin-ring-sm"></span>
            <IconBase v-else name="popout" :size="13" />
            <span>{{ isTargetLaunching('websocket-debugger:server') ? '正在打开...' : '独立打开服务端' }}</span>
          </button>
        </div>
      </div>

      <!-- 独立窗口时的精炼顶部操作栏 -->
      <div v-else class="ws-top-mode-bar standalone-mode-bar">
        <div class="standalone-mode-badge">
          <IconBase :name="activeMode === 'client' ? 'globe' : 'server'" :size="15" />
          <span>{{ activeMode === 'client' ? 'WebSocket 客户端 (独立窗口)' : 'WebSocket 服务端 (独立窗口)' }}</span>
          <span
            class="status-indicator-dot"
            :class="{ online: activeMode === 'client' ? clientMgr.client.connected : serverMgr.server.running }"
          ></span>
        </div>

        <div class="ws-top-actions">
          <button
            v-if="subMode === 'client'"
            class="popout-btn"
            :class="{ 'is-launching': isTargetLaunching('websocket-debugger:server') }"
            :disabled="isLaunching"
            type="button"
            title="在独立窗口中打开配套的 WebSocket 服务端"
            @click="popOutServer"
          >
            <span v-if="isTargetLaunching('websocket-debugger:server')" class="spin-ring-sm"></span>
            <IconBase v-else name="popout" :size="13" />
            <span>{{ isTargetLaunching('websocket-debugger:server') ? '正在打开...' : '独立打开服务端' }}</span>
          </button>

          <button
            v-if="subMode === 'server'"
            class="popout-btn"
            :class="{ 'is-launching': isTargetLaunching('websocket-debugger:client') }"
            :disabled="isLaunching"
            type="button"
            title="在独立窗口中打开配套的 WebSocket 客户端"
            @click="popOutClient"
          >
            <span v-if="isTargetLaunching('websocket-debugger:client')" class="spin-ring-sm"></span>
            <IconBase v-else name="popout" :size="13" />
            <span>{{ isTargetLaunching('websocket-debugger:client') ? '正在打开...' : '独立打开客户端' }}</span>
          </button>
        </div>
      </div>

      <!-- 主双栏工作网格 -->
      <div class="ws-main-grid">
        <!-- 左栏：控制与发送面板 -->
        <div class="ws-left-column">
          <WsClientPanel
            v-if="activeMode === 'client'"
            :config="clientMgr.config"
            :client="clientMgr.client"
            :send-state="clientMgr.sendState"
            :presets="clientMgr.presets"
            :is-connecting="clientMgr.isConnecting.value"
            :is-sending="clientMgr.isSending.value"
            @connect="clientMgr.connect"
            @disconnect="clientMgr.disconnect"
            @send="clientMgr.send"
            @send-ping="clientMgr.sendPing"
            @apply-preset="clientMgr.applyPreset"
            @format-json="clientMgr.formatJson"
            @compact-json="clientMgr.compactJson"
            @open-settings="isHeaderModalOpen = true"
          />

          <WsServerPanel
            v-else
            :config="serverMgr.config"
            :server="serverMgr.server"
            :send-state="serverMgr.sendState"
            :is-starting="serverMgr.isStarting.value"
            :is-sending="serverMgr.isSending.value"
            @start="serverMgr.start"
            @stop="serverMgr.stop"
            @send="serverMgr.send"
            @kick="serverMgr.kick"
            @format-json="serverMgr.formatJson"
            @compact-json="serverMgr.compactJson"
          />
        </div>

        <!-- 右栏：实时消息流面板 -->
        <div class="ws-right-column">
          <WsMessageStream
            ref="streamRef"
            :logs="currentFilteredLogs"
            :filter-dir="logsMgr.filterDir.value"
            :filter-type="logsMgr.filterType.value"
            :search-query="logsMgr.searchQuery.value"
            :auto-scroll="logsMgr.autoScroll.value"
            :active-mode="activeMode"
            @update:filter-dir="logsMgr.filterDir.value = $event"
            @update:filter-type="logsMgr.filterType.value = $event"
            @update:search-query="logsMgr.searchQuery.value = $event"
            @update:auto-scroll="logsMgr.autoScroll.value = $event"
            @clear="logsMgr.clearLogs(activeMode)"
            @export="logsMgr.exportLogs(activeMode)"
            @open-detail="logsMgr.activeDetailMsg.value = $event"
          />
        </div>
      </div>
    </div>

    <!-- 高级握手头设置弹窗 -->
    <WsHeaderModal
      :visible="isHeaderModalOpen"
      :config="clientMgr.config"
      @close="isHeaderModalOpen = false"
    />

    <!-- 消息详情审计弹窗 -->
    <WsMessageDetailModal
      :visible="!!logsMgr.activeDetailMsg.value"
      :msg="logsMgr.activeDetailMsg.value"
      @close="logsMgr.activeDetailMsg.value = null"
    />
  </ToolLayout>
</template>

<style scoped>
.standalone-mode-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text, #eaf0f7);
  padding: 4px 8px;
}
</style>
