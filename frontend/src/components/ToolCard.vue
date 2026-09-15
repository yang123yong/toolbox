<script setup>
import IconBase from '@/components/IconBase.vue'

// 单个工具卡片。available=false 表示后端已注册但前端未登记组件（置灰且不可点击）。
defineProps({
    tool: {
        type: Object,
        required: true,
    },
    favorite: {
        type: Boolean,
        default: false,
    },
    active: {
        type: Boolean,
        default: false,
    },
    available: {
        type: Boolean,
        default: true,
    },
})

defineEmits(['select', 'toggle-favorite'])
</script>

<template>
  <article :class="['tool-card', {active, disabled: !available}]">
    <button
        class="tool-card-main"
        type="button"
        :disabled="!available"
        @click="$emit('select', tool.id)"
    >
      <span class="tool-card-icon"><IconBase :name="tool.icon" :size="18"/></span>

      <span class="tool-card-body">
        <span class="tool-card-title">
          {{ tool.name }}
          <span v-if="tool.stage === 'beta'" class="badge badge-beta">实验</span>
        </span>
        <small class="tool-card-desc">{{ tool.description }}</small>

        <span class="tool-card-tags">
          <span class="tag tag-cat">{{ tool.categoryName }}</span>
          <span v-for="tag in (tool.tags || []).slice(0, 3)" :key="tag" class="tag">{{ tag }}</span>
        </span>

        <small v-if="!available" class="tool-card-warn">
          前端组件未登记，请在 tools/index.js 中补充映射
        </small>
      </span>
    </button>

    <button
        :class="['tool-card-fav', {on: favorite}]"
        type="button"
        :title="favorite ? '取消收藏' : '收藏'"
        @click.stop="$emit('toggle-favorite', tool.id)"
    >
      <IconBase :name="favorite ? 'star-on' : 'star'" :size="15"/>
    </button>
  </article>
</template>
