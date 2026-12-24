<!-- LogViewerTool.vue: 大文件日志查看器主入口（工具栏 + 搜索栏 + 虚拟列表 + 搜索结果面板） -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
import LogToolbar from './components/LogToolbar.vue'
import LogSearchBar from './components/LogSearchBar.vue'
import LogLinesView from './components/LogLinesView.vue'
import LogSearchPanel from './components/LogSearchPanel.vue'
import { useLogViewer } from './composables/useLogViewer.js'
import './styles/log-viewer.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const {
  runner,
  pathInput,
  meta,
  encodingChoice,
  lines,
  loading,
  loadingOlder,
  errorMsg,
  follow,
  hasMoreBefore,
  limitReached,
  selectedNo,
  recentPaths,
  viewerRef,
  keyword,
  useRegex,
  caseSensitive,
  searching,
  searchDone,
  searchResults,
  searchHasMore,
  searchScanned,
  searchTotalBytes,
  showSearchPanel,
  searchLimitReached,
  lastMatchNo,
  selectFile,
  openFile,
  refresh,
  loadOlder,
  toggleFollow,
  setEncoding,
  startSearch,
  searchMore,
  clearSearch,
  closeSearchPanel,
  jumpToResult,
  backToTail,
  selectLine,
  copyLine,
} = useLogViewer()
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <template #toolbar>
      <LogToolbar
        v-model:path-input="pathInput"
        :meta="meta"
        :loading="loading"
        :follow="follow"
        :encoding-choice="encodingChoice"
        @encoding-change="setEncoding"
        @open="selectFile"
        @open-path="openFile"
        @refresh="refresh"
        @toggle-follow="toggleFollow"
      />
    </template>

    <div class="log-viewer-layout">
      <LogSearchBar
        v-if="meta"
        v-model:keyword="keyword"
        v-model:use-regex="useRegex"
        v-model:case-sensitive="caseSensitive"
        :searching="searching"
        :disabled="loading"
        @search="startSearch"
        @clear="clearSearch"
      />

      <div class="log-main">
        <LogLinesView
          ref="viewerRef"
          :lines="lines"
          :loading="loading"
          :loading-older="loadingOlder"
          :has-more-before="hasMoreBefore"
          :limit-reached="limitReached"
          :error-msg="errorMsg"
          :selected-no="selectedNo"
          :match-no="lastMatchNo"
          :keyword="keyword"
          :use-regex="useRegex"
          :case-sensitive="caseSensitive"
          :follow="follow"
          :has-meta="!!meta"
          :recent-paths="recentPaths"
          @load-older="loadOlder"
          @copy-line="copyLine"
          @select-line="selectLine"
          @select-file="selectFile"
          @open-path="openFile"
          @back-to-tail="backToTail"
        />

        <LogSearchPanel
          v-if="showSearchPanel && meta"
          :results="searchResults"
          :searching="searching"
          :done="searchDone"
          :has-more="searchHasMore"
          :limit-reached="searchLimitReached"
          :scanned="searchScanned"
          :total-bytes="searchTotalBytes"
          :keyword="keyword"
          :use-regex="useRegex"
          :case-sensitive="caseSensitive"
          :last-match-no="lastMatchNo"
          @jump="jumpToResult"
          @more="searchMore"
          @close="closeSearchPanel"
        />
      </div>
    </div>
  </ToolLayout>
</template>
