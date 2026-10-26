<script setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  openTabs: {
    type: Array,
    required: true,
  },
  activeRightTabId: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'select',
  'close',
  'contextmenu',
  'wheel',
  'close-other',
  'close-all',
])

const tabsListEl = ref(null)
const canScrollLeft = ref(false)
const canScrollRight = ref(false)

function checkScroll() {
  if (!tabsListEl.value) return
  const el = tabsListEl.value
  canScrollLeft.value = el.scrollLeft > 2
  canScrollRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 4
}

function scrollByOffset(offset) {
  if (!tabsListEl.value) return
  tabsListEl.value.scrollBy({ left: offset, behavior: 'smooth' })
  setTimeout(checkScroll, 200)
}

watch(
  () => props.activeRightTabId,
  () => {
    nextTick(checkScroll)
  }
)

watch(
  () => props.openTabs.length,
  () => {
    nextTick(checkScroll)
  }
)

onMounted(() => {
  nextTick(checkScroll)
  window.addEventListener('resize', checkScroll)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkScroll)
})

defineExpose({
  tabsListEl,
  checkScroll,
})
</script>

<template>
  <div class="tabs-header">
    <!-- 向左滚动辅助按钮：无原生滚动条时的优雅导航 -->
    <button
      v-if="canScrollLeft"
      type="button"
      class="tab-scroll-arrow left"
      title="向左滚动标签"
      @click="scrollByOffset(-140)"
    >
      <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
        <polyline points="15 18 9 12 15 6"/>
      </svg>
    </button>

    <div
      ref="tabsListEl"
      class="tabs-list"
      @scroll="checkScroll"
      @wheel="emit('wheel', $event)"
    >
      <div
        v-for="tab in openTabs"
        :key="tab.id"
        :data-tab-id="tab.id"
        class="tab-item"
        :class="{ active: activeRightTabId === tab.id }"
        @click="emit('select', tab.id)"
        @click.middle.prevent.stop="emit('close', tab.id)"
        @contextmenu.prevent="emit('contextmenu', $event, tab)"
      >
        <span class="tab-type-icon">
          <template v-if="tab.type === 'db-overview'">
            <svg class="db-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
              <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
              <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
            </svg>
          </template>
          <template v-else-if="tab.type === 'table-data'">
            <svg class="table-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="3" y="4" width="18" height="16" rx="2"></rect>
              <line x1="3" y1="9" x2="21" y2="9"></line>
              <line x1="9" y1="9" x2="9" y2="20"></line>
            </svg>
          </template>
          <template v-else-if="tab.type === 'table-schema'">
            <IconBase name="columns" :size="13" />
          </template>
          <template v-else-if="tab.type === 'table-design'">
            <IconBase name="settings" :size="13" />
          </template>
          <template v-else>
            <IconBase name="lightning" :size="13" />
          </template>
        </span>
        <span class="tab-title">{{ tab.title }}</span>
        <button
          class="tab-close-btn"
          title="关闭标签"
          @click.stop="emit('close', tab.id)"
        >
          <svg class="tab-close-svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
            <line x1="4" y1="4" x2="12" y2="12"></line>
            <line x1="12" y1="4" x2="4" y2="12"></line>
          </svg>
        </button>
      </div>
    </div>

    <!-- 向右滚动辅助按钮：无原生滚动条时的优雅导航 -->
    <button
      v-if="canScrollRight"
      type="button"
      class="tab-scroll-arrow right"
      title="向右滚动标签"
      @click="scrollByOffset(140)"
    >
      <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
        <polyline points="9 18 15 12 9 6"/>
      </svg>
    </button>
  </div>
</template>
