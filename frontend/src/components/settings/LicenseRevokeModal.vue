<!-- LicenseRevokeModal.vue: 设置弹窗 - 清除商业授权二次确认对话框切片 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  open: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['confirm', 'cancel'])
</script>

<template>
  <div v-if="open" class="settings-confirm-mask" @click.self="$emit('cancel')">
    <div class="settings-confirm-card">
      <div class="confirm-card-header">
        <IconBase name="alert" :size="20" class="confirm-icon" />
        <h4>清除商业授权凭证确认</h4>
      </div>
      <div class="confirm-card-body">
        <p>确定要清除当前安装的许可证吗？</p>
        <p class="confirm-tip">清除后软件将恢复为初始试用或未授权状态，高级功能将受到限制。</p>
      </div>
      <div class="confirm-card-footer">
        <button class="btn-cancel" type="button" @click="$emit('cancel')">取消</button>
        <button class="btn-danger-confirm" type="button" @click="$emit('confirm')">确定清除</button>
      </div>
    </div>
  </div>
</template>
