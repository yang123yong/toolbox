<!-- JSONFormatter.vue: JSON 格式化与交互树状视图主工具组件，支持单框直操模式、层级折叠展开与即时语法分析 -->
<script setup>
import { inject, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import SendToMenu from '@/components/SendToMenu.vue'
import { sendToTool } from '@/composables/useToolLink.js'
import { useJsonFormatter } from './composables/useJsonFormatter.js'
import JsonToolbar from './components/JsonToolbar.vue'
import JsonEditorCanvas from './components/JsonEditorCanvas.vue'
import { useToast } from '@/composables/useToast.js'
import './styles/json-formatter.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])
const { showToast } = useToast()
const openTool = inject('openTool', null)

// 发送到其他工具
const sendTargets = [
  { id: 'text-diff', name: '文本对比', icon: 'text' },
  { id: 'quick-notepad', name: '随手记', icon: 'file' },
]

function handleSendTo(toolId) {
  const content = inputText.value || formattedText.value
  if (!content.trim()) {
    showToast('暂无可发送的 JSON 内容', 'warning', 1500)
    return
  }
  sendToTool(toolId, content, { label: 'JSON 格式化' })
  if (openTool) openTool(toolId)
}

// 拖拽文件直接载入 JSON 文本（限制 10 MB，避免大文件阻塞渲染）
const MAX_DROP_FILE_SIZE = 10 * 1024 * 1024
const isDragOver = ref(false)

function handleDragLeave(e) {
  if (e.relatedTarget && e.currentTarget.contains(e.relatedTarget)) return
  isDragOver.value = false
}

async function handleDropFile(e) {
  isDragOver.value = false
  const file = e.dataTransfer?.files?.[0]
  if (!file) return
  if (file.size > MAX_DROP_FILE_SIZE) {
    showToast(`文件超过 10 MB（${(file.size / 1024 / 1024).toFixed(1)} MB），暂不支持拖拽载入`, 'error')
    return
  }
  try {
    const text = await file.text()
    inputText.value = text
    let isJson = false
    try {
      if (text.trim()) {
        JSON.parse(text)
        isJson = true
      }
    } catch {
      isJson = false
    }
    if (isJson) {
      await formatCode()
    }
    showToast(`已载入 ${file.name}`, 'success', 1500)
  } catch (err) {
    showToast(`读取文件失败: ${err?.message || err}`, 'error')
  }
}

const {
  runner,
  inputText,
  indent,
  viewMode,
  searchQuery,
  currentMatchIndex,
  searchMatches,
  activeMatchPath,
  nextMatch,
  prevMatch,
  collapsedPaths,
  isValid,
  parsedData,
  parseError,
  hasLargeInteger,
  formattedText,
  stats,
  togglePath,
  expandAll,
  collapseAll,
  formatCode,
  compactCode,
  sortKeysCode,
  repairCode,
  escapeString,
  unescapeString,
  fillSample,
  clearAll,
} = useJsonFormatter()

// 复制当前工作区中的 JSON 文本到系统剪贴板
async function handleCopyJson() {
  const content = inputText.value || formattedText.value
  if (!content.trim()) {
    showToast('暂无内容可复制', 'warning', 1500)
    return
  }
  try {
    await navigator.clipboard.writeText(content)
    showToast('已复制 JSON 内容到剪贴板', 'success', 1500)
  } catch {
    showToast('复制失败，请手动选取复制', 'error')
  }
}

// 复制树节点局部内容或路径
async function handleCopyNode(val, msg) {
  try {
    await navigator.clipboard.writeText(String(val))
    showToast(msg || '已复制到剪贴板', 'success', 1200)
  } catch {
    showToast('复制失败', 'error')
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText || '就绪'"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    :output-text="inputText || formattedText"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <!-- 顶部统一操作栏插槽 -->
    <template #toolbar>
      <JsonToolbar
        v-model:view-mode="viewMode"
        v-model:indent="indent"
        v-model:search-query="searchQuery"
        :search-matches="searchMatches"
        :current-match-index="currentMatchIndex"
        :is-valid="isValid"
        :parse-error="parseError"
        :stats="stats"
        :has-input="Boolean(inputText.trim())"
        @next-match="nextMatch"
        @prev-match="prevMatch"
        @format="formatCode()"
        @compact="compactCode()"
        @sort-keys="sortKeysCode"
        @repair="repairCode"
        @escape="escapeString"
        @unescape="unescapeString"
        @expand-all="expandAll"
        @collapse-all="collapseAll"
        @copy="handleCopyJson"
        @sample="fillSample"
        @clear="clearAll"
      >
        <template #extra>
          <SendToMenu
            :items="sendTargets"
            :disabled="!inputText.trim()"
            title="将当前 JSON 内容发送到其他工具"
            @select="handleSendTo"
          />
        </template>
      </JsonToolbar>
    </template>

    <!-- 主体单框画布区域：不分原始文本与右侧列，单个工作区直接对其进行各种操作 -->
    <div
      class="json-formatter-container"
      @dragover.prevent="isDragOver = true"
      @dragleave.prevent="handleDragLeave"
      @drop.prevent="handleDropFile"
    >
      <div v-if="isDragOver" class="drop-file-overlay">
        <span>松开鼠标，载入 JSON 文件</span>
      </div>
      <JsonEditorCanvas
        v-model="inputText"
        :view-mode="viewMode"
        :indent="indent"
        :parsed-data="parsedData"
        :is-valid="isValid"
        :parse-error="parseError"
        :has-large-integer="hasLargeInteger"
        :collapsed-paths="collapsedPaths"
        :search-query="searchQuery"
        :active-match-path="activeMatchPath"
        :has-input="Boolean(inputText.trim())"
        @update:view-mode="viewMode = $event"
        @toggle-path="togglePath"
        @copy="handleCopyNode"
        @sample="fillSample"
        @format="formatCode()"
        @repair="repairCode"
      />
    </div>
  </ToolLayout>
</template>
