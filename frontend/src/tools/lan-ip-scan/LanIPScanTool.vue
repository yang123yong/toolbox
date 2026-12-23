<!-- LanIPScanTool.vue: 局域网 IP 扫描工具顶层主容器，负责网段极速扫描、实时监测、端口探测与视图调度 -->
<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useToolActive } from '@/composables/useToolActive.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import { useClipboard } from '@/composables/useClipboard.js'
import './styles/lan-ip-scan.css'

import { useLanInterfaces } from './composables/useLanInterfaces.js'
import { useLanScanner } from './composables/useLanScanner.js'
import { usePortScanModal } from './composables/usePortScanModal.js'

import LanScanToolbar from './components/LanScanToolbar.vue'
import LanScanFilterHeader from './components/LanScanFilterHeader.vue'
import LanGridMatrix from './components/LanGridMatrix.vue'
import LanListView from './components/LanListView.vue'
import LanContextMenu from './components/LanContextMenu.vue'
import HostDetailModal from './components/HostDetailModal.vue'
import PortScanModal from './components/PortScanModal.vue'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, silentRun } = useToolRunner('lan-ip-scan')
const { copy } = useClipboard()
const isActive = useToolActive(props.tool?.id || 'lan-ip-scan')
const copyKey = ref('')
let copyResetTimer = null

async function handleCopy(text, key, label = '内容') {
  if (!text) return
  const success = await copy(text, `已成功复制 ${label} 到剪贴板`)
  if (success) {
    copyKey.value = key
    if (copyResetTimer) {
      clearTimeout(copyResetTimer)
    }
    copyResetTimer = setTimeout(() => {
      if (copyKey.value === key) {
        copyKey.value = ''
      }
      copyResetTimer = null
    }, 1600)
  }
}

// 端口扫描弹窗逻辑
const defaultPrefixRef = computed(() => scanState.prefix)
const {
  portScanModal,
  openPortScanModal,
  closePortScanModal,
  startPortScan,
  stopPortScan,
  clearPortScanPoll,
} = usePortScanModal({
  defaultPrefix: defaultPrefixRef,
})

// 扫描核心逻辑
const {
  scanState,
  items,
  totalOnline,
  totalOffline,
  scannedCount,
  isBaseline,
  filteredItems,
  isItemVisible,
  resetBaseline,
  updateGridPrefix,
  startSingleScan,
  toggleRealtimeMonitor,
  stopScan,
  exportData,
  clearPoll,
  contextMenu,
  onGridRightClick,
  closeContextMenu,
  execCmd,
  inspectHost,
} = useLanScanner({
  runner,
  silentRun,
  onOpenPortScan: openPortScanModal,
  isActive,
})

// 扫描/监测/端口扫描进行中时保留实例，避免冷标签卸载中断任务
useTabDiscardGuard(props.tool?.id || 'lan-ip-scan', () =>
  Boolean(scanState.isScanning || scanState.isMonitoring || portScanModal.isScanning)
)

// 网卡管理逻辑
const { ifaceState, loadInterfaces, onIfaceChange } = useLanInterfaces({
  initialPrefix: scanState.savedPrefix,
  onPrefixChange: (newPrefix) => {
    updateGridPrefix(newPrefix)
  },
})

function onWindowContextMenu(e) {
  if (!e.target.closest('.grid-item')) {
    closeContextMenu()
  }
}

function cleanupOnClose() {
  clearPoll()
  clearPortScanPoll()
  if (scanState.isScanning || scanState.isMonitoring) {
    stopScan()
  }
  if (portScanModal.isScanning) {
    stopPortScan()
  }
}

onMounted(() => {
  loadInterfaces()
  window.addEventListener('click', closeContextMenu)
  window.addEventListener('contextmenu', onWindowContextMenu)
  window.addEventListener('beforeunload', cleanupOnClose)
})

onUnmounted(() => {
  cleanupOnClose()
  if (copyResetTimer) {
    clearTimeout(copyResetTimer)
    copyResetTimer = null
  }
  window.removeEventListener('click', closeContextMenu)
  window.removeEventListener('contextmenu', onWindowContextMenu)
  window.removeEventListener('beforeunload', cleanupOnClose)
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
    <div class="lan-ip-scan-container">
      <!-- 顶部操作工具栏 -->
      <LanScanToolbar
        v-model:selected-iface="ifaceState.selectedIface"
        v-model:prefix="scanState.prefix"
        v-model:interval-sec="scanState.intervalSec"
        v-model:view-mode="scanState.viewMode"
        :interfaces="ifaceState.interfaces"
        :is-scanning="scanState.isScanning"
        :is-monitoring="scanState.isMonitoring"
        :runner-running="runner.running"
        :total-online="totalOnline"
        :total-offline="totalOffline"
        @iface-change="onIfaceChange"
        @prefix-change="updateGridPrefix"
        @start-scan="startSingleScan"
        @toggle-monitor="toggleRealtimeMonitor"
        @export-csv="exportData"
      />

      <!-- 主体扫描展示区 -->
      <div class="scan-container">
        <!-- 筛选栏与状态 -->
        <LanScanFilterHeader
          v-model:show-online="scanState.showOnline"
          v-model:show-offline="scanState.showOffline"
          :is-baseline="isBaseline"
          :scanned-count="scannedCount"
          :is-monitoring="scanState.isMonitoring"
          :round="scanState.round"
          :total-online="totalOnline"
          :total-offline="totalOffline"
          :runner-running="runner.running"
          @reset-baseline="resetBaseline"
        />

        <!-- 网格矩阵视图 -->
        <LanGridMatrix
          v-if="scanState.viewMode === 'grid'"
          :items="items"
          :is-item-visible="isItemVisible"
          @inspect-host="inspectHost"
          @right-click-host="onGridRightClick"
        />

        <!-- 列表表格视图 -->
        <LanListView
          v-else-if="scanState.viewMode === 'list'"
          v-model:search-query="scanState.searchQuery"
          :filtered-items="filteredItems"
          :copy-key="copyKey"
          @copy-ip="handleCopy($event, $event, 'IP 地址')"
        />
      </div>

      <!-- 右键上下文菜单 -->
      <LanContextMenu
        :visible="contextMenu.visible"
        :x="contextMenu.x"
        :y="contextMenu.y"
        :item="contextMenu.item"
        @exec-cmd="execCmd"
        @copy-ip="handleCopy($event, $event, 'IP 地址')"
        @inspect-host="inspectHost"
        @close="closeContextMenu"
      />

      <!-- 弹窗：主机详情 -->
      <HostDetailModal
        :host="scanState.activeHost"
        :copy-key="copyKey"
        @close="scanState.activeHost = null"
        @copy="handleCopy"
      />

      <!-- 弹窗：端口扫描 -->
      <PortScanModal
        :visible="portScanModal.visible"
        :modal="portScanModal"
        @close="closePortScanModal"
        @start-scan="startPortScan"
        @stop-scan="stopPortScan"
        @copy-results="handleCopy"
      />
    </div>
  </ToolLayout>
</template>
