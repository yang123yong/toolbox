<script setup>
import IconBase from '@/components/IconBase.vue'

// 顶栏搜索的候选列表（浮层）。纯展示组件：高亮项与键盘导航由 TopBar 维护。
defineProps({
    query: {
        type: String,
        default: '',
    },
    results: {
        type: Array,
        default: () => [],
    },
    activeIndex: {
        type: Number,
        default: 0,
    },
    limit: {
        type: Number,
        default: 8,
    },
})

defineEmits(['select', 'hover'])
</script>

<template>
  <div class="palette">
    <p v-if="!results.length" class="palette-empty">
      未找到与「{{ query }}」匹配的工具，试试名称、英文缩写或分类名。
    </p>

    <ul v-else class="palette-list">
      <li v-for="(tool, index) in results.slice(0, limit)" :key="tool.id">
        <button
            :class="['palette-item', {active: index === activeIndex}]"
            type="button"
            @mouseenter="$emit('hover', index)"
            @click="$emit('select', tool.id)"
        >
          <span class="palette-icon"><IconBase :name="tool.icon" :size="15"/></span>
          <span class="palette-main">
            <span class="palette-name">{{ tool.name }}</span>
            <small class="palette-desc">{{ tool.description }}</small>
          </span>
          <span class="palette-cat">{{ tool.categoryName }}</span>
        </button>
      </li>
    </ul>

    <footer v-if="results.length > limit" class="palette-more">
      仅显示前 {{ limit }} 项，共 {{ results.length }} 项匹配结果
    </footer>
  </div>
</template>
