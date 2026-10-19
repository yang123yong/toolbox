<!-- 单栏行内文本对比视图组件 (Unified) -->
<script setup>
defineProps({
  unified: {
    type: Array,
    required: true,
  },
})
</script>

<template>
  <div class="unified-diff-table">
    <div
      v-for="(line, idx) in unified"
      :key="idx"
      class="unified-diff-row"
      :class="line.type"
    >
      <span class="line-num old">{{ line.oldLine || '' }}</span>
      <span class="line-num new">{{ line.newLine || '' }}</span>
      <span class="line-sign">{{ line.type === 'insert' ? '+' : (line.type === 'delete' ? '-' : ' ') }}</span>
      <span class="line-code font-mono">{{ line.text }}</span>
    </div>
  </div>
</template>
