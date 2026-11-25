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
  copiedKey: {
    type: String,
    default: '',
  },
  isHmac: {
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
      :class="{
        matched: checkMatch(result[algo.key]),
        'is-na': !result[algo.key],
      }"
    >
      <div class="algo-col">
        <span class="algo-name">{{ isHmac && algo.key !== 'crc32' ? `HMAC-${algo.name}` : algo.name }}</span>
        <span class="algo-bits">{{ algo.bits }}</span>
      </div>

      <div class="value-col">
        <span
          v-if="result[algo.key]"
          class="hash-mono"
          :title="formatHash(result[algo.key])"
        >
          {{ formatHash(result[algo.key]) }}
        </span>
        <span v-else class="hash-na">
          {{ isHmac && algo.key === 'crc32' ? '—（CRC32 非密码学散列，不支持 HMAC）' : '—' }}
        </span>
      </div>

      <div class="action-col">
        <button
          class="ghost small"
          :class="{ copied: copiedKey === algo.key }"
          type="button"
          :disabled="!result[algo.key]"
          title="复制此哈希值"
          @click="emit('copy', algo.key, formatHash(result[algo.key]), isHmac ? `HMAC-${algo.name}` : algo.name)"
        >
          <IconBase :name="copiedKey === algo.key ? 'check' : 'copy'" :size="13" />
          <span>{{ copiedKey === algo.key ? '已复制' : '复制' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>
