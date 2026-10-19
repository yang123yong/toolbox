<!-- 数据表格操作辅助弹窗：单元格双击行内就地修改弹窗与新记录插入表单模态框 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  currentTab: {
    type: Object,
    required: true,
  },
  saveCellEdit: {
    type: Function,
    required: true,
  },
  submitInsertRow: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="table-modals-wrap">
    <!-- 1. 单元格双击修改弹窗 -->
    <div
      v-if="currentTab?.editCellModal?.visible"
      class="db-modal-mask"
      @click.self="currentTab.editCellModal.visible = false"
    >
      <div class="db-modal-card small">
        <div class="modal-header">
          <h4>修改字段: {{ currentTab.editCellModal.col }}</h4>
          <button class="modal-close" type="button" @click="currentTab.editCellModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <textarea
            v-model="currentTab.editCellModal.val"
            class="db-textarea"
            rows="4"
            placeholder="请输入新的单元格值..."
          ></textarea>
        </div>
        <div class="modal-footer">
          <button class="tb-btn small" type="button" @click="currentTab.editCellModal.visible = false">取消</button>
          <button class="tb-btn small primary" type="button" @click="saveCellEdit(currentTab)">保存更改</button>
        </div>
      </div>
    </div>

    <!-- 2. 新增数据行弹窗 -->
    <div
      v-if="currentTab?.insertModal?.visible"
      class="db-modal-mask"
      @click.self="currentTab.insertModal.visible = false"
    >
      <div class="db-modal-card">
        <div class="modal-header">
          <h4>在表「{{ currentTab.table }}」中插入新记录</h4>
          <button class="modal-close" type="button" @click="currentTab.insertModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body scrollable">
          <div
            v-for="col in currentTab.columns"
            :key="col"
            class="form-row"
          >
            <label>{{ col }}</label>
            <input
              v-model="currentTab.insertModal.data[col]"
              type="text"
              class="db-input"
              :placeholder="currentTab.primaryKeys.includes(col) ? '主键 (自增列可留空)' : '输入字段值'"
            />
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="currentTab.insertModal.visible = false">取消</button>
          <button class="tb-btn primary" type="button" @click="submitInsertRow(currentTab)">提交插入</button>
        </div>
      </div>
    </div>
  </div>
</template>
