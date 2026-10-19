<!-- Redis 清空当前数据库 Flush DB 危险操作二次安全确认弹窗组件 -->
<template>
  <div v-if="visible" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-dialog" style="max-width: 440px">
      <div class="dialog-header">
        <div class="dlg-title-with-icon danger">
          <svg class="title-svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
            <line x1="12" y1="9" x2="12" y2="13"></line>
            <line x1="12" y1="17" x2="12.01" y2="17"></line>
          </svg>
          <h3 class="danger-title">清空当前数据库 (Flush DB {{ currentDB }})</h3>
        </div>
        <button class="btn-dialog-close" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="dialog-body">
        <div class="dlg-warning-banner">
          <IconBase name="alert" :size="16" class="warn-banner-icon" />
          <div class="warn-banner-text">
            此操作将永久物理删除当前数据库 (DB {{ currentDB }}) 中的<b>全部 Key 及其所有数据</b>，操作不可撤销！
          </div>
        </div>
        <div class="dialog-field">
          <label>请输入 <code class="confirm-code font-mono">db{{ currentDB }}</code> 进行安全校验确认:</label>
          <input
            :value="flushConfirmInput"
            :placeholder="`db${currentDB}`"
            class="dlg-input font-mono danger-border"
            @input="$emit('update:flushConfirmInput', $event.target.value)"
            @keydown.enter="canFlush && executeFlushDB()"
          />
        </div>
      </div>
      <div class="dialog-footer" style="justify-content: flex-end">
        <button class="btn-dlg-cancel" @click="$emit('close')">取消</button>
        <button
          :disabled="!canFlush"
          class="btn-dlg-danger"
          @click="executeFlushDB"
        >
          立即彻底清空 (Flush)
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  currentDB: { type: Number, default: 0 },
  flushConfirmInput: { type: String, default: '' },
  executeFlushDB: { type: Function, required: true },
})

defineEmits(['close', 'update:flushConfirmInput'])

const canFlush = computed(() => {
  return props.flushConfirmInput.trim() === `db${props.currentDB}`
})
</script>
