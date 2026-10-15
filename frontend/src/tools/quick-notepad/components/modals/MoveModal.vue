<script setup>
defineProps({
  modal: {
    type: Object,
    required: true,
  },
  folderOptions: {
    type: Array,
    required: true,
  },
  getNodeDisplayName: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['close', 'confirm'])
</script>

<template>
  <div v-if="modal.visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-card">
      <h3>移动到目录</h3>
      <select v-model="modal.targetParentId" class="modal-select">
        <option value="">(根目录)</option>
        <option v-for="f in folderOptions" :key="f.id" :value="f.id">📁 {{ getNodeDisplayName(f) }}</option>
      </select>
      <div class="modal-actions">
        <button class="ghost" type="button" @click="emit('close')">取消</button>
        <button type="button" @click="emit('confirm')">确定</button>
      </div>
    </div>
  </div>
</template>
