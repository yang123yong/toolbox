<!-- 表设计器表属性面板组件：维护数据表名、存储引擎、默认字符集、排序规则及表级注释 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { MYSQL_ENGINES } from '../../../composables/useTableDesigner.js'

defineProps({
  currentTab: {
    type: Object,
    required: true,
  },
  onDesignCharsetChange: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="design-options-form">
    <div class="design-modal-options-section design-options-pane-card">
      <div class="section-badge-title">
        <IconBase name="package" :size="13" />
        <span>表基本信息与属性设置</span>
      </div>
      <div class="save-options-grid">
        <div class="modal-form-item col-span-2">
          <label class="modal-form-lbl">
            数据表名 (Table Name) <span class="required-star">*</span>
          </label>
          <input
            v-model="currentTab.table"
            type="text"
            class="db-input"
            :placeholder="currentTab.isNew ? '请输入表名，如 sys_user (建议英文或下划线)' : '数据表名称'"
          />
        </div>

        <div class="modal-form-item">
          <label class="modal-form-lbl">存储引擎 (Engine)</label>
          <select
            v-model="currentTab.options.engine"
            class="db-input"
          >
            <option v-for="eng in MYSQL_ENGINES" :key="eng" :value="eng">{{ eng }}</option>
          </select>
        </div>

        <div class="modal-form-item">
          <label class="modal-form-lbl">字符集 (Charset)</label>
          <select
            v-model="currentTab.options.charset"
            class="db-input"
            @change="onDesignCharsetChange(currentTab)"
          >
            <option value="utf8mb4">utf8mb4 (推荐，支持完整 Emoji 与所有 Unicode)</option>
            <option value="utf8">utf8 (标准 UTF-8)</option>
            <option value="latin1">latin1</option>
            <option value="gbk">gbk (中文 GBK)</option>
          </select>
        </div>

        <div class="modal-form-item">
          <label class="modal-form-lbl">排序规则 (Collation)</label>
          <select
            v-model="currentTab.options.collation"
            class="db-input"
          >
            <option value="utf8mb4_general_ci">utf8mb4_general_ci (通用大小写不敏感)</option>
            <option value="utf8mb4_unicode_ci">utf8mb4_unicode_ci (国际化标准排序)</option>
            <option value="utf8mb4_bin">utf8mb4_bin (二进制大小写敏感)</option>
            <option value="utf8mb4_0900_ai_ci">utf8mb4_0900_ai_ci (MySQL 8.0 默认推荐)</option>
            <option value="utf8_general_ci">utf8_general_ci</option>
            <option value="latin1_swedish_ci">latin1_swedish_ci</option>
            <option value="gbk_chinese_ci">gbk_chinese_ci</option>
          </select>
        </div>

        <div class="modal-form-item col-span-2">
          <label class="modal-form-lbl">表注释说明 (Comment)</label>
          <input
            v-model="currentTab.options.comment"
            type="text"
            class="db-input"
            placeholder="请输入数据表的业务用途注释说明..."
          />
        </div>
      </div>
    </div>
  </div>
</template>
