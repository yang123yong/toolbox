<!-- StaticServerTool.vue: 本地静态文件 Web 服务器主入口容器组件，调度服务启停、配置与实时日志 -->
<script setup>
import { computed, inject, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useClipboard } from '@/composables/useClipboard.js'

// 组合式逻辑与子组件
import { useStaticServerState } from './composables/useStaticServerState.js'
import { useServerLogs } from './composables/useServerLogs.js'
import { useServerActions } from './composables/useServerActions.js'

import ServerStatusBanner from './components/ServerStatusBanner.vue'
import ServerConfigCard from './components/ServerConfigCard.vue'
import ServerAccessCard from './components/ServerAccessCard.vue'
import ServerLogsCard from './components/ServerLogsCard.vue'

// 聚合样式
import './styles/static-server.css'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('static-server')
const { copy } = useClipboard()

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'static-server'))

const logsCardRef = ref(null)

// 1. 核心状态与轮询
const { state, activeConfig, hasPendingConfig, startServer, stopServer } = useStaticServerState({
  run,
  silentRun,
  isActive,
  onNewLogs: () => {
    if (state.autoScroll) {
      scrollToBottom()
    }
  },
})

// 静态服务运行或启停处理中时保留实例，避免冷标签卸载触发停止服务
useTabDiscardGuard(props.tool?.id || 'static-server', () => Boolean(state.running || state.loading))

// 2. 实时日志与高亮计算
const {
  logsContainerEl,
  scrollToBottom,
  clearLogs,
  getStatusBadgeClass,
  getMethodBadgeClass,
} = useServerLogs({
  run,
  state,
})

// 绑定 DOM 引用
watch(
  () => logsCardRef.value?.logsContainerEl,
  (el) => {
    if (el) {
      logsContainerEl.value = el
    }
  }
)

watch(
  () => state.autoScroll,
  (val) => {
    if (val) {
      scrollToBottom()
    }
  }
)

// 3. 目录与浏览器快捷操作
const {
  selectDirectory,
  openDirInExplorer,
  openInBrowser,
  copyUrl,
} = useServerActions({
  run,
  state,
  copy,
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
    <div class="static-server-layout">
      <!-- 头部状态指示区 -->
      <ServerStatusBanner
        :running="state.running"
        :port="state.running ? activeConfig.port : state.port"
        :dir="state.running ? activeConfig.dir : state.dir"
        :loading="state.loading"
        :has-pending-config="hasPendingConfig"
        @start="startServer"
        @restart="startServer"
        @stop="stopServer"
      />

      <div class="main-grid">
        <!-- 左侧配置与链接面板 -->
        <div class="config-panel">
          <ServerConfigCard
            v-model:dir="state.dir"
            v-model:port="state.port"
            v-model:enableCors="state.enableCors"
            v-model:enableDirList="state.enableDirList"
            v-model:enableSpa="state.enableSpa"
            :running="state.running"
            @select-dir="selectDirectory"
            @open-dir="openDirInExplorer"
          />

          <ServerAccessCard
            :urls="state.urls"
            :running="state.running"
            @open-url="openInBrowser"
            @copy-url="copyUrl"
          />
        </div>

        <!-- 右侧实时 HTTP 访问日志 -->
        <div class="logs-panel">
          <ServerLogsCard
            ref="logsCardRef"
            :logs="state.logs"
            :req-count="state.reqCount"
            v-model:autoScroll="state.autoScroll"
            :get-status-badge-class="getStatusBadgeClass"
            :get-method-badge-class="getMethodBadgeClass"
            @clear-logs="clearLogs"
          />
        </div>
      </div>
    </div>
  </ToolLayout>
</template>
