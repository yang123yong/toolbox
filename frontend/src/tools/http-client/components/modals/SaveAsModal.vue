<!-- SaveAsModal.vue: HTTP 客户端另存为新接口弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  saveAsName: {
    type: String,
    default: '',
  },
  saveAsFolderId: {
    type: String,
    default: '',
  },
  projectFoldersList: {
    type: Array,
    required: true,
  },
})

const emit = defineEmits([
  'close',
  'update:saveAsName',
  'update:saveAsFolderId',
  'confirm',
])
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click="emit('close')">
    <div class="modal-dialog small" @click.stop>
      <div class="modal-header">
        <h3>另存为新接口</h3>
        <button class="modal-close-btn" @click="emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="modal-body">
        <div class="modal-form-item">
          <span class="modal-form-label">接口名称:</span>
          <input
            :value="saveAsName"
            type="text"
            class="modal-input"
            placeholder="输入接口名称"
            @input="emit('update:saveAsName', $event.target.value)"
          />
        </div>
        <div class="modal-form-item">
          <span class="modal-form-label">所属分组目录:</span>
          <select
            :value="saveAsFolderId"
            class="modal-select"
            @change="emit('update:saveAsFolderId', $event.target.value)"
          >
            <option v-for="f in projectFoldersList" :key="f.id" :value="f.id">
              {{ f.name }}
            </option>
          </select>
        </div>
      </div>
      <div class="modal-footer">
        <button class="ghost-btn" @click="emit('close')">取消</button>
        <button class="primary-act-btn" @click="emit('confirm')">确定另存</button>
      </div>
    </div>
  </div>
</template>
