<!-- 导出 SQL 全局预设配置组件：选择全局转储模式（结构+数据/仅结构/仅数据）与包含建库/删表高级选项 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  modal: {
    type: Object,
    required: true,
  },
  batchSetDumpType: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="dump-section">
    <div class="dump-section-header">
      <label class="dump-section-title">1. 全局预设导出内容 (支持一键批量应用)</label>
    </div>
    <div class="dump-type-grid">
      <div
        class="dump-type-card"
        :class="{ active: modal.dumpType === 'both' }"
        @click="batchSetDumpType('both')"
      >
        <div class="dump-card-header">
          <input type="radio" :checked="modal.dumpType === 'both'" name="dumpType" />
          <IconBase name="sparkle" :size="16" class="dump-card-icon" />
          <span class="dump-card-title">表结构 + 表数据</span>
        </div>
        <div class="dump-card-desc">完整备份：导出建表 DDL 与 INSERT 数据行</div>
      </div>

      <div
        class="dump-type-card"
        :class="{ active: modal.dumpType === 'structure' }"
        @click="batchSetDumpType('structure')"
      >
        <div class="dump-card-header">
          <input type="radio" :checked="modal.dumpType === 'structure'" name="dumpType" />
          <IconBase name="table" :size="16" class="dump-card-icon" />
          <span class="dump-card-title">仅导出表结构</span>
        </div>
        <div class="dump-card-desc">仅导出 CREATE TABLE 建表 DDL，无数据</div>
      </div>

      <div
        class="dump-type-card"
        :class="{ active: modal.dumpType === 'data' }"
        @click="batchSetDumpType('data')"
      >
        <div class="dump-card-header">
          <input type="radio" :checked="modal.dumpType === 'data'" name="dumpType" />
          <IconBase name="file" :size="16" class="dump-card-icon" />
          <span class="dump-card-title">仅导出表数据</span>
        </div>
        <div class="dump-card-desc">仅生成 INSERT INTO 数据语句，不含建表</div>
      </div>
    </div>

    <!-- 高级选项 (如 CREATE DATABASE & DROP TABLE) -->
    <div class="dump-extra-options">
      <label v-if="modal.conn?.type === 'mysql'" class="dump-checkbox-label">
        <input v-model="modal.createDb" type="checkbox" />
        <span>包含 <code>CREATE DATABASE IF NOT EXISTS</code> 建库语句与 <code>USE</code> 切换语句</span>
      </label>
      <label class="dump-checkbox-label">
        <input v-model="modal.dropTable" type="checkbox" />
        <span>导出表结构时包含 <code>DROP TABLE IF EXISTS</code> 语句 (推荐)</span>
      </label>
    </div>
  </div>
</template>
