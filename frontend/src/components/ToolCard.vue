<script setup>
import IconBase from '@/components/IconBase.vue'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'

// 单个工具卡片。available=false 表示后端已注册但前端未登记组件（置灰且不可点击）。
const props = defineProps({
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

const { launchTool } = useStandaloneLauncher()

function openStandalone() {
    if (!props.available || !props.tool?.id) return
    launchTool(props.tool.id, props.tool.name)
}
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

    <div class="tool-card-actions" @click.stop>
      <button
          v-if="available"
          class="tool-card-action-btn popout-btn"
          type="button"
          title="在独立窗口中打开"
          @click.stop="openStandalone"
      >
        <IconBase name="popout" :size="13"/>
      </button>

      <button
          :class="['tool-card-action-btn fav-btn', {on: favorite}]"
          type="button"
          :title="favorite ? '取消收藏' : '收藏'"
          @click.stop="$emit('toggle-favorite', tool.id)"
      >
        <IconBase :name="favorite ? 'star-on' : 'star'" :size="14"/>
      </button>
    </div>
  </article>
</template>
