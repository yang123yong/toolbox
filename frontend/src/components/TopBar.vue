<script setup>
import {nextTick, onMounted, onUnmounted, ref, watch} from 'vue'
import IconBase from '@/components/IconBase.vue'
import SearchPalette from '@/components/SearchPalette.vue'
import {useLicense} from '@/composables/useLicense.js'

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

const emit = defineEmits(['update:query', 'update:open', 'select-tool', 'open-license'])

const { licenseStatus } = useLicense()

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

    <div class="topbar-actions">
      <button
        class="license-badge-btn"
        :class="`license-${licenseStatus.state}`"
        type="button"
        title="点击查看软件授权许可证与机器码"
        @click="emit('open-license')"
      >
        <IconBase :name="licenseStatus.state === 'licensed' ? 'shield' : 'key'" :size="13" />
        <span class="license-label">
          <template v-if="licenseStatus.state === 'licensed'">
            {{ licenseStatus.isPermanent ? '已授权 (永久)' : `已授权 (${licenseStatus.expireAt})` }}
          </template>
          <template v-else-if="licenseStatus.state === 'trial'">
            试用期剩 {{ licenseStatus.trialDaysLeft }} 天
          </template>
          <template v-else-if="licenseStatus.state === 'tampered'">
            授权异常
          </template>
          <template v-else>
            试用已结束
          </template>
        </span>
      </button>
    </div>
  </header>
</template>

<style scoped>
.search-wrap {
  position: relative;
  display: flex;
  flex: 1;
  align-items: center;
  gap: 8px;
  max-width: 520px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background-color: var(--bg);
  box-sizing: border-box;
}

.search-wrap:focus-within {
  border-color: var(--accent);
}

.search-icon {
  position: static !important;
  display: inline-flex !important;
  align-items: center;
  justify-content: center;
  color: var(--text-dim);
  flex-shrink: 0;
  pointer-events: none;
}

.search-input {
  flex: 1;
  padding: 8px 0 !important;
  border: none !important;
  background: transparent !important;
  color: var(--text);
  font-family: inherit;
  font-size: 13px;
  outline: none;
  width: auto !important;
  box-sizing: border-box;
}

.search-clear {
  display: inline-flex;
  padding: 2px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  cursor: pointer;
  flex-shrink: 0;
}

.license-badge-btn {
  font-size: 11.5px;
  font-weight: 500;
  padding: 4px 11px;
  border-radius: 999px;
  border: 1px solid var(--border, #3a3a48);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  transition: all 0.15s ease;
  user-select: none;
}

.license-badge-btn.license-licensed {
  background: rgba(16, 185, 129, 0.12);
  color: #34d399;
  border-color: rgba(16, 185, 129, 0.25);
}

.license-badge-btn.license-licensed:hover {
  background: rgba(16, 185, 129, 0.22);
  border-color: #10b989;
}

.license-badge-btn.license-trial {
  background: rgba(245, 158, 11, 0.12);
  color: #fbbf24;
  border-color: rgba(245, 158, 11, 0.28);
}

.license-badge-btn.license-trial:hover {
  background: rgba(245, 158, 11, 0.22);
  border-color: #f59e0b;
}

.license-badge-btn.license-expired,
.license-badge-btn.license-tampered {
  background: rgba(239, 68, 68, 0.14);
  color: #f87171;
  border-color: rgba(239, 68, 68, 0.35);
  animation: pulse-danger 2.5s infinite;
}

@keyframes pulse-danger {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.02); }
}
</style>
