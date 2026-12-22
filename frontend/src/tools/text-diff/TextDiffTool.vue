<!-- 文本差异比对工具主入口组件（支持并排/行内比对、忽略空白大小写与统计分析） -->
<script setup>
import { onMounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToast } from '@/composables/useToast.js'
import { consumeToolLink, pendingLink } from '@/composables/useToolLink.js'
import { useTextDiff } from './composables/useTextDiff.js'
import DiffToolbar from './components/DiffToolbar.vue'
import DiffInputCards from './components/DiffInputCards.vue'
import DiffViewCard from './components/DiffViewCard.vue'
import './styles/text-diff.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

defineEmits(['back', 'open-doc'])

const {
  runner,
  viewMode,
  showInput,
  onlyDiff,
  diffError,
  state,
  diffSummaryText,
  unifiedPatchText,
  loadSample,
  swapTexts,
  clearAll,
  copyUnifiedPatch,
} = useTextDiff()

const { showToast } = useToast()

// 接收其他工具「发送到」的内容，填入左侧原文
function receiveToolLink() {
  const link = consumeToolLink('text-diff')
  if (!link) return
  state.original = link.text
  showToast(`已接收来自「${link.label || '其他工具'}」的内容到左侧文本`, 'success', 1800)
}

watch(pendingLink, (link) => {
  if (link?.toolId === 'text-diff') receiveToolLink()
})

onMounted(() => {
  receiveToolLink()
})

// 拖拽打开文件：1 个文件填入左侧原文，2 个文件依次填入原文/对比文本
const MAX_DIFF_FILE_SIZE = 5 * 1024 * 1024
const isDragOver = ref(false)

function handleDragLeave(e) {
  if (e.relatedTarget && e.currentTarget.contains(e.relatedTarget)) return
  isDragOver.value = false
}

async function handleDropFiles(e) {
  isDragOver.value = false
  const files = Array.from(e.dataTransfer?.files || []).slice(0, 2)
  if (files.length === 0) return
  const loaded = []
  for (const file of files) {
    if (file.size > MAX_DIFF_FILE_SIZE) {
      showToast(`文件 ${file.name} 超过 5 MB，暂不支持拖拽载入`, 'error')
      continue
    }
    try {
      loaded.push({ name: file.name, text: await file.text() })
    } catch (err) {
      showToast(`读取 ${file.name} 失败: ${err?.message || err}`, 'error')
    }
  }
  if (loaded.length === 0) return
  if (loaded.length === 1) {
    state.original = loaded[0].text
    showToast(`已将 ${loaded[0].name} 载入左侧文本`, 'success', 1500)
  } else {
    state.original = loaded[0].text
    state.modified = loaded[1].text
    showToast(`已载入 ${loaded[0].name} 与 ${loaded[1].name}`, 'success', 1500)
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    :output-text="diffSummaryText"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <!-- 顶栏插槽：分栏并排/行内切换、忽略选项与操作按钮 -->
    <template #toolbar>
      <DiffToolbar
        v-model:view-mode="viewMode"
        v-model:show-input="showInput"
        v-model:only-diff="onlyDiff"
        :state="state"
        @swap="swapTexts"
        @sample="loadSample"
        @clear="clearAll"
      />
    </template>

    <div
      class="diff-tool-layout"
      @dragover.prevent="isDragOver = true"
      @dragleave.prevent="handleDragLeave"
      @drop.prevent="handleDropFiles"
    >
      <div v-if="isDragOver" class="drop-file-overlay">
        <span>松开鼠标：拖入 1 个文件载入左侧，2 个文件依次载入左右两侧</span>
      </div>

      <!-- 双栏文本输入区（可折叠） -->
      <DiffInputCards
        v-show="showInput"
        :state="state"
      />

      <!-- 统计指标与差异视窗卡片 -->
      <DiffViewCard
        :result="state.result"
        :view-mode="viewMode"
        :only-diff="onlyDiff"
        :diff-error="diffError"
        :has-patch="Boolean(unifiedPatchText)"
        @copy-patch="copyUnifiedPatch"
      />
    </div>
  </ToolLayout>
</template>
