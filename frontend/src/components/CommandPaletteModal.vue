<!-- CommandPaletteModal.vue: 现代化居中全局命令面板（类似 Raycast / VS Code Ctrl+P），支持键盘上下选择与回车直达 -->
<script setup>
import { nextTick, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import SearchPalette from '@/components/SearchPalette.vue'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  query: {
    type: String,
    default: '',
  },
  results: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['update:open', 'update:query', 'select-tool'])

const RESULT_LIMIT = 8
const inputRef = ref(null)
const activeIndex = ref(0)

watch(() => props.open, async (val) => {
  if (val) {
    activeIndex.value = 0
    await nextTick()
    inputRef.value?.focus()
  } else {
    emit('update:query', '')
    activeIndex.value = 0
  }
})

watch(() => props.results, () => {
  activeIndex.value = 0
})

function onInput(e) {
  emit('update:query', e.target.value)
}

function handleChoose(toolId) {
  emit('select-tool', toolId)
  emit('update:open', false)
}

function handleKeydown(e) {
  const size = Math.min(props.results.length, RESULT_LIMIT)

  if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (size) {
      activeIndex.value = (activeIndex.value + 1) % size
    }
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (size) {
      activeIndex.value = (activeIndex.value - 1 + size) % size
    }
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    const tool = props.results[activeIndex.value]
    if (tool) {
      handleChoose(tool.id)
    }
    return
  }
  if (e.key === 'Escape') {
    e.preventDefault()
    emit('update:open', false)
  }
}
</script>

<template>
  <transition name="cmd-fade">
    <div v-if="open" class="cmd-backdrop" @click="emit('update:open', false)">
      <div class="cmd-dialog" @click.stop>
        <!-- 输入区 -->
        <div class="cmd-input-row">
          <span class="cmd-icon">
            <IconBase name="search" :size="18" />
          </span>
          <input
            ref="inputRef"
            class="cmd-input"
            :value="query"
            placeholder="搜索工具：名称 / 分类 / 关键词... (Esc 关闭)"
            spellcheck="false"
            @input="onInput"
            @keydown="handleKeydown"
          />
          <button
            v-if="query"
            class="cmd-clear-btn"
            type="button"
            title="清空搜索"
            @click="emit('update:query', ''); inputRef?.focus()"
          >
            <IconBase name="close" :size="13" />
          </button>
          <kbd class="cmd-esc-badge" @click="emit('update:open', false)">ESC</kbd>
        </div>

        <!-- 结果列表区 -->
        <div class="cmd-result-body">
          <SearchPalette
            v-if="query.trim()"
            :query="query"
            :results="results"
            :active-index="activeIndex"
            :limit="RESULT_LIMIT"
            @select="handleChoose"
            @hover="activeIndex = $event"
          />
          <div v-else class="cmd-hint-body">
            <p class="cmd-hint-title">输入工具关键词或拼音缩写快速启动</p>
            <div class="cmd-hot-keys">
              <span><kbd>↑</kbd> <kbd>↓</kbd> 导航</span>
              <span><kbd>↵</kbd> 打开</span>
              <span><kbd>Esc</kbd> 关闭</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.cmd-backdrop {
  position: fixed;
  inset: 0;
  z-index: 99999;
  background-color: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(4px);
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding-top: 12vh;
  user-select: none;
}

.cmd-dialog {
  width: 580px;
  max-width: 90vw;
  background-color: var(--bg-elevated, #1e1e28);
  border: 1px solid var(--border-strong, #3b3b4f);
  border-radius: 12px;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.45), 0 0 0 1px rgba(255, 255, 255, 0.05);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.cmd-input-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border, #2d2d3a);
  background-color: var(--bg-panel, #181822);
}

.cmd-icon {
  display: flex;
  align-items: center;
  color: var(--accent, #6366f1);
  flex-shrink: 0;
}

.cmd-input {
  flex: 1;
  border: none !important;
  background: transparent !important;
  color: var(--text, #f3f4f6);
  font-size: 14.5px;
  outline: none !important;
  box-shadow: none !important;
  padding: 0 !important;
}

.cmd-clear-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: none;
  border-radius: 50%;
  background: var(--code-bg, #2a2a38);
  color: var(--text-dim, #9ca3af);
  cursor: pointer;
  transition: all 0.15s ease;
}

.cmd-clear-btn:hover {
  background: var(--border-strong, #475569);
  color: var(--text, #ffffff);
}

.cmd-esc-badge {
  font-size: 10px;
  padding: 2px 6px;
  border-radius: 4px;
  background: var(--code-bg, #2a2a38);
  border: 1px solid var(--border, #3b3b4f);
  color: var(--text-dim, #9ca3af);
  cursor: pointer;
  font-family: inherit;
  font-weight: 600;
}

.cmd-esc-badge:hover {
  color: var(--text, #ffffff);
  border-color: var(--text-dim);
}

.cmd-result-body {
  max-height: 380px;
  overflow-y: auto;
  position: relative;
}

/* 覆盖 palette 内嵌样式，使其与模态框无缝融合 */
.cmd-result-body :deep(.palette) {
  position: static !important;
  border: none !important;
  border-radius: 0 !important;
  box-shadow: none !important;
  background: transparent !important;
  max-height: none !important;
  padding: 4px;
}

.cmd-result-body :deep(.palette-list) {
  padding: 4px 6px;
}

.cmd-result-body :deep(.palette-item) {
  padding: 9px 12px;
  border-radius: 8px;
  margin-bottom: 2px;
}

.cmd-hint-body {
  padding: 32px 20px;
  text-align: center;
  color: var(--text-dim, #9ca3af);
}

.cmd-hint-title {
  font-size: 13px;
  margin: 0 0 12px 0;
  color: var(--text-dim, #9ca3af);
}

.cmd-hot-keys {
  display: flex;
  justify-content: center;
  gap: 16px;
  font-size: 11.5px;
}

.cmd-hot-keys kbd {
  background: var(--code-bg, #2a2a38);
  border: 1px solid var(--border, #3b3b4f);
  border-radius: 4px;
  padding: 1px 5px;
  font-family: inherit;
  font-weight: 600;
  color: var(--text, #f3f4f6);
}

/* 动效 */
.cmd-fade-enter-active,
.cmd-fade-leave-active {
  transition: opacity 0.15s ease, transform 0.15s ease;
}

.cmd-fade-enter-from,
.cmd-fade-leave-to {
  opacity: 0;
  transform: translateY(-8px) scale(0.98);
}
</style>
