<!-- SFTPFileEditorModal.vue: 远程文本与配置文件就地在线查看与保存编辑弹窗 -->
<script setup>
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  modal: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['close', 'save', 'download'])

// 自定义滚动条参数：滑块最小 48px 便于长文件抓取拖动，轨道上下各留 8px 边距
const MIN_THUMB_HEIGHT = 48
const TRACK_VERTICAL_INSET = 16

const textareaRef = ref(null)
const scrollbarRef = ref(null)
const scrollMetrics = ref({ scrollable: false, thumbHeight: 0, thumbTop: 0 })
const isDragging = ref(false)

let resizeObserver = null
let observedTextarea = null
let rafId = 0
let dragging = false
let dragStartY = 0
let dragStartScrollTop = 0

// 字节数格式化，用于截断提示条展示文件总大小与预览上限
function formatSize(bytes) {
  const n = Number(bytes) || 0
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} MB`
  return `${(n / (1024 * 1024 * 1024)).toFixed(2)} GB`
}

// 根据文本域滚动状态计算自定义滚动条滑块高度与位置
function measureScroll() {
  const ta = textareaRef.value
  if (!ta) {
    scrollMetrics.value = { scrollable: false, thumbHeight: 0, thumbTop: 0 }
    return
  }
  const { scrollTop, scrollHeight, clientHeight } = ta
  const trackHeight = Math.max(0, scrollbarRef.value?.clientHeight || clientHeight - TRACK_VERTICAL_INSET)
  if (clientHeight <= 0 || scrollHeight <= clientHeight + 1 || trackHeight <= 0) {
    scrollMetrics.value = { scrollable: false, thumbHeight: 0, thumbTop: 0 }
    return
  }
  const thumbHeight = Math.min(
    trackHeight,
    Math.max(MIN_THUMB_HEIGHT, (clientHeight / scrollHeight) * trackHeight)
  )
  const maxScrollTop = scrollHeight - clientHeight
  const maxThumbTop = Math.max(0, trackHeight - thumbHeight)
  const thumbTop = maxScrollTop > 0 ? (scrollTop / maxScrollTop) * maxThumbTop : 0
  scrollMetrics.value = { scrollable: true, thumbHeight, thumbTop }
}

// 合并同一帧内的多次测量（输入换行、窗口缩放等场景）
function scheduleMeasure() {
  if (rafId) return
  rafId = requestAnimationFrame(() => {
    rafId = 0
    measureScroll()
  })
}

function observeTextarea() {
  if (typeof ResizeObserver === 'undefined') return
  const ta = textareaRef.value
  if (observedTextarea === ta) return
  if (resizeObserver) resizeObserver.disconnect()
  observedTextarea = ta
  if (!ta) return
  if (!resizeObserver) {
    resizeObserver = new ResizeObserver(() => measureScroll())
  }
  resizeObserver.observe(ta)
}

function syncTextarea() {
  observeTextarea()
  nextTick(measureScroll)
}

// 拖动滑块：按滑块可移动距离映射到文本域可滚动距离
function startThumbDrag(e) {
  const ta = textareaRef.value
  if (!ta || !scrollMetrics.value.scrollable || e.button !== 0) return
  e.preventDefault()
  dragging = true
  isDragging.value = true
  dragStartY = e.clientY
  dragStartScrollTop = ta.scrollTop
  window.addEventListener('pointermove', handleDragMove)
  window.addEventListener('pointerup', stopThumbDrag)
  window.addEventListener('pointercancel', stopThumbDrag)
}

function handleDragMove(e) {
  if (!dragging) return
  const ta = textareaRef.value
  if (!ta) return
  const { scrollHeight, clientHeight } = ta
  const trackHeight = Math.max(0, scrollbarRef.value?.clientHeight || clientHeight - TRACK_VERTICAL_INSET)
  const maxThumbTop = Math.max(1, trackHeight - scrollMetrics.value.thumbHeight)
  const maxScrollTop = Math.max(0, scrollHeight - clientHeight)
  const deltaScroll = ((e.clientY - dragStartY) / maxThumbTop) * maxScrollTop
  ta.scrollTop = Math.min(maxScrollTop, Math.max(0, dragStartScrollTop + deltaScroll))
  measureScroll()
}

function stopThumbDrag() {
  if (!dragging) return
  dragging = false
  isDragging.value = false
  window.removeEventListener('pointermove', handleDragMove)
  window.removeEventListener('pointerup', stopThumbDrag)
  window.removeEventListener('pointercancel', stopThumbDrag)
}

// 点击轨道空白处：让滑块中心跳到点击位置并同步滚动
function handleTrackPointerDown(e) {
  const ta = textareaRef.value
  const track = scrollbarRef.value
  if (!ta || !track || !scrollMetrics.value.scrollable || e.button !== 0) return
  e.preventDefault()
  const rect = track.getBoundingClientRect()
  const thumbHeight = scrollMetrics.value.thumbHeight
  const maxThumbTop = Math.max(1, rect.height - thumbHeight)
  const maxScrollTop = Math.max(0, ta.scrollHeight - ta.clientHeight)
  const targetThumbTop = Math.min(maxThumbTop, Math.max(0, e.clientY - rect.top - thumbHeight / 2))
  ta.scrollTop = (targetThumbTop / maxThumbTop) * maxScrollTop
  measureScroll()
}

watch(
  () => [props.modal.visible, props.modal.isBinary, props.modal.truncated, props.modal.path],
  () => syncTextarea(),
  { flush: 'post' }
)

watch(
  () => props.modal.content,
  () => scheduleMeasure(),
  { flush: 'post' }
)

onBeforeUnmount(() => {
  stopThumbDrag()
  if (resizeObserver) resizeObserver.disconnect()
  resizeObserver = null
  observedTextarea = null
  if (rafId) {
    cancelAnimationFrame(rafId)
    rafId = 0
  }
})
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

        <div v-if="!modal.isBinary" class="editor-textarea-wrap">
          <textarea
            ref="textareaRef"
            v-model="modal.content"
            class="remote-file-textarea"
            :class="{ 'truncated-preview': modal.truncated }"
            :readonly="modal.truncated"
            spellcheck="false"
            placeholder="文件内容为空"
            @scroll="measureScroll"
          ></textarea>

          <!-- 自定义滚动条：长文件也保持至少 48px 可抓滑块，支持按住拖动与点击轨道定位 -->
          <div
            ref="scrollbarRef"
            class="editor-scrollbar"
            :class="{ 'is-scrollable': scrollMetrics.scrollable, 'is-dragging': isDragging }"
            @pointerdown="handleTrackPointerDown"
          >
            <div
              class="editor-scrollbar-thumb"
              :style="{
                height: scrollMetrics.thumbHeight + 'px',
                transform: `translateY(${scrollMetrics.thumbTop}px)`,
              }"
              @pointerdown.stop="startThumbDrag"
            ></div>
          </div>
        </div>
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

.editor-textarea-wrap {
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: stretch;
  overflow: hidden;
}

.remote-file-textarea {
  flex: 1;
  min-width: 0;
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
  overflow: auto;
  overscroll-behavior: contain;
}

/* 隐藏原生纵向滚动条（width: 0），改用右侧自定义滚动条，长文件也保证滑块可抓取；横向滚动条保留 10px 并适配深色背景 */
.remote-file-textarea::-webkit-scrollbar {
  width: 0;
  height: 10px;
}

.remote-file-textarea::-webkit-scrollbar-track {
  background: rgba(255, 255, 255, 0.06);
  border-radius: 5px;
}

.remote-file-textarea::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.72);
  border-radius: 5px;
}

.remote-file-textarea::-webkit-scrollbar-thumb:hover {
  background: rgba(203, 213, 225, 0.92);
}

/* 自定义纵向滚动条：12px 轨道，滑块高度由 JS 计算（最小 48px），支持拖动与点击轨道定位 */
.editor-scrollbar {
  position: relative;
  flex-shrink: 0;
  width: 12px;
  margin: 8px 6px 8px 0;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.09);
  cursor: pointer;
  touch-action: none;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.15s ease;
}

.editor-scrollbar.is-scrollable {
  opacity: 1;
  pointer-events: auto;
}

.editor-scrollbar-thumb {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  border-radius: 6px;
  background: rgba(148, 163, 184, 0.72);
  cursor: grab;
  touch-action: none;
  transition: background-color 0.15s ease;
}

.editor-scrollbar-thumb:hover {
  background: rgba(203, 213, 225, 0.92);
}

.editor-scrollbar.is-dragging .editor-scrollbar-thumb,
.editor-scrollbar-thumb:active {
  background: #60a5fa;
  cursor: grabbing;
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
