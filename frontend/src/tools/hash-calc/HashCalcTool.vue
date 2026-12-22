<!-- Hash 计算器主入口组件（文本与文件哈希摘要计算、加盐与一致性校验） -->
<script setup>
import { inject, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import SendToMenu from '@/components/SendToMenu.vue'
import { sendToTool } from '@/composables/useToolLink.js'
import { useHashCalcState } from './composables/useHashCalcState.js'
import HashToolbar from './components/HashToolbar.vue'
import HashTextPanel from './components/HashTextPanel.vue'
import HashFilePanel from './components/HashFilePanel.vue'
import HashCompareBar from './components/HashCompareBar.vue'
import HashResultsList from './components/HashResultsList.vue'
import './styles/hash-calc.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

defineEmits(['back', 'open-doc'])

const {
  runner,
  copiedKey,
  copyHash,
  activeTab,
  isUppercase,
  compareInput,
  textState,
  fileState,
  currentResult,
  matchInfo,
  allSummaryText,
  clearTextState,
  selectLocalFile,
  calcDroppedFile,
  calcFileHash,
  clearFileState,
  formatHash,
  checkMatch,
} = useHashCalcState()

const openTool = inject('openTool', null)

// 发送到其他工具
const sendTargets = [
  { id: 'quick-notepad', name: '随手记', icon: 'file' },
  { id: 'text-diff', name: '文本对比', icon: 'text' },
]

function handleSendTo(toolId) {
  if (!allSummaryText.value) return
  sendToTool(toolId, allSummaryText.value, { label: '哈希摘要' })
  if (openTool) openTool(toolId)
}

// 拖拽文件到任意面板直接计算哈希
const isDragOver = ref(false)

function handleDragLeave(e) {
  if (e.relatedTarget && e.currentTarget.contains(e.relatedTarget)) return
  isDragOver.value = false
}

async function handleDropFile(e) {
  isDragOver.value = false
  const file = e.dataTransfer?.files?.[0]
  if (!file) return
  await calcDroppedFile(file)
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    :output-text="allSummaryText"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <!-- 顶栏插槽：文本/文件 Tab 切换与大写 Hex 开关 -->
    <template #toolbar>
      <HashToolbar
        v-model:active-tab="activeTab"
        v-model:is-uppercase="isUppercase"
      />
      <SendToMenu
        :items="sendTargets"
        :disabled="!allSummaryText"
        title="将哈希摘要发送到其他工具"
        @select="handleSendTo"
      />
    </template>

    <div
      class="hash-calc-content"
      @dragover.prevent="isDragOver = true"
      @dragleave.prevent="handleDragLeave"
      @drop.prevent="handleDropFile"
    >
      <div v-if="isDragOver" class="drop-file-overlay">
        <span>松开鼠标，计算该文件的哈希摘要</span>
      </div>

      <!-- 1. 文本哈希面板 -->
      <HashTextPanel
        v-if="activeTab === 'text'"
        :text-state="textState"
        @clear="clearTextState"
      />

      <!-- 2. 文件哈希面板 -->
      <HashFilePanel
        v-else
        :file-state="fileState"
        @select-file="selectLocalFile"
        @calc-hash="calcFileHash"
        @clear="clearFileState"
      />

      <!-- 3. 哈希一致性校验比对栏 -->
      <HashCompareBar
        v-model="compareInput"
        :match-info="matchInfo"
      />

      <!-- 4. 哈希结果展示列表 -->
      <HashResultsList
        v-if="currentResult"
        :result="currentResult"
        :format-hash="formatHash"
        :check-match="checkMatch"
        :copied-key="copiedKey"
        :is-hmac="activeTab === 'text' && textState.saltPos === 'hmac'"
        @copy="copyHash"
      />

      <div v-else class="empty-placeholder">
        <p v-if="activeTab === 'file' && !fileState.loading">请选择本地文件并点击“计算哈希”</p>
      </div>
    </div>
  </ToolLayout>
</template>
