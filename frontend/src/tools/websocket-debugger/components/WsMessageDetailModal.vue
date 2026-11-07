<!-- WsMessageDetailModal.vue: WebSocket 消息内容详情、JSON 排版与 Hex 十六进制审计弹窗 -->
<script setup>
import { computed, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  visible: { type: Boolean, default: false },
  msg: { type: Object, default: null },
})

const emit = defineEmits(['close'])
const { copy } = useClipboard()

const activeTab = ref('raw') // 'formatted' | 'raw' | 'hex'
const copySuccess = ref(false)

// 尝试格式化 JSON
const formattedJson = computed(() => {
  if (!props.msg?.data) return ''
  try {
    const obj = JSON.parse(props.msg.data)
    return JSON.stringify(obj, null, 2)
  } catch (e) {
    return ''
  }
})

// 生成 Hex Dump
const hexDump = computed(() => {
  if (!props.msg?.data) return ''
  const str = props.msg.data
  let hexBytes = []

  if (props.msg.type === 'binary') {
    // 原始 Hex
    const clean = str.replace(/\s+/g, '')
    for (let i = 0; i < clean.length; i += 2) {
      hexBytes.push(clean.substring(i, i + 2))
    }
  } else {
    // 文本转 Hex
    const encoder = new TextEncoder()
    const bytes = encoder.encode(str)
    for (let i = 0; i < bytes.length; i++) {
      hexBytes.push(bytes[i].toString(16).padStart(2, '0').toUpperCase())
    }
  }

  // 16 字节一行
  const lines = []
  for (let i = 0; i < hexBytes.length; i += 16) {
    const chunk = hexBytes.slice(i, i + 16)
    const offset = i.toString(16).padStart(4, '0').toUpperCase()
    const hexPart = chunk.join(' ').padEnd(48, ' ')
    
    // ASCII 部分
    let asciiPart = ''
    for (const h of chunk) {
      const code = parseInt(h, 16)
      asciiPart += code >= 32 && code <= 126 ? String.fromCharCode(code) : '.'
    }

    lines.push(`${offset}  ${hexPart}  |${asciiPart}|`)
  }

  return lines.join('\n')
})

function handleCopy() {
  const content = activeTab.value === 'formatted' && formattedJson.value
    ? formattedJson.value
    : (activeTab.value === 'hex' ? hexDump.value : (props.msg?.data || ''))

  copy(content)
  copySuccess.value = true
  setTimeout(() => {
    copySuccess.value = false
  }, 1500)
}

function handleClose() {
  emit('close')
}
</script>

<template>
  <div v-if="visible && msg" class="ws-modal-overlay" @click.self="handleClose">
    <div class="ws-modal-card ws-detail-card">
      <div class="ws-modal-header">
        <div class="ws-modal-title">
          <IconBase name="file" :size="18" />
          <span>消息帧详细审计</span>
          <span class="detail-badge" :class="msg.direction">
            {{ msg.direction === 'tx' ? '发送 (TX)' : (msg.direction === 'rx' ? '接收 (RX)' : '系统 (SYS)') }}
          </span>
          <span class="detail-type-badge">{{ msg.type.toUpperCase() }}</span>
        </div>
        <button class="ws-btn-icon-square" type="button" title="关闭" @click="handleClose">
          <IconBase name="close" :size="16" />
        </button>
      </div>

      <div class="detail-meta-bar">
        <div class="meta-item">
          <span class="meta-k">时间:</span>
          <span class="meta-v">{{ msg.time }}</span>
        </div>
        <div class="meta-item">
          <span class="meta-k">数据长度:</span>
          <span class="meta-v">{{ msg.length }} 字节</span>
        </div>
        <div v-if="msg.remoteAddr" class="meta-item">
          <span class="meta-k">远端节点:</span>
          <span class="meta-v">{{ msg.remoteAddr }}</span>
        </div>
        <div v-if="msg.clientId" class="meta-item">
          <span class="meta-k">客户端标识:</span>
          <span class="meta-v">{{ msg.clientId }}</span>
        </div>
      </div>

      <!-- Tab 切换 -->
      <div class="detail-tabs">
        <button
          class="detail-tab-btn"
          :class="{ active: activeTab === 'raw' }"
          type="button"
          @click="activeTab = 'raw'"
        >
          原始文本
        </button>
        <button
          v-if="formattedJson"
          class="detail-tab-btn"
          :class="{ active: activeTab === 'formatted' }"
          type="button"
          @click="activeTab = 'formatted'"
        >
          JSON 排版
        </button>
        <button
          class="detail-tab-btn"
          :class="{ active: activeTab === 'hex' }"
          type="button"
          @click="activeTab = 'hex'"
        >
          Hex Dump
        </button>
      </div>

      <!-- 内容区 -->
      <div class="detail-content-area">
        <pre v-if="activeTab === 'raw'" class="detail-code-block">{{ msg.data }}</pre>
        <pre v-else-if="activeTab === 'formatted'" class="detail-code-block json-block">{{ formattedJson }}</pre>
        <pre v-else-if="activeTab === 'hex'" class="detail-code-block hex-block">{{ hexDump }}</pre>
      </div>

      <div class="ws-modal-footer">
        <button class="ws-btn-secondary" type="button" @click="handleCopy">
          <IconBase :name="copySuccess ? 'check' : 'copy'" :size="14" />
          <span>{{ copySuccess ? '已复制' : '复制内容' }}</span>
        </button>
        <button class="ws-btn-primary" type="button" @click="handleClose">
          <span>关闭</span>
        </button>
      </div>
    </div>
  </div>
</template>

