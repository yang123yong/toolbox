// usePetChatTypewriter.js: 桌宠 AI 对话的逐字打字机流式输出与点击快进控制
import { ref } from 'vue'

export function usePetChatTypewriter({ scrollToBottom, onFastForward }) {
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
      if (typeof onFastForward === 'function') onFastForward(msg)
    }
  }

  return { isTyping, stopTypewriter, runTypewriter, fastForwardTypewriter }
}
