<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { ReadDoc, OpenDocFile } from '@wailsjs/go/main/App'
import { useClipboard } from '@/composables/useClipboard.js'
import { sanitizeMarkdownHtml } from '@/utils/markdown.js'
import { marked } from 'marked'

// 配置 marked 解析规则
marked.setOptions({
  gfm: true,
  breaks: true,
})

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  docPath: {
    type: String,
    default: '',
  },
  toolName: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['close'])

const loading = ref(false)
const errorMsg = ref('')
const rawContent = ref('')
const renderedHtml = ref('')

const { copied, copy } = useClipboard()

watch(
  () => [props.open, props.docPath],
  async ([isOpen, path]) => {
    if (!isOpen || !path) {
      rawContent.value = ''
      renderedHtml.value = ''
      errorMsg.value = ''
      return
    }

    loading.value = true
    errorMsg.value = ''
    try {
      const content = await ReadDoc(path)
      rawContent.value = content || ''
      renderedHtml.value = sanitizeMarkdownHtml(marked.parse(content || ''))
    } catch (err) {
      console.error('读取使用说明文档失败:', err)
      errorMsg.value = String(err?.message || err || '无法读取文档文件')
    } finally {
      loading.value = false
    }
  },
  { immediate: true }
)

const title = computed(() => {
  if (props.toolName) {
    return `${props.toolName} - 使用说明`
  }
  if (props.docPath) {
    const filename = props.docPath.split('/').pop().replace(/\.md$/i, '')
    return `${filename} - 使用说明`
  }
  return '使用说明'
})

async function openInDefaultApp() {
  if (!props.docPath) return
  try {
    await OpenDocFile(props.docPath)
  } catch (err) {
    console.error('打开外部文档失败:', err)
  }
}

function handleKeydown(e) {
  if (props.open && e.key === 'Escape') {
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', handleKeydown))
onUnmounted(() => window.removeEventListener('keydown', handleKeydown))
</script>

<template>
  <div v-if="open" class="doc-modal-backdrop" @click.self="emit('close')">
    <div class="doc-modal-card">
      <!-- 弹窗顶栏 -->
      <header class="doc-modal-header">
        <div class="doc-modal-title-wrap">
          <div class="doc-icon-badge">
            <IconBase name="file" :size="18" />
          </div>
          <div>
            <h3 class="doc-modal-title">{{ title }}</h3>
            <p class="doc-modal-path">{{ docPath }}</p>
          </div>
        </div>

        <div class="doc-header-actions">
          <button
            class="btn-subtle"
            type="button"
            title="复制 Markdown 原文"
            :disabled="!rawContent"
            @click="copy(rawContent)"
          >
            <IconBase :name="copied ? 'check' : 'copy'" :size="14" />
            <span>{{ copied ? '已复制' : '复制' }}</span>
          </button>
          <button
            class="btn-subtle"
            type="button"
            title="在系统默认应用/编辑器中打开"
            @click="openInDefaultApp"
          >
            <IconBase name="popout" :size="14" />
            <span>外部打开</span>
          </button>
          <button
            class="doc-close-btn"
            type="button"
            title="关闭说明 (Esc)"
            aria-label="关闭"
            @click="emit('close')"
          >
            <span class="close-cross"></span>
          </button>
        </div>
      </header>

      <!-- 弹窗正文容器 -->
      <div class="doc-modal-body custom-scroll">
        <div v-if="loading" class="doc-status-state">
          <div class="spinner"></div>
          <p>正在载入文档内容...</p>
        </div>

        <div v-else-if="errorMsg" class="doc-status-state error">
          <p class="error-title">文档读取失败</p>
          <p class="error-detail">{{ errorMsg }}</p>
          <button class="btn-subtle" type="button" @click="openInDefaultApp">尝试使用外部程序打开</button>
        </div>

        <article v-else class="markdown-body" v-html="renderedHtml"></article>
      </div>
    </div>
  </div>
</template>

<style scoped>
.doc-modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.65);
  backdrop-filter: blur(4px);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  animation: docFadeIn 0.18s ease-out;
}

@keyframes docFadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

.doc-modal-card {
  width: 100%;
  max-width: 920px;
  height: 84vh;
  max-height: 820px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.35);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  animation: docScaleUp 0.18s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes docScaleUp {
  from {
    transform: scale(0.96) translateY(8px);
    opacity: 0;
  }
  to {
    transform: scale(1) translateY(0);
    opacity: 1;
  }
}

.doc-modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 20px;
  background: var(--bg-surface);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.doc-modal-title-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.doc-icon-badge {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 8px;
  background: var(--accent-subtle, rgba(56, 189, 248, 0.12));
  color: var(--accent);
  flex-shrink: 0;
}

.doc-modal-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.doc-modal-path {
  margin: 2px 0 0;
  font-size: 11.5px;
  color: var(--text-dim);
  font-family: var(--font-mono, monospace);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.doc-header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.btn-subtle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  font-size: 12px;
  font-weight: 500;
  color: var(--text);
  background: var(--bg-elevated, rgba(255, 255, 255, 0.05));
  border: 1px solid var(--border);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn-subtle:hover:not(:disabled) {
  background: var(--bg-hover, rgba(255, 255, 255, 0.1));
  border-color: var(--accent);
  color: var(--accent);
}

.btn-subtle:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.doc-close-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 6px;
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
}

.doc-close-btn:hover {
  background: var(--bg-hover, rgba(255, 255, 255, 0.08));
  color: var(--text);
}

.close-cross {
  position: relative;
  width: 14px;
  height: 14px;
}

.close-cross::before,
.close-cross::after {
  content: '';
  position: absolute;
  top: 6px;
  left: 0;
  width: 14px;
  height: 1.5px;
  background-color: currentColor;
  border-radius: 1px;
}

.close-cross::before {
  transform: rotate(45deg);
}

.close-cross::after {
  transform: rotate(-45deg);
}

.doc-modal-body {
  flex: 1;
  overflow-y: auto;
  padding: 24px 32px;
  background: var(--bg-main, var(--bg-panel));
}

.doc-status-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 240px;
  gap: 12px;
  color: var(--text-dim);
}

.doc-status-state.error {
  color: var(--danger, #f87171);
}

.error-title {
  font-size: 15px;
  font-weight: 600;
  margin: 0;
}

.error-detail {
  font-size: 13px;
  color: var(--text-dim);
  margin: 0 0 12px;
  font-family: var(--font-mono, monospace);
}

.spinner {
  width: 24px;
  height: 24px;
  border: 2.5px solid var(--border);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* Markdown 排版样式 */
:deep(.markdown-body) {
  color: var(--text);
  font-size: 14px;
  line-height: 1.7;
}

:deep(.markdown-body h1),
:deep(.markdown-body h2),
:deep(.markdown-body h3),
:deep(.markdown-body h4) {
  color: var(--text);
  font-weight: 600;
  margin-top: 24px;
  margin-bottom: 12px;
  line-height: 1.35;
}

:deep(.markdown-body h1) {
  font-size: 22px;
  border-bottom: 1px solid var(--border);
  padding-bottom: 8px;
  margin-top: 0;
}

:deep(.markdown-body h2) {
  font-size: 17px;
  border-bottom: 1px solid var(--border);
  padding-bottom: 6px;
}

:deep(.markdown-body h3) {
  font-size: 15px;
}

:deep(.markdown-body p) {
  margin: 10px 0;
}

:deep(.markdown-body code) {
  font-family: var(--font-mono, monospace);
  font-size: 12.5px;
  padding: 2px 6px;
  background: var(--bg-surface);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--accent);
}

:deep(.markdown-body pre) {
  background: var(--bg-surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 12px 16px;
  overflow-x: auto;
  margin: 14px 0;
}

:deep(.markdown-body pre code) {
  background: transparent;
  border: none;
  padding: 0;
  color: var(--text);
  font-size: 12.5px;
  line-height: 1.55;
}

:deep(.markdown-body table) {
  width: 100%;
  border-collapse: collapse;
  margin: 16px 0;
  font-size: 13px;
}

:deep(.markdown-body th),
:deep(.markdown-body td) {
  padding: 8px 12px;
  border: 1px solid var(--border);
  text-align: left;
}

:deep(.markdown-body th) {
  background: var(--bg-surface);
  font-weight: 600;
  color: var(--text);
}

:deep(.markdown-body tr:nth-child(even)) {
  background: var(--bg-elevated);
}

:deep(.markdown-body blockquote) {
  margin: 14px 0;
  padding: 10px 16px;
  border-left: 3px solid var(--accent);
  background: var(--bg-surface);
  border-radius: 0 6px 6px 0;
  color: var(--text-dim);
}

:deep(.markdown-body ul),
:deep(.markdown-body ol) {
  padding-left: 22px;
  margin: 10px 0;
}

:deep(.markdown-body li) {
  margin: 4px 0;
}

:deep(.markdown-body hr) {
  border: none;
  border-top: 1px solid var(--border);
  margin: 24px 0;
}
</style>
