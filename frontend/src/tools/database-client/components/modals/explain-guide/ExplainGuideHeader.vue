<!-- EXPLAIN 指南标题栏与窗口模式切换组件：支持居中模态、独立可拖拽浮窗及右侧抽屉视图切换 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  displayMode: {
    type: String,
    required: true,
  },
  isDraggable: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['toggle-mode', 'close'])
</script>

<template>
  <div class="modal-header" :class="{ 'draggable-header': isDraggable }">
    <div class="explain-guide-modal-title">
      <span class="guide-title-icon">
        <IconBase name="sparkle" :size="16" />
      </span>
      <div class="guide-title-text">
        <h4>EXPLAIN 执行计划深度解读指南</h4>
        <span class="guide-title-sub">对照当前查询结果，快速排查索引失效与性能瓶颈</span>
      </div>
    </div>
    <div class="guide-window-controls">
      <!-- 切换为浮窗模式 -->
      <button
        v-if="displayMode !== 'floating'"
        class="window-ctrl-btn"
        title="切换为独立浮窗 (不遮挡背景，可拖拽并排查看)"
        type="button"
        @click="emit('toggle-mode', 'floating')"
      >
        <IconBase name="popout" :size="12" />
        <span>独立浮窗</span>
      </button>

      <!-- 切换为侧栏抽屉模式 -->
      <button
        v-if="displayMode !== 'drawer'"
        class="window-ctrl-btn"
        title="停靠在屏幕右侧抽屉"
        type="button"
        @click="emit('toggle-mode', 'drawer')"
      >
        <IconBase name="columns" :size="12" />
        <span>侧边栏</span>
      </button>

      <!-- 切换为居中模态模式 -->
      <button
        v-if="displayMode !== 'modal'"
        class="window-ctrl-btn"
        title="全屏居中沉浸查看"
        type="button"
        @click="emit('toggle-mode', 'modal')"
      >
        <IconBase name="monitor" :size="12" />
        <span>居中模态</span>
      </button>

      <!-- 关闭按钮 -->
      <button class="modal-close" title="关闭" type="button" @click="emit('close')">
        <IconBase name="close" :size="13" />
      </button>
    </div>
  </div>
</template>
