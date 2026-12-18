<!-- MQTTServerTool.vue: 内嵌式 MQTT Broker 服务端工具主容器 -->
<script setup>
import { computed, inject, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'

// 样式与模块引入
import './styles/mqtt-server.css'
import { useServerState } from './composables/useServerState.js'
import { useServerClients } from './composables/useServerClients.js'
import { useServerMessages } from './composables/useServerMessages.js'
import { useServerPublish } from './composables/useServerPublish.js'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'

import ServerHeaderCard from './components/ServerHeaderCard.vue'
import ServerClientsPanel from './components/ServerClientsPanel.vue'
import ServerMessageStream from './components/ServerMessageStream.vue'
import ServerPublishModal from './components/ServerPublishModal.vue'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('mqtt-server')
const { copy } = useClipboard()
const { showToast } = useToast()

const activeTabId = inject('activeTabId', ref(''))
const isStandalone = inject('isStandalone', ref(false))
const openTool = inject('openTool', null)
const { launchTool } = useStandaloneLauncher()
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'mqtt-server'))

async function handleOpenClient() {
  // 无论当前是标签页模式还是独立模式，均直接拉起「MQTT 客户端」独立小窗口，方便与服务端并排分屏测试
  const ok = await launchTool('mqtt-client', 'MQTT 客户端')
  // 若环境不支持独立窗口（如纯网页预览环境），兜底切换标签页
  if (!ok && !isStandalone.value) {
    if (typeof openTool === 'function') {
      openTool('mqtt-client')
    } else {
      window.dispatchEvent(new CustomEvent('toolbox:open-tool', { detail: { id: 'mqtt-client' } }))
    }
  }
}

const messageStreamRef = ref(null)

// 1. 消息流水与抓包
const msgs = useServerMessages({
  copy,
  showToast,
})

// 2. 核心状态与生命周期
const serverState = useServerState({
  runner,
  run,
  silentRun,
  isActive,
  showToast,
  onNewLogs: () => {
    if (msgs.autoScroll.value) {
      messageStreamRef.value?.scrollToBottom?.()
    }
  },
})

// 3. 客户端管理
const clients = useServerClients({
  runner,
  run,
  showToast,
  onStatusApply: (res) => {
    serverState.applyStatus(res)
  },
})

// 4. 服务端模拟发布
const publisher = useServerPublish({
  runner,
  run,
  showToast,
  onStatusApply: (res) => {
    serverState.applyStatus(res)
  },
})

// 服务端运行或启停处理中时保留实例，避免冷标签卸载触发停止服务
useTabDiscardGuard(props.tool?.id || 'mqtt-server', () =>
  Boolean(serverState.state.running || serverState.state.loading)
)
</script>

<template>
  <ToolLayout
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    :tool="props.tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="mqtt-server-tool">
      <!-- 1. 顶部控制与状态栏 -->
      <ServerHeaderCard
        :state="serverState.state"
        :format-uptime="serverState.formatUptime"
        @start="serverState.startServer"
        @stop="serverState.stopServer"
        @open-publish="publisher.showModal.value = true"
        @open-client="handleOpenClient"
      />

      <!-- 2. 主体双栏区域 -->
      <div class="ms-main-grid">
        <!-- 左侧在线客户端卡片 -->
        <ServerClientsPanel
          :clients="clients.getFilteredClients(serverState.state.clients)"
          :search-query="clients.searchQuery.value"
          :is-running="serverState.state.running"
          @update:search-query="clients.searchQuery.value = $event"
          @kick="clients.kickClient"
        />

        <!-- 右侧消息抓包流卡片 -->
        <ServerMessageStream
          ref="messageStreamRef"
          :logs="msgs.getFilteredLogs(serverState.state.logs)"
          :retained-messages="serverState.state.retainedMessages"
          :search-query="msgs.searchQuery.value"
          :type-filter="msgs.typeFilter.value"
          :format-mode="msgs.formatMode.value"
          :auto-scroll="msgs.autoScroll.value"
          :format-payload="msgs.formatPayload"
          @update:search-query="msgs.searchQuery.value = $event"
          @update:type-filter="msgs.typeFilter.value = $event"
          @update:format-mode="msgs.formatMode.value = $event"
          @update:auto-scroll="msgs.autoScroll.value = $event"
          @clear-logs="serverState.clearLogs"
          @clear-retained="serverState.clearRetained"
          @copy-payload="msgs.copyPayload"
        />
      </div>

      <!-- 3. 主动发布弹窗 -->
      <ServerPublishModal
        :show="publisher.showModal.value"
        :form="publisher.form"
        :presets="publisher.presets"
        :is-publishing="publisher.isPublishing.value"
        @close="publisher.showModal.value = false"
        @publish="publisher.publishMessage"
        @apply-preset="publisher.applyPreset"
      />
    </div>
  </ToolLayout>
</template>

