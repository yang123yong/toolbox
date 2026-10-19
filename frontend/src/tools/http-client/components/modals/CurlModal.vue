<!-- CurlModal.vue: HTTP 客户端 cURL 导入与导出弹窗组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  curlTab: {
    type: String,
    default: 'import',
  },
  curlInputText: {
    type: String,
    default: '',
  },
  curlExportText: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'close',
  'update:curlTab',
  'update:curlInputText',
  'parse-and-import-curl',
  'copy-text',
])
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click="emit('close')">
    <div class="modal-dialog curl-dialog" @click.stop>
      <div class="modal-header">
        <div class="modal-tabs">
          <button :class="['m-tab', { active: curlTab === 'import' }]" @click="emit('update:curlTab', 'import')">导入 cURL</button>
          <button :class="['m-tab', { active: curlTab === 'export' }]" @click="emit('update:curlTab', 'export')">导出 cURL</button>
        </div>
        <button class="modal-close-btn" @click="emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="modal-body">
        <div v-if="curlTab === 'import'">
          <p class="modal-desc">粘贴任意终端 cURL 命令，将自动解析填入当前接口：</p>
          <textarea
            :value="curlInputText"
            class="curl-textarea font-mono"
            placeholder="curl -X POST https://... -H '...' -d '...'"
            @input="emit('update:curlInputText', $event.target.value)"
          ></textarea>
        </div>
        <div v-else>
          <p class="modal-desc">可直接复制到终端中执行的 cURL 命令行：</p>
          <textarea :value="curlExportText" readonly class="curl-textarea font-mono"></textarea>
        </div>
      </div>
      <div class="modal-footer">
        <button class="ghost-btn" @click="emit('close')">关闭</button>
        <button v-if="curlTab === 'import'" class="primary-act-btn" @click="emit('parse-and-import-curl')">解析导入</button>
        <button v-else class="primary-act-btn" @click="emit('copy-text', curlExportText)">复制 cURL 命令</button>
      </div>
    </div>
  </div>
</template>
