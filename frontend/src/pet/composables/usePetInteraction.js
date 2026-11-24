/**
 * usePetInteraction.js - 悠悠 桌宠鼠标与交互状态机
 * 包含：
 * - 智能昼夜问候系统 (根据当前时间自动问候)
 * - 久坐喝水关怀 (45分钟定时提醒活动与饮水)
 * - 工具箱状态动态联动 (打开进入 working，隐藏/退出切回 idle)
 * - 戳一戳互动反馈 (happy/shy/surprised 随机触发)
 * - 桌面坐标持久化记忆
 */

import { ref, watch, onMounted, onUnmounted } from 'vue'

// 待机与互动台词库
export const IDLE_QUOTES = [
  '主人，今天也要加油哦！',
  '今天想陪主人玩什么呢~',
  '晒晒太阳，等主人来摸摸头~',
  '悠悠的小心愿：多陪主人一会儿！',
  '悠悠会一直在桌面上乖乖陪着主人哦~',
]

// 睡眠与打盹台词库
export const SLEEP_QUOTES = [
  '唔... 好困呀，悠悠先眯一会儿啦~ zZ',
  '呼啊~ 眼睛快睁不开了，进入休眠充电模式~ 💤',
  '悠悠先打个小盹，有事戳戳我就会醒哦~ ✨',
  '困困的... 轻轻道声晚安，主人也别太累啦~ 🌙',
  '电量偏低... 悠悠开启打盹模式啦 (。-ω-)zzz',
]

export const POKE_QUOTES = [
  '在呢在呢！主人有什么吩咐？',
  '嘻嘻，摸摸头，头发会乱掉的啦！(>▽<)',
  '呀！被主人戳到了~',
  '收到主人的元气戳戳！✨',
  '摸摸头就又有精神啦~',
]

export const SURPRISED_QUOTES = [
  '诶？！吓悠悠一跳！Σ(っ °Д °;)っ',
  '哇！主人突然戳过来，警觉！(°ロ°)',
  '喵呀！发生什么事了？雷达启动！⚡',
  '呜哇，悠悠还在专注巡逻呢，被突袭啦~',
]

export const WORKING_QUOTES = [
  '主人忙的时候，悠悠就在旁边乖乖等~',
  '等主人忙完，再一起玩吧~',
  '偷偷送你一点好运气~',
]

/**
 * 根据一天中的当前时刻返回温暖问候台词
 */
export function getGreetingQuote() {
  const hour = new Date().getHours()
  if (hour >= 6 && hour < 11) {
    return '早上好主人！新的一天也要元气满满哦~✨'
  } else if (hour >= 11 && hour < 14) {
    return '主人该吃午饭啦，注意劳逸结合哦~🍚'
  } else if (hour >= 14 && hour < 18) {
    return '下午好！悠悠想和你分享一个小拥抱~'
  } else if (hour >= 18 && hour < 22) {
    return '傍晚啦，今天收获满满！准备下班了吗？🌆'
  } else {
    return '夜深了，悠悠有点困啦，轻轻陪你道声晚安~'
  }
}

/**
 * 根据个性返回进入睡眠/打盹时的萌趣台词
 */
export function getSleepQuote(personality) {
  if (personality === 'affectionate') {
    const list = [
      '悠悠先靠在主人身边睡一会儿，有事叫我哦~ 💤',
      '困困的... 陪在主人身边睡得最安心啦~ 🌙',
      '唔... 好困呀，悠悠先眯一会儿啦~ zZ',
    ]
    return list[Math.floor(Math.random() * list.length)]
  }
  if (personality === 'playful') {
    const list = [
      '呼啊~ 玩累了充电中！等悠悠睡醒再战~ ⚡',
      '眼睛打架啦！悠悠先滚去睡个觉觉~ zZ',
      '呼啊~ 眼睛快睁不开了，进入休眠充电模式~ 💤',
    ]
    return list[Math.floor(Math.random() * list.length)]
  }
  if (personality === 'gentle') {
    const list = [
      '悠悠先去休息一下啦，主人也要照顾好自己哦~ 🍵',
      '安安静静地睡一小觉，轻轻晚安~ 🌙',
      '困困的... 轻轻道声晚安，主人也别太累啦~ 🌙',
    ]
    return list[Math.floor(Math.random() * list.length)]
  }
  return SLEEP_QUOTES[Math.floor(Math.random() * SLEEP_QUOTES.length)]
}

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

  // 久坐关怀计时器 (45分钟)
  let sedentaryTimer = null
  let isSedentaryAlert = false

  // 工具箱运行状态监听定时器
  let toolboxWatcherTimer = null
  let lastToolboxActive = null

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
   * 触发时间段问候
   */
  function triggerGreeting() {
    petState.playAction('wave', undefined, { priority: 20 })
    showSpeech(getGreetingQuote(), 3600)
  }

  let readyTimer = null
  let isReadyForSleepBubble = false

  /**
   * 触发进入睡眠时的台词气泡
   */
  function triggerSleep(customQuote) {
    if (isSpeechVisible.value && speechText.value) return
    const quote = customQuote || getSleepQuote(petState?.personality?.value)
    showSpeech(quote, 3600)
  }

  // 监听角色进入睡眠动作，自动弹出萌趣睡眠气泡
  if (petState?.currentAnimation) {
    watch(petState.currentAnimation, (newAnim, oldAnim) => {
      if (newAnim === 'sleep' && oldAnim && oldAnim !== 'sleep') {
        if (isReadyForSleepBubble) {
          triggerSleep()
        }
      }
    })
  }

  /**
   * 启动久坐关怀计时追踪 (每 45 分钟提醒一次)
   */
  function startSedentaryTracker() {
    if (sedentaryTimer) clearInterval(sedentaryTimer)
    const INTERVAL_MS = 45 * 60 * 1000
    sedentaryTimer = setInterval(() => {
      if (petState.currentAnimation.value !== 'sleep') {
        isSedentaryAlert = true
        petState.playAction('stretch', undefined, { priority: 20 })
        showSpeech('悠悠已经陪你 45 分钟啦，站起来活动活动筋骨，润润嗓子吧~🍵', 5000)
      }
    }, INTERVAL_MS)
  }

  /**
   * 启动工具箱主窗口状态监听器 (每 800ms 查询一次工具箱是否处于打开且可见状态)
   */
  function startToolboxWatcher() {
    if (toolboxWatcherTimer) clearInterval(toolboxWatcherTimer)
    const checkToolbox = async () => {
      try {
        if (window?.go?.main?.App?.IsToolboxActive) {
          const isActive = await window.go.main.App.IsToolboxActive()
          if (lastToolboxActive === null) {
            lastToolboxActive = isActive
            if (isActive) {
              petState.setToolboxWorking(true)
            }
          } else if (isActive !== lastToolboxActive) {
            lastToolboxActive = isActive
            if (isActive) {
              // 工具箱打开或从最小化恢复 -> 进入工作状态
              petState.setToolboxWorking(true)
              if (!petState.isResting?.value) showSpeech('主人先忙，悠悠安静陪着你~', 3000)
            } else {
              // 工具箱隐藏/最小化/退出 -> 退出工作状态
              petState.setToolboxWorking(false)
              if (!petState.isResting?.value) showSpeech('主人回来啦，要陪悠悠玩一会儿吗~', 2400)
            }
          }
        }
      } catch (err) {}
    }
    checkToolbox()
    toolboxWatcherTimer = setInterval(checkToolbox, 800)
  }

  /**
   * 单击互动 (戳一戳：触发欢快/害羞/惊讶萌趣动作与对话)
   */
  function handlePoke() {
    petState.resetAutoSleepTimer()
    if (isSedentaryAlert) {
      isSedentaryAlert = false
      petState.playAction('happy', undefined, { force: true, priority: 50 })
      showSpeech('收到摸摸头啦，悠悠很开心~', 2800)
      return
    }

    const result = petState.triggerPoke()
    if (result === 'wake') {
      showSpeech('唔... 睡醒啦！主人好呀~✨', 2600)
    } else if (result === 'surprised') {
      const quote = SURPRISED_QUOTES[Math.floor(Math.random() * SURPRISED_QUOTES.length)]
      showSpeech(quote, 2600)
    } else if (petState.personality?.value === 'affectionate') {
      showSpeech('悠悠把脑袋靠过来，今天也想和你贴近一点。', 2800)
    } else if (petState.personality?.value === 'playful') {
      showSpeech('主人来啦！悠悠攒了好多想一起玩的小点子。', 2800)
    } else if (petState.personality?.value === 'gentle') {
      showSpeech('在呢，悠悠就这样安安稳稳地陪着你。', 2800)
    } else if (petState.isToolboxWorking.value) {
      const quote = WORKING_QUOTES[Math.floor(Math.random() * WORKING_QUOTES.length)]
      showSpeech(quote, 2600)
    } else {
      const quote = POKE_QUOTES[Math.floor(Math.random() * POKE_QUOTES.length)]
      showSpeech(quote, 2600)
    }
  }

  /**
   * 拖拽结束回调：保存桌面坐标到 localStorage
   */
  async function onDragEnd() {
    let pos = null
    try {
      if (window?.go?.main?.App?.GetPetPosition) {
        pos = await window.go.main.App.GetPetPosition()
      }
    } catch (e) {}

    if (pos) {
      petState.savePosition(pos.x, pos.y)
    }
  }

  /**
   * 双击互动 (打开 悠悠 工具箱大本营)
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
        if (petState.isToolboxWorking.value) {
          showSpeech('工具箱协同中，轻戳有惊喜，双击切前台哦~💻', 2800)
        } else {
          showSpeech('主人好呀~ 单击我互动，双击开工具箱哦', 2800)
        }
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
  }

  /**
   * 切换鼠标穿透
   */
  async function toggleMouseThrough() {
    isMouseThrough.value = !isMouseThrough.value
    try {
      if (window?.go?.main?.App?.SetMouseThrough) {
        await window.go.main.App.SetMouseThrough(isMouseThrough.value)
      }
    } catch (err) {
      console.warn('切换鼠标穿透失败:', err)
    }
  }

  /**
   * 切换最上层显示
   */
  function toggleAlwaysOnTop() {
    isAlwaysOnTop.value = !isAlwaysOnTop.value
  }

  /**
   * 退出桌宠
   */
  function closePet() {
    try {
      if (typeof window !== 'undefined' && window?.runtime?.Quit) {
        window.runtime.Quit()
      } else if (typeof window !== 'undefined') {
        window.close()
      }
    } catch (err) {
      window?.close?.()
    }
  }

  onMounted(() => {
    readyTimer = setTimeout(() => {
      isReadyForSleepBubble = true
    }, 1500)
  })

  onUnmounted(() => {
    if (readyTimer) clearTimeout(readyTimer)
    if (speechTimer) clearTimeout(speechTimer)
    if (hoverTimer) clearTimeout(hoverTimer)
    if (sedentaryTimer) clearInterval(sedentaryTimer)
    if (toolboxWatcherTimer) clearInterval(toolboxWatcherTimer)
  })

  return {
    speechText,
    isSpeechVisible,
    isContextMenuOpen,
    isMouseThrough,
    isAlwaysOnTop,
    showSpeech,
    hideSpeech,
    triggerRandomQuote,
    triggerGreeting,
    triggerSleep,
    startSedentaryTracker,
    startToolboxWatcher,
    onDragEnd,
    handlePoke,
    handleDoubleClick,
    handleMouseEnter,
    handleMouseLeave,
    openContextMenu,
    closeContextMenu,
    openMainWindow,
    launchTool,
    toggleMouseThrough,
    toggleAlwaysOnTop,
    closePet,
  }
}
