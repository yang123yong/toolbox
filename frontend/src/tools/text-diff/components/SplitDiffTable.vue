<!-- 并排双栏文本对比视图组件 (Side-by-Side，支持成对修改行字符级差异高亮与上下文折叠) -->
<script setup>
import { computed } from 'vue'
import { computeInlineSegments } from '../utils/textDiffHelpers.js'

const props = defineProps({
  rows: {
    type: Array,
    required: true,
  },
  activeHunk: {
    type: Number,
    default: 0,
  },
})

const inlineSegsMap = computed(() => {
  const map = new Map()
  for (const entry of props.rows) {
    if (entry.isFolded) continue
    const row = entry.item
    if (row.leftType === 'delete' && row.rightType === 'insert') {
      map.set(entry.rawIdx, computeInlineSegments(row.leftText, row.rightText))
    }
  }
  return map
})
</script>

<template>
  <div class="split-diff-table">
    <div class="split-diff-header">
      <div class="split-col-head left">原始文本 (Original)</div>
      <div class="split-col-head right">修改后文本 (Modified)</div>
    </div>

    <template v-for="entry in rows" :key="entry.isFolded ? entry.key : entry.rawIdx">
      <div v-if="entry.isFolded" class="folded-diff-row">
        <span>⋯ 已折叠 {{ entry.foldedCount }} 行未变更内容 ⋯</span>
      </div>

      <div
        v-else
        class="split-diff-row"
        :class="{ 'is-active-hunk': entry.hunkIdx >= 0 && entry.hunkIdx === activeHunk }"
        :data-hunk-idx="entry.hunkIdx >= 0 ? entry.hunkIdx : undefined"
      >
        <!-- 左侧原文本 -->
        <div class="split-half left" :class="entry.item.leftType">
          <span class="line-num">{{ entry.item.leftNum || '' }}</span>
          <span class="line-sign">{{ entry.item.leftType === 'delete' ? '-' : ' ' }}</span>
          <span class="line-code font-mono">
            <template v-if="inlineSegsMap.has(entry.rawIdx)">
              <span
                v-for="(seg, sIdx) in inlineSegsMap.get(entry.rawIdx).leftSegs"
                :key="sIdx"
                :class="{ 'inline-diff-del': seg.changed }"
              >{{ seg.text }}</span>
            </template>
            <template v-else>{{ entry.item.leftText }}</template>
          </span>
        </div>

        <!-- 右侧修改后文本 -->
        <div class="split-half right" :class="entry.item.rightType">
          <span class="line-num">{{ entry.item.rightNum || '' }}</span>
          <span class="line-sign">{{ entry.item.rightType === 'insert' ? '+' : ' ' }}</span>
          <span class="line-code font-mono">
            <template v-if="inlineSegsMap.has(entry.rawIdx)">
              <span
                v-for="(seg, sIdx) in inlineSegsMap.get(entry.rawIdx).rightSegs"
                :key="sIdx"
                :class="{ 'inline-diff-ins': seg.changed }"
              >{{ seg.text }}</span>
            </template>
            <template v-else>{{ entry.item.rightText }}</template>
          </span>
        </div>
      </div>
    </template>
  </div>
</template>
