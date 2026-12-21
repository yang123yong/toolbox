
<!-- PetAIChat.vue: 桌宠通义千问视觉大模型极简智能对话面板 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import PetMemoryPanel from './PetMemoryPanel.vue'
import { usePetAIChat } from '../composables/usePetAIChat.js'

const props = defineProps({
  petContext: { type: String, default: '' },
  open: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['close', 'ai-start', 'ai-response', 'ai-error'])

const {
  providerDesc,
  aiConfig,
  isAsking,
  isCaring,
  memory,
  showMemory,
  isMemoryBusy,
  historyReady,
  messages,
  inputPrompt,
  attachedImage,
  textareaRef,
  messagesContainerRef,
  fileInputRef,
  copyToast,
  isTyping,
  saveProfile,
  toggleMemory,
  clearHistory,
  fastForwardTypewriter,
  copyText,
  handleSend,
  handleKeydown,
  renderMarkdown,
  chooseCare,
  care,
  triggerImageSelect,
  handleFileInput,
  removeImage,
} = usePetAIChat({ props, emit })
</script>

<template>
  <transition name="chat-slide">
    <div
      v-if="open"
      class="pet-ai-chat-panel"
      style="--wails-draggable: no-drag;"
      @click.stop
    >
      <!-- 顶栏 -->
      <header class="chat-header">
        <div class="chat-header-title-wrap">
          <div class="chat-bot-avatar">
            <img src="/pet/expressions/normal.webp" alt="悠悠" class="avatar-pic" />
          </div>
          <div class="chat-title-info">
            <div class="chat-name-row">
              <span class="chat-name">悠悠的小窝</span>
              <span v-if="aiConfig.enableThinking" class="header-thinking-badge" title="深度思考模式已开启">💭 思考</span>
            </div>
            <span class="chat-desc">{{ providerDesc }}</span>
          </div>
        </div>

        <div class="chat-header-actions">
          <button class="memory-toggle-btn" :disabled="isAsking || isTyping || isMemoryBusy" @click="toggleMemory">记忆</button>
          <button
            class="header-btn"
            title="清空聊天和摘记，保留相处偏好"
            :disabled="isAsking || isTyping || isMemoryBusy"
            @click="clearHistory(false)"
          >
            <IconBase name="trash" :size="13" />
          </button>
          <button
            class="header-btn close-btn"
            title="关闭 AI 问答"
            @click="emit('close')"
          >
            ✕
          </button>
        </div>
      </header>

      <PetMemoryPanel v-if="showMemory" :memory="memory" :busy="isMemoryBusy" @save="saveProfile" @forget="clearHistory(true)" @close="showMemory = false" />

      <!-- 消息列表视口 -->
      <div v-show="!showMemory" ref="messagesContainerRef" class="chat-messages-viewport custom-scroll">
        <div
          v-for="msg in messages"
          :key="msg.id"
          class="chat-bubble-row"
          :class="msg.role === 'user' ? 'row-user' : 'row-assistant'"
        >
          <!-- 助手头像 -->
          <div v-if="msg.role === 'assistant'" class="msg-avatar">
            <img
              :src="msg.isError ? '/pet/expressions/surprised.webp' : (msg.mood === 'shy' ? '/pet/expressions/shy.webp' : '/pet/expressions/happy.webp')"
              alt="Avatar"
            />
          </div>

          <!-- 消息卡片 -->
          <div class="msg-card" :class="{ 'msg-card-error': msg.isError }">
            <!-- 附带图片预览 -->
            <div v-if="msg.image" class="msg-img-preview">
              <img :src="msg.image" alt="用户上传截图" />
            </div>

            <!-- 文本正文 (支持打字机光标展示与点击直接快进) -->
            <div
              class="msg-text-content"
              :class="{ 'is-typing': msg.isTyping }"
              :title="msg.isTyping ? '点击可直接展开全部内容' : ''"
              @click="fastForwardTypewriter(msg)"
            >
              <!-- 助手消息支持 Markdown 语法解析 -->
              <div
                v-if="msg.role === 'assistant'"
                class="pet-markdown-body"
                v-html="renderMarkdown(msg.content, msg.isTyping)"
              ></div>
              <!-- 用户消息保留原格式 -->
              <pre v-else class="msg-text-pre">{{ msg.content }}</pre>
            </div>

            <!-- 卡片底栏信息与快捷复制 -->
            <div class="msg-meta-bar">
              <span class="msg-time">{{ msg.time }}</span>
              <button
                v-if="msg.role === 'assistant'"
                class="msg-copy-btn"
                title="一键复制回复内容"
                @click="copyText(msg.fullContent || msg.content)"
              >
                <IconBase name="copy" :size="11" />
                <span>复制</span>
              </button>
            </div>
          </div>
        </div>

        <!-- 思考中动态卡片 -->
        <div v-if="isAsking" class="chat-bubble-row row-assistant">
          <div class="msg-avatar">
            <img src="/pet/expressions/working.webp" alt="思考中" class="pulse-avatar" />
          </div>
          <div class="msg-card thinking-card">
            <div class="thinking-spinner">
              <span class="dot"></span>
              <span class="dot"></span>
              <span class="dot"></span>
            </div>
            <span class="thinking-text">悠悠正在认真听你说...</span>
          </div>
        </div>
      </div>

      <!-- 图片暂存预览栏 -->
      <div v-if="attachedImage" class="chat-attachment-bar">
        <div class="attachment-preview-box">
          <img :src="attachedImage" alt="已粘贴图片" />
        </div>
        <div class="attachment-info">
          <span class="attachment-label">已附加图片</span>
          <span class="attachment-hint">和悠悠一起看看这张图片</span>
        </div>
        <button class="attachment-remove-btn" title="移除图片" @click="removeImage">
          ✕
        </button>
      </div>

      <!-- 复制浮动反馈 -->
      <div v-if="copyToast" class="chat-toast-bar">
        {{ copyToast }}
      </div>

      <!-- 底部输入框与操作栏 -->
      <footer v-if="!showMemory" class="chat-input-area">
        <div class="care-actions">
          <button :disabled="isCaring" @click="care('feed')">喂点零食</button>
          <button :disabled="isCaring" @click="care('play')">一起玩</button>
          <button :disabled="isAsking || !historyReady" @click="chooseCare('悠悠，今天有点累，想和你聊聊天。')">说说心情</button>
        </div>
        <textarea
          ref="textareaRef"
          v-model="inputPrompt"
          class="chat-textarea"
          placeholder="今天心情怎么样？也可以摸摸悠悠的头…"
          rows="2"
          @keydown="handleKeydown"
        ></textarea>

        <div class="input-actions-bar">
          <div class="input-actions-left">
            <button
              type="button"
              class="action-icon-btn"
              title="上传截图/本地图片"
              @click="triggerImageSelect"
            >
              <IconBase name="image" :size="14" />
            </button>
            <input
              ref="fileInputRef"
              type="file"
              accept="image/*"
              style="position: absolute; opacity: 0; width: 0; height: 0; pointer-events: none;"
              @change="handleFileInput"
            />
            <span class="input-tips">Shift+Enter 换行</span>
          </div>

          <button
            class="send-msg-btn"
            :disabled="(!inputPrompt.trim() && !attachedImage) || isAsking || isMemoryBusy || !historyReady"
            @click="handleSend"
          >
            <IconBase v-if="!isAsking" name="send" :size="13" />
            <span v-else class="btn-spinner"></span>
            <span>发送</span>
          </button>
        </div>
      </footer>
    </div>
  </transition>
</template>

<style scoped src="../styles/petAIChat.css"></style>
