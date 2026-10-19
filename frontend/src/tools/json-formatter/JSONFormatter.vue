<!-- JSONFormatter.vue: JSON 格式化与交互树状视图主工具组件，支持左右双栏并排、层级折叠展开与即时语法分析 -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
import { useJsonFormatter } from './composables/useJsonFormatter.js'
import JsonToolbar from './components/JsonToolbar.vue'
import JsonInputPane from './components/JsonInputPane.vue'
import JsonTreePane from './components/JsonTreePane.vue'
import './styles/json-formatter.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const {
  runner,
  inputText,
  indent,
  viewMode,
  searchQuery,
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
    <!-- 顶部操作栏插槽 -->
    <template #toolbar>
      <JsonToolbar
        v-model:indent="indent"
        :is-valid="isValid"
        :parse-error="parseError"
        :stats="stats"
        :has-input="Boolean(inputText.trim())"
        @format="formatCode()"
        @compact="compactCode()"
        @escape="escapeString"
        @unescape="unescapeString"
        @sample="fillSample"
        @clear="clearAll"
      />
    </template>

    <!-- 主体左右双栏并排区域 -->
    <div class="json-formatter-container">
      <div class="json-dual-columns">
        <!-- 左侧列：JSON 原始输入与代码编辑 -->
        <JsonInputPane
          v-model="inputText"
          :is-valid="isValid"
          :parse-error="parseError"
          :stats="stats"
          @format="formatCode()"
          @clear="clearAll"
        />

        <!-- 右侧列：仿 Redis 的交互式 JSON 树状视图与格式化代码 -->
        <JsonTreePane
          v-model:view-mode="viewMode"
          v-model:search-query="searchQuery"
          :parsed-data="parsedData"
          :is-valid="isValid"
          :parse-error="parseError"
          :formatted-text="formattedText"
          :collapsed-paths="collapsedPaths"
          :has-input="Boolean(inputText.trim())"
          @toggle-path="togglePath"
          @expand-all="expandAll"
          @collapse-all="collapseAll"
          @sample="fillSample"
        />
      </div>
    </div>
  </ToolLayout>
</template>
