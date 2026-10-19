<!-- 操作确认二次拦截弹窗集合：负责删除行记录、移除连接与放弃未保存变更安全拦截 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  deleteRowModal: {
    type: Object,
    required: true,
  },
  deleteConnModal: {
    type: Object,
    required: true,
  },
  discardChangesModal: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'confirm-delete-rows',
  'confirm-delete-conn',
  'confirm-discard-changes',
])
</script>

<template>
  <div class="confirm-dialogs-wrap">
    <!-- 1. 删除选中行记录二次确认弹窗 -->
    <div
      v-if="deleteRowModal.visible"
      class="db-modal-mask"
      @click.self="deleteRowModal.visible = false"
    >
      <div class="db-modal-card alert-modal">
        <div class="modal-header danger-header">
          <h4 style="display: inline-flex; align-items: center; gap: 6px;">
            <IconBase name="trash" :size="16" />
            <span>删除数据行确认</span>
          </h4>
          <button class="modal-close" type="button" @click="deleteRowModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="alert-box danger-box">
            <div class="alert-icon">
              <IconBase name="alert" :size="24" />
            </div>
            <div class="alert-content">
              <div class="alert-title">确定要删除选中的 {{ deleteRowModal.count }} 条记录吗？</div>
              <div class="alert-desc">
                此操作将从数据表 <code>{{ deleteRowModal.tab?.table }}</code> 中物理删除选中的数据行，操作后不可恢复。
              </div>
            </div>
          </div>
          <div class="danger-highlight-tip" style="display: flex; align-items: center; gap: 6px;">
            <IconBase name="alert" :size="13" />
            <span>注意：删除后对应记录将被永久清除，请确认无误后再执行。</span>
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="deleteRowModal.visible = false">取消</button>
          <button
            class="tb-btn danger"
            type="button"
            :disabled="deleteRowModal.loading"
            @click="emit('confirm-delete-rows')"
          >
            {{ deleteRowModal.loading ? '正在删除...' : '确定删除' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 2. 移除连接二次确认弹窗 -->
    <div
      v-if="deleteConnModal.visible"
      class="db-modal-mask"
      @click.self="deleteConnModal.visible = false"
    >
      <div class="db-modal-card alert-modal">
        <div class="modal-header danger-header">
          <h4 style="display: inline-flex; align-items: center; gap: 6px;">
            <IconBase name="trash" :size="16" />
            <span>移除数据库连接确认</span>
          </h4>
          <button class="modal-close" type="button" @click="deleteConnModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="alert-box danger-box">
            <div class="alert-icon">
              <IconBase name="plug" :size="24" />
            </div>
            <div class="alert-content">
              <div class="alert-title">确定要移除连接「{{ deleteConnModal.conn?.name }}」吗？</div>
              <div class="alert-desc">
                移除后将断开当前连接，并关闭与该连接关联的所有标签页；该连接配置将从本地列表中清除。
              </div>
            </div>
          </div>
          <div class="danger-highlight-tip" style="display: flex; align-items: center; gap: 6px;">
            <IconBase name="sparkle" :size="13" />
            <span>提示：此操作仅移除工具箱本地保存的连接配置，不会影响远程数据库本身及其实际数据。</span>
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="deleteConnModal.visible = false">取消</button>
          <button
            class="tb-btn danger"
            type="button"
            @click="emit('confirm-delete-conn')"
          >
            确定移除
          </button>
        </div>
      </div>
    </div>

    <!-- 3. 放弃未保存修改确认弹窗 -->
    <div
      v-if="discardChangesModal.visible"
      class="db-modal-mask"
      @click.self="discardChangesModal.visible = false"
    >
      <div class="db-modal-card alert-modal">
        <div class="modal-header warning-header">
          <h4 style="display: inline-flex; align-items: center; gap: 6px;">
            <IconBase name="alert" :size="16" />
            <span>放弃未保存变更确认</span>
          </h4>
          <button class="modal-close" type="button" @click="discardChangesModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="alert-box warning-box">
            <div class="alert-icon">
              <IconBase name="edit" :size="24" />
            </div>
            <div class="alert-content">
              <div class="alert-title">确定要放弃所有未保存的修改吗？</div>
              <div class="alert-desc">
                当前表有 <b>{{ discardChangesModal.count }}</b> 处待提交的单元格修改或草稿行，放弃后将重置回数据库原始数据。
              </div>
            </div>
          </div>
          <div class="danger-highlight-tip" style="display: flex; align-items: center; gap: 6px;">
            <IconBase name="alert" :size="13" />
            <span>注意：放弃后草稿数据将丢失，且无法撤销。</span>
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="discardChangesModal.visible = false">取消</button>
          <button
            class="tb-btn warning-action-btn"
            type="button"
            @click="emit('confirm-discard-changes')"
          >
            确认放弃修改
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
