<!-- LogToolbar.vue: 日志查看器顶部工具栏（打开文件、路径输入、刷新、实时跟踪与编码切换） -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { formatBytes, formatDateTime } from '../utils/logBuffer.js'

defineProps({
  pathInput: {
    type: String,
    default: '',
  },
  meta: {
    type: Object,
    default: null,
  },
  loading: {
    type: Boolean,
    default: false,
  },
  follow: {
    type: Boolean,
    default: false,
  },
  encodingChoice: {
    type: String,
    default: 'auto',
  },
})

const emit = defineEmits(['update:pathInput', 'encoding-change', 'open', 'open-path', 'refresh', 'toggle-follow'])

function onPathInput(e) {
  emit('update:pathInput', e.target.value)
}

function onEncodingChange(e) {
  emit('encoding-change', e.target.value)
}
</script>

<template>
  <div class="log-toolbar">
    <div class="log-toolbar-row">
      <button class="ghost small log-open-btn" type="button" :disabled="loading" @click="emit('open')">
        <IconBase name="folder-open" :size="14" />打开文件
      </button>
      <input
        class="log-path-input"
        type="text"
        :value="pathInput"
        placeholder="输入或粘贴日志文件完整路径，回车打开"
        spellcheck="false"
        @input="onPathInput"
        @keyup.enter="emit('open-path', pathInput)"
      />
      <button class="ghost small" type="button" :disabled="loading" @click="emit('open-path', pathInput)">打开</button>
      <button class="ghost small" type="button" :disabled="!meta || loading" title="重新加载文件末尾" @click="emit('refresh')">
        <IconBase name="refresh" :size="14" />刷新
      </button>
      <button
        class="ghost small log-follow-btn"
        :class="{ on: follow }"
        type="button"
        :disabled="!meta || loading"
        :title="follow ? '停止实时跟踪' : '每秒跟踪新增日志'"
        @click="emit('toggle-follow')"
      >
        <span class="log-follow-dot"></span>{{ follow ? '实时跟踪中' : '实时跟踪' }}
      </button>
      <label class="log-encoding">
        <span>编码</span>
        <select :value="encodingChoice" :disabled="!meta || loading" @change="onEncodingChange">
          <option value="auto">自动识别</option>
          <option value="utf-8">UTF-8</option>
          <option value="gbk">GBK</option>
        </select>
      </label>
    </div>
    <div v-if="meta" class="log-meta-row">
      <span class="log-meta-name" :title="meta.path"><IconBase name="file" :size="13" />{{ meta.name }}</span>
      <span class="log-meta-chip">{{ formatBytes(meta.size) }}</span>
      <span class="log-meta-chip">{{ Number(meta.totalLines || 0).toLocaleString() }} 行</span>
      <span class="log-meta-chip">{{ meta.encoding || 'UTF-8' }}</span>
      <span class="log-meta-chip">修改于 {{ formatDateTime(meta.modifiedAt) }}</span>
      <span class="log-meta-path" :title="meta.path">{{ meta.path }}</span>
    </div>
  </div>
</template>
