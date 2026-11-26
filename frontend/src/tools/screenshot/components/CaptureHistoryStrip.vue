<!-- CaptureHistoryStrip.vue: 最近截图缩略图历史条，支持快速回切与删除 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  history: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
})

defineEmits(['select', 'remove'])
</script>

<template>
  <div v-if="history.length > 0" class="shot-history-strip custom-scroll">
    <div
      v-for="item in history"
      :key="item.id"
      class="history-thumb-card"
      :class="{ active: item.id === activeId }"
      :title="`${item.width}×${item.height} (${item.capturedAt})`"
      @click="$emit('select', item.id)"
    >
      <img :src="item.dataUrl" :alt="`${item.width}x${item.height}`" />
      <div class="thumb-meta">
        <span>{{ item.width }}×{{ item.height }}</span>
        <button
          type="button"
          class="thumb-close"
          title="移除"
          @click.stop="$emit('remove', item.id)"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>
    </div>
  </div>
</template>
