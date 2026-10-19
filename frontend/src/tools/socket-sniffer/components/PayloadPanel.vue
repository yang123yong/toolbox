<!-- 抓包应用层载荷内容高亮与复制面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  currentPacket: {
    type: Object,
    default: null,
  },
  payloadViewFormat: {
    type: String,
    default: 'text',
  },
  payloadDisplayContent: {
    type: String,
    default: '',
  },
  copyDataSuccess: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'update:payloadViewFormat',
  'copy-payload',
])
</script>

<template>
  <div class="payload-section">
    <div class="panel-header payload-header">
      <div class="payload-header-left">
        <span class="header-title">应用层数据区 (Data / Payload)</span>
        <span class="payload-badge">
          {{ currentPacket ? currentPacket.payloadLen : 0 }} 字节
        </span>
      </div>
      <div class="payload-header-right">
        <!-- 格式切换：文本形式 (默认) 与 HEX 十六进制 -->
        <div class="payload-format-tabs">
          <button
            :class="['format-btn', { active: payloadViewFormat === 'text' }]"
            type="button"
            title="以可见文本形式展示"
            @click="emit('update:payloadViewFormat', 'text')"
          >
            文本形式
          </button>
          <button
            :class="['format-btn', { active: payloadViewFormat === 'hex' }]"
            type="button"
            title="以 HEX 十六进制展示"
            @click="emit('update:payloadViewFormat', 'hex')"
          >
            HEX
          </button>
        </div>

        <!-- 复制 Data 按钮 -->
        <button
          class="copy-data-btn"
          type="button"
          :disabled="!currentPacket || currentPacket.payloadLen <= 0"
          title="复制 Data 负载内容到剪贴板"
          @click="emit('copy-payload')"
        >
          <span v-if="copyDataSuccess" class="copy-success-icon"><IconBase name="check" :size="12" /> 已复制</span>
          <span v-else>复制 Data</span>
        </button>
      </div>
    </div>

    <div class="payload-content">
      <textarea
        readonly
        class="payload-textarea font-mono"
        :value="payloadDisplayContent"
        :placeholder="currentPacket && currentPacket.payloadLen > 0 ? '' : '当前数据包无应用层有效负载 (Data)'"
      />
    </div>
  </div>
</template>
