<!-- DatabaseClientTool.vue: 数据库客户端顶层容器组件，负责布局骨架、标签页调度与各子模块总线串联 -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
import SidebarConnections from './components/SidebarConnections.vue'
import WorkspaceTabBar from './components/WorkspaceTabBar.vue'
import WorkspaceContent from './components/WorkspaceContent.vue'
import DatabaseModals from './components/DatabaseModals.vue'
import { useDatabaseClientController } from './composables/useDatabaseClientController.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import './database-client.css'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const {
  runner,
  tabsBarRef,
  dbModalsRef,
  workspaceContentProps,
  databaseModalsProps,
  connectionFilter,
  filteredConnections,
  activeConnId,
  connectingConnId,
  getConnState,
  isDbExpanded,
  isConnExpanded,
  getFilteredDatabases,
  getFilteredTables,
  isDbActive,
  isTableActive,
  openAddConnModal,
  toggleConnExpand,
  openCreateDbModal,
  openSqlConsoleTab,
  disconnectConn,
  openEditConnModal,
  deleteConn,
  handleDbNodeClick,
  openDbContextMenu,
  toggleDbExpand,
  openNewTableDesignTab,
  handleTableClick,
  openTableContextMenu,
  openTableSchemaTab,
  openTableDesignTab,
  openTabs,
  activeRightTabId,
  closeTab,
  openTabContextMenu,
  handleTabsWheel,
  closeOtherTabs,
  closeAllTabs,
  showSqlHistoryDrawer,
  sqlHistoryKeyword,
  handleSaveConnection,
  handleExecSqlSuccess,
  handleSaveCellDetail,
} = useDatabaseClientController(props)

// 存在已连接或连接中的数据库连接时保留实例，避免冷标签卸载触发断开
useTabDiscardGuard(props.tool?.id || 'database-client', () =>
  Boolean(connectingConnId.value) ||
  filteredConnections.value.some((conn) => Boolean(getConnState(conn.id)?.isConnected))
)
</script>

<template>
  <ToolLayout
    :tool="props.tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    class="db-client-root"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="db-client-container">
      <div class="db-body">
        <!-- 左侧连接与库表树 -->
        <SidebarConnections
          v-model:connectionFilter="connectionFilter"
          :filteredConnections="filteredConnections"
          :activeConnId="activeConnId"
          :connectingConnId="connectingConnId"
          :getConnState="getConnState"
          :isDbExpanded="isDbExpanded"
          :isConnExpanded="isConnExpanded"
          :getFilteredDatabases="getFilteredDatabases"
          :getFilteredTables="getFilteredTables"
          :isDbActive="isDbActive"
          :isTableActive="isTableActive"
          :openAddConnModal="openAddConnModal"
          :toggleConnExpand="toggleConnExpand"
          :openCreateDbModal="openCreateDbModal"
          :openSqlConsoleTab="openSqlConsoleTab"
          :disconnectConn="disconnectConn"
          :openEditConnModal="openEditConnModal"
          :deleteConn="deleteConn"
          :handleDbNodeClick="handleDbNodeClick"
          :openDbContextMenu="openDbContextMenu"
          :toggleDbExpand="toggleDbExpand"
          :openNewTableDesignTab="openNewTableDesignTab"
          :handleTableClick="handleTableClick"
          :openTableContextMenu="openTableContextMenu"
          :openTableSchemaTab="openTableSchemaTab"
          :openTableDesignTab="openTableDesignTab"
        />

        <!-- 右侧主工作区：多 Tab 切换 -->
        <div class="db-main">
          <!-- 标签页栏 -->
          <WorkspaceTabBar
            ref="tabsBarRef"
            :openTabs="openTabs"
            :activeRightTabId="activeRightTabId"
            @select="activeRightTabId = $event"
            @close="closeTab"
            @contextmenu="openTabContextMenu"
            @wheel="handleTabsWheel"
            @close-other="closeOtherTabs"
            @close-all="closeAllTabs"
          />

          <!-- 标签页内容体 (智能分发 Tab 内容) -->
          <WorkspaceContent
            v-bind="workspaceContentProps"
            @open-history="showSqlHistoryDrawer = true"
            @toggle-history="showSqlHistoryDrawer = !showSqlHistoryDrawer"
          />
        </div>
      </div>

      <!-- 模态弹窗与浮层组件总装包 -->
      <DatabaseModals
        ref="dbModalsRef"
        v-bind="databaseModalsProps"
        @save-connection="handleSaveConnection"
        @exec-sql-success="handleExecSqlSuccess"
        @save-cell-detail="handleSaveCellDetail"
        @update:show-sql-history-drawer="showSqlHistoryDrawer = $event"
        @update:sql-history-keyword="sqlHistoryKeyword = $event"
      />
    </div>
  </ToolLayout>
</template>
