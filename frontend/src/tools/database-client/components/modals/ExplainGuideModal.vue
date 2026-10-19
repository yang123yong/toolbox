<!-- EXPLAIN 执行结果深度解读指南：支持独立浮动窗(可拖拽并排对照)、右侧抽屉、居中模态三种模式 -->
<script setup>
import { onUnmounted, reactive, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import ExplainGuideHeader from './explain-guide/ExplainGuideHeader.vue'
import ExplainGuideNav from './explain-guide/ExplainGuideNav.vue'
import ExplainGuideContent from './explain-guide/ExplainGuideContent.vue'

const visible = ref(false)
const activeTab = ref('quick') // 'quick' | 'type' | 'extra' | 'cases'

// 视图模式: 'floating' (独立浮窗，默认最适合边看结果边看指南) | 'drawer' (右侧侧边栏) | 'modal' (居中模态)
const displayMode = ref('floating')

// 浮动窗口位置与拖拽状态
const windowPos = reactive({
  x: Math.max(60, window.innerWidth - 720),
  y: 80,
})

const isDragging = ref(false)
const dragOffset = reactive({ x: 0, y: 0 })

function startDrag(e) {
  if (displayMode.value !== 'floating') return
  if (e.target.closest('button')) return
  isDragging.value = true
  dragOffset.x = e.clientX - windowPos.x
  dragOffset.y = e.clientY - windowPos.y
  window.addEventListener('mousemove', onDrag)
  window.addEventListener('mouseup', stopDrag)
}

function onDrag(e) {
  if (!isDragging.value) return
  const maxX = Math.max(100, window.innerWidth - 250)
  const maxY = Math.max(100, window.innerHeight - 100)
  windowPos.x = Math.min(Math.max(10, e.clientX - dragOffset.x), maxX)
  windowPos.y = Math.min(Math.max(10, e.clientY - dragOffset.y), maxY)
}

function stopDrag() {
  isDragging.value = false
  window.removeEventListener('mousemove', onDrag)
  window.removeEventListener('mouseup', stopDrag)
}

onUnmounted(() => {
  stopDrag()
})

function open(mode) {
  if (mode) displayMode.value = mode
  visible.value = true
}

function close() {
  visible.value = false
}

function toggleMode(targetMode) {
  displayMode.value = targetMode
}

defineExpose({
  open,
  close,
})
</script>

<template>
  <div v-if="visible">
    <!-- 1. 传统居中模态模式 (全屏遮罩) -->
    <div
      v-if="displayMode === 'modal'"
      class="db-modal-mask"
      @click.self="close"
    >
      <div class="db-modal-card large explain-guide-modal-card">
        <ExplainGuideHeader
          :display-mode="displayMode"
          @toggle-mode="toggleMode"
          @close="close"
        />
        <ExplainGuideNav
          :active-tab="activeTab"
          @select="activeTab = $event"
        />
        <ExplainGuideContent :active-tab="activeTab" />
        <div class="modal-footer explain-guide-footer">
          <span class="guide-footer-tip"><IconBase name="sparkle" :size="13" /> 提示：可以在 SQL 控制台直接对照本指南调整 WHERE、JOIN 或 ORDER BY 语句后重新点击「执行 EXPLAIN」验证。</span>
          <button class="tb-btn primary" type="button" @click="close">关闭</button>
        </div>
      </div>
    </div>

    <!-- 2. 独立可拖拽浮动窗模式 (不产生遮罩、支持自由拖动、并排对照) -->
    <div
      v-else-if="displayMode === 'floating'"
      class="explain-floating-window"
      :style="{ left: `${windowPos.x}px`, top: `${windowPos.y}px` }"
    >
      <div class="explain-guide-modal-card in-floating">
        <div @mousedown="startDrag">
          <ExplainGuideHeader
            :display-mode="displayMode"
            :is-draggable="true"
            @toggle-mode="toggleMode"
            @close="close"
          />
        </div>
        <ExplainGuideNav
          :active-tab="activeTab"
          @select="activeTab = $event"
        />
        <ExplainGuideContent :active-tab="activeTab" />
      </div>
    </div>

    <!-- 3. 右侧抽屉侧栏模式 -->
    <div
      v-else-if="displayMode === 'drawer'"
      class="explain-drawer-panel"
    >
      <div class="explain-guide-modal-card in-drawer">
        <ExplainGuideHeader
          :display-mode="displayMode"
          @toggle-mode="toggleMode"
          @close="close"
        />
        <ExplainGuideNav
          :active-tab="activeTab"
          @select="activeTab = $event"
        />
        <ExplainGuideContent :active-tab="activeTab" />
      </div>
    </div>
  </div>
</template>
