<!-- SSHSessionLogModal.vue: SSH 会话日志录制控制、实时预览与清洗导出弹窗 -->
<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  session: { type: Object, default: () => null },
  logger: { type: Object, required: true },
})

const emit = defineEmits(['close'])

const cleanAnsi = ref(true)
const withMeta = ref(true)
const previewScrollRef = ref(null)

// 当前会话的录制状态
const rec = computed(() => {
  if (!props.session?.id) return null
  return props.logger.getSessionRecord(props.session.id)
})

const isRecording = computed(() => !!rec.value?.isRecording)
const durationText = computed(() => props.logger.formatDuration(rec.value?.durationSeconds || 0))
const bytesText = computed(() => props.logger.formatBytes(rec.value?.rawBytes || 0))

// 实时预览文本
const previewContent = computed(() => {
  if (!props.session?.id) return ''
  return props.logger.getLogText(props.session.id, {
    cleanAnsi: cleanAnsi.value,
    withMeta: withMeta.value,
  })
})

// 滚动到底部
function scrollToBottom() {
  nextTick(() => {
    if (previewScrollRef.value) {
      previewScrollRef.value.scrollTop = previewScrollRef.value.scrollHeight
    }
  })
}

watch(
  () => rec.value?.rawBytes,
  () => {
    if (props.visible) {
      scrollToBottom()
    }
  }
)

watch(
  () => props.visible,
  (val) => {
    if (val) {
      scrollToBottom()
    }
  }
)

function handleToggleRecording() {
  if (!props.session) return
  if (isRecording.value) {
    props.logger.stopRecording(props.session.id)
  } else {
    props.logger.startRecording(props.session)
  }
}

function handleClear() {
  if (!props.session?.id) return
  props.logger.clearLog(props.session.id)
}

function handleDownload() {
  if (!props.session) return
  props.logger.downloadLogFile(props.session, {
    cleanAnsi: cleanAnsi.value,
    withMeta: withMeta.value,
  })
}

function handleCopy() {
  if (!props.session?.id) return
  props.logger.copyLogText(props.session.id, {
    cleanAnsi: cleanAnsi.value,
    withMeta: withMeta.value,
  })
}
</script>

<template>
  <div v-if="visible" class="ssh-log-modal-overlay" @click.self="emit('close')">
    <div class="ssh-log-modal">
      <!-- 头部 -->
      <div class="ssh-log-modal-header">
        <div class="ssh-log-modal-title">
          <IconBase name="file" :size="15" />
          <span>会话日志录制与审计</span>
          <span v-if="session" class="ssh-log-modal-host-badge">
            {{ session.title }} ({{ session.username }}@{{ session.host }}:{{ session.port }})
          </span>
        </div>
        <button class="ssh-log-modal-close-btn" type="button" @click="emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>

      <!-- 弹窗主体 -->
      <div class="ssh-log-modal-body">
        <!-- 录制状态与控制操作卡片 -->
        <div class="log-status-card">
          <div class="log-status-left">
            <div class="log-status-badge" :class="isRecording ? 'recording' : 'idle'">
              <span v-if="isRecording" class="rec-dot"></span>
              <span>{{ isRecording ? '正在实时录制中' : '录制已暂停 / 未启动' }}</span>
            </div>

            <div class="log-stat-item">
              <span>时长:</span>
              <span class="log-stat-value">{{ durationText }}</span>
            </div>

            <div class="log-stat-item">
              <span>数据量:</span>
              <span class="log-stat-value">{{ bytesText }}</span>
            </div>
          </div>

          <div class="log-status-actions">
            <!-- 启动 / 停止录制按钮 -->
            <button
              class="log-ctrl-btn"
              :class="isRecording ? 'stop-btn' : 'start-btn'"
              type="button"
              @click="handleToggleRecording"
            >
              <IconBase :name="isRecording ? 'square' : 'play'" :size="11" />
              <span>{{ isRecording ? '停止录制' : '开始录制' }}</span>
            </button>

            <!-- 清空日志 -->
            <button
              class="log-ctrl-btn"
              type="button"
              title="清空当前缓冲的日志数据"
              @click="handleClear"
            >
              <IconBase name="trash" :size="11" />
              <span>清空</span>
            </button>
          </div>
        </div>

        <!-- 过滤与导出选项 -->
        <div class="log-options-bar">
          <label class="log-checkbox-label" title="自动过滤光标控制码与色彩字符，生成整洁易读的文本">
            <input v-model="cleanAnsi" type="checkbox" />
            <span>过滤 ANSI 颜色与光标控制码 (推荐纯文本)</span>
          </label>

          <label class="log-checkbox-label" title="在导出的日志开头附加主机信息、操作用户与起止时间">
            <input v-model="withMeta" type="checkbox" />
            <span>头部附加会话审计元信息</span>
          </label>
        </div>

        <!-- 实时日志内容预览视口 -->
        <div ref="previewScrollRef" class="log-preview-container">
          <div v-if="previewContent">{{ previewContent }}</div>
          <div v-else class="log-preview-empty">
            <span>暂无录制数据，点击上方「开始录制」开启当前会话流捕获</span>
          </div>
        </div>
      </div>

      <!-- 弹窗底部 -->
      <div class="ssh-log-modal-footer">
        <button class="log-modal-action-btn" type="button" @click="emit('close')">关闭</button>

        <div class="ssh-log-modal-footer-right">
          <!-- 复制 -->
          <button
            class="log-modal-action-btn"
            type="button"
            :disabled="!previewContent"
            @click="handleCopy"
          >
            <IconBase name="copy" :size="12" />
            <span>复制到剪贴板</span>
          </button>

          <!-- 导出下载 -->
          <button
            class="log-modal-action-btn primary"
            type="button"
            :disabled="!previewContent"
            @click="handleDownload"
          >
            <IconBase name="download" :size="12" />
            <span>下载 .log 文件</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

