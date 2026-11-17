<!-- SidebarDatabaseItem.vue: 侧边栏单个数据库节点及其数据表列表子树组件，负责数据库展开与表级快捷操作 -->
<template>
  <div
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
        <IconBase name="chevron" :size="10" />
      </span>
      <span class="db-icon">
        <IconBase name="database" :size="14" class="db-svg-icon" />
      </span>
      <span
        v-if="connectionFilter"
        class="db-title"
        :title="dbName"
        v-html="highlightMatch(dbName, connectionFilter)"
      ></span>
      <span v-else class="db-title" :title="dbName">{{ dbName }}</span>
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
      v-if="isDbExpanded(conn.id, dbName)"
      class="tables-list"
    >
      <div
        v-for="table in displayTables"
        :key="table.name"
        class="table-item"
        :class="{ active: isTableActive(conn.id, dbName, table.name) }"
        @click="handleTableClick(conn, dbName, table.name)"
        @contextmenu.stop.prevent="openTableContextMenu($event, conn, dbName, table.name)"
      >
        <span class="tbl-icon" :class="{ 'is-view': table.type === 'view' }">
          <IconBase v-if="table.type === 'view'" name="eye" :size="13" class="view-svg-icon" />
          <IconBase v-else name="table" :size="13" class="table-svg-icon" />
        </span>
        <span
          v-if="connectionFilter"
          class="tbl-name"
          :title="table.comment ? `${table.name} (${table.comment})` : table.name"
          v-html="highlightMatch(table.name, connectionFilter)"
        ></span>
        <span v-else class="tbl-name" :title="table.comment ? `${table.name} (${table.comment})` : table.name">
          {{ table.name }}
        </span>
        <span
          v-if="table.comment"
          class="tbl-comment"
          :title="table.comment"
          v-html="connectionFilter ? highlightMatch(table.comment, connectionFilter) : escapeHtml(table.comment)"
        ></span>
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
        v-if="!displayTables.length"
        class="empty-hint"
      >
        {{ connectionFilter ? '(无匹配的数据表)' : '(暂无数据表)' }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { highlightMatch, escapeHtml } from '@/utils/fuzzyMatch.js'

const props = defineProps({
  conn: { type: Object, required: true },
  dbName: { type: String, required: true },
  connectionFilter: { type: String, default: '' },
  filteredTables: { type: Array, default: null },
  connState: { type: Object, default: () => ({}) },
  isDbExpanded: { type: Function, required: true },
  isDbActive: { type: Function, required: true },
  isTableActive: { type: Function, required: true },

  handleDbNodeClick: { type: Function, default: () => {} },
  openDbContextMenu: { type: Function, default: () => {} },
  toggleDbExpand: { type: Function, default: () => {} },
  openSqlConsoleTab: { type: Function, default: () => {} },
  openNewTableDesignTab: { type: Function, default: () => {} },
  handleTableClick: { type: Function, default: () => {} },
  openTableContextMenu: { type: Function, default: () => {} },
  openTableSchemaTab: { type: Function, default: () => {} },
  openTableDesignTab: { type: Function, default: () => {} },
})

const displayTables = computed(() => {
  if (props.filteredTables) return props.filteredTables
  return props.connState?.tablesMap?.[props.dbName] || []
})
</script>
