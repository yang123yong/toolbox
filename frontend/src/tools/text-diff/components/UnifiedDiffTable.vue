<!-- 单栏行内文本对比视图组件 (Unified，支持差异块导航与上下文折叠) -->
<script setup>
defineProps({
  rows: {
    type: Array,
    required: true,
  },
  activeHunk: {
    type: Number,
    default: 0,
  },
})
</script>

<template>
  <div class="unified-diff-table">
    <template v-for="entry in rows" :key="entry.isFolded ? entry.key : entry.rawIdx">
      <div v-if="entry.isFolded" class="folded-diff-row">
        <span>⋯ 已折叠 {{ entry.foldedCount }} 行未变更内容 ⋯</span>
      </div>

      <div
        v-else
        class="unified-diff-row"
        :class="[entry.item.type, { 'is-active-hunk': entry.hunkIdx >= 0 && entry.hunkIdx === activeHunk }]"
        :data-hunk-idx="entry.hunkIdx >= 0 ? entry.hunkIdx : undefined"
      >
        <span class="line-num old">{{ entry.item.oldLine || '' }}</span>
        <span class="line-num new">{{ entry.item.newLine || '' }}</span>
        <span class="line-sign">{{ entry.item.type === 'insert' ? '+' : (entry.item.type === 'delete' ? '-' : ' ') }}</span>
        <span class="line-code font-mono">{{ entry.item.text }}</span>
      </div>
    </template>
  </div>
</template>
