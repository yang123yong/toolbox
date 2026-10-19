<!-- ServerAccessCard.vue: 静态服务器本机与局域网多 IP 访问入口链接展示与快速复制组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  urls: {
    type: Array,
    default: () => [],
  },
  running: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['openUrl', 'copyUrl'])
</script>

<template>
  <div v-if="running" class="card-box access-card">
    <h3 class="card-title">
      <IconBase name="globe" :size="15" />
      <span>局域网访问入口链接 (Access URLs)</span>
    </h3>
    <p class="access-tip">在同局域网手机、平板或其它电脑浏览器中打开以下链接：</p>
    <div class="url-list">
      <div v-for="(url, idx) in urls" :key="idx" class="url-item">
        <span class="url-text">{{ url }}</span>
        <div class="url-actions">
          <button class="ghost micro-btn" type="button" @click="emit('openUrl', url)">
            <IconBase name="external-link" :size="12" />
            <span>打开</span>
          </button>
          <button class="ghost micro-btn" type="button" @click="emit('copyUrl', url)">
            <IconBase name="copy" :size="12" />
            <span>复制</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
