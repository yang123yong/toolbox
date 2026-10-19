<!-- 快捷记事本软删除与彻底删除确认弹窗组件 -->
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
    <div class="modal-card danger-modal">
      <h3 class="danger-title modal-title-with-icon">
        <IconBase :name="modal.deleteType === 'hard' ? 'flame' : 'trash'" :size="16" />
        <span>{{ modal.deleteType === 'hard' ? '确认彻底删除' : '确认移入回收站' }}</span>
      </h3>
      <p class="modal-desc">{{ modal.message }}</p>
      <div class="modal-actions">
        <button class="ghost" type="button" @click="emit('close')">取消</button>
        <button class="danger-confirm-btn" type="button" @click="emit('confirm')">
          {{ modal.deleteType === 'hard' ? '彻底删除' : '确定移入' }}
        </button>
      </div>
    </div>
  </div>
</template>
