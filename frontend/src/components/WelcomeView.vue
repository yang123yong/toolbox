<script setup>
import {computed} from 'vue'
import IconBase from '@/components/IconBase.vue'

// 首页：工具总览 + 继续使用 + 分类快捷入口。
const props = defineProps({
    tools: {
        type: Array,
        default: () => [],
    },
    favorites: {
        type: Array,
        default: () => [],
    },
    recent: {
        type: Array,
        default: () => [],
    },
    navGroups: {
        type: Object,
        default: () => ({general: [], desktop: [], total: 0}),
    },
})

const emit = defineEmits(['select-tool', 'open-mode', 'open-category'])

const categories = computed(() => [...(props.navGroups?.general || []), ...(props.navGroups?.desktop || [])])
</script>

<template>
  <section class="welcome">
    <h2>Toolbox 工具箱</h2>
    <p>共 {{ tools.length }} 个工具模块已就绪，可按分类浏览、按关键词搜索，或从左侧导航直接进入。</p>

    <div class="stat-row">
      <button class="stat-card" type="button" @click="emit('open-mode', 'all')">
        <strong>{{ tools.length }}</strong>
        <span>全部工具</span>
      </button>
      <button class="stat-card" type="button" @click="emit('open-mode', 'favorites')">
        <strong>{{ favorites.length }}</strong>
        <span>收藏</span>
      </button>
      <button class="stat-card" type="button" @click="emit('open-mode', 'recent')">
        <strong>{{ recent.length }}</strong>
        <span>最近使用</span>
      </button>
      <div class="stat-card static">
        <strong>{{ categories.length }}</strong>
        <span>分类</span>
      </div>
    </div>

    <template v-if="recent.length">
      <h3 class="welcome-sub">继续使用</h3>
      <div class="mini-list">
        <button
            v-for="tool in recent.slice(0, 4)"
            :key="'recent-' + tool.id"
            class="mini-item"
            type="button"
            @click="emit('select-tool', tool.id)"
        >
          <IconBase :name="tool.icon" :size="15"/>
          <span>{{ tool.name }}</span>
          <small>{{ tool.categoryName }}</small>
        </button>
      </div>
    </template>

    <h3 class="welcome-sub">分类导航</h3>
    <div class="cat-chips">
      <button
          v-for="cat in categories"
          :key="cat.key"
          class="cat-chip"
          type="button"
          @click="emit('open-category', cat.key)"
      >
        <IconBase :name="cat.icon" :size="14"/>
        {{ cat.name }}
        <span class="count">{{ cat.count }}</span>
      </button>
    </div>
  </section>
</template>
