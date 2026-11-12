<!-- 快捷记事本统一通用确认弹窗组件 (替代原生 window.confirm) -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  modal: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['close', 'confirm'])
</script>

<template>
  <div v-if="modal.visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-card" :class="{ 'danger-modal': modal.isDanger }">
      <h3 class="modal-title-with-icon" :class="{ 'danger-title': modal.isDanger }">
        <IconBase :name="modal.icon || (modal.isDanger ? 'alert' : 'info')" :size="16" />
        <span>{{ modal.title || '操作确认' }}</span>
      </h3>
      <p class="modal-desc" style="white-space: pre-line;">{{ modal.message }}</p>
      <div class="modal-actions">
        <button class="ghost" type="button" @click="emit('close')">
          {{ modal.cancelText || '取消' }}
        </button>
        <button
          :class="modal.isDanger ? 'danger-confirm-btn' : 'primary'"
          type="button"
          @click="emit('confirm')"
        >
          {{ modal.confirmText || '确定' }}
        </button>
      </div>
    </div>
  </div>
</template>

