<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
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

const emit = defineEmits(['select', 'close', 'close-others', 'close-right', 'close-all'])

const scrollContainerRef = ref(null)
const canScrollLeft = ref(false)
const canScrollRight = ref(false)

// 标签右键菜单状态：{ x, y, tabId }，null 表示未打开
const contextMenu = ref(null)

const contextTabIndex = computed(() => {
  if (!contextMenu.value) return -1
  return props.tabs.findIndex((t) => t.id === contextMenu.value.tabId)
})

const hasRightTabs = computed(() => {
  return contextTabIndex.value >= 0 && contextTabIndex.value < props.tabs.length - 1
})

function openContextMenu(e, tab) {
  const menuWidth = 164
  const menuHeight = 152
  const x = Math.min(e.clientX, window.innerWidth - menuWidth - 8)
  const y = Math.min(e.clientY, window.innerHeight - menuHeight - 8)
  contextMenu.value = { x: Math.max(8, x), y: Math.max(8, y), tabId: tab.id }
}

function closeContextMenu() {
  contextMenu.value = null
}

function handleContextAction(action) {
  const tabId = contextMenu.value?.tabId
  closeContextMenu()
  if (!tabId) return
  if (action === 'close') {
    emit('close', tabId)
  } else if (action === 'close-others') {
    emit('close-others', tabId)
  } else if (action === 'close-right') {
    emit('close-right', tabId)
  } else if (action === 'close-all') {
    emit('close-all')
  }
}

function handleGlobalKeydown(e) {
  if (e.key === 'Escape') {
    closeContextMenu()
  }
}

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
  window.addEventListener('click', closeContextMenu)
  window.addEventListener('blur', closeContextMenu)
  window.addEventListener('keydown', handleGlobalKeydown)
})

function getTabTooltip(tab, index) {
  if (index < 8) {
    return `${tab.name} (Ctrl+${index + 1})`
  }
  if (index === props.tabs.length - 1) {
    return `${tab.name} (Ctrl+9)`
  }
  return tab.name
}

onUnmounted(() => {
  window.removeEventListener('resize', checkScroll)
  window.removeEventListener('click', closeContextMenu)
  window.removeEventListener('blur', closeContextMenu)
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <nav class="tab-bar" aria-label="工具标签栏">
    <!-- 固定主页标签 -->
    <button
      type="button"
      class="tab-item tab-home"
      :class="{ active: activeId === 'home' }"
      title="返回工具箱主页 (Ctrl+0 或 Ctrl+H)"
      @click="$emit('select', 'home')"
    >
      <IconBase name="grid" :size="14" />
      <span class="tab-title">主页</span>
    </button>

    <div class="tab-scroll-wrapper">
      <!-- 向左滚动辅助按钮：内联流式布局，不遮挡标签文字 -->
      <button
        v-if="canScrollLeft"
        type="button"
        class="tab-scroll-arrow left"
        title="向左滚动 (支持滚轮横向滑动)"
        @click="scrollByOffset(-140)"
      >
        <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="15 18 9 12 15 6"/>
        </svg>
      </button>

      <!-- 动态工具标签滚动容器 -->
      <div
        ref="scrollContainerRef"
        class="tab-scroll-container"
        @scroll="checkScroll"
        @wheel="onWheel"
      >
        <div
          v-for="(tab, index) in tabs"
          :key="tab.id"
          class="tab-item"
          :class="{ active: activeId === tab.id }"
          :title="getTabTooltip(tab, index)"
          @click="$emit('select', tab.id)"
          @click.middle.stop="$emit('close', tab.id)"
          @contextmenu.prevent.stop="openContextMenu($event, tab)"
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

      <!-- 向右滚动辅助按钮：内联流式布局，不遮挡标签文字 -->
      <button
        v-if="canScrollRight"
        type="button"
        class="tab-scroll-arrow right"
        title="向右滚动 (支持滚轮横向滑动)"
        @click="scrollByOffset(140)"
      >
        <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="9 18 15 12 9 6"/>
        </svg>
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

    <!-- 标签右键菜单：关闭当前 / 关闭其他 / 关闭右侧 / 关闭全部 -->
    <Teleport to="body">
      <div
        v-if="contextMenu"
        class="tab-context-menu"
        :style="{ left: `${contextMenu.x}px`, top: `${contextMenu.y}px` }"
        role="menu"
        @click.stop
        @contextmenu.prevent
      >
        <button type="button" class="tab-context-item" role="menuitem" @click="handleContextAction('close')">
          关闭当前标签
        </button>
        <button type="button" class="tab-context-item" role="menuitem" @click="handleContextAction('close-others')">
          关闭其他标签
        </button>
        <button
          type="button"
          class="tab-context-item"
          role="menuitem"
          :disabled="!hasRightTabs"
          @click="handleContextAction('close-right')"
        >
          关闭右侧标签
        </button>
        <div class="tab-context-divider"></div>
        <button type="button" class="tab-context-item danger" role="menuitem" @click="handleContextAction('close-all')">
          关闭全部标签
        </button>
      </div>
    </Teleport>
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
  --wails-draggable: none;
  -webkit-app-region: no-drag;
}

.tab-bar.titlebar-tabbar-embedded {
  display: flex !important;
  align-items: center !important;
  height: 100% !important;
  width: 100% !important;
  min-width: 0 !important;
  max-width: 100% !important;
  overflow: hidden !important;
  background-color: transparent !important;
  border: none !important;
  margin: 0 !important;
  padding: 0 4px !important;
  gap: 6px;
  box-sizing: border-box !important;
  --wails-draggable: drag;
  -webkit-app-region: drag;
}

/* 主页标签固定在左侧，保持与普通 tab-item 一致的胶囊规范 */
.tab-home {
  flex-shrink: 0;
  margin: 0 !important;
  --wails-draggable: none;
  -webkit-app-region: no-drag;
}

/* 标签滚动外层包裹区：弹性自适应填充中间剩余空间，min-width: 0 防止撑破父级 */
.tab-scroll-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1 1 auto;
  min-width: 0;
  height: 100%;
  gap: 4px;
  overflow: hidden;
  --wails-draggable: drag;
  -webkit-app-region: drag;
}

.tab-scroll-container {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 100%;
  flex: 1 1 auto;
  min-width: 0;
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: none; /* Firefox */
  scroll-behavior: smooth;
}

.tab-scroll-container::-webkit-scrollbar {
  display: none; /* Chrome / Safari */
}

/* 左右滚动辅助箭头：内联流式自适应排布（高 25px、宽 18px，与胶囊体系统一），绝不遮挡任何标签内容 */
.tab-scroll-arrow {
  position: relative;
  flex-shrink: 0;
  width: 18px;
  height: 25px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  color: var(--text-dim);
  border-radius: 5px;
  cursor: pointer;
  padding: 0;
  transition: all 0.15s ease;
  box-sizing: border-box;
}

.tab-scroll-arrow:hover {
  background-color: var(--bg-elevated);
  color: var(--accent);
  border-color: var(--accent);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

.tab-scroll-arrow:active {
  transform: scale(0.92);
}

.tab-scroll-arrow.left {
  margin-right: 1px;
}

.tab-scroll-arrow.right {
  margin-left: 1px;
}

/* 单个标签项：与搜索栏胶囊规格（高 25px、圆角 6px、边框与底色）完全统一 */
.tab-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 25px;
  padding: 0 9px;
  border-radius: 6px;
  font-size: 12px;
  color: var(--text-dim);
  font-weight: 500;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
  max-width: 180px;
  flex-shrink: 0;
  box-sizing: border-box;
}

.tab-item:hover {
  background-color: var(--bg-elevated);
  border-color: var(--accent);
  color: var(--text);
}

.tab-item.active {
  background-color: var(--bg);
  color: var(--text);
  border-color: var(--accent);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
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
  width: 15px !important;
  height: 15px !important;
  min-width: 15px !important;
  min-height: 15px !important;
  padding: 0 !important;
  margin: 0 0 0 4px !important;
  border: none !important;
  border-radius: 3px !important;
  background: transparent !important;
  color: var(--text-dim) !important;
  cursor: pointer !important;
  flex-shrink: 0 !important;
  transition: all 0.15s ease !important;
}

.tab-item:hover .tab-close-btn {
  color: var(--text) !important;
}

.tab-close-btn:hover {
  background-color: #ef4444 !important;
  color: #ffffff !important;
}

/* 右侧操作区：紧靠搜索栏，间距匀称 */
.tab-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
  margin-left: auto;
  margin-right: 6px;
  z-index: 5;
  background-color: transparent;
  --wails-draggable: none;
  -webkit-app-region: no-drag;
}

.tab-count-badge {
  font-size: 11px;
  height: 20px;
  line-height: 18px;
  padding: 0 6px;
  border-radius: 10px;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  box-sizing: border-box;
}

.tab-action-btn {
  font-size: 11px;
  height: 25px;
  line-height: 23px;
  color: var(--text-dim);
  font-weight: 500;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  cursor: pointer;
  padding: 0 8px;
  border-radius: 6px;
  transition: all 0.15s ease;
  white-space: nowrap;
  box-sizing: border-box;
}

.tab-action-btn:hover {
  color: #ff6b6b;
  border-color: rgba(239, 68, 68, 0.4);
  background-color: rgba(239, 68, 68, 0.1);
}

.tab-context-menu {
  position: fixed;
  z-index: 1000000;
  min-width: 152px;
  padding: 5px;
  border-radius: 9px;
  border: 1px solid var(--border-strong, var(--border));
  background: var(--bg-panel);
  color: var(--text);
  box-shadow: var(--shadow, 0 12px 32px rgba(0, 0, 0, 0.35));
  animation: tab-context-in 0.12s ease-out;
}

@keyframes tab-context-in {
  from {
    opacity: 0;
    transform: translateY(-4px) scale(0.98);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.tab-context-item {
  display: flex;
  align-items: center;
  width: 100%;
  padding: 7px 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text);
  font-size: 12px;
  text-align: left;
  cursor: pointer;
  transition: background 0.12s ease, color 0.12s ease;
}

.tab-context-item:hover:not(:disabled) {
  background: var(--bg-elevated);
}

.tab-context-item:disabled {
  color: var(--text-dim);
  opacity: 0.45;
  cursor: not-allowed;
}

.tab-context-item.danger {
  color: #ef4444;
}

.tab-context-item.danger:hover:not(:disabled) {
  background: rgba(239, 68, 68, 0.12);
}

.tab-context-divider {
  height: 1px;
  margin: 4px 6px;
  background: var(--border);
}
</style>
