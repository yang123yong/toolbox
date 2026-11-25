<!-- 数据表分页与统计底栏组件：展示查询总记录数、执行耗时、每页条数下拉与前后翻页控制 -->
<script setup>
import { computed } from 'vue'

const props = defineProps({
  currentTab: {
    type: Object,
    required: true,
  },
  handlePageSizeChange: {
    type: Function,
    required: true,
  },
  handlePageChange: {
    type: Function,
    required: true,
  },
})

const rangeSummary = computed(() => {
  const r = props.currentTab?.cellRange
  if (!r) return null
  const rows = r.endRow - r.startRow + 1
  const cols = r.endColIdx - r.startColIdx + 1
  if (rows * cols <= 1) return null
  return `${rows} 行 × ${cols} 列 (${rows * cols} 格)`
})
</script>

<template>
  <div class="pane-pagination">
    <div class="page-stats">
      总记录数:
      <b :title="currentTab.totalRowsEstimated ? '大表已自动启用估算行数以保证翻页流畅' : ''">
        {{ currentTab.totalRowsEstimated ? `~${currentTab.totalRows} (估算)` : currentTab.totalRows }}
      </b>
      | 耗时: <b>{{ currentTab.executionMs }} ms</b>
      <span v-if="rangeSummary" class="cell-range-badge" title="按住 Shift+鼠标或 Shift+方向键框选，Ctrl+C 复制，Ctrl+V 粘贴，Del 置空，Ctrl+Z 撤销">
        已选区域: <b>{{ rangeSummary }}</b> (Ctrl+C 复制 / Ctrl+V 粘贴 / Del 置 NULL)
      </span>
      <span v-if="currentTab.undoStack?.length" class="cell-range-badge" title="按 Ctrl+Z 撤销上一步单元格暂存修改">
        可撤销 <b>{{ currentTab.undoStack.length }}</b> 步 (Ctrl+Z)
      </span>
    </div>

    <div class="page-controls">
      <span class="page-label">每页:</span>
      <select
        :value="currentTab.pageSize"
        class="page-select"
        @change="handlePageSizeChange(currentTab, $event.target.value)"
      >
        <option :value="20">20 条</option>
        <option :value="50">50 条</option>
        <option :value="100">100 条</option>
        <option :value="200">200 条</option>
      </select>

      <button
        class="page-nav-btn"
        :disabled="currentTab.page <= 1"
        type="button"
        @click="handlePageChange(currentTab, currentTab.page - 1)"
      >
        ‹ 上一页
      </button>
      <span class="page-indicator">第 {{ currentTab.page }} 页</span>
      <button
        class="page-nav-btn"
        :disabled="currentTab.totalRowsEstimated ? (currentTab.rows?.length || 0) < currentTab.pageSize : (currentTab.page * currentTab.pageSize >= currentTab.totalRows)"
        type="button"
        @click="handlePageChange(currentTab, currentTab.page + 1)"
      >
        下一页 ›
      </button>
    </div>
  </div>
</template>
