<!-- ArchivePreviewModal.vue: 压缩包内文件即时免解压预览弹窗 -->
<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToolActive } from '@/composables/useToolActive.js'
import { formatBytes } from '../composables/useArchiver.js'

const props = defineProps({
  visible: { type: Boolean, default: false },
  entry: { type: Object, default: () => null },
  preview: { type: Object, default: () => null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const emit = defineEmits(['close', 'open-in-editor'])

const isToolActive = useToolActive('archiver')
const copied = ref(false)
let copyTimer = null

function handleKeydown(e) {
  if (!isToolActive.value) return
  if (e.key === 'Escape' && props.visible) {
    e.stopPropagation()
    emit('close')
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

async function copyContent() {
  if (!props.preview || !props.preview.content) return
  try {
    await navigator.clipboard.writeText(props.preview.content)
    copied.value = true
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copied.value = false
      copyTimer = null
    }, 1500)
  } catch {}
}

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  if (copyTimer) {
    clearTimeout(copyTimer)
    copyTimer = null
  }
})
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="arch-modal-backdrop preview-backdrop" @click.self="emit('close')">
      <div class="arch-modal-card preview-modal-card" @click.stop>
        <!-- 弹窗头部 -->
        <div class="arch-modal-header">
          <div class="header-titles">
            <div class="header-badge">
              <IconBase name="file" :size="16" />
            </div>
            <div>
              <h4 class="modal-title mono">{{ entry?.name || '文件预览' }}</h4>
              <span class="modal-subtitle mono">
                内部路径: {{ entry?.path }} ({{ formatBytes(entry?.size) }})
              </span>
            </div>
          </div>
          <button class="modal-close-btn" type="button" @click="emit('close')">
            <IconBase name="close" :size="12" />
          </button>
        </div>

        <!-- 弹窗内容主体 -->
        <div class="arch-modal-body preview-body">
          <!-- 加载状态 -->
          <div v-if="loading" class="preview-center-hint">
            <div class="loading-spinner"></div>
            <span>正在从压缩包读取流数据...</span>
          </div>

          <!-- 报错状态 -->
          <div v-else-if="error" class="preview-center-hint error">
            <IconBase name="alert" :size="24" class="hint-icon" />
            <span>{{ error }}</span>
          </div>

          <!-- 图片展示 -->
          <div v-else-if="preview && preview.isImage" class="preview-image-container">
            <img :src="preview.content" :alt="entry?.name" class="preview-image" />
          </div>

          <!-- 文本展示 -->
          <div v-else-if="preview && preview.isText" class="preview-text-container">
            <pre class="preview-code-box mono"><code>{{ preview.content }}</code></pre>
          </div>

          <!-- 二进制或其他无法预览的格式 -->
          <div v-else class="preview-center-hint info">
            <IconBase name="box" :size="24" class="hint-icon" />
            <span>该文件暂不支持内联流式预览</span>
            <button
              class="arch-btn primary mt-2"
              type="button"
              @click="emit('open-in-editor', entry); emit('close')"
            >
              <IconBase name="code" :size="13" />
              <span>解压并使用代码与文件编辑器打开</span>
            </button>
          </div>
        </div>

        <!-- 弹窗底部 -->
        <div class="arch-modal-footer">
          <div class="preview-footer-left">
            <span v-if="preview && preview.truncated" class="truncated-warn">
              * 文件过大，仅预览前 {{ formatBytes(preview.previewLimit || preview.size || 262144) }} 内容（完整查看请点击「在代码编辑器中打开」）
            </span>
          </div>
          <div class="preview-footer-right">
            <button
              v-if="preview && preview.isText"
              class="arch-btn"
              type="button"
              @click="copyContent"
            >
              <IconBase name="copy" :size="12" />
              <span>{{ copied ? '已复制！' : '复制全文' }}</span>
            </button>
            <button
              class="arch-btn primary"
              type="button"
              @click="emit('open-in-editor', entry); emit('close')"
            >
              <IconBase name="code" :size="12" />
              <span>在代码编辑器中打开</span>
            </button>
            <button class="arch-btn" type="button" @click="emit('close')">
              关闭
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

