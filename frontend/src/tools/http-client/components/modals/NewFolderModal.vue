<!-- NewFolderModal.vue: HTTP 客户端新建分组目录弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  newFolderName: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'close',
  'update:newFolderName',
  'confirm',
])
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click="emit('close')">
    <div class="modal-dialog small" @click.stop>
      <div class="modal-header">
        <h3>新建分组目录</h3>
        <button class="modal-close-btn" @click="emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="modal-body">
        <input
          :value="newFolderName"
          type="text"
          class="modal-input"
          placeholder="请输入分组名称"
          autofocus
          @input="emit('update:newFolderName', $event.target.value)"
          @keydown.enter="emit('confirm')"
        />
      </div>
      <div class="modal-footer">
        <button class="ghost-btn" @click="emit('close')">取消</button>
        <button class="primary-act-btn" @click="emit('confirm')">确定创建</button>
      </div>
    </div>
  </div>
</template>
