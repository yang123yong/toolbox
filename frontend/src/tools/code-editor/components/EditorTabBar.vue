<!-- EditorTabBar.vue: 多标签页管理导航栏 (支持滚轮水平滚动、未保存标点、快捷关闭与右键菜单) -->
<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tabs: { type: Array, required: true },
  activeTabId: { type: String, required: true },
})

const emit = defineEmits([
  'select-tab',
  'close-tab',
  'close-other-tabs',
  'close-tabs-to-right',
  'close-all-tabs',
  'new-tab',
])

const { copy } = useClipboard()

const tabsScrollRef = ref(null)

// 滚轮横向滚动支持
function handleWheel(e) {
  if (!tabsScrollRef.value) return
  if (Math.abs(e.deltaX) > Math.abs(e.deltaY)) return
  tabsScrollRef.value.scrollLeft += e.deltaY * 0.7
}

// 右键上下文菜单状态
const contextMenu = ref({
  visible: false,
  x: 0,
  y: 0,
  tab: null,
})

function handleContextMenu(e, tab) {
  e.preventDefault()
  contextMenu.value = {
    visible: true,
    x: e.clientX,
    y: e.clientY,
    tab,
  }
}

function closeContextMenu() {
  contextMenu.value.visible = false
}

function handleMenuAction(action) {
  const tab = contextMenu.value.tab
  closeContextMenu()
  if (!tab) return

  switch (action) {
    case 'close':
      emit('close-tab', tab.id)
      break
    case 'closeOther':
      emit('close-other-tabs', tab.id)
      break
    case 'closeRight':
      emit('close-tabs-to-right', tab.id)
      break
    case 'closeAll':
      emit('close-all-tabs')
      break
    case 'copyPath':
      if (tab.filePath) {
        copy(tab.filePath)
      }
      break
  }
}

// 全局点击自动关闭右键菜单
function handleGlobalClick(e) {
  if (contextMenu.value.visible) {
    closeContextMenu()
  }
}

onMounted(() => {
  window.addEventListener('click', handleGlobalClick)
})

onUnmounted(() => {
  window.removeEventListener('click', handleGlobalClick)
})

// 根据语言或扩展名返回图标名
function getTabIcon(tab) {
  const ext = (tab.ext || '').toLowerCase()
  if (['.js', '.ts', '.jsx', '.tsx', '.py', '.go', '.java', '.c', '.cpp', '.rs'].includes(ext)) {
    return 'code'
  }
  if (['.json', '.yaml', '.yml', '.xml'].includes(ext)) {
    return 'terminal'
  }
  if (['.md', '.markdown', '.txt', '.log'].includes(ext)) {
    return 'file'
  }
  return 'code'
}
</script>

<template>
  <div class="editor-tabbar-container">
    <!-- 标签滚动容器 -->
    <div
      ref="tabsScrollRef"
      class="editor-tabs-scroll"
      @wheel.passive="handleWheel"
    >
      <div
        v-for="tab in tabs"
        :key="tab.id"
        class="editor-tab-item"
        :class="{ 'is-active': tab.id === activeTabId, 'is-dirty': tab.isDirty }"
        :title="tab.filePath ? `${tab.name}\n${tab.filePath}` : tab.name"
        @click="emit('select-tab', tab.id)"
        @contextmenu="handleContextMenu($event, tab)"
      >
        <!-- 语言/文件图标 -->
        <IconBase :name="getTabIcon(tab)" :size="13" class="tab-type-icon" />

        <!-- 文件标题 -->
        <span class="tab-title-text">{{ tab.name }}</span>

        <!-- 未保存状态圆点 -->
        <span v-if="tab.isDirty" class="tab-dirty-dot" title="存在未保存更改">•</span>

        <!-- 关闭按钮 -->
        <button
          class="tab-close-btn"
          type="button"
          title="关闭标签页 (Ctrl+W)"
          @click.stop="emit('close-tab', tab.id)"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>

      <!-- 新建标签按钮 -->
      <button
        class="new-tab-btn"
        type="button"
        title="新建文本文件 (Ctrl+N)"
        @click="emit('new-tab')"
      >
        <IconBase name="plus" :size="12" />
      </button>
    </div>

    <!-- 右键上下文菜单 -->
    <Teleport to="body">
      <div
        v-if="contextMenu.visible"
        class="editor-context-menu"
        :style="{ left: `${contextMenu.x}px`, top: `${contextMenu.y}px` }"
        @click.stop
      >
        <button class="ctx-item" type="button" @click="handleMenuAction('close')">
          <IconBase name="close" :size="12" />
          <span>关闭当前</span>
        </button>
        <button class="ctx-item" type="button" @click="handleMenuAction('closeOther')">
          <span>关闭其他标签页</span>
        </button>
        <button class="ctx-item" type="button" @click="handleMenuAction('closeRight')">
          <span>关闭右侧标签页</span>
        </button>
        <div class="ctx-divider"></div>
        <button class="ctx-item" type="button" @click="handleMenuAction('closeAll')">
          <span>全部关闭</span>
        </button>
        <div v-if="contextMenu.tab?.filePath" class="ctx-divider"></div>
        <button
          v-if="contextMenu.tab?.filePath"
          class="ctx-item"
          type="button"
          @click="handleMenuAction('copyPath')"
        >
          <IconBase name="copy" :size="12" />
          <span>复制完整路径</span>
        </button>
      </div>
    </Teleport>
  </div>
</template>

