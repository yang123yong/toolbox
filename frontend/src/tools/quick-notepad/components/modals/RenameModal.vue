<script setup>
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
    <div class="modal-card">
      <h3>✏️ 重命名</h3>
      <input v-model="modal.name" class="modal-input" autofocus @keyup.enter="emit('confirm')" />
      <p v-if="modal.error" class="modal-error-text">{{ modal.error }}</p>
      <div class="modal-actions">
        <button class="ghost" type="button" @click="emit('close')">取消</button>
        <button type="button" @click="emit('confirm')">确定</button>
      </div>
    </div>
  </div>
</template>
