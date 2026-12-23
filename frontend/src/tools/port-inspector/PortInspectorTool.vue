<!-- PortInspectorTool.vue: 端口占用排查主入口组件，装配工具栏、数据表格与确认弹窗 -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
import PortFilterToolbar from './components/PortFilterToolbar.vue'
import PortTable from './components/PortTable.vue'
import KillProcessModal from './components/KillProcessModal.vue'
import { useToolActive } from '@/composables/useToolActive.js'
import { usePortInspectorState } from './composables/usePortInspectorState.js'
import { usePortActions } from './composables/usePortActions.js'
import './styles/port-inspector.css'

const props = defineProps({
  tool: {
    type: Object,
    default: () => ({}),
  },
})

defineEmits(['back', 'open-doc'])

const isActive = useToolActive(props.tool?.id || 'port-inspector')

// 核心状态管理与数据过滤
const {
  loading,
  errorMsg,
  keyword,
  protocolFilter,
  stateFilter,
  autoRefresh,
  sortField,
  sortOrder,
  portItems,
  paginatedPortItems,
  page,
  pageSize,
  totalPages,
  executionMs,
  stats,
  handleSort,
  handlePageChange,
  handlePageSizeChange,
  fetchPorts,
  exportCSV,
} = usePortInspectorState({ isActive })

// 行内操作与进程查杀弹窗逻辑
const {
  confirmModalOpen,
  pendingKillItem,
  killing,
  openWeb,
  openLocation,
  copyInfo,
  promptKill,
  executeKill,
} = usePortActions()
</script>

<template>
  <ToolLayout
    :tool="tool"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <div class="port-inspector-container">
      <!-- 顶部控制与筛选栏 -->
      <PortFilterToolbar
        v-model:keyword="keyword"
        v-model:protocolFilter="protocolFilter"
        v-model:stateFilter="stateFilter"
        v-model:autoRefresh="autoRefresh"
        :loading="loading"
        :matched-count="portItems.length"
        :stats="stats"
        @refresh="fetchPorts(false)"
        @export="exportCSV"
      />

      <!-- 端口表格展示区 -->
      <PortTable
        :loading="loading"
        :error-msg="errorMsg"
        :port-items="paginatedPortItems"
        :total-rows="portItems.length"
        :page="page"
        :page-size="pageSize"
        :total-pages="totalPages"
        :execution-ms="executionMs"
        :sort-field="sortField"
        :sort-order="sortOrder"
        @sort="handleSort"
        @page-change="handlePageChange"
        @page-size-change="handlePageSizeChange"
        @open-web="openWeb"
        @open-location="openLocation"
        @copy-info="copyInfo"
        @kill="promptKill"
        @retry="fetchPorts(false)"
      />
    </div>

    <!-- 确认结束进程对话框 -->
    <KillProcessModal
      :open="confirmModalOpen"
      :item="pendingKillItem"
      :killing="killing"
      @cancel="confirmModalOpen = false"
      @confirm="executeKill(() => fetchPorts(true))"
    />
  </ToolLayout>
</template>
