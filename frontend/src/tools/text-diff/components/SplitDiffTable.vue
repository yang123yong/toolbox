<!-- 并排双栏文本对比视图组件 (Side-by-Side) -->
<script setup>
defineProps({
  sideBySide: {
    type: Array,
    required: true,
  },
})
</script>

<template>
  <div class="split-diff-table">
    <div class="split-diff-header">
      <div class="split-col-head left">原始文本 (Original)</div>
      <div class="split-col-head right">修改后文本 (Modified)</div>
    </div>

    <div
      v-for="(row, idx) in sideBySide"
      :key="idx"
      class="split-diff-row"
    >
      <!-- 左侧原文本 -->
      <div class="split-half left" :class="row.leftType">
        <span class="line-num">{{ row.leftNum || '' }}</span>
        <span class="line-sign">{{ row.leftType === 'delete' ? '-' : ' ' }}</span>
        <span class="line-code font-mono">{{ row.leftText }}</span>
      </div>
      <!-- 右侧修改后文本 -->
      <div class="split-half right" :class="row.rightType">
        <span class="line-num">{{ row.rightNum || '' }}</span>
        <span class="line-sign">{{ row.rightType === 'insert' ? '+' : ' ' }}</span>
        <span class="line-code font-mono">{{ row.rightText }}</span>
      </div>
    </div>
  </div>
</template>
