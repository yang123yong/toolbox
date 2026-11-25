<!-- 本地文件选择与文件哈希流式计算面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  fileState: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['select-file', 'calc-hash', 'clear'])
</script>

<template>
  <section class="card-box">
    <div class="card-head">
      <div class="card-title-group">
        <IconBase name="file" :size="14" class="card-title-icon" />
        <span class="head-title">选择本地文件</span>
      </div>
      <div class="card-head-actions">
        <span v-if="fileState.result" class="file-size-badge">
          {{ fileState.result.fileSizeFormatted }} ({{ fileState.result.fileSize.toLocaleString() }} 字节)
        </span>
        <button
          v-if="fileState.filePath || fileState.result || fileState.error"
          class="ghost small"
          type="button"
          title="清空当前文件路径与结果"
          @click="emit('clear')"
        >
          清空
        </button>
      </div>
    </div>

    <div class="file-pick-bar">
      <input
        v-model="fileState.filePath"
        type="text"
        class="styled-input file-path-input"
        placeholder="输入或选择要计算摘要的文件路径..."
        spellcheck="false"
        @keyup.enter="emit('calc-hash')"
      />
      <button class="ghost" type="button" @click="emit('select-file')">
        <IconBase name="folder-open" :size="14" />
        <span>选择文件</span>
      </button>
      <button
        class="primary-btn"
        type="button"
        :disabled="fileState.loading || !fileState.filePath.trim()"
        @click="emit('calc-hash')"
      >
        <span v-if="fileState.loading" class="spinner-small"></span>
        <IconBase v-else name="lock" :size="14" />
        <span>{{ fileState.loading ? '正在计算...' : '计算哈希' }}</span>
      </button>
    </div>

    <div v-if="fileState.error" class="error-banner">
      <IconBase name="alert-circle" :size="14" />
      <span>{{ fileState.error }}</span>
    </div>
  </section>
</template>
