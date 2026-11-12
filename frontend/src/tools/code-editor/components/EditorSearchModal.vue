<!-- EditorSearchModal.vue: 居中规范查找与替换弹窗 (完全遵循工具箱统一卡片弹窗规范) -->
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
  <Teleport to="body">
    <div v-if="visible" class="editor-modal-backdrop search-center-backdrop" @click.self="emit('close')">
      <div class="search-modal-card" @click.stop @keydown="handleKeydown">
        <!-- 弹窗头部：标题与关闭按钮 -->
        <div class="search-modal-header">
          <div class="header-title-group">
            <div class="header-icon-badge">
              <IconBase name="search" :size="16" />
            </div>
            <div class="header-texts">
              <h4 class="modal-main-title">查找与替换</h4>
              <span class="modal-sub-tip">快捷键：Enter 查找下一个，Shift+Enter 查找上一个，Esc 关闭</span>
            </div>
          </div>
          <button
            class="modal-close-btn"
            type="button"
            title="关闭 (Esc)"
            @click="emit('close')"
          >
            <IconBase name="close" :size="12" />
          </button>
        </div>

        <!-- 弹窗表单主体 -->
        <div class="search-modal-body">
          <!-- 查找目标输入行 -->
          <div class="form-field-group">
            <label class="field-label">查找目标：</label>
            <div class="input-with-clear">
              <input
                ref="searchInputRef"
                v-model="searchText"
                type="text"
                class="modal-text-input"
                placeholder="输入要查找的字符或正则表达式..."
              />
              <button
                v-if="searchText"
                class="clear-input-btn"
                type="button"
                title="清空输入"
                @click="searchText = ''"
              >
                <IconBase name="close" :size="10" />
              </button>
            </div>
          </div>

          <!-- 替换为输入行 -->
          <div class="form-field-group">
            <label class="field-label">替换为：</label>
            <div class="input-with-clear">
              <input
                v-model="replaceText"
                type="text"
                class="modal-text-input"
                placeholder="输入要替换的新内容..."
              />
              <button
                v-if="replaceText"
                class="clear-input-btn"
                type="button"
                title="清空输入"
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
                <span class="match-badge-success">共找到 {{ stats.total }} 处匹配</span>
                <span class="match-current-text">当前位于第 {{ stats.current }} 处</span>
              </template>
              <template v-else>
                <span class="match-badge-empty">未在当前文档中找到匹配项</span>
              </template>
            </div>
            <div v-else class="status-match-info idle">
              <span>输入内容后自动在文档中高亮并搜索</span>
            </div>
          </div>
        </div>

        <!-- 弹窗底部操作按钮 -->
        <div class="search-modal-footer">
          <!-- 查找导航组 -->
          <div class="footer-btn-group">
            <button
              class="modal-action-btn"
              type="button"
              :disabled="!searchText || stats.total === 0"
              @click="emit('find-prev')"
            >
              <IconBase name="arrow-up" :size="12" />
              <span>上一个</span>
            </button>
            <button
              class="modal-action-btn primary"
              type="button"
              :disabled="!searchText || stats.total === 0"
              @click="emit('find-next')"
            >
              <IconBase name="arrow-down" :size="12" />
              <span>下一个</span>
            </button>
          </div>

          <!-- 替换与关闭组 -->
          <div class="footer-btn-group">
            <button
              class="modal-action-btn"
              type="button"
              :disabled="!searchText || stats.total === 0"
              @click="emit('replace')"
            >
              <span>替换</span>
            </button>
            <button
              class="modal-action-btn danger-hover"
              type="button"
              :disabled="!searchText || stats.total === 0"
              @click="emit('replace-all')"
            >
              <span>全部替换</span>
            </button>
            <button
              class="modal-action-btn cancel"
              type="button"
              @click="emit('close')"
            >
              <span>关闭</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
