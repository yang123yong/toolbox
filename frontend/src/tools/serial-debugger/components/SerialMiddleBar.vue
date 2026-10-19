<!-- SerialMiddleBar.vue: 串口中间控制条，提供快速清屏、数据转储、显示格式开关与快捷模板选择。 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  logsCount: {
    type: Number,
    default: 0,
  },
  receiveConfig: {
    type: Object,
    required: true,
  },
  templates: {
    type: Array,
    required: true,
  },
  errorMessage: {
    type: String,
    default: '',
  },
})

const selectedTemplate = defineModel('selectedTemplate')

const emit = defineEmits([
  'clear-logs',
  'export-logs',
  'clear-send',
  'template-change',
  'dismiss-error',
])

function handleBarWheel(e) {
  const el = e.currentTarget
  if (el && e.deltaY !== 0) {
    el.scrollLeft += e.deltaY
  }
}
</script>

<template>
  <div>
    <!-- 中部跨栏控制条 (SSCOM 操作栏) -->
    <div class="sscom-middle-bar" @wheel.passive="handleBarWheel">
      <div class="bar-left-actions">
        <button
          type="button"
          class="tool-btn danger-hover"
          title="清空当前接收窗口中的所有记录"
          @click="emit('clear-logs')"
        >
          <IconBase name="trash" :size="13" />
          <span>清空窗口</span>
        </button>
        <button
          type="button"
          class="tool-btn"
          title="导出接收区数据为本地文本文件"
          :disabled="logsCount === 0"
          @click="emit('export-logs')"
        >
          <IconBase name="file" :size="13" />
          <span>保存数据</span>
        </button>
        <button
          type="button"
          class="tool-btn"
          title="清空下方发送输入框"
          @click="emit('clear-send')"
        >
          <IconBase name="close" :size="13" />
          <span>清发送区</span>
        </button>
      </div>

      <div class="bar-right-options">
        <label class="check-item">
          <input v-model="receiveConfig.hexDisplay" type="checkbox" />
          <span class="check-text font-bold">HEX显示</span>
        </label>

        <label class="check-item">
          <input v-model="receiveConfig.showTimestamp" type="checkbox" />
          <span class="check-text">加时间戳和分包显示</span>
        </label>

        <label class="check-item">
          <input v-model="receiveConfig.autoScroll" type="checkbox" />
          <span class="check-text">自动滚屏</span>
        </label>

        <!-- 快捷指令模版下拉 -->
        <div class="template-selector-wrap">
          <select
            v-model="selectedTemplate"
            class="template-select"
            @change="emit('template-change')"
          >
            <option v-for="t in templates" :key="t.label" :value="t.value">
              {{ t.label }}
            </option>
          </select>
        </div>
      </div>
    </div>

    <!-- 错误提示横幅 (若有) -->
    <div v-if="errorMessage" class="error-strip">
      <span class="err-icon">
        <IconBase name="alert" :size="14" />
      </span>
      <span class="err-msg">{{ errorMessage }}</span>
      <button class="err-close" type="button" title="关闭提示" @click="emit('dismiss-error')">
        <IconBase name="close" :size="12" />
      </button>
    </div>
  </div>
</template>
