<!-- Redis 管理工具：顶层容器主组件，负责数据库键空间管理、树状 Key 浏览、多数据类型查看与控制台协同 -->
<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import IconBase from '@/components/IconBase.vue'

// Composables 领域逻辑拆分
import { useRedisConnections } from './composables/useRedisConnections.js'
import { useKeyBrowser } from './composables/useKeyBrowser.js'
import { useKeyDetail } from './composables/useKeyDetail.js'
import { useCliConsole } from './composables/useCliConsole.js'
import { useDiagnostics } from './composables/useDiagnostics.js'

// 子视图与右键菜单组件
import SidebarConnections from './components/SidebarConnections.vue'
import TabServerInfo from './components/tabs/TabServerInfo.vue'
import TabKeyDetail from './components/tabs/TabKeyDetail.vue'
import TabCliConsole from './components/tabs/TabCliConsole.vue'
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

const { state: runner, run, silentRun } = useToolRunner('redis-client')
const { copy } = useClipboard()
const { showToast } = useToast()

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'redis-client'))

// 右侧 ARDM 风格选项卡 (Tabs): [{ id, connId, type: 'info'|'key'|'cli', title, keyName, closable }]
const openTabs = ref([])
const activeRightTabId = ref('')
const currentTabObj = computed(() => openTabs.value.find(t => t.id === activeRightTabId.value))

// 通用确认模态框
const confirmModal = reactive({
  visible: false,
  title: '确认操作',
  message: '',
  confirmText: '确定',
  cancelText: '取消',
  type: 'danger',
  onConfirm: null,
})

function showConfirm({ title = '确认操作', message, confirmText = '确定', cancelText = '取消', type = 'danger', onConfirm }) {
  confirmModal.title = title
  confirmModal.message = message
  confirmModal.confirmText = confirmText
  confirmModal.cancelText = cancelText
  confirmModal.type = type
  confirmModal.onConfirm = onConfirm
  confirmModal.visible = true
}

// 标签页右键菜单状态
const tabContextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  tab: null,
})

function openTabContextMenu(e, tab) {
  e.preventDefault()
  e.stopPropagation()
  tabContextMenu.visible = true
  tabContextMenu.x = e.clientX
  tabContextMenu.y = e.clientY
  tabContextMenu.tab = tab
}

function closeTabContextMenu() {
  tabContextMenu.visible = false
  tabContextMenu.tab = null
}

function handleGlobalPointerDown() {
  if (tabContextMenu.visible) {
    closeTabContextMenu()
  }
}

function closeTab(tabId) {
  const idx = openTabs.value.findIndex(t => t.id === tabId)
  if (idx < 0) return
  openTabs.value.splice(idx, 1)
  if (activeRightTabId.value === tabId) {
    if (openTabs.value.length > 0) {
      activeRightTabId.value = openTabs.value[Math.max(0, idx - 1)].id
      const nextTab = openTabs.value.find(t => t.id === activeRightTabId.value)
      if (nextTab && nextTab.type === 'key') {
        keyDetail.selectKey(nextTab.keyName)
      }
    } else {
      activeRightTabId.value = ''
      keyDetail.activeKeyDetail.value = null
      keyDetail.activeKeyName.value = ''
    }
  }
  closeTabContextMenu()
}

function closeOtherTabs(targetTabId) {
  const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
  if (!id) return
  openTabs.value = openTabs.value.filter(t => t.id === id)
  activeRightTabId.value = id
  closeTabContextMenu()
}

function closeTabsToRight(targetTabId) {
  const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
  const idx = openTabs.value.findIndex(t => t.id === id)
  if (idx === -1) return
  const currentActiveIdx = openTabs.value.findIndex(t => t.id === activeRightTabId.value)
  openTabs.value = openTabs.value.slice(0, idx + 1)
  if (currentActiveIdx > idx) {
    activeRightTabId.value = id
  }
  closeTabContextMenu()
}

function closeAllTabs() {
  openTabs.value = []
  activeRightTabId.value = ''
  keyDetail.activeKeyDetail.value = null
  keyDetail.activeKeyName.value = ''
  closeTabContextMenu()
}

function openInfoTab() {
  const connLabel = connections.connForm.name || `${connections.connForm.host}@${connections.connForm.port}`
  const tabId = `info_${connLabel}`
  const title = connLabel
  const existing = openTabs.value.find(t => t.id === tabId)
  if (!existing) {
    openTabs.value.unshift({
      id: tabId,
      connId: connections.activeConnId.value,
      type: 'info',
      title,
      closable: true,
    })
  } else {
    existing.title = title
  }
  activeRightTabId.value = tabId
}

function openCliTab() {
  const connLabel = connections.connForm.name || `${connections.connForm.host}@${connections.connForm.port}`
  const tabId = `cli_${connLabel}`
  const title = `>_ Console | ${connLabel}`
  const existing = openTabs.value.find(t => t.id === tabId)
  if (!existing) {
    openTabs.value.push({
      id: tabId,
      connId: connections.activeConnId.value,
      type: 'cli',
      title,
      closable: true,
    })
  }
  activeRightTabId.value = tabId
}

// 组合式函数初始化
const connections = useRedisConnections({
  run,
  silentRun,
  showToast,
  showConfirm,
  openTabs,
  activeRightTabId,
  openInfoTab,
  openCliTab,
  closeTab,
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
  closeTab,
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

// TTL 动态倒计时与事件监听
let ttlTicker = null

onMounted(async () => {
  connections.loadConnections()
  await connections.fetchStatus()
  ttlTicker = setInterval(() => {
    if (keyDetail.activeKeyDetail.value && typeof keyDetail.activeKeyDetail.value.ttl === 'number' && keyDetail.activeKeyDetail.value.ttl > 0) {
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

watch(() => connections.autoRefreshServer.value, (newVal) => {
  if (newVal) {
    connections.startAutoRefresh(keyDetail.refreshActiveKey)
  } else {
    connections.stopAutoRefresh()
  }
})

watch(() => connections.isConnected.value, (connected) => {
  if (!connected) {
    keyBrowser.keyList.value = []
    keyDetail.activeKeyDetail.value = null
    keyDetail.activeKeyName.value = ''
  }
})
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
        <div v-if="openTabs.length > 0" class="ardm-tabs-header">
          <div class="tabs-scroll-area">
            <div
              v-for="t in openTabs"
              :key="t.id"
              :class="['ardm-tab-pill', { active: activeRightTabId === t.id }]"
              @click="activeRightTabId = t.id; if (t.type === 'key') keyDetail.selectKey(t.keyName)"
              @contextmenu.prevent="openTabContextMenu($event, t)"
            >
              <span class="tab-pill-icon">
                <!-- Info 页面图标 -->
                <svg v-if="t.type === 'info'" class="tab-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path>
                  <polyline points="9 22 9 12 15 12 15 22"></polyline>
                </svg>
                <!-- Key 详情图标 -->
                <svg v-else-if="t.type === 'key'" class="tab-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"></path>
                </svg>
                <!-- CLI 终端图标 -->
                <svg v-else class="tab-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="4 17 10 11 4 5"></polyline>
                  <line x1="12" y1="19" x2="20" y2="19"></line>
                </svg>
              </span>
              <span class="tab-pill-title font-mono">{{ t.title }}</span>
              <button
                v-if="t.closable"
                class="tab-pill-close"
                title="关闭标签页"
                @click.stop="closeTab(t.id)"
              >
                <svg class="tab-close-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </button>
            </div>
          </div>

          <!-- Auto Refresh 动态轮询开关 -->
          <div class="auto-refresh-switch">
            <label :class="['auto-ref-label', { active: connections.autoRefreshServer.value }]">
              <span v-if="connections.isAutoRefreshing.value" class="refresh-live-spin"><IconBase name="refresh" :size="12" /></span>
              <span>实时刷新</span>
              <span v-if="connections.autoRefreshServer.value" class="refresh-cycle-badge font-mono">{{ connections.autoRefreshInterval.value }}s</span>
            </label>
            <label class="switch-control">
              <input
                v-model="connections.autoRefreshServer.value"
                type="checkbox"
                @change="connections.autoRefreshServer.value ? connections.startAutoRefresh(keyDetail.refreshActiveKey) : connections.stopAutoRefresh()"
              />
              <span class="slider-thumb"></span>
            </label>
          </div>
        </div>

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
        <div v-else class="ardm-empty-viewport">
          <!-- 4.1 连接建立中 (Connecting) 反馈诊断状态 -->
          <div v-if="connections.isConnecting.value" class="conn-feedback-card connecting">
            <div class="feedback-spinner"></div>
            <h4 class="feedback-title">正在连接 Redis 服务...</h4>
            <div class="feedback-sub font-mono">{{ connections.lastAttemptedConn.value?.name || `${connections.lastAttemptedConn.value?.host}:${connections.lastAttemptedConn.value?.port}` }}</div>
            <p class="feedback-tip">正在建立 TCP 连接与握手验证，请稍候</p>
          </div>

          <!-- 4.2 连接失败 (Failed) 诊断排错与一键重试卡片 -->
          <div v-else-if="connections.failedConnId.value && !connections.isConnected.value" class="conn-feedback-card failed">
            <div class="feedback-err-icon"><IconBase name="alert" :size="24" /></div>
            <h4 class="feedback-title-err">Redis 连接失败</h4>
            <div class="feedback-sub font-mono">{{ connections.lastAttemptedConn.value?.name || `${connections.lastAttemptedConn.value?.host}:${connections.lastAttemptedConn.value?.port}` }}</div>
            <div class="feedback-err-box font-mono">{{ connections.connectionError.value }}</div>
            <div class="feedback-troubleshoot">
              <div class="troubleshoot-title">常见排查建议:</div>
              <ul class="troubleshoot-list">
                <li>确认本地或远程 Redis 服务进程已正常启动并在监听对应端口</li>
                <li>确认配置的主机地址 (Host) 与端口 (Port) 正确无误</li>
                <li>若开启了密码认证 (requirepass) 或 ACL 用户体系，请核对凭证</li>
                <li>检查防火墙、云服务器安全组是否放行 Redis 端口</li>
              </ul>
            </div>
            <div class="feedback-actions">
              <button class="btn-fb-retry" @click="connections.retryLastConnection">重新尝试连接</button>
              <button class="btn-fb-edit" @click="connections.editLastConnection">修改连接配置</button>
            </div>
          </div>

          <!-- 4.3 默认空白引导视口 -->
          <div v-else class="empty-default-box">
            <div class="empty-big-ico">
              <svg class="empty-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
              </svg>
            </div>
            <p>{{ connections.isConnected.value ? '请在左侧选择要查看或编辑的 Key，或点击顶部「服务信息」查看服务状态' : '请先在左侧选择或新建一个 Redis 连接' }}</p>
          </div>
        </div>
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
        :close-current-tab="() => closeTab(tabContextMenu.tab?.id)"
        :close-other-tabs="() => closeOtherTabs(tabContextMenu.tab?.id)"
        :close-tabs-to-right="() => closeTabsToRight(tabContextMenu.tab?.id)"
        :close-all-tabs="closeAllTabs"
      />
    </div>
  </ToolLayout>
</template>
