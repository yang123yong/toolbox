<!-- QrcodeTool.vue: 二维码生成与解析工具主界面（纯前端离线执行） -->
<script setup>
import { inject, onMounted, onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import SendToMenu from '@/components/SendToMenu.vue'
import { sendToTool } from '@/composables/useToolLink.js'
import { useToolActive } from '@/composables/useToolActive.js'
import { useQrcode } from './composables/useQrcode.js'
import { QR_ECC_OPTIONS, QR_SIZE_OPTIONS } from './utils/qrHelpers.js'
import './styles/qrcode.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const openTool = inject('openTool', null)
const isToolActive = useToolActive('qrcode')
const {
  runner,
  activeTab,
  gen,
  dec,
  generate,
  clearGenerate,
  decodeFile,
  clearDecoded,
  copyText,
  downloadQr,
} = useQrcode()

const fileInputRef = ref(null)
const isDragging = ref(false)

const sendTargets = [
  { id: 'text-diff', name: '文本对比', icon: 'text' },
  { id: 'quick-notepad', name: '随手记', icon: 'file' },
]

function handleSendTo(toolId) {
  if (!dec.result) return
  sendToTool(toolId, dec.result, { label: '二维码解析' })
  if (openTool) openTool(toolId)
}

function triggerFileInput() {
  fileInputRef.value?.click()
}

function handleFileSelect(e) {
  const file = e.target.files?.[0]
  if (file) decodeFile(file)
  e.target.value = ''
}

function handleDragOver() {
  isDragging.value = true
}

function handleDragLeave(e) {
  if (e.relatedTarget && e.currentTarget.contains(e.relatedTarget)) return
  isDragging.value = false
}

function handleDrop(e) {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) decodeFile(file)
}

function handlePaste(e) {
  if (!isToolActive.value || activeTab.value !== 'decode') return
  const items = e.clipboardData?.items
  if (!items) return
  for (const item of items) {
    if (item.kind === 'file' && item.type.startsWith('image/')) {
      const file = item.getAsFile()
      if (file) {
        e.preventDefault()
        decodeFile(file)
        return
      }
    }
  }
}

onMounted(() => {
  window.addEventListener('paste', handlePaste)
})

onUnmounted(() => {
  window.removeEventListener('paste', handlePaste)
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText || '就绪'"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    :output-text="activeTab === 'generate' ? gen.text : dec.result"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <template #toolbar>
      <div class="qr-tab-nav">
        <button
          type="button"
          class="qr-tab-btn"
          :class="{ active: activeTab === 'generate' }"
          @click="activeTab = 'generate'"
        >
          <IconBase name="qrcode" :size="14" />
          <span>生成二维码</span>
        </button>
        <button
          type="button"
          class="qr-tab-btn"
          :class="{ active: activeTab === 'decode' }"
          @click="activeTab = 'decode'"
        >
          <IconBase name="search" :size="14" />
          <span>解析二维码</span>
        </button>
      </div>
    </template>

    <div class="qr-tool-body">
      <!-- 生成二维码面板 -->
      <section v-if="activeTab === 'generate'" class="qr-card">
        <div class="qr-card-head">
          <span class="qr-card-title">输入内容</span>
          <button
            v-if="gen.text || gen.dataUrl"
            type="button"
            class="qr-btn ghost"
            @click="clearGenerate"
          >
            清空
          </button>
        </div>

        <textarea
          v-model="gen.text"
          class="qr-textarea font-mono"
          rows="4"
          placeholder="输入文本、网址、WiFi 配置等任意内容..."
          spellcheck="false"
        ></textarea>

        <div class="qr-options-grid">
          <label class="qr-field">
            <span>尺寸</span>
            <select v-model.number="gen.size" class="qr-select">
              <option v-for="size in QR_SIZE_OPTIONS" :key="size" :value="size">
                {{ size }} × {{ size }} px
              </option>
            </select>
          </label>

          <label class="qr-field">
            <span>纠错等级</span>
            <select v-model="gen.ecc" class="qr-select">
              <option v-for="level in QR_ECC_OPTIONS" :key="level" :value="level">
                {{ level }}（{{ level === 'L' ? '7%' : level === 'M' ? '15%' : level === 'Q' ? '25%' : '30%' }}）
              </option>
            </select>
          </label>

          <label class="qr-field">
            <span>边距</span>
            <input v-model.number="gen.margin" type="number" min="0" max="10" class="qr-input" />
          </label>

          <label class="qr-field">
            <span>前景色</span>
            <input v-model="gen.dark" type="color" class="qr-color" />
          </label>

          <label class="qr-field">
            <span>背景色</span>
            <input v-model="gen.light" type="color" class="qr-color" />
          </label>
        </div>

        <div class="qr-actions">
          <button
            type="button"
            class="qr-btn primary"
            :disabled="gen.generating || !gen.text.trim()"
            @click="generate"
          >
            <IconBase name="qrcode" :size="14" />
            <span>{{ gen.generating ? '正在生成...' : '生成二维码' }}</span>
          </button>
        </div>

        <div v-if="gen.error" class="qr-error">
          <IconBase name="alert-circle" :size="14" />
          <span>{{ gen.error }}</span>
        </div>

        <div v-if="gen.dataUrl" class="qr-result-card">
          <div class="qr-preview-box">
            <img :src="gen.dataUrl" alt="生成的二维码" class="qr-image" />
          </div>
          <div class="qr-result-actions">
            <button type="button" class="qr-btn primary" @click="downloadQr">
              <IconBase name="download" :size="14" />
              <span>下载 PNG</span>
            </button>
            <button type="button" class="qr-btn ghost" @click="copyText(gen.text, '已复制二维码内容')">
              <IconBase name="copy" :size="14" />
              <span>复制内容</span>
            </button>
          </div>
        </div>
      </section>

      <!-- 解析二维码面板 -->
      <section v-else class="qr-card">
        <div class="qr-card-head">
          <span class="qr-card-title">选择或粘贴二维码图片</span>
          <button
            v-if="dec.previewUrl || dec.result || dec.error"
            type="button"
            class="qr-btn ghost"
            @click="clearDecoded"
          >
            清空
          </button>
        </div>

        <input
          ref="fileInputRef"
          type="file"
          accept="image/*"
          class="qr-file-input"
          @change="handleFileSelect"
        />

        <div
          class="qr-dropzone"
          :class="{ 'is-dragging': isDragging, 'is-busy': dec.decoding }"
          @click="triggerFileInput"
          @dragover.prevent="handleDragOver"
          @dragleave.prevent="handleDragLeave"
          @drop.prevent="handleDrop"
        >
          <IconBase name="image" :size="30" class="qr-dropzone-icon" />
          <p class="qr-dropzone-main">
            {{ dec.decoding ? '正在识别二维码...' : '点击选择图片、拖拽到此处，或按 Ctrl+V 粘贴图片' }}
          </p>
          <p class="qr-dropzone-sub">支持 PNG / JPG / WEBP / BMP / GIF，单张不超过 10 MB</p>
        </div>

        <div v-if="dec.previewUrl" class="qr-preview-row">
          <img :src="dec.previewUrl" :alt="dec.fileName || '二维码图片预览'" class="qr-preview-thumb" />
          <div class="qr-preview-meta">
            <span class="qr-preview-name" :title="dec.fileName">{{ dec.fileName }}</span>
            <span class="qr-preview-tip">已载入图片，自动识别中</span>
          </div>
        </div>

        <div v-if="dec.error" class="qr-error">
          <IconBase name="alert-circle" :size="14" />
          <span>{{ dec.error }}</span>
        </div>

        <div v-if="dec.result" class="qr-result-card qr-decode-result">
          <div class="qr-result-head">
            <span class="qr-card-title">识别结果</span>
            <div class="qr-result-head-actions">
              <SendToMenu
                :items="sendTargets"
                title="将识别结果发送到其他工具"
                @select="handleSendTo"
              />
              <button type="button" class="qr-btn ghost" @click="copyText(dec.result, '已复制识别结果')">
                <IconBase name="copy" :size="13" />
                <span>复制</span>
              </button>
            </div>
          </div>
          <textarea
            class="qr-textarea qr-result-text font-mono"
            readonly
            rows="4"
            :value="dec.result"
          ></textarea>
        </div>
      </section>
    </div>
  </ToolLayout>
</template>
