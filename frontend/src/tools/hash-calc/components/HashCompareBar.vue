<!-- 哈希值一致性自动比对与匹配指示条组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  modelValue: {
    type: String,
    default: '',
  },
  matchInfo: {
    type: Object,
    default: null,
  },
})

const emit = defineEmits(['update:modelValue'])
</script>

<template>
  <div class="compare-bar">
    <div class="compare-input-wrap">
      <IconBase name="search" :size="14" class="compare-icon" />
      <input
        :value="modelValue"
        type="text"
        class="styled-input compare-input"
        placeholder="粘贴待比对的哈希值或校验码（自动比对一致性）..."
        spellcheck="false"
        @input="emit('update:modelValue', $event.target.value)"
      />
      <button
        v-if="modelValue"
        class="clear-icon-btn"
        type="button"
        title="清空比对内容"
        @click="emit('update:modelValue', '')"
      >
        <IconBase name="close" :size="12" />
      </button>
    </div>

    <div
      v-if="matchInfo"
      class="compare-result"
      :class="{ success: matchInfo.matched, fail: !matchInfo.matched }"
    >
      <template v-if="matchInfo.matched">
        <IconBase name="check" :size="13" />
        <span>与 {{ matchInfo.name }} 完全一致</span>
      </template>
      <template v-else>
        <IconBase name="close" :size="13" />
        <span>未匹配任何当前计算结果</span>
      </template>
    </div>
  </div>
</template>
