<!-- SSHDeleteConfirmModal.vue: 删除主机二次确认弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  target: {
    type: Object,
    default: null,
  },
})

const emit = defineEmits(['cancel', 'confirm'])
</script>

<template>
  <div
    v-if="target"
    class="ssh-modal-backdrop"
    @click.self="emit('cancel')"
  >
    <div class="ssh-mini-modal delete-confirm-modal" @click.stop>
      <div class="confirm-modal-header">
        <div class="confirm-modal-icon danger">
          <IconBase name="trash" :size="16" />
        </div>
        <h4 class="mini-modal-title">删除主机确认</h4>
      </div>
      <p class="confirm-modal-desc">
        确定要彻底删除主机
        <span class="delete-target-name">「{{ target.name }}」</span>吗？<br />
        <span class="confirm-warning">此操作将移除该主机的全部保存配置，不可撤销。</span>
      </p>
      <div class="mini-modal-footer">
        <button
          class="ssh-btn cancel-btn"
          type="button"
          @click="emit('cancel')"
        >
          取消
        </button>
        <button
          class="ssh-btn danger-btn"
          type="button"
          @click="emit('confirm')"
        >
          确认删除
        </button>
      </div>
    </div>
  </div>
</template>
