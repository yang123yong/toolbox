<!-- EditorSearchModal.vue: 现代化查找与替换浮动面板 (对标 VS Code / 高质感卡片设计，替代 CodeMirror 原生丑陋表单) -->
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
const showReplace = ref(true)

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

function handleSearchKeydown(e) {
  if (e.key === 'Enter') {
    e.preventDefault()
    if (e.shiftKey) {
      emit('find-prev')
    } else {
      emit('find-next')
    }
  } else if (e.key === 'Escape') {
    e.preventDefault()
    emit('close')
  }
}

function handleReplaceKeydown(e) {
  if (e.key === 'Enter') {
    e.preventDefault()
    emit('replace')
  } else if (e.key === 'Escape') {
    e.preventDefault()
    emit('close')
  }
}
</script>

<template>
  <Transition name="slide-down">
    <div v-if="visible" class="editor-search-floating-card" @click.stop>
      <!-- 第一行：查找输入与匹配选项 -->
      <div class="search-row">
        <!-- 展开/折叠替换行按钮 -->
        <button
          class="search-btn toggle-arrow"
          :class="{ 'is-expanded': showReplace }"
          type="button"
          :title="showReplace ? '收起替换面板' : '展开替换面板'"
          @click="showReplace = !showReplace"
        >
          <IconBase name="arrow-right" :size="10" />
        </button>

        <!-- 查找输入框 -->
        <div class="search-input-wrap">
          <IconBase name="search" :size="12" class="input-prefix-icon" />
          <input
            ref="searchInputRef"
            v-model="searchText"
            type="text"
            placeholder="查找内容..."
            class="search-input"
            @keydown="handleSearchKeydown"
          />

          <!-- 匹配选项开关 -->
          <div class="search-options">
            <button
              class="opt-btn"
              :class="{ 'is-active': caseSensitive }"
              type="button"
              title="区分大小写 (Match Case)"
              @click="caseSensitive = !caseSensitive"
            >
              <span>Aa</span>
            </button>
            <button
              class="opt-btn"
              :class="{ 'is-active': wholeWord }"
              type="button"
              title="全字匹配 (Match Whole Word)"
              @click="wholeWord = !wholeWord"
            >
              <span>\b</span>
            </button>
            <button
              class="opt-btn"
              :class="{ 'is-active': regexp }"
              type="button"
              title="使用正则表达式 (Use Regular Expression)"
              @click="regexp = !regexp"
            >
              <span>.*</span>
            </button>
          </div>
        </div>

        <!-- 匹配计数指示 -->
        <div class="search-count-badge mono">
          <template v-if="searchText">
            <span v-if="stats.total > 0">{{ stats.current }} / {{ stats.total }}</span>
            <span v-else class="no-match">无匹配</span>
          </template>
          <span v-else class="empty-hint">未输入</span>
        </div>

        <!-- 导航按钮：上一个 / 下一个 -->
        <div class="search-nav-btns">
          <button
            class="search-btn"
            type="button"
            title="查找上一个 (Shift+Enter)"
            :disabled="!searchText || stats.total === 0"
            @click="emit('find-prev')"
          >
            <IconBase name="arrow-up" :size="12" />
          </button>
          <button
            class="search-btn"
            type="button"
            title="查找下一个 (Enter)"
            :disabled="!searchText || stats.total === 0"
            @click="emit('find-next')"
          >
            <IconBase name="arrow-down" :size="12" />
          </button>
        </div>

        <!-- 关闭面板按钮 -->
        <button
          class="search-btn close-search-btn"
          type="button"
          title="关闭查找面板 (Esc)"
          @click="emit('close')"
        >
          <IconBase name="close" :size="11" />
        </button>
      </div>

      <!-- 第二行：替换输入与批量操作按钮 -->
      <div v-if="showReplace" class="search-row replace-row">
        <div class="search-input-wrap indent-icon">
          <IconBase name="redo" :size="12" class="input-prefix-icon" />
          <input
            v-model="replaceText"
            type="text"
            placeholder="替换为..."
            class="search-input"
            @keydown="handleReplaceKeydown"
          />
        </div>

        <!-- 替换操作按钮 -->
        <div class="replace-action-btns">
          <button
            class="replace-btn"
            type="button"
            title="替换当前选中匹配项"
            :disabled="!searchText || stats.total === 0"
            @click="emit('replace')"
          >
            <span>替换</span>
          </button>
          <button
            class="replace-btn primary"
            type="button"
            title="全部替换当前文档中的所有匹配项"
            :disabled="!searchText || stats.total === 0"
            @click="emit('replace-all')"
          >
            <span>全部替换</span>
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>
