<!-- Hash 计算器顶栏 Tab 模式切换与大写 Hex 开关组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeTab: {
    type: String,
    required: true,
  },
  isUppercase: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:activeTab', 'update:isUppercase'])
</script>

<template>
  <div class="tab-nav">
    <button
      type="button"
      class="tab-btn"
      :class="{ active: activeTab === 'text' }"
      @click="emit('update:activeTab', 'text')"
    >
      <IconBase name="text" :size="14" />
      <span>文本哈希</span>
    </button>
    <button
      type="button"
      class="tab-btn"
      :class="{ active: activeTab === 'file' }"
      @click="emit('update:activeTab', 'file')"
    >
      <IconBase name="file" :size="14" />
      <span>文件哈希</span>
    </button>
  </div>

  <div class="toolbar-right">
    <label class="toggle-label" title="切换十六进制大写或小写字母显示">
      <input
        type="checkbox"
        :checked="isUppercase"
        @change="emit('update:isUppercase', $event.target.checked)"
      />
      <span>大写 Hex</span>
    </label>
  </div>
</template>
