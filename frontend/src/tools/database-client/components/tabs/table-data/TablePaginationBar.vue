<!-- 数据表分页与统计底栏组件：展示查询总记录数、执行耗时、每页条数下拉与前后翻页控制 -->
<script setup>
defineProps({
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
</script>

<template>
  <div class="pane-pagination">
    <div class="page-stats">
      总记录数: <b>{{ currentTab.totalRows }}</b> | 耗时: <b>{{ currentTab.executionMs }} ms</b>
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
        :disabled="currentTab.page * currentTab.pageSize >= currentTab.totalRows"
        type="button"
        @click="handlePageChange(currentTab, currentTab.page + 1)"
      >
        下一页 ›
      </button>
    </div>
  </div>
</template>
