<!-- SidebarConnectionItem.vue: 侧边栏单个连接根节点组件，负责渲染连接状态、快捷动作、错误信息与子库列表 -->
<template>
  <div
    class="conn-node-wrap"
    :class="{
      'is-expanded': isConnExpanded ? isConnExpanded(conn.id) : getConnState(conn.id).expanded,
      'is-active': activeConnId === conn.id,
    }"
  >
    <!-- 连接根节点 -->
    <div
      class="conn-node"
      :class="{
        active: activeConnId === conn.id,
        connected: getConnState(conn.id).isConnected,
        connecting: connectingConnId === conn.id,
      }"
      @click="toggleConnExpand(conn)"
    >
      <span class="expand-arrow" :class="{ open: isConnExpanded ? isConnExpanded(conn.id) : getConnState(conn.id).expanded }">
        <IconBase name="chevron" :size="10" />
      </span>

      <span class="conn-icon" :class="conn.type">
        <IconBase v-if="conn.type === 'sqlite'" name="folder" :size="14" />
        <IconBase v-else name="database" :size="14" />
      </span>

      <span
        v-if="connectionFilter"
        class="conn-name"
        :title="conn.name"
        v-html="highlightMatch(conn.name, connectionFilter)"
      ></span>
      <span v-else class="conn-name" :title="conn.name">{{ conn.name }}</span>

      <span
        class="status-dot"
        :class="{
          online: getConnState(conn.id).isConnected,
          busy: connectingConnId === conn.id,
        }"
        :title="getConnState(conn.id).isConnected ? '已连接' : '未连接'"
      ></span>

      <!-- 连接右侧操作组 -->
      <div class="conn-hover-actions" @click.stop>
        <button
          v-if="getConnState(conn.id).isConnected && conn.type === 'mysql'"
          class="tiny-icon-btn"
          title="新建数据库 (CREATE DATABASE)"
          @click.stop="openCreateDbModal(conn)"
        >
          <IconBase name="plus" :size="11" />
        </button>
        <button
          v-if="getConnState(conn.id).isConnected"
          class="tiny-icon-btn"
          title="新建 SQL 查询"
          @click="openSqlConsoleTab(conn)"
        >
          <IconBase name="lightning" :size="11" />
        </button>
        <button
          v-if="getConnState(conn.id).isConnected"
          class="tiny-icon-btn"
          title="断开连接"
          @click="disconnectConn(conn.id)"
        >
          <IconBase name="plug" :size="11" />
        </button>
        <button
          class="tiny-icon-btn"
          title="编辑连接"
          @click="openEditConnModal(conn)"
        >
          <IconBase name="edit" :size="11" />
        </button>
        <button
          class="tiny-icon-btn danger"
          title="删除连接"
          @click="deleteConn(conn)"
        >
          <IconBase name="trash" :size="11" />
        </button>
      </div>
    </div>

    <!-- 连接失败提示栏 -->
    <div
      v-if="getConnState(conn.id).error && !getConnState(conn.id).isConnected"
      class="conn-error-badge"
    >
      <div class="conn-error-text" :title="getConnState(conn.id).error">
        <IconBase name="alert" :size="12" />
        <span>{{ getConnState(conn.id).error }}</span>
      </div>
      <button class="conn-fix-btn" @click.stop="openEditConnModal(conn)">
        修改配置
      </button>
    </div>

    <!-- 连接子节点（展开数据库与表） -->
    <div
      v-if="(isConnExpanded ? isConnExpanded(conn.id) : getConnState(conn.id).expanded) && getConnState(conn.id).isConnected"
      class="conn-children"
    >
      <SidebarDatabaseItem
        v-for="dbName in (getFilteredDatabases ? getFilteredDatabases(conn.id) : getConnState(conn.id).databases)"
        :key="dbName"
        :conn="conn"
        :db-name="dbName"
        :connection-filter="connectionFilter"
        :conn-state="getConnState(conn.id)"
        :filtered-tables="getFilteredTables ? getFilteredTables(conn.id, dbName) : null"
        :is-db-expanded="isDbExpanded"
        :is-db-active="isDbActive"
        :is-table-active="isTableActive"
        :handle-db-node-click="handleDbNodeClick"
        :open-db-context-menu="openDbContextMenu"
        :toggle-db-expand="toggleDbExpand"
        :open-sql-console-tab="openSqlConsoleTab"
        :open-new-table-design-tab="openNewTableDesignTab"
        :handle-table-click="handleTableClick"
        :open-table-context-menu="openTableContextMenu"
        :open-table-schema-tab="openTableSchemaTab"
        :open-table-design-tab="openTableDesignTab"
      />
    </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'
import SidebarDatabaseItem from './SidebarDatabaseItem.vue'
import { highlightMatch } from '@/utils/fuzzyMatch.js'

defineProps({
  conn: { type: Object, required: true },
  connectionFilter: { type: String, default: '' },
  activeConnId: { type: String, default: '' },
  connectingConnId: { type: String, default: '' },
  getConnState: { type: Function, required: true },
  isConnExpanded: { type: Function, default: () => false },
  getFilteredDatabases: { type: Function, default: () => [] },
  getFilteredTables: { type: Function, default: () => [] },
  isDbExpanded: { type: Function, required: true },
  isDbActive: { type: Function, required: true },
  isTableActive: { type: Function, required: true },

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
</script>
