<!-- SFTPFileEditorModal.vue: 远程文本与配置文件就地在线查看与保存编辑弹窗 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  modal: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['close', 'save', 'download'])

// 字节数格式化，用于截断提示条展示文件总大小与预览上限
function formatSize(bytes) {
  const n = Number(bytes) || 0
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} MB`
  return `${(n / (1024 * 1024 * 1024)).toFixed(2)} GB`
}
</script>

<template>
  <div v-if="modal.visible" class="ssh-modal-backdrop" @click.self="emit('close')">
    <div class="ssh-modal-card editor-modal-card" @click.stop>
      <!-- 弹窗顶栏 -->
      <div class="ssh-modal-header">
        <div class="header-title-wrap">
          <div class="modal-badge-icon">
            <IconBase name="file" :size="15" />
          </div>
          <div class="editor-header-meta">
            <span class="editor-filename">{{ modal.filename }}</span>
            <span class="editor-filepath" :title="modal.path">{{ modal.path }}</span>
          </div>
        </div>

        <button class="modal-close-btn" type="button" @click="emit('close')">
          <IconBase name="close" :size="12" />
        </button>
      </div>

      <!-- 编辑区 -->
      <div class="editor-modal-body">
        <div v-if="modal.isBinary" class="binary-warning-box">
          <IconBase name="alert" :size="16" />
          <span>该文件为二进制数据（或包含不可视控制字符），为保护远程文件完整性，不支持在线文本修改。请点击右键「下载到本地」进行查看。</span>
        </div>

        <div v-else-if="modal.truncated" class="truncated-warning-box">
          <IconBase name="alert" :size="16" class="truncated-warning-icon" />
          <span class="truncated-warning-text">
            文件共 {{ formatSize(modal.size) }}，仅预览前 {{ formatSize(modal.maxBytes || 3 * 1024 * 1024) }} 内容，已禁用编辑与保存以免截断覆盖。可下载到本地后用「大文件日志查看器」打开，或在 SSH 终端执行 tail / less 查看。
          </span>
          <button class="ssh-btn cancel-btn truncated-download-btn" type="button" @click="emit('download')">
            下载到本地
          </button>
        </div>

        <textarea
          v-if="!modal.isBinary"
          v-model="modal.content"
          class="remote-file-textarea"
          :class="{ 'truncated-preview': modal.truncated }"
          :readonly="modal.truncated"
          spellcheck="false"
          placeholder="文件内容为空"
        ></textarea>
      </div>

      <!-- 底栏 -->
      <div class="ssh-modal-footer">
        <div class="editor-tips">
          <span v-if="modal.truncated && !modal.isBinary">提示: 仅预览模式，不可保存；请下载到本地编辑后上传</span>
          <span v-else>提示: 修改后点击保存将直接覆盖远程服务器该文件</span>
        </div>

        <div class="footer-right-btns">
          <button class="ssh-btn cancel-btn" type="button" @click="emit('close')">
            {{ modal.truncated && !modal.isBinary ? '关闭' : '取消' }}
          </button>
          <button
            class="ssh-btn primary-btn"
            type="button"
            :disabled="modal.isBinary || modal.truncated || modal.saving"
            @click="emit('save')"
          >
            <IconBase v-if="modal.saving" name="refresh" :size="13" class="spin-icon" />
            <span>{{ modal.saving ? '正在写入...' : '保存修改' }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.editor-modal-card {
  width: 85vw !important;
  max-width: 960px !important;
  height: 80vh !important;
  max-height: 720px !important;
  display: flex;
  flex-direction: column;
}

.editor-header-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  overflow: hidden;
}

.editor-filename {
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
}

.editor-filepath {
  font-size: 11px;
  color: var(--text-dim);
  font-family: Consolas, monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 600px;
}

.editor-modal-body {
  flex: 1;
  padding: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #0d1117;
}

.remote-file-textarea {
  flex: 1;
  width: 100%;
  height: 100%;
  padding: 14px 16px;
  border: none;
  outline: none;
  resize: none;
  background: transparent;
  color: #c9d1d9;
  font-family: Consolas, "Fira Code", Monaco, monospace;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre;
  tab-size: 4;
  box-sizing: border-box;
}

.binary-warning-box {
  margin: 24px;
  padding: 14px 18px;
  background: rgba(245, 158, 11, 0.12);
  border: 1px solid rgba(245, 158, 11, 0.3);
  border-radius: 8px;
  color: #fbbf24;
  font-size: 13px;
  display: flex;
  align-items: center;
  gap: 10px;
}

.truncated-warning-box {
  margin: 12px 16px 0;
  padding: 10px 14px;
  background: rgba(245, 158, 11, 0.12);
  border: 1px solid rgba(245, 158, 11, 0.3);
  border-radius: 8px;
  color: #fbbf24;
  font-size: 12.5px;
  line-height: 1.6;
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.truncated-warning-icon {
  flex-shrink: 0;
}

.truncated-warning-text {
  flex: 1;
  min-width: 0;
}

.truncated-download-btn {
  flex-shrink: 0;
  white-space: nowrap;
  padding: 5px 12px;
  font-size: 12px;
}

.remote-file-textarea.truncated-preview {
  cursor: default;
}

.editor-tips {
  font-size: 12px;
  color: var(--text-dim);
}
</style>
