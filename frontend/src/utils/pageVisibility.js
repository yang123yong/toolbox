// pageVisibility.js: 页面可见性门控，窗口最小化或切到后台时暂停前端轮询，恢复可见时通知补拉
const visibleListeners = new Set()
let listening = false

function handleVisibilityChange() {
  if (isPageHidden()) return
  for (const listener of Array.from(visibleListeners)) {
    try {
      listener()
    } catch (e) {
      console.warn('页面恢复可见回调执行失败:', e)
    }
  }
}

// 页面当前是否处于隐藏状态（窗口最小化、切到后台或锁屏）
export function isPageHidden() {
  return typeof document !== 'undefined' && document.hidden === true
}

// 订阅页面从隐藏恢复可见事件，返回取消订阅函数
export function onPageVisible(listener) {
  if (typeof listener !== 'function') return () => {}
  visibleListeners.add(listener)
  if (!listening && typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', handleVisibilityChange)
    listening = true
  }
  return () => {
    if (!visibleListeners.delete(listener)) return
    if (visibleListeners.size === 0 && listening && typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', handleVisibilityChange)
      listening = false
    }
  }
}

// 轮询可见性门控：隐藏时挂起等待恢复可见，恢复后执行一次回调；dispose 用于停止轮询时释放监听
export function createVisibilityGate() {
  let unsubscribe = null
  let resumeCallback = null

  function handleResume() {
    const callback = resumeCallback
    resumeCallback = null
    const off = unsubscribe
    unsubscribe = null
    if (off) off()
    if (typeof callback === 'function') callback()
  }

  return {
    pause(onVisible) {
      resumeCallback = typeof onVisible === 'function' ? onVisible : null
      if (unsubscribe) return
      unsubscribe = onPageVisible(handleResume)
    },
    dispose() {
      resumeCallback = null
      if (!unsubscribe) return
      const off = unsubscribe
      unsubscribe = null
      off()
    },
  }
}
