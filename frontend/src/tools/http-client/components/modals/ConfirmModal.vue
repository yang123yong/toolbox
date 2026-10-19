<!-- ConfirmModal.vue: HTTP 客户端通用操作二次确认弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  title: {
    type: String,
    default: '确认操作',
  },
  message: {
    type: String,
    default: '',
  },
  confirmText: {
    type: String,
    default: '确定',
  },
  type: {
    type: String,
    default: 'danger',
  },
})

const emit = defineEmits(['close', 'confirm'])
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click="emit('close')">
    <div class="modal-dialog small" @click.stop style="max-width: 400px;">
      <div class="modal-header">
        <h3 :style="{ color: type === 'danger' ? '#f87171' : 'inherit' }">{{ title }}</h3>
        <button class="modal-close-btn" @click="emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="modal-body">
        <p style="margin: 0; font-size: 13px; line-height: 1.6; color: #94a3b8;">{{ message }}</p>
      </div>
      <div class="modal-footer">
        <button class="ghost-btn" @click="emit('close')">取消</button>
        <button
          :class="type === 'danger' ? 'danger-act-btn' : 'primary-act-btn'"
          @click="emit('confirm')"
        >
          {{ confirmText }}
        </button>
      </div>
    </div>
  </div>
</template>
