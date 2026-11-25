<!-- 文本对比顶栏操作栏（分栏/行内切换、忽略选项与快捷工具）组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  viewMode: {
    type: String,
    required: true,
  },
  showInput: {
    type: Boolean,
    required: true,
  },
  onlyDiff: {
    type: Boolean,
    default: false,
  },
  state: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'update:viewMode',
  'update:showInput',
  'update:onlyDiff',
  'swap',
  'sample',
  'clear',
])
</script>

<template>
  <div class="tab-nav">
    <button
      type="button"
      class="tab-btn"
      :class="{ active: viewMode === 'split' }"
      @click="emit('update:viewMode', 'split')"
    >
      <IconBase name="split" :size="13" />
      <span>分栏并排 (Split)</span>
    </button>
    <button
      type="button"
      class="tab-btn"
      :class="{ active: viewMode === 'unified' }"
      @click="emit('update:viewMode', 'unified')"
    >
      <IconBase name="columns" :size="13" />
      <span>统一行内 (Unified)</span>
    </button>
  </div>

  <div class="filter-options">
    <label class="check-opt" title="仅显示包含差异的行及其上下 3 行上下文，折叠大段相同内容">
      <input
        type="checkbox"
        :checked="onlyDiff"
        @change="emit('update:onlyDiff', $event.target.checked)"
      />
      <span>仅看差异</span>
    </label>
    <label class="check-opt" title="比对时忽略行首与行尾的空格和制表符">
      <input type="checkbox" v-model="state.ignoreWhitespace" />
      <span>忽略首尾空白</span>
    </label>
    <label class="check-opt" title="比对时不区分英文字母大小写">
      <input type="checkbox" v-model="state.ignoreCase" />
      <span>忽略大小写</span>
    </label>
  </div>

  <div class="toolbar-right">
    <button class="ghost small" type="button" @click="emit('update:showInput', !showInput)">
      <IconBase :name="showInput ? 'chevron-down' : 'chevron'" :size="13" />
      <span>{{ showInput ? '折叠输入' : '展开输入' }}</span>
    </button>
    <button class="ghost small" type="button" @click="emit('swap')" title="左右文本互换">
      <IconBase name="shuffle" :size="13" />
      <span>互换</span>
    </button>
    <button class="ghost small" type="button" @click="emit('sample')">
      <IconBase name="sparkle" :size="13" />
      <span>示例</span>
    </button>
    <button class="ghost small" type="button" @click="emit('clear')">
      <IconBase name="trash" :size="13" />
      <span>清空</span>
    </button>
  </div>
</template>
