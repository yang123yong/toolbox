<!-- EditorDropZone.vue: 文件拖入编辑器时的全屏高亮提示蒙层 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
})
</script>

<template>
  <Transition name="fade">
    <div v-if="visible" class="editor-drop-overlay">
      <div class="drop-card">
        <div class="drop-icon-pulse">
          <IconBase name="folder" :size="36" />
        </div>
        <h3 class="drop-title">释放鼠标即可在编辑器中打开文件</h3>
        <p class="drop-hint">支持拖入任意源代码、配置、日志或文本文件 (自动识别 GBK / UTF-8 编码)</p>
      </div>
    </div>
  </Transition>
</template>

