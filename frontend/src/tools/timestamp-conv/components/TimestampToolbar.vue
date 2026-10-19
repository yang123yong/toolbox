<!-- 时间戳转换工具顶栏实时本地时钟与秒/毫秒快速复制组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  isLiveTicking: {
    type: Boolean,
    required: true,
  },
  nowFormatted: {
    type: String,
    required: true,
  },
  nowSec: {
    type: [Number, String],
    required: true,
  },
  nowMs: {
    type: [Number, String],
    required: true,
  },
})

const emit = defineEmits(['toggle-clock', 'copy-sec', 'copy-ms'])
</script>

<template>
  <div class="ts-toolbar">
    <div class="live-clock-badge">
      <span class="live-dot" :class="{ paused: !isLiveTicking }"></span>
      <span>当前本地时间: </span>
      <span class="font-mono time-str">{{ nowFormatted }}</span>
    </div>
    <div class="toolbar-actions">
      <button class="ghost small" type="button" @click="emit('toggle-clock')">
        <IconBase :name="isLiveTicking ? 'clock' : 'history'" :size="13" />
        <span>{{ isLiveTicking ? '暂停跳动' : '恢复跳动' }}</span>
      </button>
      <button class="ghost small" type="button" @click="emit('copy-sec')">
        <IconBase name="copy" :size="12" />
        <span>复制秒戳</span>
      </button>
      <button class="ghost small" type="button" @click="emit('copy-ms')">
        <IconBase name="copy" :size="12" />
        <span>复制毫秒戳</span>
      </button>
    </div>
  </div>
</template>
