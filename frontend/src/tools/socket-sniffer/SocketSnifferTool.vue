<!-- 网络套接字抓包嗅探主工具组件，支持实时封包捕获、过滤、协议树解析与十六进制转储 -->
<script setup>
import { computed, inject, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { useToast } from '@/composables/useToast.js'

import './styles/socket-sniffer.css'

// 模块 Composables
import { useSnifferState } from './composables/useSnifferState.js'
import { usePacketInspect } from './composables/usePacketInspect.js'
import { useFilterDialog } from './composables/useFilterDialog.js'

// 子组件
import SnifferToolbar from './components/SnifferToolbar.vue'
import PacketTable from './components/PacketTable.vue'
import MiddleControlBar from './components/MiddleControlBar.vue'
import ProtoTreePanel from './components/ProtoTreePanel.vue'
import HexDumpPanel from './components/HexDumpPanel.vue'
import PayloadPanel from './components/PayloadPanel.vue'
import SnifferStatusBar from './components/SnifferStatusBar.vue'
import SnifferFilterDialog from './components/SnifferFilterDialog.vue'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { silentRun } = useToolRunner('socket-sniffer')
const { copy } = useClipboard()
const { theme } = usePreferences()
const { showToast } = useToast()

// 抓包工具外观自动与工具箱全局主题保持联动
const currentTheme = computed(() => (theme.value === 'light' ? 'light' : 'dark'))

// 页面可见性管理
const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'socket-sniffer'))

// 报文列表与检查 Composable
const tableBodyRef = ref(null)
const inspect = usePacketInspect({ copy, tableBodyRef, showToast, silentRun })
const {
  packets,
  selectedIndex,
  autoScroll,
  searchKeyword,
  copySuccessMsg,
  showBinaryData,
  showTextData,
  expandedNodes,
  selectedNodeKey,
  highlightRange,
  payloadViewFormat,
  copyDataSuccess,
  filteredPackets,
  currentPacket,
  hexDumpRows,
  payloadDisplayContent,
  copyPayloadData,
  selectPacket,
  prevPacket,
  nextPacket,
  expandAllTree,
  collapseAllTree,
  toggleTreeNode,
  onTreeNodeClick,
  onByteClick,
  copySelectedSummary,
  handleExport,
} = inspect

// 过滤配置弹窗 Composable
const filter = useFilterDialog({ silentRun, showToast })
const {
  showFilterDialog,
  filterActiveTab,
  filterDraft,
  portInput,
  commonPorts,
  selectedPortRuleId,
  activeFilterCount,
  openFilterDialog,
  addPortRule,
  deleteSelectedPortRule,
  clearAllPortRules,
  applyCommonPort,
  onSlotOffsetChange,
  onSlotHexInput,
  onSlotTextInput,
  getSlotLineCount,
  getSlotLineOffsetStr,
  checkDataBlockEnabled,
  resetAllFilters,
  handleExportFilter,
  handleImportFilter,
  applyFiltersAndClose,
} = filter

// 抓包核心运行状态 Composable
const sniffer = useSnifferState({
  silentRun,
  isActive,
  onPacketsReceived: (newPackets) => {
    inspect.setPackets(newPackets)
  },
  showToast,
})
const {
  status,
  chosenNicIP,
  isRefreshing,
  formatBytes,
  fetchStatus,
  handleStop,
  handleInjectSample,
  handleRelaunchAsAdmin,
} = sniffer

// 抓包运行中保留实例，避免冷标签卸载触发停止抓包
useTabDiscardGuard(props.tool?.id || 'socket-sniffer', () => Boolean(status.running))

function onStartWithFilter() {
  sniffer.handleStart({
    portFilter: filterDraft.portFilter,
    dataBlockFilter: filterDraft.dataBlockFilter,
  })
}

function onToggleCapture() {
  if (status.running) {
    handleStop()
  } else {
    onStartWithFilter()
  }
}

function onClearAll() {
  sniffer.handleClear(() => {
    inspect.clearPackets()
  })
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="status.errorMessage || (status.running ? '捕包中' : '就绪')"
    :status-level="status.errorMessage ? 'error' : (status.running ? 'running' : 'idle')"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    @run="onToggleCapture"
  >
    <div :class="['iptool-container', `theme-${currentTheme}`]">
      <!-- 1. 顶部操作栏 (Toolbar) -->
      <SnifferToolbar
        :status="status"
        :chosen-nic-i-p="chosenNicIP"
        :active-filter-count="activeFilterCount"
        :packets-count="packets.length"
        :is-refreshing="isRefreshing"
        @update:chosen-nic-i-p="chosenNicIP = $event"
        @start="onStartWithFilter"
        @stop="handleStop"
        @open-filter="openFilterDialog"
        @clear="onClearAll"
        @export="handleExport"
        @inject-sample="handleInjectSample"
        @refresh-status="fetchStatus(true)"
        @relaunch-admin="handleRelaunchAsAdmin"
      />

      <!-- 2. 上半部分：抓包数据表格 (Packet Table) -->
      <PacketTable
        :filtered-packets="filteredPackets"
        :selected-index="selectedIndex"
        :search-keyword="searchKeyword"
        :auto-scroll="autoScroll"
        :is-running="status.running"
        @update:search-keyword="searchKeyword = $event"
        @update:auto-scroll="autoScroll = $event"
        @select-packet="selectPacket"
      />

      <!-- 3. 中间导航/概要条 (Middle Control Bar) -->
      <MiddleControlBar
        :current-packet="currentPacket"
        :copy-success-msg="copySuccessMsg"
        :show-binary-data="showBinaryData"
        :show-text-data="showTextData"
        @prev-packet="prevPacket"
        @next-packet="nextPacket"
        @expand-all-tree="expandAllTree"
        @collapse-all-tree="collapseAllTree"
        @copy-summary="copySelectedSummary"
        @update:show-binary-data="showBinaryData = $event"
        @update:show-text-data="showTextData = $event"
      />

      <!-- 4. 下半部分：双栏联动详情 (Protocol Tree + Hex/Text Dump + Payload) -->
      <div class="iptool-lower">
        <!-- 4.1 左侧：协议层级结构树 -->
        <ProtoTreePanel
          :current-packet="currentPacket"
          :expanded-nodes="expandedNodes"
          :selected-node-key="selectedNodeKey"
          @toggle-tree-node="toggleTreeNode"
          @node-click="onTreeNodeClick"
        />

        <!-- 4.2 右侧：十六进制与文本对照 + 底部 Data (Payload) 复制框 -->
        <div class="hexdump-panel">
          <HexDumpPanel
            :current-packet="currentPacket"
            :hex-dump-rows="hexDumpRows"
            :highlight-range="highlightRange"
            :show-binary-data="showBinaryData"
            :show-text-data="showTextData"
            @byte-click="onByteClick"
          />

          <PayloadPanel
            :current-packet="currentPacket"
            :payload-view-format="payloadViewFormat"
            :payload-display-content="payloadDisplayContent"
            :copy-data-success="copyDataSuccess"
            @update:payload-view-format="payloadViewFormat = $event"
            @copy-payload="copyPayloadData"
          />
        </div>
      </div>

      <!-- 5. 底部状态栏 (Status Bar) -->
      <SnifferStatusBar
        :status="status"
        :chosen-nic-i-p="chosenNicIP"
        :filtered-count="filteredPackets.length"
        :active-filter-count="activeFilterCount"
        :format-bytes="formatBytes"
      />

      <!-- 6. 捕包分析过滤弹窗 (Modal) -->
      <SnifferFilterDialog
        :show="showFilterDialog"
        :current-theme="currentTheme"
        :filter-active-tab="filterActiveTab"
        :filter-draft="filterDraft"
        :port-input="portInput"
        :common-ports="commonPorts"
        :selected-port-rule-id="selectedPortRuleId"
        :active-filter-count="activeFilterCount"
        :check-data-block-enabled="checkDataBlockEnabled"
        :get-slot-line-count="getSlotLineCount"
        :get-slot-line-offset-str="getSlotLineOffsetStr"
        @close="showFilterDialog = false"
        @update:filter-active-tab="filterActiveTab = $event"
        @update:selected-port-rule-id="selectedPortRuleId = $event"
        @add-port-rule="addPortRule"
        @delete-selected-port-rule="deleteSelectedPortRule"
        @clear-all-port-rules="clearAllPortRules"
        @apply-common-port="applyCommonPort"
        @slot-offset-change="onSlotOffsetChange"
        @slot-hex-input="onSlotHexInput"
        @slot-text-input="onSlotTextInput"
        @reset-all-filters="resetAllFilters"
        @export-filter="handleExportFilter"
        @import-filter="handleImportFilter"
        @apply-filters="applyFiltersAndClose"
      />
    </div>
  </ToolLayout>
</template>
