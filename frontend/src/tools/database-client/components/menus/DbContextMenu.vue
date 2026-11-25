<!-- 数据库节点右键快捷菜单组件：提供复制库名、刷新库、新建查询、运行SQL脚本、转储导出、新建数据表与删除库操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  dbContextMenu: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'copy-database-name',
  'refresh-database',
  'toggle-database-expand',
  'collapse-all-databases',
  'open-sql-console',
  'open-exec-sql-script',
  'open-export-database-sql',
  'open-new-table-design',
  'open-drop-db-modal',
])
</script>

<template>
  <Teleport to="body">
    <div
      v-if="dbContextMenu.visible"
      class="db-context-menu db-node-context-menu"
      :style="{ left: dbContextMenu.x + 'px', top: dbContextMenu.y + 'px' }"
      @click.stop
      @pointerdown.stop
      @contextmenu.stop.prevent
    >
      <div class="menu-header">
        <span class="menu-table-icon">
          <IconBase name="database" :size="14" />
        </span>
        <span class="menu-table-name" :title="dbContextMenu.database">{{ dbContextMenu.database }}</span>
      </div>
      <div class="menu-divider"></div>

      <button class="context-menu-item" title="复制库名到剪贴板" type="button" @click="emit('copy-database-name')">
        <span class="menu-icon">
          <IconBase name="copy" :size="13" />
        </span>
        <span class="menu-text">复制库名</span>
      </button>

      <button class="context-menu-item" title="刷新数据库下的表列表" type="button" @click="emit('refresh-database')">
        <span class="menu-icon">
          <IconBase name="refresh" :size="13" />
        </span>
        <span class="menu-text">刷新数据库</span>
      </button>

      <button
        class="context-menu-item"
        :title="dbContextMenu.isExpanded ? '收起此数据库下的表列表' : '展开此数据库下的表列表'"
        type="button"
        @click="emit('toggle-database-expand')"
      >
        <span class="menu-icon">
          <IconBase :name="dbContextMenu.isExpanded ? 'chevron-up' : 'chevron-down'" :size="13" />
        </span>
        <span class="menu-text">{{ dbContextMenu.isExpanded ? '折叠此数据库' : '展开此数据库' }}</span>
      </button>

      <button class="context-menu-item" title="收起当前连接下全部已展开的数据库" type="button" @click="emit('collapse-all-databases')">
        <span class="menu-icon">
          <IconBase name="chevron-up" :size="13" />
        </span>
        <span class="menu-text">收起全部数据库</span>
      </button>

      <button class="context-menu-item" title="在此库下新建 SQL 查询" type="button" @click="emit('open-sql-console')">
        <span class="menu-icon">
          <IconBase name="lightning" :size="13" />
        </span>
        <span class="menu-text">新建 SQL 查询</span>
      </button>

      <button class="context-menu-item" title="运行本地 .sql 脚本文件" type="button" @click="emit('open-exec-sql-script')">
        <span class="menu-icon">
          <IconBase name="file" :size="13" />
        </span>
        <span class="menu-text">运行 SQL 脚本...</span>
      </button>

      <button class="context-menu-item" title="导出数据库 SQL 脚本（可自定义选表、结构或数据按需导出）" type="button" @click="emit('open-export-database-sql')">
        <span class="menu-icon">
          <IconBase name="download" :size="13" />
        </span>
        <span class="menu-text">导出数据库 (SQL 转储)...</span>
      </button>

      <button
        v-if="dbContextMenu.conn?.type === 'mysql'"
        class="context-menu-item"
        title="在此库下设计新建数据表"
        type="button"
        @click="emit('open-new-table-design')"
      >
        <span class="menu-icon">
          <IconBase name="plus" :size="13" />
        </span>
        <span class="menu-text">新建数据表</span>
      </button>

      <div class="menu-divider"></div>

      <button class="context-menu-item danger" title="彻底删除此数据库 (不可恢复)" type="button" @click="emit('open-drop-db-modal')">
        <span class="menu-icon">
          <IconBase name="trash" :size="13" />
        </span>
        <span class="menu-text">删除数据库 (Drop)</span>
      </button>
    </div>
  </Teleport>
</template>
