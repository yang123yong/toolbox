<script setup>
import { ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run } = useToolRunner('image-base64')
const { copy } = useClipboard()

const activeTab = ref('img2b64') // 'img2b64' | 'b642img'
const copyToast = ref('')

// Mode 1: Image to Base64
const imgFile = ref(null)
const imgPreview = ref('')
const imgFileName = ref('')
const imgFileSizeText = ref('')
const imgDimensions = ref('')
const imgMimeType = ref('')
const pureBase64 = ref('')
const dataUrl = ref('')
const htmlCode = ref('')
const cssCode = ref('')

// Mode 2: Base64 to Image
const b64Input = ref('')
const decodedPreview = ref('')
const decodedInfo = ref(null)
const decodeError = ref('')

function handleFileDrop(e) {
  const files = e.dataTransfer ? e.dataTransfer.files : e.target.files
  if (files && files[0]) {
    processImageFile(files[0])
  }
}

function handleFileSelect(e) {
  if (e.target.files && e.target.files[0]) {
    processImageFile(e.target.files[0])
  }
}

function processImageFile(file) {
  if (!file.type.startsWith('image/')) {
    runner.statusLevel = 'error'
    runner.statusText = '请选择有效的图片文件 (.png, .jpg, .gif, .webp, .svg等)'
    return
  }

  imgFile.value = file
  imgFileName.value = file.name
  imgMimeType.value = file.type || 'image/png'
  imgFileSizeText.value = formatBytes(file.size)

  const reader = new FileReader()
  reader.onload = (evt) => {
    const rawDataUrl = evt.target.result
    dataUrl.value = rawDataUrl
    imgPreview.value = rawDataUrl

    const idx = rawDataUrl.indexOf(';base64,')
    if (idx !== -1) {
      pureBase64.value = rawDataUrl.substring(idx + 8)
    } else {
      pureBase64.value = rawDataUrl
    }

    htmlCode.value = `<img src="${rawDataUrl}" alt="${file.name}" />`
    cssCode.value = `background-image: url("${rawDataUrl}");`

    // 获取图片尺寸
    const tempImg = new Image()
    tempImg.onload = () => {
      imgDimensions.value = `${tempImg.naturalWidth} × ${tempImg.naturalHeight} px`
    }
    tempImg.src = rawDataUrl

    runner.statusLevel = 'ok'
    runner.statusText = `图片已转换为 Base64 (大小: ${imgFileSizeText.value})`
  }

  reader.readAsDataURL(file)
}

async function parseB64ToImg() {
  decodeError.value = ''
  decodedPreview.value = ''
  decodedInfo.value = null

  if (!b64Input.value.trim()) {
    decodeError.value = '请输入 Base64 编码或 DataURL 字符串'
    return
  }

  runner.running = true
  runner.statusLevel = 'running'
  runner.statusText = '正在解析 Base64 并提取图片数据...'

  try {
    const res = await run({
      action: 'parse-base64',
      base64: b64Input.value.trim(),
    })

    if (res && res.isValid) {
      decodedInfo.value = res
      decodedPreview.value = res.dataUrl

      const tempImg = new Image()
      tempImg.onload = () => {
        if (decodedInfo.value) {
          decodedInfo.value.dimensions = `${tempImg.naturalWidth} × ${tempImg.naturalHeight} px`
        }
      }
      tempImg.src = res.dataUrl

      runner.running = false
      runner.statusLevel = 'ok'
      runner.statusText = `Base64 解析成功！图片大小: ${res.sizeText}`
    } else {
      decodeError.value = res?.errText || 'Base64 解析失败'
      runner.running = false
      runner.statusLevel = 'error'
      runner.statusText = decodeError.value
    }
  } catch (e) {
    decodeError.value = e?.message || String(e)
    runner.running = false
    runner.statusLevel = 'error'
    runner.statusText = `解析失败: ${decodeError.value}`
  }
}

function fillExampleB64() {
  b64Input.value = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAACAAAAAgCAYAAABzenr0AAAACXBIWXMAAAsTAAALEwEAmpwYAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAABMSURBVHgB7dKxDQAgDATAxP0n5Q1E0FGBGflI2p3b3B1f5x0A/lV2AAB/CgEAe0oBAHtKAQBsKQQA7CkFAOCfEgDAlkoAgE/1ACDXA851DxKylKvgAAAAAElFTkSuQmCC'
  parseB64ToImg()
}

function downloadDecodedImage() {
  if (!decodedPreview.value) return
  const link = document.createElement('a')
  link.href = decodedPreview.value
  const ext = (decodedInfo.value?.mimeType || 'image/png').split('/')[1] || 'png'
  link.download = `decoded_image_${Date.now()}.${ext}`
  link.click()
}

function formatBytes(bytes) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(2)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

async function handleCopy(text, label = '代码') {
  if (!text) return
  const ok = await copy(text)
  if (ok) {
    copyToast.value = `已成功复制 ${label} 到剪贴板`
    setTimeout(() => {
      copyToast.value = ''
    }, 1800)
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.statusLevel"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <template #toolbar>
      <div class="img-toolbar">
        <div class="tab-nav">
          <button
            :class="['tab-btn', { active: activeTab === 'img2b64' }]"
            type="button"
            @click="activeTab = 'img2b64'"
          >
            🖼️ 图片 ➔ Base64 编码
          </button>
          <button
            :class="['tab-btn', { active: activeTab === 'b642img' }]"
            type="button"
            @click="activeTab = 'b642img'"
          >
            🔤 Base64 ➔ 图片还原与下载
          </button>
        </div>
      </div>
    </template>

    <div class="img-container">
      <!-- Toast 提示 -->
      <transition name="toast-fade">
        <div v-if="copyToast" class="copy-toast-tip">
          ✓ {{ copyToast }}
        </div>
      </transition>

      <!-- TAB 1: 图片 -> Base64 -->
      <div v-if="activeTab === 'img2b64'" class="tab-pane">
        <div
          class="drop-zone"
          @dragover.prevent
          @drop.prevent="handleFileDrop"
          @click="$refs.fileInput.click()"
        >
          <input
            ref="fileInput"
            type="file"
            accept="image/*"
            class="file-input-hidden"
            @change="handleFileSelect"
          />
          <div class="drop-icon">📁</div>
          <div class="drop-text">点击选择本地图片 或 将图片拖拽至此处</div>
          <div class="drop-sub">支持 PNG, JPG, JPEG, GIF, WEBP, SVG, ICO 等常见图片格式</div>
        </div>

        <!-- 图片转换结果面板 -->
        <div v-if="dataUrl" class="card-box">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">📊</span>
              <span>图片文件信息与预览</span>
            </div>
            <div class="file-tags">
              <span class="tag-badge">{{ imgFileName }}</span>
              <span class="tag-badge">{{ imgFileSizeText }}</span>
              <span class="tag-badge" v-if="imgDimensions">{{ imgDimensions }}</span>
              <span class="tag-badge mime">{{ imgMimeType }}</span>
            </div>
          </div>

          <div class="card-body row-layout">
            <!-- 预览视窗 -->
            <div class="preview-box">
              <img :src="imgPreview" alt="Preview" class="preview-img" />
            </div>

            <!-- 代码及 Base64 文本框 -->
            <div class="code-outputs">
              <div class="output-item">
                <div class="output-head">
                  <span>Data URL (标准语法: data:image/...;base64,...)</span>
                  <button class="copy-btn" type="button" @click="handleCopy(dataUrl, 'Data URL')">复制 DataURL</button>
                </div>
                <textarea class="code-textarea" readonly :value="dataUrl" rows="3"></textarea>
              </div>

              <div class="output-item">
                <div class="output-head">
                  <span>HTML &lt;img&gt; 标签代码</span>
                  <button class="copy-btn" type="button" @click="handleCopy(htmlCode, 'HTML 代码')">复制 HTML</button>
                </div>
                <input type="text" class="code-input font-mono" readonly :value="htmlCode" />
              </div>

              <div class="output-item">
                <div class="output-head">
                  <span>CSS background-image 属性代码</span>
                  <button class="copy-btn" type="button" @click="handleCopy(cssCode, 'CSS 代码')">复制 CSS</button>
                </div>
                <input type="text" class="code-input font-mono" readonly :value="cssCode" />
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 2: Base64 -> 图片还原 -->
      <div v-else-if="activeTab === 'b642img'" class="tab-pane">
        <div class="card-box">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">🔤</span>
              <span>输入 Base64 编码或 DataURL 字符串</span>
            </div>
            <div class="preset-btns">
              <button class="ghost small" type="button" @click="fillExampleB64">填入示例 Base64</button>
              <button class="ghost small" type="button" @click="b64Input = ''; decodedPreview = ''; decodedInfo = null">清空</button>
            </div>
          </div>

          <div class="card-body">
            <textarea
              v-model="b64Input"
              class="b64-textarea"
              placeholder="请输入 Base64 编码（如 data:image/png;base64,... 或纯 Base64 字符串）..."
              rows="4"
            ></textarea>

            <div class="action-bar">
              <button class="btn-primary" type="button" :disabled="runner.running" @click="parseB64ToImg">
                🔍 还原预览图片
              </button>
            </div>

            <div v-if="decodeError" class="error-tip">
              ⚠️ {{ decodeError }}
            </div>
          </div>
        </div>

        <!-- 解码后的图片预览与下载面板 -->
        <div v-if="decodedPreview && decodedInfo" class="card-box">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">🖼️</span>
              <span>图片还原成功</span>
            </div>
            <div class="info-actions">
              <button class="btn-download" type="button" @click="downloadDecodedImage">
                💾 下载保存图片
              </button>
            </div>
          </div>

          <div class="card-body row-layout">
            <div class="preview-box">
              <img :src="decodedPreview" alt="Decoded Image" class="preview-img" />
            </div>

            <div class="decoded-meta">
              <div class="meta-row">
                <span class="meta-label">MIME 类型：</span>
                <span class="meta-val font-mono highlight">{{ decodedInfo.mimeType }}</span>
              </div>
              <div class="meta-row">
                <span class="meta-label">文件大小：</span>
                <span class="meta-val font-mono">{{ decodedInfo.sizeText }}</span>
              </div>
              <div class="meta-row" v-if="decodedInfo.dimensions">
                <span class="meta-label">图片尺寸：</span>
                <span class="meta-val font-mono">{{ decodedInfo.dimensions }}</span>
              </div>

              <div class="meta-actions">
                <button class="ghost small" type="button" @click="handleCopy(decodedInfo.dataUrl, 'DataURL')">
                  复制 DataURL
                </button>
                <button class="ghost small" type="button" @click="handleCopy(decodedInfo.pureBase64, '纯 Base64')">
                  复制纯 Base64
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.img-toolbar {
  display: flex;
  align-items: center;
  width: 100%;
}

.tab-nav {
  display: flex;
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border-color, #2a384b);
  border-radius: 6px;
  padding: 2px;
}

.tab-btn {
  background: transparent;
  border: none;
  color: var(--text-dim, #94a3b8);
  padding: 6px 16px;
  font-size: 13px;
  cursor: pointer;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.tab-btn.active {
  background: #1890ff;
  color: #ffffff;
  font-weight: 600;
}

.img-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 12px;
  position: relative;
}

.drop-zone {
  background: var(--bg-card, #16202c);
  border: 2px dashed var(--border-color, #2d3e52);
  border-radius: 10px;
  padding: 36px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.drop-zone:hover {
  border-color: #38bdf8;
  background: rgba(56, 189, 248, 0.04);
}

.file-input-hidden {
  display: none;
}

.drop-icon {
  font-size: 36px;
}

.drop-text {
  font-size: 15px;
  font-weight: 600;
  color: var(--text);
}

.drop-sub {
  font-size: 12px;
  color: var(--text-dim);
  font-weight: 500;
}

.card-box {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.card-head {
  padding: 12px 16px;
  background: var(--bg-header);
  border-bottom: 1px solid var(--border);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
}

.card-icon { font-size: 16px; }

.file-tags {
  display: flex;
  gap: 6px;
}

.tag-badge {
  background: var(--code-bg);
  border: 1px solid var(--border);
  color: var(--text);
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}
.tag-badge.mime {
  background: rgba(37, 99, 235, 0.12);
  color: var(--accent);
  border-color: rgba(37, 99, 235, 0.3);
  font-weight: 600;
}

.card-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.card-body.row-layout {
  display: grid;
  grid-template-columns: 200px 1fr;
  gap: 16px;
}

.preview-box {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 160px;
  background-image: radial-gradient(var(--border) 1px, transparent 1px);
  background-size: 12px 12px;
}

.preview-img {
  max-width: 100%;
  max-height: 180px;
  object-fit: contain;
  border-radius: 4px;
}

.code-outputs {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.output-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.output-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  color: var(--text-dim);
  font-weight: 500;
}

.code-textarea, .code-input, .b64-textarea {
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--code-color, #047857);
  font-size: 12.5px;
  padding: 8px;
  border-radius: 6px;
  box-sizing: border-box;
  font-family: Consolas, Monaco, monospace;
  outline: none;
  resize: vertical;
}

.code-input {
  height: 32px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.b64-textarea {
  color: var(--text);
}

.b64-textarea:focus {
  border-color: var(--accent);
}

.action-bar {
  display: flex;
  justify-content: flex-end;
}

.btn-primary {
  background: var(--accent);
  color: var(--btn-text);
  border: none;
  padding: 6px 18px;
  border-radius: 6px;
  font-weight: 600;
  font-size: 13px;
  cursor: pointer;
  box-shadow: 0 2px 6px rgba(37, 99, 235, 0.3);
  transition: all 0.2s ease;
}

.btn-download {
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #fff;
  border: none;
  padding: 5px 14px;
  border-radius: 6px;
  font-weight: 600;
  font-size: 13px;
  cursor: pointer;
  box-shadow: 0 2px 6px rgba(16, 185, 129, 0.3);
}

.decoded-meta {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.meta-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.meta-label { color: var(--text-dim); }
.meta-val { color: var(--text); font-weight: 500; }
.meta-val.highlight { color: var(--accent); font-weight: 600; }

.meta-actions {
  display: flex;
  gap: 8px;
  margin-top: 10px;
}

.copy-btn {
  background: transparent;
  border: 1px solid var(--border);
  color: var(--accent);
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.copy-btn:hover {
  background: var(--bg-elevated);
  border-color: var(--accent);
}

.error-tip {
  background: rgba(239, 68, 68, 0.15);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #ef4444;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 13px;
}

.copy-toast-tip {
  position: absolute;
  top: 0;
  right: 12px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.4);
  z-index: 2500;
}

.toast-fade-enter-active, .toast-fade-leave-active {
  transition: all 0.3s ease;
}
.toast-fade-enter-from, .toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-12px);
}
</style>
