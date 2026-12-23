// useGlobalFileDrop.js: 统一注册 Wails 文件拖放并派发全局事件
// WebView2 中 HTML5 drop 的 File 对象没有 path 属性，需通过 Wails OnFileDrop 获取拖入文件的绝对路径；
// OnFileDrop 为全局单例，只能在应用根部注册一次，再由需要绝对路径的工具监听全局事件处理
import { onMounted, onUnmounted } from 'vue'

export const GLOBAL_FILE_DROP_EVENT = 'toolbox:file-drop'

export function registerGlobalFileDrop() {
  const runtime = globalThis.window?.runtime
  if (!runtime?.OnFileDrop) return () => {}
  runtime.OnFileDrop((x, y, paths) => {
    if (!Array.isArray(paths) || paths.length === 0) return
    globalThis.window.dispatchEvent(
      new CustomEvent(GLOBAL_FILE_DROP_EVENT, { detail: { x, y, paths } })
    )
  }, false)
  return () => {
    runtime.OnFileDropOff?.()
  }
}

export function useGlobalFileDrop() {
  let cleanup = null
  onMounted(() => {
    cleanup = registerGlobalFileDrop()
  })
  onUnmounted(() => {
    if (cleanup) {
      cleanup()
      cleanup = null
    }
  })
}
