<!-- WorkspaceTabBar.vue: 数据库客户端主工作区标签栏组件，支持多标签横向滚轮滚动、右键菜单与快捷关闭 -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

defineProps({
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

defineExpose({
  tabsListEl,
})
</script>

<template>
  <div class="tabs-header">
    <div
      ref="tabsListEl"
      class="tabs-list"
      @wheel="emit('wheel', $event)"
    >
      <div
        v-for="tab in openTabs"
        :key="tab.id"
        :data-tab-id="tab.id"
        class="tab-item"
        :class="{ active: activeRightTabId === tab.id }"
        @click="emit('select', tab.id)"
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

    <!-- 标签页头部右侧快捷操作区 (关闭所有 / 批量操作) -->
    <div v-if="openTabs.length > 0" class="tabs-header-actions">
      <button
        v-if="openTabs.length > 1"
        class="tab-header-action-btn"
        title="关闭除当前选中的标签页以外的所有标签"
        @click="emit('close-other', activeRightTabId)"
      >
        <span>关闭其他</span>
      </button>
      <button
        class="tab-header-action-btn danger"
        title="关闭全部标签页"
        @click="emit('close-all')"
      >
        <span>全部关闭 ({{ openTabs.length }})</span>
      </button>
    </div>
  </div>
</template>
