<!-- 快捷记事本顶栏操作与编辑/分屏/预览视图模式切换组件 -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

defineProps({
  viewMode: {
    type: String,
    default: 'edit',
  },
})

const emit = defineEmits(['update:viewMode', 'export-zip', 'import-files'])

const fileImportInput = ref(null)

function triggerFileImport() {
  if (fileImportInput.value) {
    fileImportInput.value.click()
  }
}

function onFileImportSelected(e) {
  const files = e.target.files
  if (!files || files.length === 0) return
  emit('import-files', files)
  e.target.value = ''
}
</script>

<template>
  <div class="notepad-toolbar-actions">
    <button class="ghost" type="button" @click="triggerFileImport">
      <IconBase name="upload" :size="14" />
      <span>导入文件</span>
    </button>
    <button class="ghost" type="button" @click="emit('export-zip')">
      <IconBase name="package" :size="14" />
      <span>打包导出 Zip</span>
    </button>

    <input
      ref="fileImportInput"
      type="file"
      multiple
      accept=".txt,.md,.json,.csv,.log,.go,.js,.html,.css"
      style="display: none"
      @change="onFileImportSelected"
    />

    <!-- 编辑/分屏/预览 模式切换 -->
    <div class="view-mode-toggle">
      <button
        class="mode-btn"
        :class="{ active: viewMode === 'edit' }"
        type="button"
        @click="emit('update:viewMode', 'edit')"
      >
        <IconBase name="edit" :size="13" />
        <span>编辑</span>
      </button>
      <button
        class="mode-btn"
        :class="{ active: viewMode === 'split' }"
        type="button"
        @click="emit('update:viewMode', 'split')"
      >
        <IconBase name="split" :size="13" />
        <span>分屏</span>
      </button>
      <button
        class="mode-btn"
        :class="{ active: viewMode === 'preview' }"
        type="button"
        @click="emit('update:viewMode', 'preview')"
      >
        <IconBase name="eye" :size="13" />
        <span>预览</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.notepad-toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
