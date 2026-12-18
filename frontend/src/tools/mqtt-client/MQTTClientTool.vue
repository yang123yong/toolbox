<!-- MQTT 调试客户端：顶层主容器，负责连接状态管理、主题订阅侧边栏、消息流水流式展示与发布面板协同 -->
<script setup>
import { computed, inject, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'

// 样式直接通过 ES Module 引入，并在内部通过 .mqtt-tool-container 与 .modal-backdrop 隔离
import './styles/mqtt-client.css'

// 业务 Composables
import { useMqttConnection } from './composables/useMqttConnection.js'
import { useMqttSubscriptions } from './composables/useMqttSubscriptions.js'
import { useMqttMessages } from './composables/useMqttMessages.js'
import { useMqttPublish } from './composables/useMqttPublish.js'

// 表现层子组件
import MqttHeaderCard from './components/MqttHeaderCard.vue'
import MqttSubsSidebar from './components/MqttSubsSidebar.vue'
import MqttMessageStream from './components/MqttMessageStream.vue'
import MqttPublishPanel from './components/MqttPublishPanel.vue'
import MqttAddSubModal from './components/MqttAddSubModal.vue'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runnerState, run, silentRun } = useToolRunner('mqtt-client')
const { copy } = useClipboard()
const { showToast } = useToast()

// 注入当前激活 Tab，失活时暂停轮询
const activeTabId = inject('activeTabId', ref(''))
const isStandalone = inject('isStandalone', ref(false))
const openTool = inject('openTool', null)
const { launchTool } = useStandaloneLauncher()
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'mqtt-client'))

async function handleOpenServer() {
  // 直接拉起「MQTT 服务端」独立小窗口，便于与客户端分屏测试
  const ok = await launchTool('mqtt-server', 'MQTT 服务端')
  if (!ok && !isStandalone.value) {
    if (typeof openTool === 'function') {
      openTool('mqtt-server')
    } else {
      window.dispatchEvent(new CustomEvent('toolbox:open-tool', { detail: { id: 'mqtt-server' } }))
    }
  }
}

// 1. 订阅管理
const subs = useMqttSubscriptions({
  run,
  runnerState,
  showToast,
  onStatusApply: (res) => {
    conn.applyStatus(res)
  },
})

// 2. 消息流与过滤器
const msgs = useMqttMessages({
  copy,
  showToast,
  run,
  runnerState,
  matchMqttTopic: subs.matchMqttTopic,
  onStatusApply: (res) => {
    conn.applyStatus(res)
  },
})

// 3. 连接与生命周期管理
const conn = useMqttConnection({
  run,
  silentRun,
  runnerState,
  isActive,
  showToast,
  onStatusSync: (res, incremental = false) => {
    if (res.subs) {
      subs.setSubscriptions(res.subs)
    }
    if (res.logs) {
      msgs.setLogs(res.logs, incremental)
    }
  },
  getLogSinceId: () => msgs.getLastLogId(),
  onDisconnectCleanup: () => {
    pub.stopAutoPublish()
  },
})

// 4. 消息发布与定时调度
const pub = useMqttPublish({
  run,
  runnerState,
  showToast,
  isConnected: conn.isConnected,
  onStatusApply: (res) => {
    conn.applyStatus(res)
  },
})

// 已连接或连接中时保留实例，避免冷标签卸载触发断开
useTabDiscardGuard(props.tool?.id || 'mqtt-client', () =>
  Boolean(conn.isConnected.value || conn.isConnecting.value)
)
</script>

<template>
  <ToolLayout
    :tool="props.tool"
    :elapsed="runnerState.elapsed"
    :status="runnerState.statusText"
    :status-level="runnerState.status"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="mqtt-tool-container" @keydown="pub.handleKeydown">
      <!-- 1. 顶部连接控制面板与指标条 -->
      <MqttHeaderCard
        :config="conn.config"
        :broker-presets="conn.brokerPresets"
        :show-advanced-config="conn.showAdvancedConfig.value"
        :is-connecting="conn.isConnecting.value"
        :is-connected="conn.isConnected.value"
        :is-refreshing="conn.isRefreshing.value"
        :broker-u-r-l="conn.brokerURL.value"
        :server-uptime-sec="conn.serverUptimeSec.value"
        :subscriptions-count="subs.subscriptions.value.length"
        :stats="conn.stats"
        :format-uptime="conn.formatUptime"
        :format-bytes="conn.formatBytes"
        @toggle-advanced="conn.showAdvancedConfig.value = !conn.showAdvancedConfig.value"
        @randomize-client-id="conn.randomizeClientId"
        @apply-preset="conn.applyBrokerPreset"
        @connect="conn.handleConnect"
        @disconnect="conn.handleDisconnect"
        @refresh-status="conn.fetchStatus(true)"
        @open-server="handleOpenServer"
      />

      <!-- 2. 主体双栏区域 -->
      <main class="main-body-layout">
        <!-- 2.1 左侧栏：主题订阅与管理 -->
        <MqttSubsSidebar
          :subscriptions="subs.subscriptions.value"
          :filter-topic="msgs.filterTopic.value"
          :quick-sub-topics="subs.quickSubTopics"
          @open-add-modal="subs.showAddSubModal.value = true"
          @update:filter-topic="msgs.filterTopic.value = $event"
          @subscribe-quick="(t) => { subs.newSub.topic = t; subs.handleSubscribe(t); }"
          @unsubscribe="subs.handleUnsubscribe"
        />

        <!-- 2.2 右侧区域：消息时间线与发布器 -->
        <section class="main-content-flow">
          <!-- 消息数据流面板 -->
          <MqttMessageStream
            :filtered-logs="msgs.filteredLogs.value"
            :logs-count="msgs.logs.value.length"
            :rx-count="conn.stats.rxCount"
            :tx-count="conn.stats.txCount"
            :filter-direction="msgs.filterDirection.value"
            :filter-topic="msgs.filterTopic.value"
            :filter-keyword="msgs.filterKeyword.value"
            :auto-scroll="msgs.autoScroll.value"
            :get-topic-color="subs.getTopicColor"
            :get-payload-mode="msgs.getPayloadMode"
            @update:filter-direction="msgs.filterDirection.value = $event"
            @update:filter-topic="msgs.filterTopic.value = $event"
            @update:filter-keyword="msgs.filterKeyword.value = $event"
            @update:auto-scroll="msgs.autoScroll.value = $event"
            @clear-logs="msgs.handleClearLogs"
            @export-logs="msgs.exportLogs"
            @set-payload-mode="msgs.setPayloadMode"
            @copy-payload="msgs.copyPayload"
            @quote-publish="pub.quoteToPublish"
          />

          <!-- 底部消息发布面板 -->
          <MqttPublishPanel
            :publish-form="pub.publishForm"
            :auto-publish="pub.autoPublish"
            :is-connected="conn.isConnected.value"
            @format-json="pub.formatJsonPayload"
            @minify-json="pub.minifyJsonPayload"
            @toggle-auto-publish="pub.toggleAutoPublish"
            @publish="pub.handlePublish"
          />
        </section>
      </main>

      <!-- 3. 新增主题订阅浮层模态框 (Modal) -->
      <MqttAddSubModal
        :show="subs.showAddSubModal.value"
        :new-sub="subs.newSub"
        :color-palette="subs.colorPalette"
        @close="subs.showAddSubModal.value = false"
        @subscribe="subs.handleSubscribe()"
      />
    </div>
  </ToolLayout>
</template>
