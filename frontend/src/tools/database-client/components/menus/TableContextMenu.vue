<!-- 数据表右键快捷菜单组件：提供复制表名、设计表、重命名、复制表、导出SQL、Truncate及Drop操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  contextMenu: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'copy-table-name',
  'refresh-database',
  'collapse-database',
  'open-design-tab',
  'open-rename-modal',
  'open-copy-modal',
  'open-export-sql-modal',
  'open-truncate-modal',
  'open-drop-modal',
])
</script>

<template>
  <Teleport to="body">
    <div
      v-if="contextMenu.visible"
      class="db-context-menu"
      :style="{ left: contextMenu.x + 'px', top: contextMenu.y + 'px' }"
      @click.stop
      @pointerdown.stop
      @contextmenu.stop.prevent
    >
      <div class="menu-header">
        <span class="menu-table-icon">
          <IconBase name="table" :size="14" />
        </span>
        <span class="menu-table-name" :title="contextMenu.table">{{ contextMenu.table }}</span>
      </div>
      <div class="menu-divider"></div>

      <button class="context-menu-item" title="复制表名到剪贴板" type="button" @click="emit('copy-table-name')">
        <span class="menu-icon">
          <IconBase name="copy" :size="13" />
        </span>
        <span class="menu-text">复制表名</span>
      </button>

      <button class="context-menu-item" title="刷新数据库下的表列表" type="button" @click="emit('refresh-database')">
        <span class="menu-icon">
          <IconBase name="refresh" :size="13" />
        </span>
        <span class="menu-text">刷新</span>
      </button>

      <button class="context-menu-item" title="收起当前所属数据库下的表列表" type="button" @click="emit('collapse-database')">
        <span class="menu-icon">
          <IconBase name="chevron-up" :size="13" />
        </span>
        <span class="menu-text">折叠当前数据库</span>
      </button>

      <button
        v-if="contextMenu.conn?.type === 'mysql'"
        class="context-menu-item"
        title="可视化设计表字段、类型与索引"
        type="button"
        @click="emit('open-design-tab')"
      >
        <span class="menu-icon">
          <IconBase name="edit" :size="13" />
        </span>
        <span class="menu-text">设计表结构</span>
      </button>

      <button class="context-menu-item" type="button" @click="emit('open-rename-modal')">
        <span class="menu-icon">
          <IconBase name="edit" :size="13" />
        </span>
        <span class="menu-text">重命名表</span>
      </button>

      <button class="context-menu-item" type="button" @click="emit('open-copy-modal')">
        <span class="menu-icon">
          <IconBase name="copy" :size="13" />
        </span>
        <span class="menu-text">复制表</span>
      </button>

      <button class="context-menu-item" title="导出表结构与数据为 .sql 脚本文件" type="button" @click="emit('open-export-sql-modal')">
        <span class="menu-icon">
          <IconBase name="download" :size="13" />
        </span>
        <span class="menu-text">导出为 .sql 文件...</span>
      </button>

      <div class="menu-divider"></div>

      <button class="context-menu-item warning" type="button" @click="emit('open-truncate-modal')">
        <span class="menu-icon">
          <IconBase name="trash" :size="13" />
        </span>
        <span class="menu-text">清空表 (Truncate)</span>
      </button>

      <button class="context-menu-item danger" type="button" @click="emit('open-drop-modal')">
        <span class="menu-icon">
          <IconBase name="trash" :size="13" />
        </span>
        <span class="menu-text">删除表 (Drop)</span>
      </button>
    </div>
  </Teleport>
</template>
