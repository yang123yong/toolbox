<script setup>
import {computed} from 'vue'
import ToolCard from '@/components/ToolCard.vue'
import {resolveToolComponent} from '@/tools/index.js'

// 工具卡片网格：所有工具列表视图（全部 / 分类 / 收藏 / 最近）共用。
const props = defineProps({
    title: {
        type: String,
        default: '',
    },
    subtitle: {
        type: String,
        default: '',
    },
    tools: {
        type: Array,
        default: () => [],
    },
    favorites: {
        type: Array,
        default: () => [],
    },
    emptyText: {
        type: String,
        default: '这里还没有工具。',
    },
})

defineEmits(['select', 'toggle-favorite'])

// 是否已在前端登记页面组件：未登记时卡片置灰，避免点进去是空白页
const items = computed(() => props.tools.map((tool) => ({
    tool,
    available: !!resolveToolComponent(tool.id),
})))
</script>

<template>
  <section class="tool-grid-view">
    <header class="view-head">
      <h2>{{ title }}</h2>
      <p v-if="subtitle">{{ subtitle }}</p>
    </header>

    <div v-if="items.length" class="card-grid">
      <ToolCard
          v-for="item in items"
          :key="item.tool.id"
          :tool="item.tool"
          :available="item.available"
          :favorite="favorites.includes(item.tool.id)"
          @select="$emit('select', $event)"
          @toggle-favorite="$emit('toggle-favorite', $event)"
      />
    </div>

    <p v-else class="tip">{{ emptyText }}</p>
  </section>
</template>
