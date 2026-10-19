<!-- TabBody.vue: HTTP 客户端请求 Body 内容编辑器组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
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

    <!-- JSON 编辑器 -->
    <div v-if="currentReq.bodyType === 'json' || currentReq.bodyType === 'raw'" class="json-editor-wrapper">
      <div class="editor-sub-bar">
        <span>{{ currentReq.bodyType === 'json' ? 'JSON 文本内容' : 'Raw 纯文本' }}</span>
        <div class="editor-sub-actions">
          <button v-if="currentReq.bodyType === 'json'" class="mini-btn" @click="emit('prettify-json-body')">
            美化 JSON (Prettify)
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
