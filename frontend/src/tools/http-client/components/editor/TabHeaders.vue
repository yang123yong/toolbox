<!-- TabHeaders.vue: HTTP 客户端请求头编辑器组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  headers: {
    type: Array,
    required: true,
  },
  activeEnv: {
    type: Object,
    default: null,
  },
  cleanTrailingRows: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['on-param-input', 'remove-table-row', 'add-table-row', 'open-env-modal'])
</script>

<template>
  <div class="tab-content-panel">
    <!-- 继承环境全局 Header 横幅 -->
    <div
      v-if="activeEnv && cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length > 0"
      class="inherited-global-banner"
      title="点击打开全局参数配置窗口"
      @click="emit('open-env-modal', 'headers')"
    >
      <svg class="banner-icon-svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <circle cx="12" cy="12" r="10"></circle>
        <line x1="2" y1="12" x2="22" y2="12"></line>
        <path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"></path>
      </svg>
      <span class="banner-text">
        已继承当前环境「<b>{{ activeEnv.name }}</b>」的 <b>{{ cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length }}</b> 个全局 Header
      </span>
      <span class="banner-action-link">查看与配置 →</span>
    </div>

    <table class="kv-table font-mono">
      <thead>
        <tr>
          <th class="col-enable"></th>
          <th class="col-key">请求头 (Header)</th>
          <th class="col-val">Header 值 (Value)</th>
          <th class="col-desc">说明</th>
          <th class="col-act"></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(item, idx) in headers" :key="idx">
          <td class="col-enable"><input v-model="item.enabled" type="checkbox" /></td>
          <td><input v-model="item.key" type="text" placeholder="如 Content-Type, User-Agent" @input="emit('on-param-input', idx)" /></td>
          <td><input v-model="item.value" type="text" placeholder="Value" @input="emit('on-param-input', idx)" /></td>
          <td><input v-model="item.desc" type="text" placeholder="说明" /></td>
          <td class="col-act">
            <button class="row-del-btn" type="button" title="删除请求头" @click="emit('remove-table-row', idx)">
              <IconBase name="close" :size="11" />
            </button>
          </td>
        </tr>
      </tbody>
    </table>

    <div class="table-bottom-actions">
      <button class="add-row-mini-btn" type="button" @click="emit('add-table-row')">
        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <line x1="12" y1="5" x2="12" y2="19" />
          <line x1="5" y1="12" x2="19" y2="12" />
        </svg>
        <span>添加请求头</span>
      </button>
    </div>
  </div>
</template>
