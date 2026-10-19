<!-- 图片与 Base64 互转工具顶部导航切换栏组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeTab: {
    type: String,
    required: true,
  },
})

defineEmits(['update:activeTab'])
</script>

<template>
  <div class="img-toolbar">
    <div class="tab-nav">
      <button
        :class="['tab-btn', { active: activeTab === 'img2b64' }]"
        type="button"
        @click="$emit('update:activeTab', 'img2b64')"
      >
        <IconBase name="image" :size="14" />
        <span>图片 → Base64 编码</span>
      </button>
      <button
        :class="['tab-btn', { active: activeTab === 'b642img' }]"
        type="button"
        @click="$emit('update:activeTab', 'b642img')"
      >
        <IconBase name="code" :size="14" />
        <span>Base64 → 图片还原与下载</span>
      </button>
    </div>
  </div>
</template>
