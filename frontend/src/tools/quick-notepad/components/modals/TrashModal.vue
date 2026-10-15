<script setup>
defineProps({
  modal: {
    type: Object,
    required: true,
  },
  trash: {
    type: Array,
    required: true,
  },
})

const emit = defineEmits(['close', 'empty-trash', 'restore-item'])
</script>

<template>
  <div v-if="modal.visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-card trash-modal-card">
      <div class="trash-header">
        <h3>🗑️ 笔记回收站</h3>
        <button v-if="trash.length" class="micro-btn danger-btn" @click="emit('empty-trash')">清空回收站</button>
      </div>
      <div v-if="trash.length === 0" class="empty-text">回收站空空如也</div>
      <div v-else class="trash-list">
        <div v-for="item in trash" :key="item.id" class="trash-item">
          <span class="trash-icon">{{ item.type === 'folder' ? '📁' : '📄' }}</span>
          <span class="trash-name">{{ item.name }}</span>
          <span class="trash-time">{{ item.createdAt }}</span>
          <button class="micro-btn" @click="emit('restore-item', item.id)">还原</button>
        </div>
      </div>
      <div class="modal-actions">
        <button class="ghost" type="button" @click="emit('close')">关闭</button>
      </div>
    </div>
  </div>
</template>
