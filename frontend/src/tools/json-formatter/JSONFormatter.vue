<!-- JSONFormatter.vue: JSON 格式化与交互树状视图主工具组件，支持单框直操模式、层级折叠展开与即时语法分析 -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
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
  formattedText,
  stats,
  togglePath,
  expandAll,
  collapseAll,
  formatCode,
  compactCode,
  escapeString,
  unescapeString,
  fillSample,
  clearAll,
} = useJsonFormatter()

// 复制 JSON 文本到系统剪贴板
async function handleCopyJson() {
  const content = formattedText.value || inputText.value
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
    :output-text="formattedText"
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
        @escape="escapeString"
        @unescape="unescapeString"
        @expand-all="expandAll"
        @collapse-all="collapseAll"
        @copy="handleCopyJson"
        @sample="fillSample"
        @clear="clearAll"
      />
    </template>

    <!-- 主体单框画布区域：不分原始文本与右侧列，单个工作区直接对其进行各种操作 -->
    <div class="json-formatter-container">
      <JsonEditorCanvas
        v-model="inputText"
        :view-mode="viewMode"
        :parsed-data="parsedData"
        :is-valid="isValid"
        :parse-error="parseError"
        :collapsed-paths="collapsedPaths"
        :search-query="searchQuery"
        :active-match-path="activeMatchPath"
        :has-input="Boolean(inputText.trim())"
        @update:view-mode="viewMode = $event"
        @toggle-path="togglePath"
        @copy="handleCopyNode"
        @sample="fillSample"
        @format="formatCode()"
      />
    </div>
  </ToolLayout>
</template>
