<!-- SSHSnippetEditModal.vue: 常用指令新建与编辑模态框 (支持动态变量占位符) -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  isEditing: { type: Boolean, default: false },
  formTitle: { type: String, default: '' },
  formGroup: { type: String, default: '' },
  formCommand: { type: String, default: '' },
  formDesc: { type: String, default: '' },
  groups: { type: Array, default: () => [] },
})

const emit = defineEmits([
  'update:visible',
  'update:formTitle',
  'update:formGroup',
  'update:formCommand',
  'update:formDesc',
  'save',
])
</script>

<template>
  <div
    v-if="visible"
    class="ssh-modal-backdrop"
    @click.self="emit('update:visible', false)"
  >
    <div class="ssh-modal-card" style="max-width: 480px" @click.stop>
      <div class="ssh-modal-header">
        <div class="header-title-wrap">
          <div class="modal-badge-icon">
            <IconBase name="code" :size="15" />
          </div>
          <span class="modal-title">{{ isEditing ? '编辑常用指令' : '新建常用指令' }}</span>
        </div>
        <button
          class="modal-close-btn"
          type="button"
          @click="emit('update:visible', false)"
        >
          <IconBase name="close" :size="12" />
        </button>
      </div>

      <div class="ssh-modal-body">
        <div class="form-item">
          <label class="form-label required">指令标题</label>
          <input
            :value="formTitle"
            type="text"
            class="ssh-input"
            placeholder="如：查看 Docker 容器日志"
            @input="emit('update:formTitle', $event.target.value)"
          />
        </div>

        <div class="form-item">
          <label class="form-label">分组分类</label>
          <input
            :value="formGroup"
            type="text"
            class="ssh-input"
            placeholder="如：Docker、网络排查、服务运维"
            list="snippet-groups-datalist"
            @input="emit('update:formGroup', $event.target.value)"
          />
          <datalist id="snippet-groups-datalist">
            <option v-for="g in groups" :key="g" :value="g" />
          </datalist>
        </div>

        <div class="form-item">
          <label class="form-label required">
            Shell 命令内容 (支持 &#123;&#123;变量名&#125;&#125; 动态占位符)
          </label>
          <textarea
            :value="formCommand"
            rows="3"
            class="ssh-textarea key-area"
            placeholder="如：docker logs -f --tail 100 {{container_name}}"
            @input="emit('update:formCommand', $event.target.value)"
          ></textarea>
        </div>

        <div class="form-item">
          <label class="form-label">使用说明 (可选)</label>
          <input
            :value="formDesc"
            type="text"
            class="ssh-input"
            placeholder="简要描述指令用途或执行注意点"
            @input="emit('update:formDesc', $event.target.value)"
          />
        </div>
      </div>

      <div class="ssh-modal-footer">
        <button
          class="ssh-btn cancel-btn"
          type="button"
          @click="emit('update:visible', false)"
        >
          取消
        </button>
        <div class="footer-right-btns">
          <button
            class="ssh-btn primary-btn"
            type="button"
            @click="emit('save')"
          >
            保存
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
