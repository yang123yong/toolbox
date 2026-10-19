<!-- 快捷记事本多标签页浏览与关闭管理组件 -->
<script setup>
import { ref, reactive, watch, nextTick, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  openTabFiles: {
    type: Array,
    required: true,
  },
  activeId: {
    type: String,
    required: true,
  },
  getNodeDisplayName: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'select-tab',
  'close-tab',
  'close-other-tabs',
  'close-tabs-to-right',
  'close-all-tabs',
])

const tabsBarRef = ref(null)

// 1. 自动平滑滚动定位到当前选中的 Tab
function scrollToActiveTab() {
  nextTick(() => {
    if (!tabsBarRef.value || !props.activeId) return
    const activeEl =
      tabsBarRef.value.querySelector(`[data-tab-id="${CSS.escape(props.activeId)}"]`) ||
      tabsBarRef.value.querySelector('.tab-item.active')
    if (activeEl) {
      activeEl.scrollIntoView({
        behavior: 'smooth',
        block: 'nearest',
        inline: 'nearest',
      })
    }
  })
}

watch(() => props.activeId, () => {
  scrollToActiveTab()
})

watch(() => props.openTabFiles.length, () => {
  scrollToActiveTab()
})

onMounted(() => {
  scrollToActiveTab()
  window.addEventListener('click', closeTabMenu)
})

onUnmounted(() => {
  window.removeEventListener('click', closeTabMenu)
})

// 2. 鼠标滚轮横向滚动支持
function handleTabsWheel(e) {
  if (!tabsBarRef.value) return
  if (e.deltaY !== 0) {
    e.preventDefault()
    tabsBarRef.value.scrollLeft += e.deltaY
  }
}

// 3. Tab 专属右键菜单
const tabMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  targetId: '',
})

function openTabContextMenu(e, fileId) {
  tabMenu.visible = true
  tabMenu.x = e.clientX
  tabMenu.y = e.clientY
  tabMenu.targetId = fileId || props.activeId
}

function closeTabMenu() {
  tabMenu.visible = false
}

function handleCloseCurrent() {
  if (tabMenu.targetId) {
    emit('close-tab', tabMenu.targetId)
  }
  closeTabMenu()
}

function handleCloseOthers() {
  if (tabMenu.targetId) {
    emit('close-other-tabs', tabMenu.targetId)
  }
  closeTabMenu()
}

function handleCloseToRight() {
  if (tabMenu.targetId) {
    emit('close-tabs-to-right', tabMenu.targetId)
  }
  closeTabMenu()
}

function handleCloseAll() {
  emit('close-all-tabs')
  closeTabMenu()
}

function canCloseToRight(targetId) {
  const idx = props.openTabFiles.findIndex((f) => f.id === targetId)
  return idx !== -1 && idx < props.openTabFiles.length - 1
}
</script>

<template>
  <div
    ref="tabsBarRef"
    class="tabs-bar"
    @wheel="handleTabsWheel"
    @contextmenu.prevent="openTabContextMenu($event, '')"
  >
    <div
      v-for="file in openTabFiles"
      :key="file.id"
      :data-tab-id="file.id"
      class="tab-item"
      :class="{ active: file.id === activeId }"
      @click="emit('select-tab', file.id)"
      @click.middle.prevent.stop="emit('close-tab', file.id, $event)"
      @contextmenu.prevent.stop="openTabContextMenu($event, file.id)"
    >
      <span class="tab-icon">
        <IconBase name="file" :size="13" />
      </span>
      <span class="tab-name">{{ getNodeDisplayName(file) }}</span>
      <span class="tab-close" title="关闭标签页" @click.stop="emit('close-tab', file.id, $event)">
        <IconBase name="close" :size="11" />
      </span>
    </div>

    <!-- Tab 专属右键菜单 -->
    <div
      v-if="tabMenu.visible"
      class="tab-context-menu"
      :style="{ left: tabMenu.x + 'px', top: tabMenu.y + 'px' }"
      @click.stop
    >
      <div v-if="tabMenu.targetId" class="tab-menu-item" @click="handleCloseCurrent">
        <IconBase name="close" :size="12" />
        <span>关闭当前标签</span>
      </div>
      <div v-if="tabMenu.targetId && openTabFiles.length > 1" class="tab-menu-item" @click="handleCloseOthers">
        <IconBase name="split" :size="12" />
        <span>关闭其他标签</span>
      </div>
      <div v-if="tabMenu.targetId && canCloseToRight(tabMenu.targetId)" class="tab-menu-item" @click="handleCloseToRight">
        <IconBase name="chevron" :size="12" />
        <span>关闭右侧标签</span>
      </div>
      <div v-if="openTabFiles.length > 0" class="tab-menu-divider"></div>
      <div v-if="openTabFiles.length > 0" class="tab-menu-item danger-text" @click="handleCloseAll">
        <IconBase name="trash" :size="12" />
        <span>关闭所有标签</span>
      </div>
    </div>
  </div>
</template>
