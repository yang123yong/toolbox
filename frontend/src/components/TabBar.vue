<script setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  tabs: {
    type: Array,
    default: () => [],
  },
  activeId: {
    type: String,
    default: 'home',
  },
})

const emit = defineEmits(['select', 'close', 'close-others', 'close-all'])

const scrollContainerRef = ref(null)
const canScrollLeft = ref(false)
const canScrollRight = ref(false)

function checkScroll() {
  if (!scrollContainerRef.value) return
  const el = scrollContainerRef.value
  canScrollLeft.value = el.scrollLeft > 2
  canScrollRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 4
}

function scrollByOffset(offset) {
  if (!scrollContainerRef.value) return
  scrollContainerRef.value.scrollBy({ left: offset, behavior: 'smooth' })
  setTimeout(checkScroll, 200)
}

function onWheel(e) {
  if (!scrollContainerRef.value) return
  if (e.deltaY !== 0) {
    e.preventDefault()
    scrollContainerRef.value.scrollLeft += e.deltaY
    checkScroll()
  }
}

watch(
  () => props.activeId,
  async () => {
    await nextTick()
    if (!scrollContainerRef.value) return
    const activeEl = scrollContainerRef.value.querySelector('.tab-item.active')
    if (activeEl) {
      activeEl.scrollIntoView({ behavior: 'smooth', block: 'nearest', inline: 'nearest' })
    }
    checkScroll()
  }
)

watch(
  () => props.tabs.length,
  async () => {
    await nextTick()
    checkScroll()
  }
)

onMounted(() => {
  checkScroll()
  window.addEventListener('resize', checkScroll)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkScroll)
})
</script>

<template>
  <nav class="tab-bar" aria-label="工具标签栏">
    <!-- 固定主页标签 -->
    <button
      type="button"
      class="tab-item tab-home"
      :class="{ active: activeId === 'home' }"
      title="返回工具箱主页"
      @click="$emit('select', 'home')"
    >
      <IconBase name="grid" :size="14" />
      <span class="tab-title">主页</span>
    </button>

    <div class="tab-scroll-wrapper">
      <!-- 向左滚动辅助按钮 -->
      <button
        v-if="canScrollLeft"
        type="button"
        class="tab-scroll-arrow left"
        title="向左滚动标签"
        @click="scrollByOffset(-160)"
      >
        ‹
      </button>

      <!-- 动态工具标签滚动容器 -->
      <div
        ref="scrollContainerRef"
        class="tab-scroll-container"
        @scroll="checkScroll"
        @wheel="onWheel"
      >
        <div
          v-for="tab in tabs"
          :key="tab.id"
          class="tab-item"
          :class="{ active: activeId === tab.id }"
          :title="tab.name"
          @click="$emit('select', tab.id)"
          @click.middle.stop="$emit('close', tab.id)"
        >
          <span class="tab-icon">
            <IconBase :name="tab.icon || 'box'" :size="14" />
          </span>
          <span class="tab-title">{{ tab.name }}</span>
          <button
            type="button"
            class="tab-close-btn"
            title="关闭标签 (Ctrl+W)"
            @click.stop="$emit('close', tab.id)"
          >
            <svg
              width="10"
              height="10"
              viewBox="0 0 10 10"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
              style="display: block; pointer-events: none;"
            >
              <path
                d="M2 2L8 8M8 2L2 8"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </button>
        </div>
      </div>

      <!-- 向右滚动辅助按钮 -->
      <button
        v-if="canScrollRight"
        type="button"
        class="tab-scroll-arrow right"
        title="向右滚动标签"
        @click="scrollByOffset(160)"
      >
        ›
      </button>
    </div>

    <!-- 右侧固定工具辅助操作区（永不被挤出） -->
    <div v-if="tabs.length > 0" class="tab-actions">
      <span class="tab-count-badge" :title="`当前打开了 ${tabs.length} 个工具标签`">
        {{ tabs.length }}
      </span>
      <button
        type="button"
        class="tab-action-btn"
        title="关闭全部工具标签"
        @click="$emit('close-all')"
      >
        全部关闭
      </button>
    </div>
  </nav>
</template>

<style scoped>
.tab-bar {
  display: flex;
  align-items: center;
  height: 38px;
  background-color: var(--bg-panel);
  border-bottom: 1px solid var(--border);
  user-select: none;
  flex-shrink: 0;
  padding: 0 10px 0 8px;
  gap: 6px;
  overflow: hidden;
  position: relative;
  z-index: 10;
}

/* 主页标签固定在左侧 */
.tab-home {
  padding: 0 10px 0 8px !important;
  font-weight: 500;
  flex-shrink: 0;
}

/* 标签滚动外层包裹区：弹性自适应填充中间剩余空间，min-width: 0 防止撑破父级 */
.tab-scroll-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 0;
  height: 100%;
}

.tab-scroll-container {
  display: flex;
  align-items: center;
  gap: 4px;
  height: 100%;
  width: 100%;
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: none; /* Firefox */
}

.tab-scroll-container::-webkit-scrollbar {
  display: none; /* Chrome / Safari */
}

/* 左右滚动辅助箭头 */
.tab-scroll-arrow {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  z-index: 5;
  width: 20px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-card);
  border: 1px solid var(--border);
  color: var(--text);
  border-radius: 4px;
  cursor: pointer;
  font-size: 15px;
  line-height: 1;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
  transition: all 0.15s;
}

.tab-scroll-arrow:hover {
  background: var(--accent);
  color: #ffffff;
  border-color: var(--accent);
}

.tab-scroll-arrow.left {
  left: 2px;
}

.tab-scroll-arrow.right {
  right: 2px;
}

/* 单个标签项 */
.tab-item {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 28px;
  padding: 0 10px;
  border-radius: 6px;
  font-size: 12.5px;
  color: var(--text);
  font-weight: 500;
  background: transparent;
  border: 1px solid transparent;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
  max-width: 180px;
  flex-shrink: 0;
}

.tab-item:hover {
  background-color: var(--bg-elevated);
  color: var(--accent);
}

.tab-item.active {
  background-color: var(--bg);
  color: var(--text);
  border-color: var(--border);
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.12);
  font-weight: 600;
}

.tab-item.active .tab-icon {
  color: var(--accent);
}

.tab-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-dim);
  flex-shrink: 0;
}

.tab-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tab-close-btn {
  all: unset;
  box-sizing: border-box !important;
  display: inline-flex !important;
  align-items: center !important;
  justify-content: center !important;
  width: 18px !important;
  height: 18px !important;
  min-width: 18px !important;
  min-height: 18px !important;
  padding: 0 !important;
  margin: 0 0 0 5px !important;
  border: none !important;
  border-radius: 4px !important;
  background: var(--code-bg) !important;
  color: var(--text-dim) !important;
  cursor: pointer !important;
  flex-shrink: 0 !important;
  transition: all 0.15s ease !important;
}

.tab-item:hover .tab-close-btn {
  color: var(--text) !important;
  background: var(--border-strong) !important;
}

.tab-item.active .tab-close-btn {
  color: var(--text) !important;
  background: var(--code-bg) !important;
}

.tab-close-btn:hover {
  background-color: #ef4444 !important;
  color: #ffffff !important;
}

/* 右侧操作区：固定保持在右侧，永不被挤出 */
.tab-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  margin-left: auto;
  z-index: 5;
  background-color: var(--bg-panel);
}

.tab-count-badge {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 10px;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  color: var(--text);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.tab-action-btn {
  font-size: 11.5px;
  color: var(--text);
  font-weight: 500;
  background: var(--code-bg);
  border: 1px solid var(--border);
  cursor: pointer;
  padding: 3px 8px;
  border-radius: 4px;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.tab-action-btn:hover {
  color: #ff6b6b;
  border-color: rgba(239, 68, 68, 0.4);
  background-color: rgba(239, 68, 68, 0.1);
}
</style>
