<!-- LogSearchBar.vue: 日志搜索栏（关键字/正则、区分大小写与清空） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  keyword: {
    type: String,
    default: '',
  },
  useRegex: {
    type: Boolean,
    default: false,
  },
  caseSensitive: {
    type: Boolean,
    default: false,
  },
  searching: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:keyword', 'update:useRegex', 'update:caseSensitive', 'search', 'clear'])
</script>

<template>
  <div class="log-search-bar">
    <div class="log-search-input-wrap">
      <IconBase name="search" :size="14" />
      <input
        type="text"
        :value="keyword"
        placeholder="搜索关键字或正则表达式（在整文件中流式查找）"
        spellcheck="false"
        @input="emit('update:keyword', $event.target.value)"
        @keyup.enter="emit('search')"
      />
    </div>
    <label class="log-check">
      <input type="checkbox" :checked="useRegex" @change="emit('update:useRegex', $event.target.checked)" />正则
    </label>
    <label class="log-check">
      <input type="checkbox" :checked="caseSensitive" @change="emit('update:caseSensitive', $event.target.checked)" />区分大小写
    </label>
    <button class="ghost small" type="button" :disabled="searching || disabled" @click="emit('search')">
      <IconBase name="search" :size="13" />{{ searching ? '搜索中…' : '搜索' }}
    </button>
    <button class="ghost small" type="button" :disabled="searching" @click="emit('clear')">清空</button>
  </div>
</template>
