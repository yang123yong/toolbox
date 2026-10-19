<!-- 工作区标签页 (Tab) 右键快捷菜单组件：提供关闭当前、关闭其他、关闭右侧与关闭全部标签操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  tabContextMenu: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'close-current',
  'close-others',
  'close-to-right',
  'close-all',
])
</script>

<template>
  <Teleport to="body">
    <div
      v-if="tabContextMenu?.visible"
      class="db-context-menu tab-context-menu"
      :style="{ left: tabContextMenu.x + 'px', top: tabContextMenu.y + 'px' }"
      @click.stop
      @pointerdown.stop
      @contextmenu.stop.prevent
    >
      <div class="menu-header">
        <span class="menu-header-badge">标签页</span>
        <span class="menu-table-name" :title="tabContextMenu.tab?.title">
          {{ tabContextMenu.tab?.title }}
        </span>
      </div>
      <div class="menu-divider"></div>

      <button
        class="context-menu-item"
        title="关闭当前标签页"
        type="button"
        @click="emit('close-current')"
      >
        <span class="menu-icon">
          <IconBase name="close" :size="13" />
        </span>
        <span class="menu-text">关闭标签页</span>
        <span class="menu-shortcut-hint">Ctrl+W</span>
      </button>

      <button
        class="context-menu-item"
        title="仅保留当前标签页，关闭其他所有标签"
        type="button"
        @click="emit('close-others')"
      >
        <span class="menu-icon">
          <IconBase name="columns" :size="13" />
        </span>
        <span class="menu-text">关闭其他标签页</span>
      </button>

      <button
        class="context-menu-item"
        title="关闭当前标签右侧的所有标签页"
        type="button"
        @click="emit('close-to-right')"
      >
        <span class="menu-icon">
          <IconBase name="arrow-down" :size="13" />
        </span>
        <span class="menu-text">关闭右侧标签页</span>
      </button>

      <div class="menu-divider"></div>

      <button
        class="context-menu-item danger"
        title="关闭当前工作区全部打开的标签页"
        type="button"
        @click="emit('close-all')"
      >
        <span class="menu-icon">
          <IconBase name="trash" :size="13" />
        </span>
        <span class="menu-text">关闭全部标签页</span>
      </button>
    </div>
  </Teleport>
</template>
