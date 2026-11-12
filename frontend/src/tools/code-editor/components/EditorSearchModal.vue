<!-- EditorSearchModal.vue: 右上角紧凑无蒙层浮动查找与替换卡片 (对标 VS Code / 高度可见不遮挡代码) -->
<script setup>
import { ref, watch, nextTick } from 'vue'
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
const searchText = ref('')
const replaceText = ref('')
const caseSensitive = ref(false)
const regexp = ref(false)
const wholeWord = ref(false)

function emitQuery() {
  emit('update-query', {
    text: searchText.value,
    replaceText: replaceText.value,
    caseSensitive: caseSensitive.value,
    regexp: regexp.value,
    wholeWord: wholeWord.value,
  })
}

watch([searchText, replaceText, caseSensitive, regexp, wholeWord], () => {
  emitQuery()
})

watch(
  () => props.visible,
  (val) => {
    if (val) {
      nextTick(() => {
        searchInputRef.value?.focus()
        searchInputRef.value?.select()
        emitQuery()
      })
    }
  }
)

function handleKeydown(e) {
  if (e.key === 'Escape') {
    e.preventDefault()
    emit('close')
  } else if (e.key === 'Enter') {
    e.preventDefault()
    if (e.shiftKey) {
      emit('find-prev')
    } else {
      emit('find-next')
    }
  }
}
</script>

<template>
  <div
    v-if="visible"
    class="editor-search-floating-card"
    @click.stop
    @keydown="handleKeydown"
  >
    <!-- 卡片头部：标题与关闭按钮 -->
    <div class="search-modal-header">
      <div class="header-title-group">
        <IconBase name="search" :size="13" />
        <h4 class="modal-main-title">查找与替换</h4>
      </div>
      <button
        class="modal-close-btn"
        type="button"
        title="关闭查找替换 (Esc)"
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
          <template v-if="stats.total > 0">
            <span class="match-badge-success">共 {{ stats.total }} 处匹配</span>
            <span class="match-current-text">第 {{ stats.current }} 处</span>
          </template>
          <template v-else>
            <span class="match-badge-empty">未在当前文档中找到匹配项</span>
          </template>
        </div>
        <div v-else class="status-match-info idle">
          <span>输入关键字自动高亮匹配</span>
        </div>
      </div>
    </div>

    <!-- 卡片底部操作按钮 -->
    <div class="search-modal-footer">
      <!-- 查找导航组 -->
      <div class="footer-btn-group">
        <button
          class="modal-action-btn"
          type="button"
          :disabled="!searchText || stats.total === 0"
          title="查找上一个 (Shift+Enter)"
          @click="emit('find-prev')"
        >
          <IconBase name="arrow-up" :size="11" />
          <span>上一个</span>
        </button>
        <button
          class="modal-action-btn primary"
          type="button"
          :disabled="!searchText || stats.total === 0"
          title="查找下一个 (Enter)"
          @click="emit('find-next')"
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
          :disabled="!searchText || stats.total === 0"
          title="替换当前匹配项"
          @click="emit('replace')"
        >
          <span>替换</span>
        </button>
        <button
          class="modal-action-btn danger-hover"
          type="button"
          :disabled="!searchText || stats.total === 0"
          title="替换文档中所有匹配项"
          @click="emit('replace-all')"
        >
          <span>全部替换</span>
        </button>
      </div>
    </div>
  </div>
</template>
