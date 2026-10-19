<!-- 多算法哈希计算结果行列表与一键复制组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { HASH_ALGORITHMS } from '../composables/useHashCalcState.js'

defineProps({
  result: {
    type: Object,
    default: null,
  },
  formatHash: {
    type: Function,
    required: true,
  },
  checkMatch: {
    type: Function,
    required: true,
  },
  copied: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['copy'])
</script>

<template>
  <div v-if="result" class="hash-results-list">
    <div
      v-for="algo in HASH_ALGORITHMS"
      :key="algo.key"
      class="hash-item-row"
      :class="{ matched: checkMatch(result[algo.key]) }"
    >
      <div class="algo-col">
        <span class="algo-name">{{ algo.name }}</span>
        <span class="algo-bits">{{ algo.bits }}</span>
      </div>

      <div class="value-col">
        <span class="hash-mono">
          {{ formatHash(result[algo.key]) }}
        </span>
      </div>

      <div class="action-col">
        <button
          class="ghost small"
          type="button"
          title="复制此哈希值"
          @click="emit('copy', formatHash(result[algo.key]))"
        >
          <IconBase :name="copied ? 'check' : 'copy'" :size="13" />
          <span>{{ copied ? '已复制' : '复制' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>
