<!-- NodeRenameModal.vue: HTTP 客户端节点重命名弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  renameNewName: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'close',
  'update:renameNewName',
  'confirm',
])
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click="emit('close')">
    <div class="modal-dialog small" @click.stop>
      <div class="modal-header">
        <h3>重命名</h3>
        <button class="modal-close-btn" @click="emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="modal-body">
        <input
          :value="renameNewName"
          type="text"
          class="modal-input"
          placeholder="输入新名称"
          @input="emit('update:renameNewName', $event.target.value)"
          @keydown.enter="emit('confirm')"
        />
      </div>
      <div class="modal-footer">
        <button class="ghost-btn" @click="emit('close')">取消</button>
        <button class="primary-act-btn" @click="emit('confirm')">确定</button>
      </div>
    </div>
  </div>
</template>
