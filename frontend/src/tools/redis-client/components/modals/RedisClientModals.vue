<!-- Redis 客户端弹窗与右键菜单统一聚合挂载组件 -->
<script setup>
import ConnectionModal from './ConnectionModal.vue'
import NewKeyModal from './NewKeyModal.vue'
import ScanConfigModal from './ScanConfigModal.vue'
import SlowlogModal from './SlowlogModal.vue'
import ClientListModal from './ClientListModal.vue'
import FlushDbModal from './FlushDbModal.vue'
import ConfirmModal from './ConfirmModal.vue'
import TabContextMenu from '../menus/TabContextMenu.vue'

defineProps({
  connections: {
    type: Object,
    required: true,
  },
  keyBrowser: {
    type: Object,
    required: true,
  },
  keyDetail: {
    type: Object,
    required: true,
  },
  diagnostics: {
    type: Object,
    required: true,
  },
  confirmModal: {
    type: Object,
    required: true,
  },
  tabContextMenu: {
    type: Object,
    required: true,
  },
  closeTab: {
    type: Function,
    required: true,
  },
  closeOtherTabs: {
    type: Function,
    required: true,
  },
  closeTabsToRight: {
    type: Function,
    required: true,
  },
  closeAllTabs: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="redis-client-modals">
    <!-- 1. 新建/编辑连接模态框 -->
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

    <!-- 2. 新建 Key 模态框 -->
    <NewKeyModal
      :visible="keyDetail.showNewKeyModal.value"
      :current-d-b="connections.currentDB.value"
      v-model:newKeyForm="keyDetail.newKeyForm"
      :handle-create-new-key="keyDetail.handleCreateNewKey"
      @close="keyDetail.showNewKeyModal.value = false"
    />

    <!-- 3. SCAN 扫描配置模态框 -->
    <ScanConfigModal
      :visible="connections.showScanConfigModal.value"
      :scan-pattern="keyBrowser.scanPattern.value"
      :scan-count="keyBrowser.scanCount.value"
      @apply="keyBrowser.refreshKeys(true); connections.showScanConfigModal.value = false"
      @close="connections.showScanConfigModal.value = false"
      @update:scanPattern="keyBrowser.scanPattern.value = $event"
      @update:scanCount="keyBrowser.scanCount.value = $event"
    />

    <!-- 4. 慢查询日志 Slowlog 模态框 -->
    <SlowlogModal
      :visible="diagnostics.showSlowlogModal.value"
      :slowlog-list="diagnostics.slowlogList.value"
      :is-loading="diagnostics.isLoadingSlowlog.value"
      :open-slowlog="diagnostics.openSlowlogModal"
      :reset-slowlog="diagnostics.resetSlowlog"
      @close="diagnostics.showSlowlogModal.value = false"
    />

    <!-- 5. 活跃客户端监控 Client List 模态框 -->
    <ClientListModal
      :visible="diagnostics.showClientListModal.value"
      :client-list="diagnostics.clientList.value"
      :is-loading="diagnostics.isLoadingClients.value"
      :refresh-client-list="diagnostics.openClientListModal"
      @close="diagnostics.showClientListModal.value = false"
    />

    <!-- 6. 清空当前库 Flush DB 模态框 -->
    <FlushDbModal
      :visible="keyDetail.showFlushModal.value"
      :current-d-b="connections.currentDB.value"
      :flush-confirm-input="keyDetail.flushConfirmInput.value"
      :execute-flush-d-b="keyDetail.executeFlushDB"
      @close="keyDetail.showFlushModal.value = false"
      @update:flushConfirmInput="keyDetail.flushConfirmInput.value = $event"
    />

    <!-- 7. 通用二次确认模态弹窗 -->
    <ConfirmModal
      :modal="confirmModal"
    />

    <!-- 8. 标签页右键快捷菜单 (Teleport 挂载到 body) -->
    <TabContextMenu
      :tab-context-menu="tabContextMenu"
      :close-current-tab="() => closeTab(tabContextMenu.tab?.id, (k) => keyDetail.selectKey(k), () => { keyDetail.activeKeyDetail.value = null; keyDetail.activeKeyName.value = '' })"
      :close-other-tabs="() => closeOtherTabs(tabContextMenu.tab?.id)"
      :close-tabs-to-right="() => closeTabsToRight(tabContextMenu.tab?.id)"
      :close-all-tabs="() => closeAllTabs(() => { keyDetail.activeKeyDetail.value = null; keyDetail.activeKeyName.value = '' })"
    />
  </div>
</template>
