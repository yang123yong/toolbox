<!-- KillProcessModal.vue: 进程强制终止安全确认对话框与详细信息核验卡片 -->
<script setup>
import { onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToolActive } from '@/composables/useToolActive.js'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  item: {
    type: Object,
    default: null,
  },
  killing: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['cancel', 'confirm'])

const isToolActive = useToolActive('port-inspector')

function handleKeydown(e) {
  if (!isToolActive.value) return
  if (e.key === 'Escape' && props.open && !props.killing) {
    emit('cancel')
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <transition name="modal-fade">
    <div v-if="open" class="confirm-modal-overlay" @click.self="$emit('cancel')">
      <div class="confirm-modal-box">
        <div class="modal-header">
          <div class="warning-icon-wrap">
            <IconBase name="alert" :size="20" />
          </div>
          <h3>确认终止占用进程？</h3>
        </div>

        <div v-if="item" class="modal-body">
          <p class="modal-desc">
            即将强制终止以下进程。未保存的程序数据可能会丢失，请核实后继续操作：
          </p>
          <div class="kill-details-card">
            <div class="detail-row">
              <span class="label">进程名称:</span>
              <span class="val highlight">{{ item.processName }}</span>
            </div>
            <div class="detail-row">
              <span class="label">进程 PID:</span>
              <span class="val">{{ item.pid }}</span>
            </div>
            <div class="detail-row">
              <span class="label">占用端口:</span>
              <span class="val port-val">{{ item.localAddr }} ({{ item.protocol }})</span>
            </div>
            <div v-if="item.processPath" class="detail-row">
              <span class="label">程序文件:</span>
              <span class="val font-mono path-val" :title="item.processPath">{{ item.processPath }}</span>
            </div>
          </div>
        </div>

        <div class="modal-footer">
          <button
            type="button"
            class="btn-cancel"
            :disabled="killing"
            @click="$emit('cancel')"
          >
            取消
          </button>
          <button
            type="button"
            class="btn-confirm-kill"
            :disabled="killing"
            @click="$emit('confirm')"
          >
            <span v-if="killing">正在终止...</span>
            <span v-else>确认终止</span>
          </button>
        </div>
      </div>
    </div>
  </transition>
</template>
