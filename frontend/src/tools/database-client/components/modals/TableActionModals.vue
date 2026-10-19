<!-- 数据表与数据库操作确认弹窗总装组件：汇聚表变更、库管理及二次安全拦截对话框 -->
<script setup>
import TableSchemaModals from './actions/TableSchemaModals.vue'
import DatabaseModals from './actions/DatabaseModals.vue'
import ConfirmDialogs from './actions/ConfirmDialogs.vue'

defineProps({
  renameModal: { type: Object, required: true },
  copyModal: { type: Object, required: true },
  truncateModal: { type: Object, required: true },
  dropModal: { type: Object, required: true },
  deleteRowModal: { type: Object, required: true },
  deleteConnModal: { type: Object, required: true },
  discardChangesModal: { type: Object, required: true },
  createDbModal: { type: Object, required: true },
  dropDbModal: { type: Object, required: true },
  onCharsetChange: { type: Function, default: () => {} },
  submitRenameTable: { type: Function, default: () => {} },
  submitCopyTable: { type: Function, default: () => {} },
  submitTruncateTable: { type: Function, default: () => {} },
  submitDropTable: { type: Function, default: () => {} },
  confirmDeleteRows: { type: Function, default: () => {} },
  confirmDeleteConn: { type: Function, default: () => {} },
  confirmDiscardChanges: { type: Function, default: () => {} },
  submitCreateDb: { type: Function, default: () => {} },
  submitDropDatabase: { type: Function, default: () => {} },
})
</script>

<template>
  <div class="table-action-modals-container">
    <!-- 1. 表结构变更弹窗 (重命名、复制、清空、删除表) -->
    <TableSchemaModals
      :rename-modal="renameModal"
      :copy-modal="copyModal"
      :truncate-modal="truncateModal"
      :drop-modal="dropModal"
      @submit-rename="submitRenameTable"
      @submit-copy="submitCopyTable"
      @submit-truncate="submitTruncateTable"
      @submit-drop="submitDropTable"
    />

    <!-- 2. 数据库级管理弹窗 (新建库、删除库) -->
    <DatabaseModals
      :create-db-modal="createDbModal"
      :drop-db-modal="dropDbModal"
      :on-charset-change="onCharsetChange"
      @submit-create-db="submitCreateDb"
      @submit-drop-database="submitDropDatabase"
    />

    <!-- 3. 操作确认二次拦截弹窗 (删除行、移除连接、放弃修改) -->
    <ConfirmDialogs
      :delete-row-modal="deleteRowModal"
      :delete-conn-modal="deleteConnModal"
      :discard-changes-modal="discardChangesModal"
      @confirm-delete-rows="confirmDeleteRows"
      @confirm-delete-conn="confirmDeleteConn"
      @confirm-discard-changes="confirmDiscardChanges"
    />
  </div>
</template>
