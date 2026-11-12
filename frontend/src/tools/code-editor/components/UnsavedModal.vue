<!-- UnsavedModal.vue: 标签页关闭/重载未保存更改时的统一质感确认弹窗 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  tab: { type: Object, default: () => null },
})

const emit = defineEmits(['choice'])
</script>

<template>
  <div v-if="visible && tab" class="editor-modal-backdrop" @click.self="emit('choice', 'cancel')">
    <div class="editor-unsaved-modal" @click.stop>
      <!-- 头部：警告图标与标题 -->
      <div class="modal-head">
        <div class="head-icon-warn">
          <IconBase name="alert" :size="20" />
        </div>
        <div class="head-titles">
          <h4 class="head-main-title">文件包含未保存的更改</h4>
          <span class="head-sub-title">关闭前是否需要保存？</span>
        </div>
      </div>

      <!-- 文件提示内容 -->
      <div class="modal-body-card">
        <div class="file-name-row">
          <IconBase name="file" :size="13" />
          <span class="file-name-text">{{ tab.name }}</span>
        </div>
        <p v-if="tab.filePath" class="file-path-hint mono">{{ tab.filePath }}</p>
        <p class="file-action-desc">
          如果直接关闭而不保存，自上次保存以来的所有输入和修改将永久丢失。
        </p>
      </div>

      <!-- 底部三态操作按钮 -->
      <div class="modal-footer-actions">
        <button
          class="modal-btn cancel-btn"
          type="button"
          @click="emit('choice', 'cancel')"
        >
          取消
        </button>
        <button
          class="modal-btn discard-btn"
          type="button"
          @click="emit('choice', 'discard')"
        >
          不保存
        </button>
        <button
          class="modal-btn save-btn"
          type="button"
          @click="emit('choice', 'save')"
        >
          <IconBase name="check" :size="12" />
          <span>保存更改</span>
        </button>
      </div>
    </div>
  </div>
</template>

