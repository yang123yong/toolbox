<!-- 通用高质感确认模态弹窗组件：替代丑陋原生的 window.confirm -->
<template>
  <div v-if="modal.visible" class="modal-overlay" @click.self="modal.visible = false">
    <div class="modal-dialog" style="max-width: 420px">
      <div class="dialog-header">
        <h3 :style="{ color: modal.type === 'danger' ? '#ef4444' : 'var(--text-primary, #1e293b)' }">
          {{ modal.title }}
        </h3>
        <button class="btn-dialog-close" @click="modal.visible = false">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="dialog-body">
        <p class="confirm-message-text">
          {{ modal.message }}
        </p>
      </div>
      <div class="dialog-footer" style="justify-content: flex-end">
        <button class="btn-dlg-cancel" @click="modal.visible = false">
          {{ modal.cancelText || '取消' }}
        </button>
        <button
          :class="modal.type === 'danger' ? 'btn-dlg-danger' : 'btn-dlg-primary'"
          @click="onConfirm"
        >
          {{ modal.confirmText || '确定' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  modal: { type: Object, required: true },
})

function onConfirm() {
  const cb = props.modal.onConfirm
  props.modal.visible = false
  if (cb) cb()
}
</script>
