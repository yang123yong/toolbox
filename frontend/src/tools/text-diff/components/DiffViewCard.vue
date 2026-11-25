<!-- 差异比对结果视口容器与增删统计卡片组件 -->
<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import SplitDiffTable from './SplitDiffTable.vue'
import UnifiedDiffTable from './UnifiedDiffTable.vue'
import { buildDisplayRows } from '../utils/textDiffHelpers.js'

const props = defineProps({
  result: {
    type: Object,
    default: null,
  },
  viewMode: {
    type: String,
    required: true,
  },
  onlyDiff: {
    type: Boolean,
    default: false,
  },
  diffError: {
    type: String,
    default: '',
  },
  hasPatch: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['copy-patch'])

const viewportRef = ref(null)
const activeHunk = ref(0)

const displayData = computed(() => {
  if (!props.result) return { rows: [], hunkCount: 0 }
  if (props.viewMode === 'split') {
    return buildDisplayRows(
      props.result.sideBySide || [],
      (row) => row.leftType !== 'normal' || row.rightType !== 'normal',
      props.onlyDiff,
      3
    )
  }
  return buildDisplayRows(
    props.result.unified || [],
    (line) => line.type !== 'equal',
    props.onlyDiff,
    3
  )
})

watch(
  () => [props.result, props.viewMode, props.onlyDiff],
  () => {
    activeHunk.value = 0
  }
)

function jumpHunk(delta) {
  const total = displayData.value.hunkCount
  if (total <= 0) return
  activeHunk.value = (activeHunk.value + delta + total) % total
  nextTick(() => {
    const vp = viewportRef.value
    if (!vp) return
    const target = vp.querySelector(`[data-hunk-idx="${activeHunk.value}"]`)
    if (target) {
      target.scrollIntoView({ block: 'center', behavior: 'smooth' })
    }
  })
}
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

        <div v-if="displayData.hunkCount > 0" class="hunk-nav-group">
          <button
            type="button"
            class="ghost small nav-hunk-btn"
            title="跳转到上一处差异"
            @click="jumpHunk(-1)"
          >
            <IconBase name="arrow-up" :size="12" />
            <span>上一处</span>
          </button>
          <span class="hunk-counter">{{ activeHunk + 1 }} / {{ displayData.hunkCount }}</span>
          <button
            type="button"
            class="ghost small nav-hunk-btn"
            title="跳转到下一处差异"
            @click="jumpHunk(1)"
          >
            <IconBase name="arrow-down" :size="12" />
            <span>下一处</span>
          </button>
        </div>

        <button
          v-if="hasPatch"
          type="button"
          class="ghost small nav-hunk-btn"
          title="复制标准 Unified Diff (.patch) 文本"
          @click="emit('copy-patch')"
        >
          <IconBase name="copy" :size="12" />
          <span>复制补丁</span>
        </button>
      </div>
      <div v-else class="stats-badges">
        <span class="text-dim">输入两段文本后自动实时计算差异</span>
      </div>
    </div>

    <div v-if="diffError" class="diff-error-banner">
      <IconBase name="alert-circle" :size="14" />
      <span>{{ diffError }}</span>
    </div>

    <div class="diff-body">
      <div
        v-if="result && displayData.rows.length > 0"
        ref="viewportRef"
        class="diff-viewport custom-scroll"
      >
        <!-- 1. 并排视图 (Side-by-Side) -->
        <SplitDiffTable
          v-if="viewMode === 'split'"
          :rows="displayData.rows"
          :active-hunk="activeHunk"
        />

        <!-- 2. 行内视图 (Unified) -->
        <UnifiedDiffTable
          v-else
          :rows="displayData.rows"
          :active-hunk="activeHunk"
        />
      </div>

      <div v-else-if="!diffError" class="empty-diff">
        <p>暂无差异对比内容，请在上方输入或点击“示例”按钮快速体验。</p>
      </div>
    </div>
  </div>
</template>
