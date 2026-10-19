<!-- 表结构保存预览模态弹窗组件：提供表属性最终配置校验、待执行 DDL 语句差量预览、复制 SQL 与确认执行保存 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { MYSQL_ENGINES } from '../../../composables/useTableDesigner.js'

defineProps({
  currentTab: {
    type: Object,
    required: true,
  },
  refreshDesignModalSql: {
    type: Function,
    required: true,
  },
  onDesignCharsetChange: {
    type: Function,
    required: true,
  },
  confirmExecuteDesignSql: {
    type: Function,
    required: true,
  },
  copy: {
    type: Function,
    required: true,
  },
  showToast: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div
    v-if="currentTab.previewModal?.visible"
    class="db-modal-mask"
    @click.self="currentTab.previewModal.visible = false"
  >
    <div class="db-modal-card preview-sql-modal-card design-save-modal-card">
      <div class="modal-header">
        <h4>{{ currentTab.isNew ? '新建表 - 保存结构与属性' : '保存表结构与属性变更' }}</h4>
        <button class="modal-close" type="button" @click="currentTab.previewModal.visible = false">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="modal-body design-save-modal-body">
        <!-- 表基本信息与属性配置 -->
        <div class="design-modal-options-section">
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
                @input="refreshDesignModalSql(currentTab)"
              />
            </div>

            <div class="modal-form-item">
              <label class="modal-form-lbl">存储引擎 (Engine)</label>
              <select
                v-model="currentTab.options.engine"
                class="db-input"
                @change="refreshDesignModalSql(currentTab)"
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
                @change="refreshDesignModalSql(currentTab)"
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

            <div class="modal-form-item">
              <label class="modal-form-lbl">表注释说明 (Comment)</label>
              <input
                v-model="currentTab.options.comment"
                type="text"
                class="db-input"
                placeholder="请输入数据表的业务用途注释说明..."
                @input="refreshDesignModalSql(currentTab)"
              />
            </div>
          </div>
        </div>

        <!-- DDL 变更预览区域 -->
        <div class="design-modal-sql-section">
          <div class="sql-preview-tip">
            即将向数据库「<b>{{ currentTab.database }}</b>」执行以下 <b>{{ currentTab.previewModal.sqlList.length }}</b> 条 DDL 变更语句：
          </div>
          <div class="sql-preview-code-box">
            <pre><code>{{ currentTab.previewModal.sqlText || '-- 暂无待执行变更 --' }}</code></pre>
          </div>
        </div>
      </div>
      <div class="modal-footer">
        <button
          class="tb-btn"
          type="button"
          :disabled="!currentTab.previewModal.sqlText"
          @click="copy(currentTab.previewModal.sqlText); showToast('已复制待执行 DDL', 'success')"
        >
          <IconBase name="copy" :size="13" />
          <span>复制 SQL</span>
        </button>
        <button class="tb-btn" type="button" @click="currentTab.previewModal.visible = false">取消</button>
        <button
          class="tb-btn primary"
          type="button"
          :disabled="currentTab.saving"
          @click="confirmExecuteDesignSql(currentTab)"
        >
          <IconBase v-if="!currentTab.saving" name="lightning" :size="13" />
          <span>{{ currentTab.saving ? '执行中...' : '确认保存 / 执行' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>
