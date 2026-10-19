<!-- 差异比对结果视口容器与增删统计卡片组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import SplitDiffTable from './SplitDiffTable.vue'
import UnifiedDiffTable from './UnifiedDiffTable.vue'

defineProps({
  result: {
    type: Object,
    default: null,
  },
  viewMode: {
    type: String,
    required: true,
  },
})
</script>

<template>
  <div class="card-box results-card">
    <div class="card-head">
      <div class="card-title">
        <span class="card-icon">
          <IconBase name="split" :size="15" />
        </span>
        <span>差异对比视图</span>
      </div>

      <div v-if="result && result.stats" class="stats-badges">
        <span class="stat-badge add">+ {{ result.stats.additions }} 行新增</span>
        <span class="stat-badge del">- {{ result.stats.deletions }} 行删除</span>
        <span class="stat-badge same">{{ result.stats.unchanged }} 行相同</span>
      </div>
      <div v-else class="stats-badges">
        <span class="text-dim">输入两段文本后自动实时计算差异</span>
      </div>
    </div>

    <div class="diff-body">
      <div
        v-if="result && ((result.unified && result.unified.length > 0) || (result.sideBySide && result.sideBySide.length > 0))"
        class="diff-viewport custom-scroll"
      >
        <!-- 1. 并排视图 (Side-by-Side) -->
        <SplitDiffTable
          v-if="viewMode === 'split'"
          :side-by-side="result.sideBySide || []"
        />

        <!-- 2. 行内视图 (Unified) -->
        <UnifiedDiffTable
          v-else
          :unified="result.unified || []"
        />
      </div>

      <div v-else class="empty-diff">
        <p>暂无差异对比内容，请在上方输入或点击“示例”按钮快速体验。</p>
      </div>
    </div>
  </div>
</template>
