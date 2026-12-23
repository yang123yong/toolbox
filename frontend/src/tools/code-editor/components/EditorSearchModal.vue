<!-- EditorSearchModal.vue: 右上角紧凑无蒙层浮动查找与替换卡片 (对标 VS Code / 高度可见不遮挡代码) -->
<script setup>
import { computed, ref, watch, nextTick, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  stats: {
    type: Object,
    default: () => ({ current: 0, total: 0 }),
  },
})

const emit = defineEmits([
  'close',
  'find-next',
  'find-prev',
  'replace',
  'replace-all',
  'update-query',
])

const searchInputRef = ref(null)
const cardRef = ref(null)
const searchText = ref('')
const replaceText = ref('')
const caseSensitive = ref(false)
const regexp = ref(false)
const wholeWord = ref(false)
// 输入变化后不实时扫描整份文档，按 Enter 或点击查找/替换按钮时再应用查询
const searchDirty = ref(false)
const replaceDirty = ref(false)

// 卡片拖拽状态：dragPos 为相对编辑器容器左上角的像素坐标，null 表示使用默认右上角定位
const dragPos = ref(null)
const isDragging = ref(false)
let dragState = null

const dragStyle = computed(() => {
  if (!dragPos.value) return {}
  return {
    left: `${dragPos.value.left}px`,
    top: `${dragPos.value.top}px`,
    right: 'auto',
  }
})

function clampDrag(left, top, bounds) {
  const maxLeft = Math.max(0, bounds.parentWidth - bounds.cardWidth)
  const maxTop = Math.max(0, bounds.parentHeight - bounds.cardHeight)
  return {
    left: Math.min(Math.max(0, left), maxLeft),
    top: Math.min(Math.max(0, top), maxTop),
  }
}

function measureBounds() {
  const card = cardRef.value
  if (!card) return null
  const parent = card.offsetParent || card.parentElement
  if (!parent) return null
  const cardRect = card.getBoundingClientRect()
  const parentRect = parent.getBoundingClientRect()
  return {
    parentWidth: parentRect.width,
    parentHeight: parentRect.height,
    cardWidth: cardRect.width,
    cardHeight: cardRect.height,
    left: cardRect.left - parentRect.left,
    top: cardRect.top - parentRect.top,
  }
}

function startDrag(e) {
  if (e.button !== undefined && e.button !== 0) return
  if (e.target?.closest?.('.modal-close-btn')) return
  const bounds = measureBounds()
  if (!bounds) return
  dragState = {
    pointerId: e.pointerId,
    startX: e.clientX,
    startY: e.clientY,
    startLeft: bounds.left,
    startTop: bounds.top,
    bounds,
  }
  dragPos.value = { left: bounds.left, top: bounds.top }
  isDragging.value = true
  e.preventDefault()
  window.addEventListener('pointermove', onDragMove)
  window.addEventListener('pointerup', stopDrag)
  window.addEventListener('pointercancel', stopDrag)
}

function onDragMove(e) {
  if (!dragState) return
  if (e.pointerId !== undefined && dragState.pointerId !== undefined && e.pointerId !== dragState.pointerId) return
  const next = clampDrag(
    dragState.startLeft + (e.clientX - dragState.startX),
    dragState.startTop + (e.clientY - dragState.startY),
    dragState.bounds
  )
  dragPos.value = next
}

function stopDrag(e) {
  if (dragState && e && e.pointerId !== undefined && dragState.pointerId !== undefined && e.pointerId !== dragState.pointerId) return
  dragState = null
  isDragging.value = false
  window.removeEventListener('pointermove', onDragMove)
  window.removeEventListener('pointerup', stopDrag)
  window.removeEventListener('pointercancel', stopDrag)
}

// 容器尺寸变化或重新打开时把卡片拉回可见区域
function clampCurrentPosition() {
  if (!dragPos.value) return
  const bounds = measureBounds()
  if (!bounds) return
  dragPos.value = clampDrag(bounds.left, bounds.top, bounds)
}

onMounted(() => {
  window.addEventListener('resize', clampCurrentPosition)
})

onUnmounted(() => {
  stopDrag()
  window.removeEventListener('resize', clampCurrentPosition)
})

function emitQuery() {
  searchDirty.value = false
  replaceDirty.value = false
  emit('update-query', {
    text: searchText.value,
    replaceText: replaceText.value,
    caseSensitive: caseSensitive.value,
    regexp: regexp.value,
    wholeWord: wholeWord.value,
  })
}

// 仅标记待查找，不在每次按键时扫描整份文档（大日志文件输入会卡顿）
watch([searchText, caseSensitive, regexp, wholeWord], () => {
  if (!searchText.value) {
    // 清空关键字时立即清除编辑器里的匹配高亮（空查询无需扫描文档）
    emitQuery()
    return
  }
  searchDirty.value = true
})

watch(replaceText, () => {
  replaceDirty.value = true
})

// 执行查找/替换前确保最新输入已应用到查询
function ensureQueryApplied() {
  if (searchDirty.value || replaceDirty.value) {
    emitQuery()
  }
}

// 点击「查找」：应用最新输入并统计整份文档的匹配数量（不跳转当前位置）
function requestSearch() {
  if (!searchText.value) return
  emitQuery()
}

function requestFindNext() {
  if (!searchText.value) return
  ensureQueryApplied()
  emit('find-next')
}

function requestFindPrev() {
  if (!searchText.value) return
  ensureQueryApplied()
  emit('find-prev')
}

function requestReplace() {
  if (!searchText.value) return
  ensureQueryApplied()
  emit('replace')
}

function requestReplaceAll() {
  if (!searchText.value) return
  ensureQueryApplied()
  emit('replace-all')
}

watch(
  () => props.visible,
  (val) => {
    if (val) {
      nextTick(() => {
        searchInputRef.value?.focus()
        searchInputRef.value?.select()
        emitQuery()
        clampCurrentPosition()
      })
    }
  }
)

function handleKeydown(e) {
  if (e.key === 'Escape') {
    e.preventDefault()
    emit('close')
  } else if (e.key === 'Enter' && e.target?.tagName === 'INPUT') {
    e.preventDefault()
    if (searchDirty.value || replaceDirty.value) {
      // 首次回车先执行查找并统计匹配数量，之后回车再逐个定位
      requestSearch()
    } else if (e.shiftKey) {
      requestFindPrev()
    } else {
      requestFindNext()
    }
  }
}
</script>

<template>
  <div
    v-if="visible"
    ref="cardRef"
    class="editor-search-floating-card"
    :class="{ 'is-dragging': isDragging }"
    :style="dragStyle"
    @click.stop
    @keydown="handleKeydown"
  >
    <!-- 卡片头部：标题与关闭按钮（按住可拖动面板） -->
    <div class="search-modal-header" title="按住标题栏拖动面板" @pointerdown="startDrag">
      <div class="header-title-group">
        <IconBase name="search" :size="13" />
        <h4 class="modal-main-title">查找与替换</h4>
      </div>
      <button
        class="modal-close-btn"
        type="button"
        title="关闭查找替换 (Esc)"
        @pointerdown.stop
        @click="emit('close')"
      >
        <IconBase name="close" :size="11" />
      </button>
    </div>

    <!-- 卡片表单主体 -->
    <div class="search-modal-body">
      <!-- 查找目标输入行 -->
      <div class="form-field-group">
        <div class="input-with-clear">
          <input
            ref="searchInputRef"
            v-model="searchText"
            type="text"
            class="modal-text-input"
            placeholder="查找目标 (Enter 下一个，Shift+Enter 上一个)..."
          />
          <button
            v-if="searchText"
            class="clear-input-btn"
            type="button"
            title="清空查找内容"
            @click="searchText = ''"
          >
            <IconBase name="close" :size="10" />
          </button>
        </div>
      </div>

      <!-- 替换为输入行 -->
      <div class="form-field-group">
        <div class="input-with-clear">
          <input
            v-model="replaceText"
            type="text"
            class="modal-text-input"
            placeholder="替换为..."
          />
          <button
            v-if="replaceText"
            class="clear-input-btn"
            type="button"
            title="清空替换内容"
            @click="replaceText = ''"
          >
            <IconBase name="close" :size="10" />
          </button>
        </div>
      </div>

      <!-- 匹配选项复选框 -->
      <div class="search-options-row">
        <label class="search-checkbox-label">
          <input v-model="caseSensitive" type="checkbox" class="modal-checkbox" />
          <span>区分大小写 (Aa)</span>
        </label>
        <label class="search-checkbox-label">
          <input v-model="wholeWord" type="checkbox" class="modal-checkbox" />
          <span>全字匹配 (\b)</span>
        </label>
        <label class="search-checkbox-label">
          <input v-model="regexp" type="checkbox" class="modal-checkbox" />
          <span>正则表达式 (.*)</span>
        </label>
      </div>

      <!-- 匹配统计状态指示栏 -->
      <div class="search-status-bar">
        <div v-if="searchText" class="status-match-info mono">
          <template v-if="searchDirty">
            <span class="match-current-text">按 Enter 或点击「查找」开始查找</span>
          </template>
          <template v-else-if="stats.total > 0">
            <span class="match-badge-success">共 {{ stats.total }} 处匹配</span>
            <span class="match-current-text">第 {{ stats.current }} 处</span>
          </template>
          <template v-else>
            <span class="match-badge-empty">未在当前文档中找到匹配项</span>
          </template>
        </div>
        <div v-else class="status-match-info idle">
          <span>输入关键字后按 Enter 或点击「查找」统计匹配数量</span>
        </div>
      </div>
    </div>

    <!-- 卡片底部操作按钮 -->
    <div class="search-modal-footer">
      <!-- 查找与导航组 -->
      <div class="footer-btn-group">
        <button
          class="modal-action-btn primary"
          type="button"
          :disabled="!searchText"
          title="查找并统计匹配数量 (Enter)"
          @click="requestSearch"
        >
          <IconBase name="search" :size="11" />
          <span>查找</span>
        </button>
        <button
          class="modal-action-btn"
          type="button"
          :disabled="!searchText"
          title="查找上一个 (Shift+Enter)"
          @click="requestFindPrev"
        >
          <IconBase name="arrow-up" :size="11" />
          <span>上一个</span>
        </button>
        <button
          class="modal-action-btn"
          type="button"
          :disabled="!searchText"
          title="查找下一个 (Enter)"
          @click="requestFindNext"
        >
          <IconBase name="arrow-down" :size="11" />
          <span>下一个</span>
        </button>
      </div>

      <!-- 替换操作组 -->
      <div class="footer-btn-group">
        <button
          class="modal-action-btn"
          type="button"
          :disabled="!searchText"
          title="替换当前匹配项"
          @click="requestReplace"
        >
          <span>替换</span>
        </button>
        <button
          class="modal-action-btn danger-hover"
          type="button"
          :disabled="!searchText"
          title="替换文档中所有匹配项"
          @click="requestReplaceAll"
        >
          <span>全部替换</span>
        </button>
      </div>
    </div>
  </div>
</template>
