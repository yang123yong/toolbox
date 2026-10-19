<!-- NewProjectModal.vue: HTTP 客户端新建项目弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  newProjectName: {
    type: String,
    default: '',
  },
  newProjectDesc: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'close',
  'update:newProjectName',
  'update:newProjectDesc',
  'confirm',
])
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click="emit('close')">
    <div class="modal-dialog small" @click.stop>
      <div class="modal-header">
        <h3>新建项目</h3>
        <button class="modal-close-btn" @click="emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="modal-body">
        <label class="modal-form-label">
          项目名称:
          <input
            :value="newProjectName"
            type="text"
            class="modal-input"
            placeholder="输入项目名称 (如: 用户中心、支付服务)"
            @input="emit('update:newProjectName', $event.target.value)"
            @keydown.enter="emit('confirm')"
          />
        </label>
        <label class="modal-form-label">
          说明描述:
          <input
            :value="newProjectDesc"
            type="text"
            class="modal-input"
            placeholder="简短描述项目用途..."
            @input="emit('update:newProjectDesc', $event.target.value)"
            @keydown.enter="emit('confirm')"
          />
        </label>
      </div>
      <div class="modal-footer">
        <button class="ghost-btn" @click="emit('close')">取消</button>
        <button class="primary-act-btn" @click="emit('confirm')">创建</button>
      </div>
    </div>
  </div>
</template>
