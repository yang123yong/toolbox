<!-- EXPLAIN 指南标签导航栏：切换速查口诀、type访问梯队、Extra避坑与优化案例 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeTab: {
    type: String,
    required: true,
  },
})

const emit = defineEmits(['select'])
</script>

<template>
  <div class="explain-guide-nav">
    <button
      class="guide-nav-item"
      :class="{ active: activeTab === 'quick' }"
      type="button"
      @click="emit('select', 'quick')"
    >
      <IconBase name="search" :size="13" />
      <span>核心速查 (4步走)</span>
    </button>
    <button
      class="guide-nav-item"
      :class="{ active: activeTab === 'type' }"
      type="button"
      @click="emit('select', 'type')"
    >
      <IconBase name="lightning" :size="13" />
      <span>type 访问类型梯队</span>
    </button>
    <button
      class="guide-nav-item"
      :class="{ active: activeTab === 'extra' }"
      type="button"
      @click="emit('select', 'extra')"
    >
      <IconBase name="alert" :size="13" />
      <span>Extra 关键信息与避坑</span>
    </button>
    <button
      class="guide-nav-item"
      :class="{ active: activeTab === 'cases' }"
      type="button"
      @click="emit('select', 'cases')"
    >
      <IconBase name="star" :size="13" />
      <span>典型优化实战案例</span>
    </button>
  </div>
</template>
