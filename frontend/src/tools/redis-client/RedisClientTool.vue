<!-- RedisClientTool.vue: Redis 客户端顶层容器组件，负责布局骨架调度、多选项卡管理与各子模块协同 -->
<script setup>
import { onMounted, onUnmounted, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'

// Composables 领域逻辑拆分
import { useRedisTabs } from './composables/useRedisTabs.js'
import { useRedisConnections } from './composables/useRedisConnections.js'
import { useKeyBrowser } from './composables/useKeyBrowser.js'
import { useKeyDetail } from './composables/useKeyDetail.js'
import { useCliConsole } from './composables/useCliConsole.js'
import { useDiagnostics } from './composables/useDiagnostics.js'

// 子视图与右键菜单组件
import SidebarConnections from './components/SidebarConnections.vue'
import RedisTabBar from './components/RedisTabBar.vue'
import TabServerInfo from './components/tabs/TabServerInfo.vue'
import TabKeyDetail from './components/tabs/TabKeyDetail.vue'
import TabCliConsole from './components/tabs/TabCliConsole.vue'
import RedisFeedbackViewport from './components/RedisFeedbackViewport.vue'
import TabContextMenu from './components/menus/TabContextMenu.vue'

// 模态弹窗组件
import ConnectionModal from './components/modals/ConnectionModal.vue'
import NewKeyModal from './components/modals/NewKeyModal.vue'
import ScanConfigModal from './components/modals/ScanConfigModal.vue'
import SlowlogModal from './components/modals/SlowlogModal.vue'
import ClientListModal from './components/modals/ClientListModal.vue'
import FlushDbModal from './components/modals/FlushDbModal.vue'
import ConfirmModal from './components/modals/ConfirmModal.vue'

// 模块化样式入口
import './redis-client.css'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { run, silentRun } = useToolRunner('redis-client')
const { copy } = useClipboard()
const { showToast } = useToast()

// 1. 多 Tab 选项卡与确认弹窗组合式函数
const {
  openTabs,
  activeRightTabId,
  currentTabObj,
  confirmModal,
  showConfirm,
  tabContextMenu,
  openTabContextMenu,
  handleGlobalPointerDown,
  closeTab,
  closeOtherTabs,
  closeTabsToRight,
  closeAllTabs,
  openInfoTab,
  openCliTab,
} = useRedisTabs()

// 2. 领域服务与业务逻辑组合式函数
const connections = useRedisConnections({
  run,
  silentRun,
  showToast,
  showConfirm,
  openTabs,
  activeRightTabId,
  openInfoTab: () => {
    const connLabel = connections.connForm.name || `${connections.connForm.host}@${connections.connForm.port}`
    openInfoTab(connLabel, connections.activeConnId.value)
  },
  openCliTab: () => {
    const connLabel = connections.connForm.name || `${connections.connForm.host}@${connections.connForm.port}`
    openCliTab(connLabel, connections.activeConnId.value)
  },
  closeTab: (tabId) => closeTab(tabId, (key) => keyDetail.selectKey(key), () => {
    keyDetail.activeKeyDetail.value = null
    keyDetail.activeKeyName.value = ''
  }),
  refreshKeys: (reset) => keyBrowser.refreshKeys(reset),
})

const keyBrowser = useKeyBrowser({
  silentRun,
  showToast,
  isConnected: connections.isConnected,
})

const keyDetail = useKeyDetail({
  run,
  silentRun,
  showToast,
  showConfirm,
  activeConnId: connections.activeConnId,
  connForm: connections.connForm,
  currentDB: connections.currentDB,
  openTabs,
  activeRightTabId,
  closeTab: (tabId) => closeTab(tabId, (key) => keyDetail.selectKey(key), () => {
    keyDetail.activeKeyDetail.value = null
    keyDetail.activeKeyName.value = ''
  }),
  refreshKeys: (reset) => keyBrowser.refreshKeys(reset),
  refreshDBs: connections.refreshDBs,
  keyList: keyBrowser.keyList,
})

const cliConsole = useCliConsole({
  silentRun,
  isConnected: connections.isConnected,
})

const diagnostics = useDiagnostics({
  run,
  silentRun,
  showToast,
  showConfirm,
})

function handleTabClose(tabId) {
  closeTab(
    tabId,
    (key) => keyDetail.selectKey(key),
    () => {
      keyDetail.activeKeyDetail.value = null
      keyDetail.activeKeyName.value = ''
    }
  )
}

function handleTabSelect(t) {
  activeRightTabId.value = t.id
  if (t.type === 'key') {
    keyDetail.selectKey(t.keyName)
  }
}

// TTL 动态倒计时与事件监听
let ttlTicker = null

onMounted(async () => {
  connections.loadConnections()
  await connections.fetchStatus()
  ttlTicker = setInterval(() => {
    if (
      keyDetail.activeKeyDetail.value &&
      typeof keyDetail.activeKeyDetail.value.ttl === 'number' &&
      keyDetail.activeKeyDetail.value.ttl > 0
    ) {
      keyDetail.activeKeyDetail.value.ttl--
    }
  }, 1000)
  window.addEventListener('pointerdown', handleGlobalPointerDown)
  window.addEventListener('contextmenu', handleGlobalPointerDown)
})

onUnmounted(() => {
  if (ttlTicker) clearInterval(ttlTicker)
  connections.stopAutoRefresh()
  window.removeEventListener('pointerdown', handleGlobalPointerDown)
  window.removeEventListener('contextmenu', handleGlobalPointerDown)
})

watch(
  () => connections.autoRefreshServer.value,
  (newVal) => {
    if (newVal) {
      connections.startAutoRefresh(keyDetail.refreshActiveKey)
    } else {
      connections.stopAutoRefresh()
    }
  }
)

watch(
  () => connections.isConnected.value,
  (connected) => {
    if (!connected) {
      keyBrowser.keyList.value = []
      keyDetail.activeKeyDetail.value = null
      keyDetail.activeKeyName.value = ''
    }
  }
)
</script>

<template>
  <ToolLayout :tool="props.tool" @back="emit('back')" @open-doc="emit('open-doc', $event)">
    <div class="ardm-container">
      <!-- 1. 左侧边栏 (多连接列表、DB 切换、键浏览器) -->
      <SidebarConnections
        :filtered-connections="connections.filteredConnections.value"
        :expanded-conns="connections.expandedConns"
        :active-conn-id="connections.activeConnId.value"
        :is-connected="connections.isConnected.value"
        :connecting-conn-id="connections.connectingConnId.value"
        :failed-conn-id="connections.failedConnId.value"
        :connection-filter="connections.connectionFilter.value"
        :current-d-b="connections.currentDB.value"
        :db-list="connections.dbList.value"
        :key-filter="keyBrowser.keyFilter.value"
        :is-tree-view="keyBrowser.isTreeView.value"
        :filtered-key-list="keyBrowser.filteredKeyList.value"
        :key-tree="keyBrowser.keyTree.value"
        :expanded-nodes="keyBrowser.expandedNodes"
        :active-key-name="keyDetail.activeKeyName.value"
        :has-more-keys="keyBrowser.hasMoreKeys.value"
        :is-loading-keys="keyBrowser.isLoadingKeys.value"
        :open-create-conn-modal="connections.openCreateConnModal"
        :open-slowlog-modal="diagnostics.openSlowlogModal"
        :open-client-list-modal="diagnostics.openClientListModal"
        :toggle-connection-node="connections.toggleConnectionNode"
        :switch-and-open-info="connections.switchAndOpenInfo"
        :switch-and-open-cli="connections.switchAndOpenCli"
        :switch-and-refresh="connections.switchAndRefresh"
        :connect-profile="connections.connectProfile"
        :edit-conn="connections.editConn"
        :delete-connection-profile="connections.deleteConnectionProfile"
        :select-database="connections.selectDatabase"
        :refresh-keys="keyBrowser.refreshKeys"
        :toggle-tree-node="keyBrowser.toggleTreeNode"
        :select-key="keyDetail.selectKey"
        :load-more-keys="keyBrowser.loadMoreKeys"
        :load-all-keys="keyBrowser.loadAllKeys"
        @update:connectionFilter="connections.connectionFilter.value = $event"
        @update:keyFilter="keyBrowser.keyFilter.value = $event"
        @update:isTreeView="keyBrowser.isTreeView.value = $event"
        @open-flush-modal="keyDetail.showFlushModal.value = true"
        @open-new-key-modal="keyDetail.showNewKeyModal.value = true"
        @open-scan-config-modal="connections.showScanConfigModal.value = true"
      />

      <!-- 分隔线 -->
      <div class="ardm-resizer-line"></div>

      <!-- 2. 右侧主工作区 (Tabs 与各功能面板) -->
      <main class="ardm-main-content">
        <!-- 顶部选项卡栏 -->
        <RedisTabBar
          :open-tabs="openTabs"
          :active-right-tab-id="activeRightTabId"
          :auto-refresh-server="connections.autoRefreshServer.value"
          :is-auto-refreshing="connections.isAutoRefreshing.value"
          :auto-refresh-interval="connections.autoRefreshInterval.value"
          @select="handleTabSelect"
          @close="handleTabClose"
          @contextmenu="openTabContextMenu"
          @toggle-auto-refresh="
            connections.autoRefreshServer.value = $event;
            $event ? connections.startAutoRefresh(keyDetail.refreshActiveKey) : connections.stopAutoRefresh();
          "
        />

        <!-- 视图 1: Server Info 仪表盘 -->
        <TabServerInfo
          v-if="currentTabObj?.type === 'info'"
          :server-info="connections.serverInfo.value"
          :db-list="connections.dbList.value"
          :select-database="connections.selectDatabase"
          :format-ttl="keyDetail.formatTtl"
          :copy="copy"
        />

        <!-- 视图 2: Key 详情与结构化编辑器 -->
        <TabKeyDetail
          v-else-if="currentTabObj?.type === 'key' && keyDetail.activeKeyDetail.value"
          :active-key-detail="keyDetail.activeKeyDetail.value"
          :active-key-name="keyDetail.activeKeyName.value"
          :is-saving="keyDetail.isSaving.value"
          :is-reloading="keyDetail.isReloading.value"
          :copy="copy"
          :select-key="keyDetail.selectKey"
          :refresh-active-key="keyDetail.refreshActiveKey"
          :delete-key="keyDetail.deleteKey"
          :update-ttl="keyDetail.updateTtl"
          :execute-rename="keyDetail.executeRename"
          :save-active-key="keyDetail.saveActiveKey"
          :format-json-value="keyDetail.formatJsonValue"
          :compact-json-value="keyDetail.compactJsonValue"
          :toggle-json-path="keyDetail.toggleJsonPath"
          :expand-all-json="keyDetail.expandAllJson"
          :collapse-all-json="keyDetail.collapseAllJson"
          :parsed-json-object="keyDetail.parsedJsonObject.value"
          :json-validate-state="keyDetail.jsonValidateState.value"
          v-model:editingKeyName="keyDetail.editingKeyName.value"
          v-model:editTtlVal="keyDetail.editTtlVal.value"
          v-model:stringFormat="keyDetail.stringFormat.value"
          v-model:stringEditValue="keyDetail.stringEditValue.value"
          v-model:stringHexView="keyDetail.stringHexView.value"
          v-model:stringBase64View="keyDetail.stringBase64View.value"
          v-model:jsonViewMode="keyDetail.jsonViewMode.value"
          v-model:jsonCollapsedPaths="keyDetail.jsonCollapsedPaths"
          v-model:hashFilter="keyDetail.hashFilter.value"
          v-model:hashFields="keyDetail.hashFields.value"
          v-model:newHashField="keyDetail.newHashField"
          v-model:filteredHashFields="keyDetail.filteredHashFields.value"
          v-model:listItems="keyDetail.listItems.value"
          v-model:newListItem="keyDetail.newListItem.value"
          v-model:setMembers="keyDetail.setMembers.value"
          v-model:newSetMember="keyDetail.newSetMember.value"
          v-model:zsetMembers="keyDetail.zsetMembers.value"
          v-model:newZSet="keyDetail.newZSet"
          v-model:streamEntries="keyDetail.streamEntries.value"
        />

        <!-- 视图 3: CLI 命令行控制台 -->
        <TabCliConsole
          v-else-if="currentTabObj?.type === 'cli'"
          v-model:cliOutputRef="cliConsole.cliOutputRef.value"
          :conn-label="connections.connForm.name || `${connections.connForm.host}@${connections.connForm.port}`"
          :current-d-b="connections.currentDB.value"
          :cli-input="cliConsole.cliInput.value"
          :cli-logs="cliConsole.cliLogs.value"
          :execute-cli-cmd="cliConsole.executeCliCmd"
          :handle-cli-keydown="cliConsole.handleCliKeydown"
          :clear-cli-logs="cliConsole.clearCliLogs"
          @update:cliInput="cliConsole.cliInput.value = $event"
        />

        <!-- 视图 4: 空白视口或连接状态诊断卡片 -->
        <RedisFeedbackViewport
          v-else
          :is-connecting="connections.isConnecting.value"
          :failed-conn-id="connections.failedConnId.value"
          :is-connected="connections.isConnected.value"
          :last-attempted-conn="connections.lastAttemptedConn.value"
          :connection-error="connections.connectionError.value"
          @retry="connections.retryLastConnection"
          @edit="connections.editLastConnection"
        />
      </main>

      <!-- 3. 模态弹窗系统 -->
      <!-- 3.1 新建/编辑连接模态框 -->
      <ConnectionModal
        :visible="connections.showNewConnModal.value"
        :is-editing="connections.isEditingConn.value"
        v-model:connForm="connections.connForm"
        :raw-uri-input="connections.rawUriInput.value"
        :is-testing="connections.isTestingConn.value"
        :parse-and-apply-uri="connections.parseAndApplyUri"
        :test-connection="connections.testConnectionConfig"
        :save-connection="connections.saveConnectionProfile"
        @close="connections.showNewConnModal.value = false"
        @update:rawUriInput="connections.rawUriInput.value = $event"
      />

      <!-- 3.2 新建 Key 模态框 -->
      <NewKeyModal
        :visible="keyDetail.showNewKeyModal.value"
        :current-d-b="connections.currentDB.value"
        v-model:newKeyForm="keyDetail.newKeyForm"
        :handle-create-new-key="keyDetail.handleCreateNewKey"
        @close="keyDetail.showNewKeyModal.value = false"
      />

      <!-- 3.3 SCAN 扫描配置模态框 -->
      <ScanConfigModal
        :visible="connections.showScanConfigModal.value"
        :scan-pattern="keyBrowser.scanPattern.value"
        :scan-count="keyBrowser.scanCount.value"
        @apply="keyBrowser.refreshKeys(true); connections.showScanConfigModal.value = false"
        @close="connections.showScanConfigModal.value = false"
        @update:scanPattern="keyBrowser.scanPattern.value = $event"
        @update:scanCount="keyBrowser.scanCount.value = $event"
      />

      <!-- 3.4 慢查询日志 Slowlog 模态框 -->
      <SlowlogModal
        :visible="diagnostics.showSlowlogModal.value"
        :slowlog-list="diagnostics.slowlogList.value"
        :is-loading="diagnostics.isLoadingSlowlog.value"
        :open-slowlog="diagnostics.openSlowlogModal"
        :reset-slowlog="diagnostics.resetSlowlog"
        @close="diagnostics.showSlowlogModal.value = false"
      />

      <!-- 3.5 活跃客户端监控 Client List 模态框 -->
      <ClientListModal
        :visible="diagnostics.showClientListModal.value"
        :client-list="diagnostics.clientList.value"
        :is-loading="diagnostics.isLoadingClients.value"
        :refresh-client-list="diagnostics.openClientListModal"
        @close="diagnostics.showClientListModal.value = false"
      />

      <!-- 3.6 清空当前库 Flush DB 模态框 -->
      <FlushDbModal
        :visible="keyDetail.showFlushModal.value"
        :current-d-b="connections.currentDB.value"
        :flush-confirm-input="keyDetail.flushConfirmInput.value"
        :execute-flush-d-b="keyDetail.executeFlushDB"
        @close="keyDetail.showFlushModal.value = false"
        @update:flushConfirmInput="keyDetail.flushConfirmInput.value = $event"
      />

      <!-- 3.7 通用二次确认模态弹窗 -->
      <ConfirmModal
        :modal="confirmModal"
      />

      <!-- 3.8 标签页右键快捷菜单 (Teleport 挂载到 body) -->
      <TabContextMenu
        :tab-context-menu="tabContextMenu"
        :close-current-tab="() => closeTab(tabContextMenu.tab?.id, (k) => keyDetail.selectKey(k), () => { keyDetail.activeKeyDetail.value = null; keyDetail.activeKeyName.value = '' })"
        :close-other-tabs="() => closeOtherTabs(tabContextMenu.tab?.id)"
        :close-tabs-to-right="() => closeTabsToRight(tabContextMenu.tab?.id)"
        :close-all-tabs="() => closeAllTabs(() => { keyDetail.activeKeyDetail.value = null; keyDetail.activeKeyName.value = '' })"
      />
    </div>
  </ToolLayout>
</template>
