
<!-- PetAIChat.vue: 桌宠通义千问视觉大模型极简智能对话面板 -->
<script setup>
import { ref, reactive, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { marked } from 'marked'
import IconBase from '@/components/IconBase.vue'
import { sanitizeMarkdownHtml, escapeHtmlText } from '@/utils/markdown.js'
import PetMemoryPanel from './PetMemoryPanel.vue'
import { useAI } from '@/composables/useAI.js'
import { usePetCare } from '../composables/usePetCare.js'

// 配置 marked 解析规则
marked.setOptions({
  gfm: true,
  breaks: true,
})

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

// 格式化输出: 支持思考过程折叠解析、Markdown 语法解析与打字机流式光标跟随
function formatThinkTags(text, isTyping = false) {
  if (!text) return text
  let formatted = text

  // 1. 若当前未开启深度思考模式，彻底剥除并过滤所有 <think> 思考内容，绝不显示思考卡片
  if (!aiConfig.value?.enableThinking) {
    formatted = formatted.replace(/<think>[\s\S]*?<\/think>/g, '').trim()
    if (formatted.includes('<think>')) {
      formatted = formatted.split('<think>')[0].trim()
    }
    return formatted
  }

  // 2. 开启思考模式时，流式打字若包含未闭合的 <think>，临时补齐标签以确保结构稳定
  if (formatted.includes('<think>') && !formatted.includes('</think>')) {
    formatted += '\n</think>'
  }

  // 将 <think>...</think> 转换为定制可折叠卡片
  formatted = formatted.replace(
    /<think>([\s\S]*?)<\/think>/g,
    (match, thinkContent) => {
      const trimmed = thinkContent.trim()
      if (!trimmed && isTyping) {
        return '<details class="pet-think-card" open><summary class="pet-think-summary"><span>💭</span><span>思考中...</span></summary><div class="pet-think-content">▌</div></details>\n\n'
      }
      return `<details class="pet-think-card" open><summary class="pet-think-summary"><span>💭</span><span>深度思考过程</span></summary><div class="pet-think-content">\n\n${trimmed}\n\n</div></details>\n\n`
    }
  )

  return formatted
}

function renderMarkdown(rawText, isTyping = false) {
  if (!rawText) {
    return isTyping ? '<span class="typing-cursor">▌</span>' : ''
  }
  try {
    let textToParse = formatThinkTags(rawText, isTyping)
    if (isTyping) {
      textToParse += ' ▌'
    }
    let html = marked.parse(textToParse)
    if (isTyping) {
      html = html.replace(/▌(?=[^▌]*$)/, '<span class="typing-cursor">▌</span>')
    }
    // AI 回复属于远端内容，插入页面前必须净化，避免事件属性/脚本通过 v-html 进入 WebView
    return sanitizeMarkdownHtml(html)
  } catch (e) {
    // 解析异常时按纯文本转义回退，绝不直接拼接原始 HTML
    return escapeHtmlText(rawText) + (isTyping ? '<span class="typing-cursor">▌</span>' : '')
  }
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

<style scoped>
.care-actions { display: flex; gap: 5px; overflow-x: auto; overflow-y: hidden; margin-bottom: 6px; }
.care-actions button, .memory-toggle-btn { white-space: nowrap; flex-shrink: 0; padding: 3px 6px; font-size: 10px; background: #e0f2f1; color: #0f766e; border: 1px solid #99d5cd; border-radius: 6px; }
html[data-theme="dark"] .care-actions button, html[data-theme="dark"] .memory-toggle-btn { background: #164e63; color: #e0f2fe; border-color: #155e75; }
.chat-header-title-wrap, .chat-title-info { min-width: 0; }
.chat-desc { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.chat-header-actions { flex-shrink: 0; }

.pet-ai-chat-panel {
  position: absolute;
  top: 10px;
  left: 10px;
  right: 10px;
  bottom: 180px; /* 严格高于足底 165px 的桌宠角色，留出舒适的头顶间距，杜绝压头 */
  background: rgba(255, 255, 255, 0.94);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border: 1.5px solid #009688;
  border-radius: 16px;
  box-shadow: 0 10px 30px rgba(0, 150, 136, 0.25), 0 4px 12px rgba(0, 0, 0, 0.12);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  z-index: 400;
  user-select: text;
  -webkit-user-select: text;
}

html[data-theme="dark"] .pet-ai-chat-panel {
  background: rgba(15, 23, 42, 0.92);
  border-color: #38bdf8;
  box-shadow: 0 10px 32px rgba(0, 0, 0, 0.6), 0 0 16px rgba(56, 189, 248, 0.25);
  color: #f1f5f9;
}

/* 顶栏 */
.chat-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: rgba(0, 150, 136, 0.08);
  border-bottom: 1px solid rgba(0, 150, 136, 0.2);
  flex-shrink: 0;
}

html[data-theme="dark"] .chat-header {
  background: rgba(56, 189, 248, 0.08);
  border-bottom-color: rgba(56, 189, 248, 0.2);
}

.chat-header-title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
}

.chat-bot-avatar {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  overflow: hidden;
  background: rgba(0, 150, 136, 0.15);
  border: 1px solid #009688;
  display: flex;
  align-items: center;
  justify-content: center;
}

.avatar-pic {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.chat-title-info {
  display: flex;
  flex-direction: column;
}

.chat-name-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.chat-name {
  font-size: 12.5px;
  font-weight: 600;
  color: #0f172a;
}

html[data-theme="dark"] .chat-name {
  color: #f8fafc;
}

.model-badge {
  font-size: 10px;
  font-weight: 500;
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(0, 150, 136, 0.15);
  color: #009688;
}

html[data-theme="dark"] .model-badge {
  background: rgba(56, 189, 248, 0.2);
  color: #38bdf8;
}

.header-thinking-badge {
  font-size: 9.5px;
  font-weight: 500;
  padding: 1px 5px;
  border-radius: 4px;
  background: rgba(139, 92, 246, 0.15);
  color: #8b5cf6;
  border: 1px solid rgba(139, 92, 246, 0.3);
}

html[data-theme="dark"] .header-thinking-badge {
  background: rgba(167, 139, 250, 0.2);
  color: #c4b5fd;
  border-color: rgba(167, 139, 250, 0.35);
}

.chat-desc {
  font-size: 10px;
  color: #64748b;
}

.chat-header-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.header-btn {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  border: none;
  background: transparent;
  color: #64748b;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s;
}

.header-btn:hover {
  background: rgba(0, 0, 0, 0.06);
  color: #0f172a;
}

html[data-theme="dark"] .header-btn:hover {
  background: rgba(255, 255, 255, 0.1);
  color: #f8fafc;
}

.header-btn.close-btn:hover {
  background: #ef4444;
  color: #fff;
}

/* 消息视口 */
.chat-messages-viewport {
  flex: 1;
  padding: 10px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.chat-bubble-row {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}

.row-user {
  flex-direction: row-reverse;
}

.msg-avatar {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  overflow: hidden;
  flex-shrink: 0;
  border: 1px solid rgba(0, 150, 136, 0.3);
  background: rgba(0, 150, 136, 0.1);
}

.msg-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.pulse-avatar {
  animation: pulseAvatar 1.2s infinite ease-in-out;
}

@keyframes pulseAvatar {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.1); }
}

.msg-card {
  max-width: 82%;
  padding: 8px 11px;
  border-radius: 12px;
  font-size: 12px;
  line-height: 1.5;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
}

.row-assistant .msg-card {
  max-width: calc(100% - 36px);
  background: rgba(241, 245, 249, 0.9);
  color: #0f172a;
  border-top-left-radius: 2px;
}

html[data-theme="dark"] .row-assistant .msg-card {
  background: rgba(30, 41, 59, 0.95);
  color: #f1f5f9;
  border: 1px solid rgba(255, 255, 255, 0.06);
}

.row-user .msg-card {
  background: #009688;
  color: #ffffff;
  border-top-right-radius: 2px;
}

html[data-theme="dark"] .row-user .msg-card {
  background: #0284c7;
}

.msg-card-error {
  border: 1px solid #ef4444 !important;
  background: rgba(239, 68, 68, 0.08) !important;
  color: #ef4444 !important;
}

.msg-img-preview {
  margin-bottom: 6px;
  border-radius: 8px;
  overflow: hidden;
  max-height: 140px;
}

.msg-img-preview img {
  width: 100%;
  height: auto;
  display: block;
}

.msg-text-pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: inherit;
  font-size: 12px;
}

/* Markdown 语法排版样式 */
:deep(.pet-markdown-body) {
  font-size: 12px;
  line-height: 1.55;
  color: inherit;
  word-break: break-word;
}

/* 深度思考过程可折叠卡片 */
:deep(.pet-think-card) {
  margin: 6px 0 8px;
  border-radius: 8px;
  border: 1px dashed rgba(139, 92, 246, 0.35);
  background: rgba(139, 92, 246, 0.05);
  overflow: hidden;
  font-size: 11px;
}

html[data-theme="dark"] :deep(.pet-think-card) {
  border-color: rgba(167, 139, 250, 0.35);
  background: rgba(167, 139, 250, 0.06);
}

:deep(.pet-think-summary) {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  cursor: pointer;
  font-weight: 600;
  font-size: 11px;
  color: #7c3aed;
  background: rgba(139, 92, 246, 0.08);
  user-select: none;
  border-bottom: 1px dashed transparent;
  transition: all 0.15s ease;
}

html[data-theme="dark"] :deep(.pet-think-summary) {
  color: #c4b5fd;
  background: rgba(167, 139, 250, 0.12);
}

:deep(.pet-think-card[open] .pet-think-summary) {
  border-bottom-color: rgba(139, 92, 246, 0.25);
}

html[data-theme="dark"] :deep(.pet-think-card[open] .pet-think-summary) {
  border-bottom-color: rgba(167, 139, 250, 0.25);
}

:deep(.pet-think-content) {
  padding: 6px 8px;
  color: #475569;
  line-height: 1.5;
  font-size: 11px;
  opacity: 0.9;
}

html[data-theme="dark"] :deep(.pet-think-content) {
  color: #94a3b8;
}

:deep(.pet-think-content p) {
  margin: 3px 0;
}

:deep(.pet-markdown-body p) {
  margin: 4px 0;
  line-height: 1.55;
}

:deep(.pet-markdown-body p:first-child) {
  margin-top: 0;
}

:deep(.pet-markdown-body p:last-child) {
  margin-bottom: 0;
}

:deep(.pet-markdown-body h1),
:deep(.pet-markdown-body h2),
:deep(.pet-markdown-body h3),
:deep(.pet-markdown-body h4) {
  margin: 8px 0 4px;
  font-weight: 600;
  line-height: 1.35;
  color: inherit;
}

:deep(.pet-markdown-body h1:first-child),
:deep(.pet-markdown-body h2:first-child),
:deep(.pet-markdown-body h3:first-child),
:deep(.pet-markdown-body h4:first-child) {
  margin-top: 0;
}

:deep(.pet-markdown-body h1) { font-size: 13.5px; }
:deep(.pet-markdown-body h2) { font-size: 13px; }
:deep(.pet-markdown-body h3) { font-size: 12.5px; }
:deep(.pet-markdown-body h4) { font-size: 12px; }

:deep(.pet-markdown-body strong),
:deep(.pet-markdown-body b) {
  font-weight: 600;
  color: #00796b;
}

html[data-theme="dark"] :deep(.pet-markdown-body strong),
html[data-theme="dark"] :deep(.pet-markdown-body b) {
  color: #38bdf8;
}

:deep(.pet-markdown-body ul),
:deep(.pet-markdown-body ol) {
  margin: 4px 0;
  padding-left: 18px;
}

:deep(.pet-markdown-body li) {
  margin: 2px 0;
  line-height: 1.5;
}

:deep(.pet-markdown-body code) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace;
  font-size: 11px;
  background: rgba(0, 150, 136, 0.12);
  color: #00796b;
  border: 1px solid rgba(0, 150, 136, 0.25);
  padding: 1px 5px;
  border-radius: 4px;
}

html[data-theme="dark"] :deep(.pet-markdown-body code) {
  background: rgba(56, 189, 248, 0.15);
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.3);
}

:deep(.pet-markdown-body pre) {
  margin: 6px 0;
  padding: 8px 10px;
  background: #1e1e2e;
  color: #f8fafc;
  border-radius: 8px;
  overflow-x: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  line-height: 1.45;
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow: inset 0 1px 3px rgba(0, 0, 0, 0.2);
}

:deep(.pet-markdown-body pre::-webkit-scrollbar) {
  height: 4px;
}

:deep(.pet-markdown-body pre::-webkit-scrollbar-thumb) {
  background: rgba(255, 255, 255, 0.25);
  border-radius: 4px;
}

:deep(.pet-markdown-body pre code) {
  background: transparent !important;
  color: inherit !important;
  border: none !important;
  padding: 0 !important;
  border-radius: 0 !important;
  font-size: inherit;
  font-family: inherit;
  white-space: pre;
}

:deep(.pet-markdown-body blockquote) {
  margin: 6px 0;
  padding: 4px 8px;
  border-left: 3px solid #009688;
  background: rgba(0, 150, 136, 0.08);
  border-radius: 0 6px 6px 0;
  color: #334155;
  font-size: 11.5px;
}

html[data-theme="dark"] :deep(.pet-markdown-body blockquote) {
  border-left-color: #38bdf8;
  background: rgba(56, 189, 248, 0.1);
  color: #cbd5e1;
}

:deep(.pet-markdown-body table) {
  width: 100%;
  border-collapse: collapse;
  margin: 6px 0;
  font-size: 11px;
}

:deep(.pet-markdown-body th),
:deep(.pet-markdown-body td) {
  border: 1px solid rgba(0, 0, 0, 0.1);
  padding: 3px 6px;
  text-align: left;
}

html[data-theme="dark"] :deep(.pet-markdown-body th),
html[data-theme="dark"] :deep(.pet-markdown-body td) {
  border-color: rgba(255, 255, 255, 0.12);
}

:deep(.pet-markdown-body th) {
  background: rgba(0, 150, 136, 0.1);
  font-weight: 600;
}

html[data-theme="dark"] :deep(.pet-markdown-body th) {
  background: rgba(56, 189, 248, 0.12);
}

:deep(.pet-markdown-body a) {
  color: #009688;
  text-decoration: underline;
  text-underline-offset: 2px;
}

html[data-theme="dark"] :deep(.pet-markdown-body a) {
  color: #38bdf8;
}

:deep(.pet-markdown-body hr) {
  border: none;
  border-top: 1px solid rgba(0, 0, 0, 0.1);
  margin: 8px 0;
}

html[data-theme="dark"] :deep(.pet-markdown-body hr) {
  border-top-color: rgba(255, 255, 255, 0.1);
}

/* 错误卡片内部统一错误色 */
.msg-card-error :deep(.pet-markdown-body),
.msg-card-error :deep(.pet-markdown-body strong),
.msg-card-error :deep(.pet-markdown-body b),
.msg-card-error :deep(.pet-markdown-body p),
.msg-card-error :deep(.pet-markdown-body code) {
  color: #ef4444 !important;
}

.msg-text-content.is-typing {
  cursor: pointer;
}

:deep(.typing-cursor),
.typing-cursor {
  display: inline-block;
  color: #009688;
  font-weight: bold;
  margin-left: 2px;
  animation: blinkCursor 0.7s infinite;
}

html[data-theme="dark"] :deep(.typing-cursor),
html[data-theme="dark"] .typing-cursor {
  color: #38bdf8;
}

@keyframes blinkCursor {
  0%, 100% { opacity: 1; }
  50% { opacity: 0; }
}

.msg-meta-bar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  margin-top: 4px;
}

.msg-time {
  font-size: 10px;
  opacity: 0.65;
}

.msg-copy-btn {
  display: flex;
  align-items: center;
  gap: 3px;
  padding: 1px 5px;
  font-size: 10px;
  border-radius: 4px;
  background: transparent;
  border: none;
  cursor: pointer;
  color: inherit;
  opacity: 0.7;
}

.msg-copy-btn:hover {
  opacity: 1;
  background: rgba(0, 0, 0, 0.05);
}

/* 思考中卡片 */
.thinking-card {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
}

.thinking-spinner {
  display: flex;
  gap: 4px;
}

.thinking-spinner .dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #009688;
  animation: bounceDot 1.2s infinite ease-in-out;
}

html[data-theme="dark"] .thinking-spinner .dot {
  background: #38bdf8;
}

.thinking-spinner .dot:nth-child(2) {
  animation-delay: 0.2s;
}

.thinking-spinner .dot:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes bounceDot {
  0%, 80%, 100% { transform: scale(0.6); opacity: 0.4; }
  40% { transform: scale(1.1); opacity: 1; }
}

.thinking-text {
  font-size: 11.5px;
  font-weight: 500;
  color: #009688;
}

html[data-theme="dark"] .thinking-text {
  color: #38bdf8;
}

/* 附件栏 */
.chat-attachment-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  background: rgba(0, 150, 136, 0.08);
  border-top: 1px dashed rgba(0, 150, 136, 0.3);
}

.attachment-preview-box {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  overflow: hidden;
  border: 1px solid #009688;
  flex-shrink: 0;
}

.attachment-preview-box img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.attachment-info {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.attachment-label {
  font-size: 11px;
  font-weight: 600;
  color: #009688;
}

.attachment-hint {
  font-size: 9.5px;
  color: #64748b;
}

.attachment-remove-btn {
  background: transparent;
  border: none;
  color: #ef4444;
  cursor: pointer;
  padding: 4px;
  font-size: 12px;
}

/* 复制小气泡提示 */
.chat-toast-bar {
  position: absolute;
  top: 48px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0, 0, 0, 0.85);
  color: #fff;
  font-size: 11px;
  padding: 4px 10px;
  border-radius: 6px;
  pointer-events: none;
  animation: fadeIn 0.2s ease-out;
  z-index: 500;
}

/* 底部输入框 */
.chat-input-area {
  padding: 8px 10px;
  background: rgba(0, 0, 0, 0.02);
  border-top: 1px solid rgba(0, 150, 136, 0.2);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

html[data-theme="dark"] .chat-input-area {
  background: rgba(15, 23, 42, 0.6);
  border-top-color: rgba(56, 189, 248, 0.2);
}

.chat-textarea {
  width: 100%;
  resize: none;
  padding: 6px 8px;
  font-size: 12px;
  font-family: inherit;
  color: inherit;
  background: rgba(255, 255, 255, 0.8);
  border: 1px solid rgba(0, 150, 136, 0.3);
  border-radius: 8px;
  outline: none;
  box-sizing: border-box;
  line-height: 1.4;
  transition: border-color 0.2s;
}

html[data-theme="dark"] .chat-textarea {
  background: rgba(30, 41, 59, 0.7);
  border-color: rgba(56, 189, 248, 0.3);
}

.chat-textarea:focus {
  border-color: #009688;
}

html[data-theme="dark"] .chat-textarea:focus {
  border-color: #38bdf8;
}

.input-actions-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.input-actions-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.action-icon-btn {
  background: transparent;
  border: 1px solid rgba(0, 150, 136, 0.3);
  border-radius: 6px;
  width: 24px;
  height: 24px;
  color: #009688;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s;
}

html[data-theme="dark"] .action-icon-btn {
  border-color: rgba(56, 189, 248, 0.3);
  color: #38bdf8;
}

.action-icon-btn:hover {
  background: rgba(0, 150, 136, 0.15);
}

.input-tips {
  font-size: 10px;
  color: #94a3b8;
}

.send-msg-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 12px;
  font-size: 11.5px;
  font-weight: 500;
  border-radius: 6px;
  background: #009688;
  border: none;
  color: #fff;
  cursor: pointer;
  transition: all 0.2s;
}

html[data-theme="dark"] .send-msg-btn {
  background: #0284c7;
}

.send-msg-btn:hover:not(:disabled) {
  opacity: 0.9;
  transform: translateY(-1px);
}

.send-msg-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.btn-spinner {
  width: 10px;
  height: 10px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* 过渡动效 */
.chat-slide-enter-active,
.chat-slide-leave-active {
  transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);
}

.chat-slide-enter-from,
.chat-slide-leave-to {
  opacity: 0;
  transform: translateY(-8px) scale(0.96);
}
</style>

