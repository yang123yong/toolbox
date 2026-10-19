<!-- 快捷记事本回收站条目列表与恢复清空管理弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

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
        <h3 class="modal-title-with-icon">
          <IconBase name="trash" :size="16" />
          <span>笔记回收站</span>
        </h3>
        <button v-if="trash.length" class="micro-btn danger-btn" @click="emit('empty-trash')">
          <IconBase name="flame" :size="12" />
          <span>清空回收站</span>
        </button>
      </div>
      <div v-if="trash.length === 0" class="empty-text">回收站空空如也</div>
      <div v-else class="trash-list">
        <div v-for="item in trash" :key="item.id" class="trash-item">
          <span class="trash-icon">
            <IconBase :name="item.type === 'folder' ? 'folder' : 'file'" :size="14" />
          </span>
          <span class="trash-name">{{ item.name }}</span>
          <span class="trash-time">{{ item.createdAt }}</span>
          <button class="micro-btn restore-btn" @click="emit('restore-item', item.id)">
            <IconBase name="undo" :size="12" />
            <span>还原</span>
          </button>
        </div>
      </div>
      <div class="modal-actions">
        <button class="ghost" type="button" @click="emit('close')">关闭</button>
      </div>
    </div>
  </div>
</template>
