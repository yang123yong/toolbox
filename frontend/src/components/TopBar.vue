<script setup>
import {nextTick, onMounted, onUnmounted, ref, watch} from 'vue'
import IconBase from '@/components/IconBase.vue'
import SearchPalette from '@/components/SearchPalette.vue'

// 顶栏：全局搜索与命令面板（快捷视图与设置已由左侧导航栏承载）
const RESULT_LIMIT = 8

const props = defineProps({
    query: {
        type: String,
        default: '',
    },
    open: {
        type: Boolean,
        default: false,
    },
    results: {
        type: Array,
        default: () => [],
    },
})

const emit = defineEmits(['update:query', 'update:open', 'select-tool'])

const rootRef = ref(null)
const inputRef = ref(null)
const activeIndex = ref(0)

// 搜索面板打开时聚焦输入框；关闭时重置高亮项
watch(() => props.open, async (value) => {
    if (!value) {
        activeIndex.value = 0
        return
    }
    await nextTick()
    inputRef.value?.focus()
})

watch(() => props.results, () => {
    activeIndex.value = 0
})

function onInput(event) {
    const value = event.target.value
    emit('update:query', value)
    emit('update:open', true)
}

function clearQuery() {
    emit('update:query', '')
    emit('update:open', false)
    inputRef.value?.focus()
}

function choose(id) {
    emit('select-tool', id)
}

function onKeydown(event) {
    const size = Math.min(props.results.length, RESULT_LIMIT)

    if (event.key === 'ArrowDown') {
        event.preventDefault()
        if (size) {
            activeIndex.value = (activeIndex.value + 1) % size
        }
        return
    }
    if (event.key === 'ArrowUp') {
        event.preventDefault()
        if (size) {
            activeIndex.value = (activeIndex.value - 1 + size) % size
        }
        return
    }
    if (event.key === 'Enter') {
        const tool = props.results[activeIndex.value]
        if (tool) {
            choose(tool.id)
        }
    }
}

// 点击搜索区域之外时收起候选浮层
function onDocumentClick(event) {
    if (!props.open) {
        return
    }
    if (rootRef.value && !rootRef.value.contains(event.target)) {
        emit('update:open', false)
    }
}

onMounted(() => document.addEventListener('click', onDocumentClick))
onUnmounted(() => document.removeEventListener('click', onDocumentClick))
</script>

<template>
  <header class="topbar">
    <div ref="rootRef" class="search-wrap">
      <span class="search-icon"><IconBase name="search" :size="15"/></span>
      <input
          ref="inputRef"
          class="search-input"
          :value="query"
          placeholder="搜索工具：名称 / 关键词 / 标签（Ctrl + K）"
          spellcheck="false"
          @input="onInput"
          @focus="emit('update:open', true)"
      />
      <button v-if="query" class="search-clear" type="button" title="清除" @click="clearQuery">
        <IconBase name="close" :size="13"/>
      </button>

      <SearchPalette
          v-if="open && query.trim()"
          :query="query"
          :results="results"
          :active-index="activeIndex"
          :limit="RESULT_LIMIT"
          @select="choose"
          @hover="activeIndex = $event"
      />
    </div>
  </header>
</template>
