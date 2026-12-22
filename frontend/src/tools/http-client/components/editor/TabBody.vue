<!-- TabBody.vue: HTTP 客户端请求 Body 内容编辑器组件 -->
<script setup>
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToolActive } from '@/composables/useToolActive.js'

const props = defineProps({
  currentReq: {
    type: Object,
    required: true,
  },
  formatErrorMsg: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['prettify-json-body', 'on-param-input', 'remove-table-row', 'add-table-row'])

// 控制 JSON / Raw Body 编辑区是否进入全屏放大弹窗模式
const isToolActive = useToolActive('http-client')
const isBodyExpanded = ref(false)
const expandedTextareaRef = ref(null)

const bodyStats = computed(() => {
  const text = props.currentReq?.rawBody || ''
  const lines = text ? text.split('\n').length : 0
  return { lines, chars: text.length }
})

function openExpandedEditor() {
  isBodyExpanded.value = true
  nextTick(() => {
    expandedTextareaRef.value?.focus()
  })
}

function closeExpandedEditor() {
  isBodyExpanded.value = false
}

/**
 * 放大模式下按 Esc 优先关闭编辑浮层，并阻止事件继续冒泡到外层取消请求逻辑
 */
function handleExpandKeydown(e) {
  if (!isToolActive.value) return
  if (e.key === 'Escape' && isBodyExpanded.value) {
    e.preventDefault()
    e.stopPropagation()
    closeExpandedEditor()
  }
}

watch(isBodyExpanded, (expanded) => {
  if (expanded) {
    window.addEventListener('keydown', handleExpandKeydown, true)
  } else {
    window.removeEventListener('keydown', handleExpandKeydown, true)
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleExpandKeydown, true)
})
</script>

<template>
  <div class="tab-content-panel">
    <div class="body-type-selector">
      <label class="radio-label">
        <input v-model="currentReq.bodyType" type="radio" value="none" /> none
      </label>
      <label class="radio-label">
        <input v-model="currentReq.bodyType" type="radio" value="json" /> json (raw)
      </label>
      <label class="radio-label">
        <input v-model="currentReq.bodyType" type="radio" value="x-www-form-urlencoded" /> x-www-form-urlencoded
      </label>
      <label class="radio-label">
        <input v-model="currentReq.bodyType" type="radio" value="form-data" /> form-data
      </label>
      <label class="radio-label">
        <input v-model="currentReq.bodyType" type="radio" value="raw" /> raw (Text)
      </label>
    </div>

    <!-- JSON / Raw 编辑器 -->
    <div v-if="currentReq.bodyType === 'json' || currentReq.bodyType === 'raw'" class="json-editor-wrapper">
      <div class="editor-sub-bar">
        <span>
          {{ currentReq.bodyType === 'json' ? 'JSON 文本内容' : 'Raw 纯文本' }}
          <span class="body-stats-hint">({{ bodyStats.lines }} 行 · {{ bodyStats.chars }} 字符)</span>
        </span>
        <div class="editor-sub-actions">
          <button v-if="currentReq.bodyType === 'json'" class="mini-btn" type="button" @click="emit('prettify-json-body')">
            美化 JSON (Prettify)
          </button>
          <button class="mini-btn expand-body-btn" type="button" title="放大编辑区 (按 Esc 退出)" @click="openExpandedEditor">
            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="15 3 21 3 21 9" />
              <polyline points="9 21 3 21 3 15" />
              <line x1="21" y1="3" x2="14" y2="10" />
              <line x1="3" y1="21" x2="10" y2="14" />
            </svg>
            <span>放大编辑</span>
          </button>
          <span v-if="formatErrorMsg" class="format-err">{{ formatErrorMsg }}</span>
        </div>
      </div>
      <textarea
        v-model="currentReq.rawBody"
        class="body-textarea font-mono"
        placeholder="在此输入请求体内容..."
        spellcheck="false"
      />
    </div>

    <!-- 放大全屏编辑遮罩弹窗（保留在 .apifox-container 树内以直接继承亮/暗主题） -->
    <div v-if="isBodyExpanded" class="body-expand-overlay" @click.self="closeExpandedEditor">
      <div class="body-expand-modal">
        <div class="body-expand-header">
          <div class="body-expand-title">
            <span>{{ currentReq.bodyType === 'json' ? 'JSON 请求体编辑' : 'Raw 请求体编辑' }}</span>
            <span class="body-stats-hint">{{ bodyStats.lines }} 行 · {{ bodyStats.chars }} 字符</span>
            <span v-if="formatErrorMsg" class="format-err">{{ formatErrorMsg }}</span>
          </div>
          <div class="editor-sub-actions">
            <button v-if="currentReq.bodyType === 'json'" class="mini-btn" type="button" @click="emit('prettify-json-body')">
              美化 JSON (Prettify)
            </button>
            <button class="mini-btn close-expand-btn" type="button" @click="closeExpandedEditor">
              退出放大 (Esc)
            </button>
          </div>
        </div>
        <textarea
          ref="expandedTextareaRef"
          v-model="currentReq.rawBody"
          class="body-textarea body-expand-textarea font-mono"
          placeholder="在此输入请求体内容..."
          spellcheck="false"
        />
      </div>
    </div>

    <!-- urlencoded 表格 -->
    <div v-else-if="currentReq.bodyType === 'x-www-form-urlencoded'" class="kv-editor-wrapper">
      <table class="kv-table font-mono">
        <thead>
          <tr>
            <th class="col-enable"></th>
            <th class="col-key">键名 (Key)</th>
            <th class="col-val">键值 (Value)</th>
            <th class="col-desc">说明</th>
            <th class="col-act"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, idx) in currentReq.urlEncodedData" :key="idx">
            <td class="col-enable"><input v-model="item.enabled" type="checkbox" /></td>
            <td><input v-model="item.key" type="text" placeholder="Key" @input="emit('on-param-input', 'urlEncoded', idx)" /></td>
            <td><input v-model="item.value" type="text" placeholder="Value" @input="emit('on-param-input', 'urlEncoded', idx)" /></td>
            <td><input v-model="item.desc" type="text" placeholder="说明" /></td>
            <td class="col-act">
              <button class="row-del-btn" type="button" title="删除行" @click="emit('remove-table-row', 'urlEncoded', idx)">
                <IconBase name="close" :size="11" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <div class="table-bottom-actions">
        <button class="add-row-mini-btn" type="button" @click="emit('add-table-row', 'urlEncoded')">
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="12" y1="5" x2="12" y2="19" />
            <line x1="5" y1="12" x2="19" y2="12" />
          </svg>
          <span>添加 URL-Encoded 参数</span>
        </button>
      </div>
    </div>

    <!-- form-data 表格 -->
    <div v-else-if="currentReq.bodyType === 'form-data'" class="kv-editor-wrapper">
      <table class="kv-table font-mono">
        <thead>
          <tr>
            <th class="col-enable"></th>
            <th class="col-key">参数名 (Key)</th>
            <th class="col-val">文本值 (Value)</th>
            <th class="col-desc">说明</th>
            <th class="col-act"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, idx) in currentReq.formData" :key="idx">
            <td class="col-enable"><input v-model="item.enabled" type="checkbox" /></td>
            <td><input v-model="item.key" type="text" placeholder="Key" @input="emit('on-param-input', 'formData', idx)" /></td>
            <td><input v-model="item.value" type="text" placeholder="Value" @input="emit('on-param-input', 'formData', idx)" /></td>
            <td><input v-model="item.desc" type="text" placeholder="说明" /></td>
            <td class="col-act">
              <button class="row-del-btn" type="button" title="删除行" @click="emit('remove-table-row', 'formData', idx)">
                <IconBase name="close" :size="11" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <div class="table-bottom-actions">
        <button class="add-row-mini-btn" type="button" @click="emit('add-table-row', 'formData')">
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="12" y1="5" x2="12" y2="19" />
            <line x1="5" y1="12" x2="19" y2="12" />
          </svg>
          <span>添加 Form-Data 参数</span>
        </button>
      </div>
    </div>

    <!-- none -->
    <div v-else class="empty-body-tip">
      当前请求未设置 Body 负载
    </div>
  </div>
</template>
