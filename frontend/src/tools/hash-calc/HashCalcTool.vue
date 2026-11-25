<!-- Hash 计算器主入口组件（文本与文件哈希摘要计算、加盐与一致性校验） -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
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
  calcFileHash,
  clearFileState,
  formatHash,
  checkMatch,
} = useHashCalcState()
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
    </template>

    <div class="hash-calc-content">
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
