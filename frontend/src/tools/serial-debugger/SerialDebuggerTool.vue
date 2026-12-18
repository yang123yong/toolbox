<!-- SerialDebuggerTool.vue: 串口调试工具根组件，负责子组件装配、状态生命周期协同与错误提示。 -->
<script setup>
import { computed, inject, onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'

import SerialReceivePanel from './components/SerialReceivePanel.vue'
import SerialMiddleBar from './components/SerialMiddleBar.vue'
import SerialPortConfig from './components/SerialPortConfig.vue'
import SerialSendPanel from './components/SerialSendPanel.vue'
import SerialStatusBar from './components/SerialStatusBar.vue'

import { useSerialConnection } from './composables/useSerialConnection.js'
import { useSerialSend } from './composables/useSerialSend.js'
import { useSerialLogs } from './composables/useSerialLogs.js'

import './styles/serial-debugger.css'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const runner = useToolRunner('serial-debugger')
const { state: runnerState } = runner

const logsManager = useSerialLogs(runner)
const { logs, logsContainerEl, receiveConfig, updateLogs, clearLogs, exportLogs, formatBytes } = logsManager

const connection = useSerialConnection(runner, { getLogSinceId: logsManager.getLastLogId })
const {
  serialState,
  portError,
  actionLoading,
  isRefreshingPorts,
  showMoreSettings,
  baudRateOptions,
  applyStatus,
  fetchStatus,
  refreshPorts,
  toggleConnection,
  toggleDTR,
  toggleRTS,
  startPolling,
  stopPolling,
  resetCounts,
} = connection

const sendManager = useSerialSend(runner)
const {
  sendConfig,
  sendError,
  templates,
  selectedTemplate,
  appendChecksumToInput,
  sendData,
  stopAutoSend,
  toggleAutoSend,
  onTemplateChange,
  clearSendData,
} = sendManager

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'serial-debugger'))

// 串口已打开或正在打开/关闭时保留实例，避免冷标签卸载触发关闭串口
useTabDiscardGuard(props.tool?.id || 'serial-debugger', () =>
  Boolean(serialState.connected || actionLoading.value)
)

function handleStatusApplied(res) {
  applyStatus(res, updateLogs)
}

function handleToggleConnection() {
  toggleConnection(updateLogs, () => stopAutoSend(), () => isActive.value)
}

function handleSendData() {
  sendData(serialState, handleStatusApplied)
}

function handleToggleAutoSend() {
  toggleAutoSend(serialState, handleStatusApplied)
}

function handleClearLogs() {
  clearLogs(handleStatusApplied)
}

function handleResetCounts() {
  resetCounts(updateLogs)
}

function handleDismissError() {
  portError.value = ''
  sendError.value = ''
  runnerState.error = ''
}

watch(() => serialState.connected, (connected) => {
  if (!connected) {
    stopPolling()
    stopAutoSend()
  }
})

watch(isActive, (active) => {
  if (active) {
    fetchStatus(updateLogs)
    if (serialState.connected) {
      startPolling(updateLogs, () => isActive.value)
    }
  } else {
    stopPolling()
  }
})

onMounted(async () => {
  await fetchStatus(updateLogs)
  if (serialState.connected && isActive.value) {
    startPolling(updateLogs, () => isActive.value)
  }
})

onUnmounted(() => {
  stopPolling()
  stopAutoSend()
})
</script>

<template>
  <ToolLayout
    :elapsed="runnerState.elapsed"
    :status="runnerState.statusText"
    :status-level="runnerState.status"
    :tool="tool"
    custom-mode
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="sscom-layout-container">
      <!-- 1. 顶部大面积：数据接收与显示窗口 -->
      <SerialReceivePanel
        v-model:container-ref="logsContainerEl"
        :logs="logs"
        :receive-config="receiveConfig"
      />

      <!-- 2. 中部跨栏控制条 -->
      <SerialMiddleBar
        v-model:selected-template="selectedTemplate"
        :logs-count="logs.length"
        :receive-config="receiveConfig"
        :templates="templates"
        :error-message="portError || sendError || runnerState.error"
        @clear-logs="handleClearLogs"
        @export-logs="exportLogs(serialState.port)"
        @clear-send="clearSendData"
        @template-change="onTemplateChange"
        @dismiss-error="handleDismissError"
      />

      <!-- 3. 底部配置与发送区 -->
      <div class="sscom-bottom-grid">
        <!-- 3.1 左侧：串口硬件参数与开关控制 -->
        <SerialPortConfig
          v-model:show-more-settings="showMoreSettings"
          :serial-state="serialState"
          :baud-rate-options="baudRateOptions"
          :action-loading="actionLoading"
          :is-refreshing-ports="isRefreshingPorts"
          @refresh-ports="refreshPorts"
          @toggle-connection="handleToggleConnection"
          @toggle-dtr="toggleDTR"
          @toggle-rts="toggleRTS"
        />

        <!-- 3.2 右侧：数据发送选项、输入框与大发送按钮 -->
        <SerialSendPanel
          :send-config="sendConfig"
          :connected="serialState.connected"
          :action-loading="actionLoading"
          @toggle-auto-send="handleToggleAutoSend"
          @append-checksum="appendChecksumToInput"
          @send-data="handleSendData"
        />
      </div>

      <!-- 4. 底部状态指示与统计计数条 -->
      <SerialStatusBar
        :serial-state="serialState"
        :format-bytes="formatBytes"
        @reset-counts="handleResetCounts"
      />
    </div>
  </ToolLayout>
</template>
