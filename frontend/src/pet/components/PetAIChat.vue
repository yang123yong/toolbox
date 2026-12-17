
<!-- PetAIChat.vue: 桌宠通义千问视觉大模型极简智能对话面板 -->
<script setup>
import { ref, reactive, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import PetMemoryPanel from './PetMemoryPanel.vue'
import { useAI } from '@/composables/useAI.js'
import { usePetCare } from '../composables/usePetCare.js'
import { renderChatMarkdown } from '../utils/petChatMarkdown.js'

const props = defineProps({
  petContext: { type: String, default: '' },
  open: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['close', 'ai-start', 'ai-response', 'ai-error'])

const { aiConfig, isAsking, ask } = useAI()
const { isActing: isCaring, interact: interactWithPet } = usePetCare()

const providerDesc = computed(() => '陪你聊天，慢慢熟悉彼此')

function getGreetingText() {
  const name = memory.value?.profile?.nickname || '主人'
  return `嗨，${name}！悠悠在这里。今天想摸摸头、陪我玩，还是说说你的心情？也可以在「记忆」里告诉我你喜欢怎样相处。`
}

const memory = ref(null)
const showMemory = ref(false)
const isMemoryBusy = ref(false)
const historyReady = ref(false)
let disposed = false

function memoryAPI() {
  const api = window?.go?.main?.App
  if (!api?.GetPetMemory || !api?.SavePetProfile || !api?.ClearPetMemory) {
    throw new Error('宠物记忆接口未就绪，请重新编译并启动应用')
  }
  return api
}

async function loadMemory() {
  if (isMemoryBusy.value || historyReady.value) return
  isMemoryBusy.value = true
  try {
    const saved = await memoryAPI().GetPetMemory()
    if (disposed) return
    memory.value = saved
    if (saved?.messages?.length) {
      messages.value = saved.messages.map((msg, index) => ({
        ...msg, id: `saved-${index}`, time: '', mood: 'happy', isTyping: false,
      }))
    } else {
      messages.value[0].content = getGreetingText()
    }
    historyReady.value = true
    scrollToBottom()
  } catch (err) {
    showCopyFeedback(err?.message || String(err))
  } finally {
    isMemoryBusy.value = false
  }
}

async function saveProfile(profile) {
  isMemoryBusy.value = true
  try {
    await memoryAPI().SavePetProfile(profile)
    memory.value = await memoryAPI().GetPetMemory()
    if (messages.value.length === 1 && messages.value[0].id === 1) messages.value[0].content = getGreetingText()
    showCopyFeedback('相处偏好已经保存')
    showMemory.value = false
  } catch (err) {
    showCopyFeedback(err?.message || String(err))
  } finally { isMemoryBusy.value = false }
}

async function toggleMemory() {
  if (!historyReady.value) await loadMemory()
  if (historyReady.value) {
    try { memory.value = await memoryAPI().GetPetMemory() }
    catch (err) { showCopyFeedback(err?.message || String(err)) }
  }
  // Keep the reset control reachable if a damaged memory file cannot be loaded.
  showMemory.value = !showMemory.value
}

const messages = ref([
  {
    id: 1,
    role: 'assistant',
    content: getGreetingText(),
    time: formatTime(new Date()),
    mood: 'happy',
    isTyping: false,
  },
])

// 监听配置更新，若聊天面板处于初始未对话状态，同步刷新欢迎语
watch(
  () => [aiConfig.value?.provider, aiConfig.value?.model],
  () => {
    if (messages.value.length === 1 && messages.value[0].id === 1) {
      messages.value[0].content = getGreetingText()
    }
  }
)

const inputPrompt = ref('')
const attachedImage = ref('')
const textareaRef = ref(null)
const messagesContainerRef = ref(null)
const fileInputRef = ref(null)
const copyToast = ref('')

let typewriterTimer = null
const isTyping = ref(false)

function stopTypewriter() {
  if (typewriterTimer) {
    clearInterval(typewriterTimer)
    typewriterTimer = null
  }
  isTyping.value = false
}

// 逐字打字机流式动效
function runTypewriter(targetMsg, fullText, onComplete) {
  stopTypewriter()
  isTyping.value = true
  targetMsg.content = ''
  targetMsg.isTyping = true

  if (!fullText) {
    targetMsg.content = '（悠悠没有收到内容）'
    targetMsg.isTyping = false
    isTyping.value = false
    if (typeof onComplete === 'function') onComplete()
    return
  }

  let currentIndex = 0
  const totalLen = fullText.length

  // 根据总字数动态调速，保证打字感的同时长文本不拖沓
  let step = 1
  let interval = 22

  if (totalLen > 300) {
    step = 3
    interval = 16
  } else if (totalLen > 150) {
    step = 2
    interval = 18
  } else if (totalLen > 50) {
    step = 1
    interval = 20
  } else {
    step = 1
    interval = 25
  }

  typewriterTimer = setInterval(() => {
    currentIndex = Math.min(currentIndex + step, totalLen)
    targetMsg.content = fullText.slice(0, currentIndex)
    scrollToBottom()

    if (currentIndex >= totalLen) {
      stopTypewriter()
      targetMsg.isTyping = false
      if (typeof onComplete === 'function') {
        onComplete()
      }
    }
  }, interval)
}

// 点击打字中的消息可快进直出全部内容
function fastForwardTypewriter(msg) {
  if (msg?.isTyping && typewriterTimer) {
    stopTypewriter()
    msg.content = msg.fullContent || msg.content
    msg.isTyping = false
    scrollToBottom()
    emit('ai-response', msg)
  }
}

function formatTime(d) {
  const h = String(d.getHours()).padStart(2, '0')
  const m = String(d.getMinutes()).padStart(2, '0')
  return `${h}:${m}`
}

function scrollToBottom() {
  nextTick(() => {
    if (messagesContainerRef.value) {
      messagesContainerRef.value.scrollTop = messagesContainerRef.value.scrollHeight
    }
  })
}

// 粘贴剪贴板截图侦听
function handlePaste(e) {
  if (!props.open || showMemory.value) return
  const items = e.clipboardData?.items
  if (!items) return

  for (let i = 0; i < items.length; i++) {
    if (items[i].type.indexOf('image') !== -1) {
      const file = items[i].getAsFile()
      if (file) {
        readImageFile(file)
        e.preventDefault()
        break
      }
    }
  }
}

// 读取图片为 Base64
function readImageFile(file) {
  if (!file) return
  if (file.size > 8 * 1024 * 1024) {
    showCopyFeedback('图片过大，请上传 8MB 以内的图片')
    return
  }
  const reader = new FileReader()
  reader.onload = (event) => {
    attachedImage.value = event.target.result
    showCopyFeedback('已成功附加图片 📷')
  }
  reader.readAsDataURL(file)
}

// 选择本地图片或截图文件
async function triggerImageSelect() {
  try {
    if (window?.go?.main?.App?.SelectImageDialog) {
      const dataUrl = await window.go.main.App.SelectImageDialog()
      if (dataUrl) {
        attachedImage.value = dataUrl
        showCopyFeedback('已成功选择图片 📸')
      }
      return
    }
  } catch (err) {
    console.warn('Native dialog failed, fallback to input:', err)
  }
  // 网页调试模式兜底调用 DOM input
  fileInputRef.value?.click()
}

function handleFileInput(e) {
  const file = e.target?.files?.[0]
  if (file) {
    readImageFile(file)
  }
  if (e.target) {
    e.target.value = ''
  }
}

function removeImage() {
  attachedImage.value = ''
}

async function clearHistory(forgetProfile = false) {
  if (isAsking.value || isMemoryBusy.value) return
  isMemoryBusy.value = true
  try {
    await memoryAPI().ClearPetMemory(forgetProfile)
    stopTypewriter()
    memory.value = await memoryAPI().GetPetMemory()
    historyReady.value = true
    messages.value = [{ id: 1, role: 'assistant', content: getGreetingText(), time: formatTime(new Date()), mood: 'happy', isTyping: false }]
    showMemory.value = false
    showCopyFeedback(forgetProfile ? '聊天、摘记和相处档案均已清空' : '聊天和摘记已清空，相处偏好仍保留')
  } catch (err) {
    showCopyFeedback(err?.message || String(err))
  } finally { isMemoryBusy.value = false }
}

function chooseCare(text) {
  inputPrompt.value = text
  textareaRef.value?.focus()
}

async function care(action) {
  try { showCopyFeedback((await interactWithPet(action)).message) }
  catch (err) { showCopyFeedback(err?.message || String(err)) }
}

function showCopyFeedback(msg) {
  copyToast.value = msg
  setTimeout(() => {
    copyToast.value = ''
  }, 2000)
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text)
    showCopyFeedback('已复制到剪贴板 ✨')
  } catch (err) {
    showCopyFeedback('复制失败，请手动选取')
  }
}

async function handleSend() {
  const text = inputPrompt.value.trim()
  const img = attachedImage.value

  if (!text && !img) return
  if (isAsking.value || isMemoryBusy.value || !historyReady.value) return
  if (aiConfig.value?.enabled === false) {
    showCopyFeedback('AI 智能体已被停用，请在设置中开启')
    return
  }
  stopTypewriter()

  // 1. 添加用户消息
  const userMsgId = Date.now()
  messages.value.push({
    id: userMsgId,
    role: 'user',
    content: text || '（分享了一张图片）',
    image: img || null,
    time: formatTime(new Date()),
  })

  inputPrompt.value = ''
  attachedImage.value = ''
  scrollToBottom()

  // 2. 触发主窗口与桌宠思考动画
  emit('ai-start')

  try {
    const res = await ask(text, img, props.petContext)
    if (disposed) return
    if (res?.memoryWarning) showCopyFeedback(res.memoryWarning)
    const fullContent = res?.content || '（悠悠没有收到内容）'
    const mood = res?.mood || 'happy'

    const assistantMsg = reactive({
      id: Date.now() + 1,
      role: 'assistant',
      content: '',
      fullContent: fullContent,
      time: formatTime(new Date()),
      mood: mood,
      isTyping: true,
    })
    messages.value.push(assistantMsg)
    messages.value = messages.value.slice(-12)
    scrollToBottom()

    // 逐字打字机流式动效输出
    runTypewriter(assistantMsg, fullContent, () => {
      emit('ai-response', assistantMsg)
    })
  } catch (err) {
    if (disposed) return
    const errMsg = err?.message || String(err)
    const errObj = {
      id: Date.now() + 1,
      role: 'assistant',
      isError: true,
      content: `抱歉主人，遇到了一点小麻烦：${errMsg}\n\n💡 提示：可以在系统偏好设置的「AI 大模型」选项卡中检查 API Key 与端点配置。`,
      time: formatTime(new Date()),
      mood: 'alert',
    }
    messages.value.push(errObj)
    messages.value = messages.value.slice(-12)
    emit('ai-error', errObj)
  } finally {
    scrollToBottom()
  }
}

function handleKeydown(e) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    handleSend()
  }
}

// 格式化输出: 思考过程折叠解析、Markdown 语法解析与打字机流式光标跟随由 petChatMarkdown 统一实现
function renderMarkdown(rawText, isTyping = false) {
  return renderChatMarkdown(rawText, {
    enableThinking: aiConfig.value?.enableThinking,
    isTyping,
  })
}

watch(() => props.open, (val) => {
  if (val) {
    loadMemory()
    nextTick(() => {
      textareaRef.value?.focus()
      scrollToBottom()
    })
  }
})

onMounted(() => {
  if (props.open) loadMemory()
  window.addEventListener('paste', handlePaste)
})

onUnmounted(() => {
  disposed = true
  stopTypewriter()
  window.removeEventListener('paste', handlePaste)
})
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
