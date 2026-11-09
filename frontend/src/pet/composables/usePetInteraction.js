/**
 * usePetInteraction.js - YHY 桌宠鼠标与交互状态机（纯净待机专注版）
 * 依据用户最新要求：丢弃多余动作切换，专注做好纯净待机微动下的鼠标交互与台词系统
 */

import { ref, onMounted, onUnmounted } from 'vue'
import { Quit } from '@wailsjs/runtime/runtime'

// 纯净待机与互动专属台词库
export const IDLE_QUOTES = [
  '主人，今天也要加油哦！',
  '工具箱 28 项全模块就绪，随时待命~',
  '坐在发光工具箱上看着主人写代码~',
  '遇到死锁或端口占用别慌，双击唤醒工具箱！',
  '悠悠会一直在桌面上乖乖陪着主人哦~',
]

export const POKE_QUOTES = [
  '在呢在呢！主人有什么吩咐？',
  '嘻嘻，摸摸头，头发会乱掉的啦！(>▽<)',
  '呀！被主人戳到了~',
  '收到主人的元气戳戳！✨',
  '主人写代码辛苦啦，注意休息喝水哦~',
]

export function usePetInteraction(petState) {
  // 对话气泡状态
  const speechText = ref('')
  const isSpeechVisible = ref(false)
  let speechTimer = null

  // 右键菜单与穿透状态
  const isContextMenuOpen = ref(false)
  const isMouseThrough = ref(false)
  const isAlwaysOnTop = ref(true)

  // 悬停感知计时器
  let hoverTimer = null

  /**
   * 显示对话气泡 (自动定时淡出，支持单次持续配置)
   */
  function showSpeech(text, durationMs = 3200) {
    speechText.value = text
    isSpeechVisible.value = true
    if (speechTimer) {
      clearTimeout(speechTimer)
    }
    speechTimer = setTimeout(() => {
      isSpeechVisible.value = false
    }, durationMs)
  }

  function hideSpeech() {
    isSpeechVisible.value = false
    if (speechTimer) {
      clearTimeout(speechTimer)
      speechTimer = null
    }
  }

  /**
   * 触发随机台词
   */
  function triggerRandomQuote() {
    const quote = IDLE_QUOTES[Math.floor(Math.random() * IDLE_QUOTES.length)]
    showSpeech(quote)
  }

  /**
   * 单击互动 (戳一戳：触发欢快/害羞萌趣动作与对话)
   */
  function handlePoke() {
    petState.resetAutoSleepTimer()
    const result = petState.triggerPoke()
    if (result === 'wake') {
      showSpeech('唔... 睡醒啦！主人好呀~✨', 2600)
    } else {
      const quote = POKE_QUOTES[Math.floor(Math.random() * POKE_QUOTES.length)]
      showSpeech(quote, 2600)
    }
  }

  /**
   * 双击互动 (打开 YHY 工具箱大本营)
   */
  async function handleDoubleClick() {
    showSpeech('正在为您打开工具箱大本营~✨', 2400)
    await openMainWindow()
  }

  /**
   * 鼠标悬停 (显示简短提示或欢迎微动)
   */
  function handleMouseEnter() {
    if (hoverTimer) clearTimeout(hoverTimer)
    // 若角色正在睡觉充能，保持安静入睡，不吵醒它
    if (petState.currentAnimation.value === 'sleep') {
      return
    }
    hoverTimer = setTimeout(() => {
      if (!isSpeechVisible.value) {
        showSpeech('主人好呀~ 单击我互动，双击开工具箱哦', 2800)
      }
    }, 900)
  }

  function handleMouseLeave() {
    if (hoverTimer) {
      clearTimeout(hoverTimer)
      hoverTimer = null
    }
    // 鼠标离开桌宠超过 2 分钟无操作，自动休眠计时开始
    petState.resetAutoSleepTimer()
  }

  /**
   * 打开右键菜单
   */
  function openContextMenu(e) {
    if (e) {
      e.preventDefault()
      e.stopPropagation()
    }
    isContextMenuOpen.value = true
    hideSpeech()
  }

  function closeContextMenu() {
    isContextMenuOpen.value = false
  }

  /**
   * 呼出或打开主窗口
   */
  async function openMainWindow() {
    try {
      if (window?.go?.main?.App?.OpenToolInNewWindow) {
        await window.go.main.App.OpenToolInNewWindow('')
      }
    } catch (err) {
      console.warn('打开主窗口失败:', err)
    }
  }

  /**
   * 快捷启动指定工具 (桌宠联动进入 working 工作状态)
   */
  async function launchTool(toolId, toolName) {
    try {
      if (petState?.playAction) {
        petState.playAction('working', 3500)
      }
      if (window?.go?.main?.App?.OpenToolInNewWindow) {
        await window.go.main.App.OpenToolInNewWindow(toolId)
        showSpeech(`正在专注为您处理 ${toolName || toolId}~💻`, 2400)
      }
    } catch (err) {
      console.warn('启动工具失败:', err)
    }
    closeContextMenu()
  }

  /**
   * 切换最上层显示置顶
   */
  async function toggleAlwaysOnTop() {
    isAlwaysOnTop.value = !isAlwaysOnTop.value
    if (window?.runtime?.WindowSetAlwaysOnTop) {
      try {
        await window.runtime.WindowSetAlwaysOnTop(isAlwaysOnTop.value)
      } catch (err) {}
    }
    showSpeech(isAlwaysOnTop.value ? '已置顶显示' : '已取消置顶', 1800)
  }

  /**
   * 切换鼠标穿透 (支持快捷键和恢复提示)
   */
  async function toggleMouseThrough() {
    isMouseThrough.value = !isMouseThrough.value
    closeContextMenu()

    try {
      if (window?.go?.main?.App?.SetMouseThrough) {
        await window.go.main.App.SetMouseThrough(isMouseThrough.value)
      }
    } catch (err) {}

    if (isMouseThrough.value) {
      showSpeech('鼠标穿透已开启！按【Ctrl+Shift+P】重新交互', 3500)
    } else {
      showSpeech('鼠标穿透已关闭，恢复正常交互~', 2000)
    }
  }

  /**
   * 窗口最小化与关闭
   */
  function minimizePet() {
    closeContextMenu()
    if (window?.runtime?.WindowMinimise) {
      window.runtime.WindowMinimise()
    }
  }

  function closePet() {
    closeContextMenu()
    try {
      Quit()
    } catch (e) {
      if (window?.runtime?.Quit) {
        window.runtime.Quit()
      } else if (window?.close) {
        window.close()
      }
    }
  }

  // 全局快捷键监听（按 Escape 关闭菜单，按 Ctrl+Shift+P 解除穿透）
  function handleKeyDown(e) {
    if (e.key === 'Escape') {
      closeContextMenu()
    }
    if ((e.ctrlKey || e.metaKey) && e.shiftKey && (e.key === 'p' || e.key === 'P')) {
      toggleMouseThrough()
    }
  }

  onMounted(() => {
    window.addEventListener('keydown', handleKeyDown)
    // 启动初始问候
    setTimeout(() => {
      showSpeech('YHY 元气助手娘上线啦~', 2500)
    }, 600)
  })

  onUnmounted(() => {
    window.removeEventListener('keydown', handleKeyDown)
    if (speechTimer) clearTimeout(speechTimer)
    if (hoverTimer) clearTimeout(hoverTimer)
  })

  return {
    speechText,
    isSpeechVisible,
    showSpeech,
    hideSpeech,
    triggerRandomQuote,
    isContextMenuOpen,
    isMouseThrough,
    isAlwaysOnTop,
    handlePoke,
    handleDoubleClick,
    handleMouseEnter,
    handleMouseLeave,
    openContextMenu,
    closeContextMenu,
    openMainWindow,
    launchTool,
    toggleAlwaysOnTop,
    toggleMouseThrough,
    minimizePet,
    closePet,
  }
}
