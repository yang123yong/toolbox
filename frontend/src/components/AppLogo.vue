<script setup>
import { computed } from 'vue'

const props = defineProps({
  size: {
    type: [Number, String],
    default: 34,
  },
  // badge 类型: 'gradient' (蓝紫渐变底白标) | 'dark' (深色底渐变标) | 'flat' (纯图形无底)
  variant: {
    type: String,
    default: 'gradient',
  },
  rounded: {
    type: [Number, String],
    default: 9,
  },
})

// 生成唯一渐变 ID 避免多处挂载冲突
const uid = Math.random().toString(36).slice(2, 8)
const numSize = computed(() => Number(props.size) || 34)
</script>

<template>
  <div
    class="app-logo-box"
    :style="{
      width: numSize + 'px',
      height: numSize + 'px',
      borderRadius: rounded + 'px',
    }"
    :class="['variant-' + variant]"
  >
    <svg
      viewBox="0 0 100 100"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      class="app-logo-svg"
    >
      <defs>
        <!-- 方案三：蔚蓝电光青 (#06b6d4) -> 皇家科技蓝 (#3b82f6) -->
        <linearGradient :id="'yhy-grad-' + uid" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#06b6d4" />
          <stop offset="100%" stop-color="#3b82f6" />
        </linearGradient>

        <linearGradient :id="'yhy-bg-' + uid" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#1e293b" />
          <stop offset="100%" stop-color="#0f172a" />
        </linearGradient>
      </defs>

      <!-- 深色底板 (仅 variant='dark' 时使用) -->
      <rect
        v-if="variant === 'dark'"
        x="2"
        y="2"
        width="96"
        height="96"
        rx="22"
        :fill="'url(#yhy-bg-' + uid + ')'"
        stroke="rgba(255, 255, 255, 0.12)"
        stroke-width="3"
      />

      <!-- ==================== 方案三：穹顶拱桥标 (Arch-Dome Connected YHY) ==================== -->
      <!-- 左外臂与左立柱 -->
      <path
        d="M 20 25 Q 25 41, 34 47 L 34 76"
        :stroke="variant === 'gradient' ? '#ffffff' : 'url(#yhy-grad-' + uid + ')'"
        stroke-width="11.5"
        stroke-linecap="round"
        stroke-linejoin="round"
      />

      <!-- 右外臂与右立柱 -->
      <path
        d="M 80 25 Q 75 41, 66 47 L 66 76"
        :stroke="variant === 'gradient' ? '#ffffff' : 'url(#yhy-grad-' + uid + ')'"
        stroke-width="11.5"
        stroke-linecap="round"
        stroke-linejoin="round"
      />

      <!-- 中央内侧圆拱连接：优雅拱桥穹顶 -->
      <path
        d="M 34 47 C 38 24, 62 24, 66 47"
        :stroke="variant === 'gradient' ? '#ffffff' : 'url(#yhy-grad-' + uid + ')'"
        stroke-width="11.5"
        stroke-linecap="round"
        stroke-linejoin="round"
      />

      <!-- 中间连接横杠 -->
      <path
        d="M 34 61 L 66 61"
        :stroke="variant === 'gradient' ? '#ffffff' : 'url(#yhy-grad-' + uid + ')'"
        stroke-width="11.5"
        stroke-linecap="round"
      />
    </svg>
  </div>
</template>

<style scoped>
.app-logo-box {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  overflow: hidden;
  user-select: none;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.app-logo-box:hover {
  transform: scale(1.05);
}

/* 渐变底白标 (方案三) */
.variant-gradient {
  background: linear-gradient(135deg, #06b6d4 0%, #3b82f6 100%);
  box-shadow: 0 4px 12px rgba(6, 182, 212, 0.35);
}

/* 深色底带渐变线条 */
.variant-dark {
  background: transparent;
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.4);
}

/* 纯透明底 */
.variant-flat {
  background: transparent;
}

.app-logo-svg {
  width: 78%;
  height: 78%;
  display: block;
}

.variant-flat .app-logo-svg,
.variant-dark .app-logo-svg {
  width: 100%;
  height: 100%;
}
</style>
