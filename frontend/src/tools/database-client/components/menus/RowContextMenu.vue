<!-- 数据行右键快捷菜单组件：提供单元格编辑详情、置NULL、置空、复制字段值/名、复制INSERT/UPDATE与删行操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  rowContextMenu: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'open-cell-detail',
  'set-cell-null',
  'set-cell-empty-str',
  'set-cell-bit-val',
  'set-range-null',
  'set-range-empty-str',
  'copy-cell-value',
  'copy-cell-range',
  'paste-cell-range',
  'copy-column-name',
  'copy-single-row-insert',
  'copy-row-update',
  'delete-row',
])

function isBitCol(tab, col) {
  if (!tab?.columnTypesMap || !col) return false
  const t = (tab.columnTypesMap[col] || '').toUpperCase()
  return t === 'BIT' || t.startsWith('BIT')
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="rowContextMenu.visible"
      class="db-context-menu db-row-context-menu"
      :style="{ left: rowContextMenu.x + 'px', top: rowContextMenu.y + 'px' }"
      @click.stop
      @pointerdown.stop
      @contextmenu.stop.prevent
    >
      <div class="menu-header">
        <span class="menu-header-badge">数据行</span>
        <span class="menu-table-name" :title="`第 ${rowContextMenu.rowIdx + 1} 行 (${rowContextMenu.tab?.table || ''})`">
          第 {{ rowContextMenu.rowIdx + 1 }} 行<template v-if="rowContextMenu.col"> · {{ rowContextMenu.col }}</template>
        </span>
      </div>
      <div class="menu-divider"></div>

      <!-- 查看/编辑详情与值操作 -->
      <button
        v-if="rowContextMenu.col"
        class="context-menu-item"
        title="大窗口查看/编辑多行文本或格式化 JSON"
        type="button"
        @click="emit('open-cell-detail')"
      >
        <span class="menu-icon">
          <IconBase name="search" :size="13" />
        </span>
        <span class="menu-text">查看/编辑详情 (JSON/文本)</span>
      </button>

      <!-- BIT 字段专属快捷设值 -->
      <template v-if="rowContextMenu.col && isBitCol(rowContextMenu.tab, rowContextMenu.col)">
        <button
          class="context-menu-item"
          title="将当前单元格设为 1"
          type="button"
          @click="emit('set-cell-bit-val', 1)"
        >
          <span class="menu-icon">
            <IconBase name="check" :size="13" />
          </span>
          <span class="menu-text">设为 1 (TRUE)</span>
        </button>

        <button
          class="context-menu-item"
          title="将当前单元格设为 0"
          type="button"
          @click="emit('set-cell-bit-val', 0)"
        >
          <span class="menu-icon">
            <IconBase name="close" :size="13" />
          </span>
          <span class="menu-text">设为 0 (FALSE)</span>
        </button>
      </template>

      <button
        v-if="rowContextMenu.col"
        class="context-menu-item"
        title="将当前单元格设为 NULL"
        type="button"
        @click="emit('set-cell-null')"
      >
        <span class="menu-icon">
          <IconBase name="close" :size="13" />
        </span>
        <span class="menu-text">设为 NULL</span>
      </button>

      <button
        v-if="rowContextMenu.col"
        class="context-menu-item"
        title="将当前单元格设为空文本字符串"
        type="button"
        @click="emit('set-cell-empty-str')"
      >
        <span class="menu-icon">
          <IconBase name="text" :size="13" />
        </span>
        <span class="menu-text">设为空文本 ("")</span>
      </button>

      <div v-if="rowContextMenu.col" class="menu-divider"></div>

      <!-- 复制选中区域 / 粘贴到区域 / 复制单元格值 / 复制字段名 -->
      <button
        v-if="rowContextMenu.rangeStats?.isMulti"
        class="context-menu-item"
        title="复制当前框选的矩形单元格区域 (Ctrl+C)"
        type="button"
        @click="emit('copy-cell-range')"
      >
        <span class="menu-icon">
          <IconBase name="grid" :size="13" />
        </span>
        <span class="menu-text">复制选中区域 ({{ rowContextMenu.rangeStats.rows }}×{{ rowContextMenu.rangeStats.cols }})</span>
        <span class="menu-shortcut-hint">Ctrl+C</span>
      </button>

      <button
        v-if="rowContextMenu.rangeStats?.isMulti"
        class="context-menu-item"
        title="将当前框选区域的所有单元格批量设为 NULL (Delete)"
        type="button"
        @click="emit('set-range-null')"
      >
        <span class="menu-icon">
          <IconBase name="close" :size="13" />
        </span>
        <span class="menu-text">选中区域批量设为 NULL</span>
        <span class="menu-shortcut-hint">Del</span>
      </button>

      <button
        v-if="rowContextMenu.rangeStats?.isMulti"
        class="context-menu-item"
        title="将当前框选区域的所有单元格批量设为空文本"
        type="button"
        @click="emit('set-range-empty-str')"
      >
        <span class="menu-icon">
          <IconBase name="text" :size="13" />
        </span>
        <span class="menu-text">选中区域批量设为空文本 ("")</span>
      </button>

      <button
        v-if="rowContextMenu.col"
        class="context-menu-item"
        title="将剪贴板内容从当前单元格位置起原地粘贴 (Ctrl+V)"
        type="button"
        @click="emit('paste-cell-range')"
      >
        <span class="menu-icon">
          <IconBase name="file" :size="13" />
        </span>
        <span class="menu-text">粘贴到此处区域</span>
        <span class="menu-shortcut-hint">Ctrl+V</span>
      </button>

      <button
        v-if="rowContextMenu.col"
        class="context-menu-item"
        title="复制当前单元格的具体数据值到剪贴板"
        type="button"
        @click="emit('copy-cell-value')"
      >
        <span class="menu-icon">
          <IconBase name="copy" :size="13" />
        </span>
        <span class="menu-text">复制单元格值</span>
        <span class="menu-shortcut-hint">值</span>
      </button>

      <button
        v-if="rowContextMenu.col"
        class="context-menu-item"
        :title="`复制字段名「${rowContextMenu.col}」到剪贴板`"
        type="button"
        @click="emit('copy-column-name')"
      >
        <span class="menu-icon">
          <IconBase name="text" :size="13" />
        </span>
        <span class="menu-text">复制字段名</span>
        <span class="menu-shortcut-hint">{{ rowContextMenu.col }}</span>
      </button>

      <div v-if="rowContextMenu.col" class="menu-divider"></div>

      <!-- 复制 INSERT 与 UPDATE 语句 -->
      <button
        class="context-menu-item"
        title="复制此行完整的 INSERT 语句 (保留主键与全字段)"
        type="button"
        @click="emit('copy-single-row-insert', true)"
      >
        <span class="menu-icon">
          <IconBase name="code" :size="13" />
        </span>
        <span class="menu-text">复制 INSERT (含主键)</span>
      </button>

      <button
        class="context-menu-item"
        title="复制此行 INSERT 语句 (自动排除主键列，便于自增插入)"
        type="button"
        @click="emit('copy-single-row-insert', false)"
      >
        <span class="menu-icon">
          <IconBase name="lightning" :size="13" />
        </span>
        <span class="menu-text">复制 INSERT (不含主键)</span>
      </button>

      <button
        class="context-menu-item"
        title="基于此行主键条件生成对应的 UPDATE 语句"
        type="button"
        @click="emit('copy-row-update')"
      >
        <span class="menu-icon">
          <IconBase name="save" :size="13" />
        </span>
        <span class="menu-text">复制 UPDATE 语句</span>
      </button>

      <!-- 行级删除操作 -->
      <div class="menu-divider"></div>
      <button
        class="context-menu-item danger"
        title="打开删除二次确认弹窗，安全删除此行记录"
        type="button"
        @click="emit('delete-row')"
      >
        <span class="menu-icon">
          <IconBase name="trash" :size="13" />
        </span>
        <span class="menu-text">删除此行记录</span>
      </button>
    </div>
  </Teleport>
</template>
