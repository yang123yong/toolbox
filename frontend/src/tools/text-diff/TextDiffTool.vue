<!-- 文本差异比对工具主入口组件（支持并排/行内比对、忽略空白大小写与统计分析） -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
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

    <div class="diff-tool-layout">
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
