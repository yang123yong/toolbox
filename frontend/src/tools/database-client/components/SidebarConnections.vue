<!-- SidebarConnections.vue: 侧边栏连接树容器组件，负责连接顶部操作栏、关键字搜索与连接列表调度 -->
<template>
  <div class="db-sidebar">
    <!-- 侧边栏顶部快捷操作条 (新建连接) -->
    <div class="sidebar-top-bar">
      <button class="sidebar-new-btn primary" title="新建 MySQL 实例连接" @click="openAddConnModal('mysql')">
        <IconBase name="plus" :size="13" class="btn-ico" />
        <span>新建 MySQL</span>
      </button>
      <button class="sidebar-new-btn secondary" title="打开本地 SQLite 文件数据库" @click="openAddConnModal('sqlite')">
        <IconBase name="folder" :size="13" class="btn-ico" />
        <span>打开 SQLite</span>
      </button>
    </div>

    <!-- 快捷过滤输入框 -->
    <div class="sidebar-search">
      <IconBase name="search" :size="14" class="search-icon" />
      <input
        :value="connectionFilter"
        type="text"
        class="tree-search-input"
        placeholder="搜索连接 / 库名 / 表名..."
        @input="$emit('update:connectionFilter', $event.target.value)"
      />
      <button
        v-if="connectionFilter"
        class="search-clear-btn"
        title="清空搜索"
        @click="$emit('update:connectionFilter', '')"
      >
        <IconBase name="close" :size="11" />
      </button>
    </div>

    <!-- 连接与库表树列表 -->
    <div class="sidebar-tree">
      <SidebarConnectionItem
        v-for="conn in filteredConnections"
        :key="conn.id"
        :conn="conn"
        :connection-filter="connectionFilter"
        :active-conn-id="activeConnId"
        :connecting-conn-id="connectingConnId"
        :get-conn-state="getConnState"
        :is-conn-expanded="isConnExpanded"
        :get-filtered-databases="getFilteredDatabases"
        :get-filtered-tables="getFilteredTables"
        :is-db-expanded="isDbExpanded"
        :is-db-active="isDbActive"
        :is-table-active="isTableActive"
        :toggle-conn-expand="toggleConnExpand"
        :open-create-db-modal="openCreateDbModal"
        :open-sql-console-tab="openSqlConsoleTab"
        :disconnect-conn="disconnectConn"
        :open-edit-conn-modal="openEditConnModal"
        :delete-conn="deleteConn"
        :handle-db-node-click="handleDbNodeClick"
        :open-db-context-menu="openDbContextMenu"
        :toggle-db-expand="toggleDbExpand"
        :open-new-table-design-tab="openNewTableDesignTab"
        :handle-table-click="handleTableClick"
        :open-table-context-menu="openTableContextMenu"
        :open-table-schema-tab="openTableSchemaTab"
        :open-table-design-tab="openTableDesignTab"
      />

      <div v-if="!filteredConnections.length" class="empty-tree">
        {{ connectionFilter ? `未找到与 "${connectionFilter}" 匹配的连接、库或表` : '未找到匹配的数据库连接' }}
      </div>
    </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'
import SidebarConnectionItem from './sidebar/SidebarConnectionItem.vue'

defineProps({
  connectionFilter: { type: String, default: '' },
  filteredConnections: { type: Array, default: () => [] },
  activeConnId: { type: String, default: '' },
  connectingConnId: { type: String, default: '' },
  getConnState: { type: Function, required: true },
  isDbExpanded: { type: Function, required: true },
  isConnExpanded: { type: Function, default: () => false },
  getFilteredDatabases: { type: Function, default: () => [] },
  getFilteredTables: { type: Function, default: () => [] },
  isDbActive: { type: Function, required: true },
  isTableActive: { type: Function, required: true },

  openAddConnModal: { type: Function, default: () => {} },
  toggleConnExpand: { type: Function, default: () => {} },
  openCreateDbModal: { type: Function, default: () => {} },
  openSqlConsoleTab: { type: Function, default: () => {} },
  disconnectConn: { type: Function, default: () => {} },
  openEditConnModal: { type: Function, default: () => {} },
  deleteConn: { type: Function, default: () => {} },
  handleDbNodeClick: { type: Function, default: () => {} },
  openDbContextMenu: { type: Function, default: () => {} },
  toggleDbExpand: { type: Function, default: () => {} },
  openNewTableDesignTab: { type: Function, default: () => {} },
  handleTableClick: { type: Function, default: () => {} },
  openTableContextMenu: { type: Function, default: () => {} },
  openTableSchemaTab: { type: Function, default: () => {} },
  openTableDesignTab: { type: Function, default: () => {} },
})

defineEmits(['update:connectionFilter'])
</script>
