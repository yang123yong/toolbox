// usePetAIChat.js: 桌宠 AI 对话面板的状态、记忆持久化、图片附加与消息发送
import { ref, reactive, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useAI } from '@/composables/useAI.js'
import { usePetCare } from './usePetCare.js'
import { renderChatMarkdown } from '../utils/petChatMarkdown.js'
import { usePetChatTypewriter } from './usePetChatTypewriter.js'

export function usePetAIChat({ props, emit }) {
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
  let copyToastTimer = null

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

  const { isTyping, stopTypewriter, runTypewriter, fastForwardTypewriter } = usePetChatTypewriter({
    scrollToBottom,
    onFastForward: (msg) => emit('ai-response', msg),
  })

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
    if (copyToastTimer) clearTimeout(copyToastTimer)
    copyToastTimer = setTimeout(() => {
      copyToastTimer = null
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
    if (copyToastTimer) {
      clearTimeout(copyToastTimer)
      copyToastTimer = null
    }
    window.removeEventListener('paste', handlePaste)
  })

  return {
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
  }
}
