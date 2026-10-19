<!-- 导出 SQL 表勾选清单组件：支持按表模糊检索、全选/反选、每表独立配置转储类型与快捷批量操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  modal: {
    type: Object,
    required: true,
  },
  filteredExportTables: {
    type: Array,
    required: true,
  },
  selectAllExportTables: {
    type: Function,
    required: true,
  },
  deselectAllExportTables: {
    type: Function,
    required: true,
  },
  invertExportTableSelection: {
    type: Function,
    required: true,
  },
  batchSetDumpType: {
    type: Function,
    required: true,
  },
  toggleExportTable: {
    type: Function,
    required: true,
  },
  getTableDumpType: {
    type: Function,
    required: true,
  },
  setTableDumpType: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="dump-section">
    <div class="dump-table-header">
      <label class="dump-section-title">
        2. 选择数据表并独立配置每表导出类型
        <span class="dump-count-badge">已选 {{ modal.selectedTables.length }} / {{ modal.availableTables.length }}</span>
      </label>
      <div class="dump-table-actions">
        <button type="button" class="dump-link-btn" @click="selectAllExportTables">全选</button>
        <span class="dump-sep">|</span>
        <button type="button" class="dump-link-btn" @click="deselectAllExportTables">清空</button>
        <span class="dump-sep">|</span>
        <button type="button" class="dump-link-btn" @click="invertExportTableSelection">反选</button>
      </div>
    </div>

    <!-- 搜索过滤条与快捷批量设置条 -->
    <div class="dump-filter-and-batch">
      <div class="dump-search-bar">
        <IconBase name="search" :size="13" class="dump-search-icon" />
        <input
          v-model="modal.tableSearch"
          type="text"
          class="dump-search-input"
          placeholder="过滤表名或表备注..."
        />
        <button
          v-if="modal.tableSearch"
          class="dump-search-clear"
          type="button"
          @click="modal.tableSearch = ''"
        >
          <IconBase name="close" :size="11" />
        </button>
      </div>
      <div class="dump-batch-tags">
        <span class="dump-batch-hint">快捷批量设为:</span>
        <button
          type="button"
          class="dump-batch-pill"
          :class="{ active: modal.dumpType === 'both' }"
          @click="batchSetDumpType('both')"
        >
          <IconBase name="sparkle" :size="11" />
          <span>结构+数据</span>
        </button>
        <button
          type="button"
          class="dump-batch-pill"
          :class="{ active: modal.dumpType === 'structure' }"
          @click="batchSetDumpType('structure')"
        >
          <IconBase name="table" :size="11" />
          <span>仅结构</span>
        </button>
        <button
          type="button"
          class="dump-batch-pill"
          :class="{ active: modal.dumpType === 'data' }"
          @click="batchSetDumpType('data')"
        >
          <IconBase name="file" :size="11" />
          <span>仅数据</span>
        </button>
      </div>
    </div>

    <!-- 表格列表容器 -->
    <div class="dump-table-list-wrap">
      <div v-if="modal.loadingTables" class="dump-table-loading">
        <div class="tb-loading-spinner mini"></div>
        <span>正在读取数据表列表...</span>
      </div>
      <div v-else-if="!modal.availableTables.length" class="dump-table-empty">
        <span>当前数据库下暂无可导出的数据表</span>
      </div>
      <div v-else-if="!filteredExportTables.length" class="dump-table-empty">
        <span>未匹配到符合「{{ modal.tableSearch }}」的数据表</span>
      </div>
      <div v-else class="dump-table-list">
        <div
          v-for="tbl in filteredExportTables"
          :key="tbl.name"
          class="dump-table-item"
          :class="{ selected: modal.selectedTables.includes(tbl.name) }"
          @click="toggleExportTable(tbl.name)"
        >
          <input
            type="checkbox"
            :checked="modal.selectedTables.includes(tbl.name)"
            @click.stop="toggleExportTable(tbl.name)"
          />
          <span class="dump-table-icon">
            <IconBase name="table" :size="14" />
          </span>
          <div class="dump-table-info-col">
            <div class="dump-table-main-row">
              <span class="dump-table-name" :title="tbl.name">{{ tbl.name }}</span>
              <span v-if="tbl.type === 'view'" class="dump-table-badge view">VIEW</span>
              <span v-if="tbl.rows !== undefined" class="dump-table-rows">{{ Number(tbl.rows).toLocaleString() }} 行</span>
            </div>
            <div v-if="tbl.comment" class="dump-table-comment" :title="tbl.comment">{{ tbl.comment }}</div>
          </div>

          <!-- 针对该单表独立的导出模式分段切换器 -->
          <div class="dump-item-seg-wrap" @click.stop>
            <button
              type="button"
              class="dump-seg-btn"
              :class="{ active: getTableDumpType(tbl.name) === 'both' }"
              title="导出表结构和数据"
              @click="setTableDumpType(tbl.name, 'both')"
            >
              结构+数据
            </button>
            <button
              type="button"
              class="dump-seg-btn"
              :class="{ active: getTableDumpType(tbl.name) === 'structure' }"
              title="仅导出表结构 (DDL)"
              @click="setTableDumpType(tbl.name, 'structure')"
            >
              仅结构
            </button>
            <button
              type="button"
              class="dump-seg-btn"
              :class="{ active: getTableDumpType(tbl.name) === 'data' }"
              title="仅导出表数据 (INSERT)"
              @click="setTableDumpType(tbl.name, 'data')"
            >
              仅数据
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
