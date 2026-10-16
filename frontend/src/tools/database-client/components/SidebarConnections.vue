<!-- 侧边栏连接树组件：负责展示与过滤数据库连接、库表对象展开树及节点快捷操作 -->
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

          <div class="sidebar-search">
            <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              :value="connectionFilter" @input="$emit('update:connectionFilter', $event.target.value)"
              type="text"
              class="tree-search-input"
              placeholder="搜索连接 / 库名 / 表名..."
            />
          </div>

          <div class="sidebar-tree">
            <div
              v-for="conn in filteredConnections"
              :key="conn.id"
              class="conn-node-wrap"
              :class="{
                'is-expanded': getConnState(conn.id).expanded,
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
                <span class="expand-arrow" :class="{ open: getConnState(conn.id).expanded }">
                  ▶
                </span>

                <span class="conn-icon" :class="conn.type">
                  <IconBase v-if="conn.type === 'sqlite'" name="folder" :size="14" />
                  <IconBase v-else name="database" :size="14" />
                </span>

                <span class="conn-name" :title="conn.name">{{ conn.name }}</span>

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
                v-if="getConnState(conn.id).expanded && getConnState(conn.id).isConnected"
                class="conn-children"
              >
                <div
                  v-for="dbName in getConnState(conn.id).databases"
                  :key="dbName"
                  class="database-node-wrap"
                  :class="{
                    'is-expanded': isDbExpanded(conn.id, dbName),
                    'is-active': isDbActive(conn.id, dbName),
                  }"
                >
                  <!-- 数据库节点 -->
                  <div
                    class="db-node"
                    :class="{
                      active: isDbActive(conn.id, dbName),
                      expanded: isDbExpanded(conn.id, dbName),
                    }"
                    @click="handleDbNodeClick(conn, dbName)"
                    @contextmenu.stop.prevent="openDbContextMenu($event, conn, dbName)"
                  >
                    <span
                      class="expand-arrow"
                      :class="{ open: isDbExpanded(conn.id, dbName) }"
                      @click.stop="toggleDbExpand(conn.id, dbName)"
                    >
                      ▶
                    </span>
                    <span class="db-icon">
                      <svg class="db-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                        <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                        <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
                      </svg>
                    </span>
                    <span class="db-title">{{ dbName }}</span>
                    <button
                      class="tiny-icon-btn"
                      title="在此库新建查询"
                      @click.stop="openSqlConsoleTab(conn, dbName)"
                    >
                      <IconBase name="lightning" :size="11" />
                    </button>
                    <button
                      v-if="conn.type === 'mysql'"
                      class="tiny-icon-btn"
                      title="在此库新建数据表"
                      @click.stop="openNewTableDesignTab(conn, dbName)"
                    >
                      <IconBase name="plus" :size="11" />
                    </button>
                  </div>

                  <!-- 数据表列表 (展开时展示) -->
                  <div
                    v-if="isDbExpanded(conn.id, dbName) && getConnState(conn.id).tablesMap[dbName]"
                    class="tables-list"
                  >
                    <div
                      v-for="table in getConnState(conn.id).tablesMap[dbName]"
                      :key="table.name"
                      class="table-item"
                      :class="{ active: isTableActive(conn.id, dbName, table.name) }"
                      @click="handleTableClick(conn, dbName, table.name)"
                      @contextmenu.stop.prevent="openTableContextMenu($event, conn, dbName, table.name)"
                    >
                      <span class="tbl-icon" :class="{ 'is-view': table.type === 'view' }">
                        <svg v-if="table.type === 'view'" class="view-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                          <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
                          <circle cx="12" cy="12" r="3"></circle>
                        </svg>
                        <svg v-else class="table-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                          <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                          <line x1="3" y1="9" x2="21" y2="9"></line>
                          <line x1="9" y1="9" x2="9" y2="20"></line>
                        </svg>
                      </span>
                      <span class="tbl-name" :title="table.name">{{ table.name }}</span>
                      <span v-if="isTableActive(conn.id, dbName, table.name)" class="active-table-badge" title="当前激活查看的表">当前</span>
                      <span v-else-if="table.rows > 0" class="tbl-badge">{{ table.rows }}行</span>

                      <div class="table-actions" @click.stop>
                        <button
                          class="tiny-btn"
                          title="查看表结构与 DDL"
                          @click="openTableSchemaTab(conn, dbName, table.name)"
                        >
                          结构
                        </button>
                        <button
                          v-if="conn.type === 'mysql'"
                          class="tiny-btn"
                          title="可视化设计表字段、类型与索引"
                          @click="openTableDesignTab(conn, dbName, table.name)"
                        >
                          设计
                        </button>
                        <button
                          class="tiny-btn"
                          title="管理表: 重命名 / 复制 / 清空 / 删除 (也可直接鼠标右键)"
                          @click.stop="openTableContextMenu($event, conn, dbName, table.name)"
                        >
                          <IconBase name="settings" :size="11" />
                        </button>
                      </div>
                    </div>

                    <div
                      v-if="!getConnState(conn.id).tablesMap[dbName].length"
                      class="empty-hint"
                    >
                      (暂无数据表)
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div v-if="!filteredConnections.length" class="empty-tree">
              未找到匹配的数据库连接
            </div>
          </div>
        </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  connectionFilter: { type: String, default: '' },
  filteredConnections: { type: Array, default: () => [] },
  activeConnId: { type: String, default: '' },
  connectingConnId: { type: String, default: '' },
  getConnState: { type: Function, required: true },
  isDbExpanded: { type: Function, required: true },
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
