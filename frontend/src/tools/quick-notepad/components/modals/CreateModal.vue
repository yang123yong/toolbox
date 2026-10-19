<!-- 快捷记事本新建笔记或分类目录弹窗组件 -->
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
    <div class="modal-card">
      <h3 class="modal-title-with-icon">
        <IconBase :name="modal.type === 'folder' ? 'folder' : 'file'" :size="16" />
        <span>{{ modal.type === 'folder' ? '新建目录' : '新建笔记文件' }}</span>
      </h3>
      <input
        v-model="modal.name"
        class="modal-input"
        :placeholder="modal.type === 'folder' ? '请输入目录名称' : '请输入笔记文件名称'"
        autofocus
        @keyup.enter="emit('confirm')"
      />
      <p v-if="modal.error" class="modal-error-text">{{ modal.error }}</p>
      <div class="modal-actions">
        <button class="ghost" type="button" @click="emit('close')">取消</button>
        <button type="button" @click="emit('confirm')">确定创建</button>
      </div>
    </div>
  </div>
</template>
