<!-- SSHTerminalView.vue: Xterm.js 交互式终端容器组件，支持系统剪贴板原生联动与右键快捷菜单 -->
<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import { ClipboardGetText, ClipboardSetText } from '@wailsjs/runtime/runtime'
import { useToast } from '@/composables/useToast.js'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  sessionId: { type: String, required: true },
})

const emit = defineEmits(['input', 'resize'])

const { showToast } = useToast()
const terminalContainerRef = ref(null)
let terminal = null
let fitAddon = null
let resizeObserver = null

// 经典夜航者终端配色 (深黑底色配合高对比 ANSI 霓虹语法)
const darkTheme = {
  background: '#0d1117',
  foreground: '#c9d1d9',
  cursor: '#58a6ff',
  cursorAccent: '#0d1117',
  selectionBackground: '#388bfd40',
  black: '#484f58',
  red: '#ff7b72',
  green: '#3fb950',
  yellow: '#d29922',
  blue: '#58a6ff',
  magenta: '#bc8cff',
  cyan: '#39c5cf',
  white: '#b1bac4',
  brightBlack: '#6e7681',
  brightRed: '#ffa198',
  brightGreen: '#56d364',
  brightYellow: '#e3b341',
  brightBlue: '#79c0ff',
  brightMagenta: '#d2a8ff',
  brightCyan: '#56d4dd',
  brightWhite: '#f0f6fc',
  scrollbarSliderBackground: 'rgba(255, 255, 255, 0.2)',
  scrollbarSliderHoverBackground: 'rgba(255, 255, 255, 0.45)',
  scrollbarSliderActiveBackground: 'rgba(255, 255, 255, 0.65)',
}

// 复制选中文本到系统剪贴板 (优先 Wails 本地 Win32 API，回退至浏览器 Clipboard API)
async function copyText(text, tip = '已成功复制选中文本') {
  if (!text) return false
  let success = false
  try {
    if (ClipboardSetText) {
      await ClipboardSetText(String(text))
      success = true
    }
  } catch (e) {}

  if (!success && navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(String(text))
      success = true
    } catch (e) {}
  }

  if (success) {
    if (tip) showToast(tip, 'success')
    return true
  }
  showToast('复制失败，请检查剪贴板权限', 'error')
  return false
}

// 从系统剪贴板读取文本并输入至终端
async function pasteClipboard() {
  let text = ''
  try {
    if (ClipboardGetText) {
      text = await ClipboardGetText()
    }
  } catch (e) {}

  if (!text && navigator.clipboard?.readText) {
    try {
      text = await navigator.clipboard.readText()
    } catch (e) {}
  }

  if (text) {
    emit('input', text)
    terminal?.focus()
  } else {
    showToast('剪贴板中无文本内容', 'info')
  }
}

// 右键快捷菜单状态管理
const contextMenuVisible = ref(false)
const contextMenuX = ref(0)
const contextMenuY = ref(0)
const hasSelection = ref(false)

function handleContextMenu(e) {
  e.preventDefault()
  hasSelection.value = !!terminal?.hasSelection()
  const x = Math.min(e.clientX, window.innerWidth - 190)
  const y = Math.min(e.clientY, window.innerHeight - 220)
  contextMenuX.value = x
  contextMenuY.value = y
  contextMenuVisible.value = true
}

function closeContextMenu() {
  contextMenuVisible.value = false
}

async function handleMenuCopy() {
  if (terminal?.hasSelection()) {
    await copyText(terminal.getSelection())
  }
  closeContextMenu()
  terminal?.focus()
}

async function handleMenuPaste() {
  closeContextMenu()
  await pasteClipboard()
}

async function handleMenuCopyAndPaste() {
  if (terminal?.hasSelection()) {
    const text = terminal.getSelection()
    await copyText(text, '')
    emit('input', text)
  }
  closeContextMenu()
  terminal?.focus()
}

function handleMenuSelectAll() {
  terminal?.selectAll()
  closeContextMenu()
  terminal?.focus()
}

function handleMenuClear() {
  terminal?.clear()
  closeContextMenu()
  terminal?.focus()
}

function initTerminal() {
  if (!terminalContainerRef.value) return

  terminal = new Terminal({
    theme: darkTheme,
    fontSize: 13,
    fontFamily: 'Consolas, "Fira Code", Monaco, Menlo, "Courier New", monospace',
    cursorBlink: true,
    cursorStyle: 'block',
    scrollback: 5000,
    allowProposedApi: true,
    convertEol: false, // SSH 远程终端已有自身行尾控制
  })

  fitAddon = new FitAddon()
  terminal.loadAddon(fitAddon)

  terminal.open(terminalContainerRef.value)
  safeFit()

  // 修复 xterm.js v6 自定义滚动条：缩小宽度、去除底部圆角白点、隐藏箭头
  fixXtermScrollbar()

  // 快捷键拦截与剪贴板增强
  terminal.attachCustomKeyEventHandler((e) => {
    if (e.type !== 'keydown') return true

    // 1. Ctrl+C 或 Ctrl+Shift+C: 若终端有选中文本则复制，若无选中文本则保留默认行为 (向远端发送 SIGINT 中断信号)
    if ((e.ctrlKey || e.metaKey) && (e.key === 'c' || e.key === 'C')) {
      if (terminal.hasSelection()) {
        copyText(terminal.getSelection())
        return false // 阻止默认的 ^C 中断字符
      }
      return true
    }

    // 2. Ctrl+V 或 Ctrl+Shift+V 或 Shift+Insert: 粘贴剪贴板内容到终端
    if (
      ((e.ctrlKey || e.metaKey) && (e.key === 'v' || e.key === 'V')) ||
      (e.shiftKey && e.key === 'Insert')
    ) {
      pasteClipboard()
      return false // 阻止默认的 ^V 字符
    }

    // 3. Ctrl+Insert: 经典 Linux 复制
    if ((e.ctrlKey || e.metaKey) && e.key === 'Insert') {
      if (terminal.hasSelection()) {
        copyText(terminal.getSelection())
        return false
      }
    }

    return true
  })

  // 监听前端击键输入并派发给后端
  terminal.onData((data) => {
    emit('input', data)
  })

  // 监听终端行列变化并同步通知后端 (记录最后一次上报尺寸，避免重复触发 PTY WindowChange 重绘)
  let lastReportedCols = 0
  let lastReportedRows = 0

  function reportResize(cols, rows) {
    // 防御性过滤：绝不上报过渡畸形尺寸 (如切换页签 display:none 导致计算出的 cols=9)
    if (cols < 30 || rows < 4) return
    if (cols === lastReportedCols && rows === lastReportedRows) return
    lastReportedCols = cols
    lastReportedRows = rows
    emit('resize', { cols, rows })
  }

  terminal.onResize(({ cols, rows }) => {
    reportResize(cols, rows)
  })

  // 监听容器尺寸调整自适应
  if (window.ResizeObserver) {
    resizeObserver = new ResizeObserver((entries) => {
      for (const entry of entries) {
        // 当标签页处于非激活 (v-show 隐藏) 或尺寸未完全展开时，忽略临时过渡尺寸
        if (entry.contentRect.width < 180 || entry.contentRect.height < 80) {
          return
        }
      }
      safeFit()
    })
    resizeObserver.observe(terminalContainerRef.value)
  }

  // 首次聚焦并向后端上报尺寸 (如果合法)
  terminal.focus()
  reportResize(terminal.cols, terminal.rows)

  // 延时微任务再次适配，确保窗口动画与容器布局完全稳定
  setTimeout(() => {
    safeFit()
  }, 60)
}

// 安全的 fit 自适应：仅当容器在 DOM 中可见且具有足够有效宽度时才执行，杜绝在切页签过渡期出现畸形尺寸导致终端提示符疯狂换行
function safeFit() {
  if (!terminalContainerRef.value || !fitAddon) return
  const el = terminalContainerRef.value
  if (!el.offsetParent && el.clientWidth === 0) return
  if (el.clientWidth < 200 || el.clientHeight < 80) return
  try {
    fitAddon.fit()
    fixXtermScrollbar()
  } catch (e) {}
}

// 直接操作 xterm.js v6 自定义滚动条 DOM，覆盖 JS 内联样式
function fixXtermScrollbar() {
  const root = terminalContainerRef.value
  if (!root) return
  const scrollbar = root.querySelector('.xterm-scrollable-element > .scrollbar')
  if (!scrollbar) return
  // 缩小滚动条容器宽度
  scrollbar.style.width = '6px'
  // 隐藏上下箭头按钮
  const arrows = scrollbar.querySelectorAll('.scra')
  arrows.forEach((el) => { el.style.display = 'none' })
  // 修复滑块：去除圆角避免底部白点，限制最大高度防止溢出
  const slider = scrollbar.querySelector('.slider')
  if (slider) {
    slider.style.width = '6px'
    slider.style.borderRadius = '0'
    const containerHeight = scrollbar.clientHeight || 0
    if (containerHeight > 0) {
      const currentHeight = slider.clientHeight || 0
      const maxH = Math.floor(containerHeight * 0.8)
      if (currentHeight > maxH) {
        slider.style.height = maxH + 'px'
      }
    }
  }
}

function handleWindowResize() {
  safeFit()
}

function write(text) {
  terminal?.write(text)
}

function clear() {
  terminal?.clear()
}

function focus() {
  terminal?.focus()
}

function fit() {
  safeFit()
}

defineExpose({
  write,
  clear,
  focus,
  fit,
})

onMounted(() => {
  initTerminal()
  window.addEventListener('resize', handleWindowResize)
  window.addEventListener('click', closeContextMenu)
  window.addEventListener('blur', closeContextMenu)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleWindowResize)
  window.removeEventListener('click', closeContextMenu)
  window.removeEventListener('blur', closeContextMenu)
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (terminal) {
    terminal.dispose()
    terminal = null
  }
})
</script>

<template>
  <div class="ssh-terminal-view" @contextmenu.prevent="handleContextMenu">
    <div ref="terminalContainerRef" class="xterm-mount-container" @click="focus"></div>

    <!-- 终端右键快捷菜单 -->
    <div
      v-if="contextMenuVisible"
      class="ssh-context-menu"
      :style="{ left: `${contextMenuX}px`, top: `${contextMenuY}px` }"
      @click.stop
    >
      <div class="context-menu-header">
        <IconBase name="terminal" :size="12" />
        <span class="menu-host-title">终端快捷操作</span>
      </div>

      <div class="context-menu-divider"></div>

      <!-- 复制 -->
      <button
        class="context-menu-item"
        type="button"
        :disabled="!hasSelection"
        :style="!hasSelection ? { opacity: 0.5, cursor: 'not-allowed' } : {}"
        @click="handleMenuCopy"
      >
        <IconBase name="copy" :size="13" class="menu-icon" />
        <span>复制 (Ctrl+C)</span>
      </button>

      <!-- 粘贴 -->
      <button class="context-menu-item" type="button" @click="handleMenuPaste">
        <IconBase name="download" :size="13" class="menu-icon" />
        <span>粘贴 (Ctrl+V)</span>
      </button>

      <!-- 复制并立即粘贴 -->
      <button
        v-if="hasSelection"
        class="context-menu-item"
        type="button"
        @click="handleMenuCopyAndPaste"
      >
        <IconBase name="lightning" :size="13" class="menu-icon" />
        <span>复制并发送</span>
      </button>

      <div class="context-menu-divider"></div>

      <!-- 全选 -->
      <button class="context-menu-item" type="button" @click="handleMenuSelectAll">
        <IconBase name="columns" :size="13" class="menu-icon" />
        <span>全选</span>
      </button>

      <!-- 清屏 -->
      <button class="context-menu-item" type="button" @click="handleMenuClear">
        <IconBase name="trash" :size="13" class="menu-icon" />
        <span>清空屏幕</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.ssh-terminal-view {
  position: relative;
  width: 100%;
  height: 100%;
  background-color: #0d1117;
  overflow: hidden;
  box-sizing: border-box;
}

.xterm-mount-container {
  width: 100%;
  height: 100%;
  padding: 0;
  box-sizing: border-box;
}

:deep(.xterm) {
  padding: 4px 8px 8px 8px;
  box-sizing: border-box;
  height: 100%;
}

:deep(.xterm .xterm-viewport) {
  scrollbar-width: thin !important;
  scrollbar-color: rgba(255, 255, 255, 0.2) transparent !important;
}

:deep(.xterm .xterm-viewport::-webkit-scrollbar) {
  width: 6px !important;
  height: 6px !important;
  background: transparent !important;
}

:deep(.xterm .xterm-viewport::-webkit-scrollbar-track) {
  background: transparent !important;
}

:deep(.xterm .xterm-viewport::-webkit-scrollbar-thumb) {
  background-color: rgba(255, 255, 255, 0.2) !important;
  border-radius: 4px !important;
  transition: background-color 0.2s ease !important;
}

:deep(.xterm .xterm-viewport::-webkit-scrollbar-thumb:hover) {
  background-color: rgba(255, 255, 255, 0.48) !important;
}

:deep(.xterm .xterm-viewport::-webkit-scrollbar-button) {
  display: none !important;
  width: 0 !important;
  height: 0 !important;
}

/* xterm.js v6 自定义滚动条容器与滑块 (覆盖 JS 内联样式，纤细 6px) */
:deep(.xterm .xterm-scrollable-element > .scrollbar) {
  width: 6px !important;
}

/* 隐藏滚动条上下箭头按钮 */
:deep(.xterm .xterm-scrollable-element > .scrollbar > .scra) {
  display: none !important;
}

:deep(.xterm .xterm-scrollable-element > .scrollbar > .slider) {
  width: 6px !important;
  background: rgba(255, 255, 255, 0.2) !important;
  border-radius: 3px !important;
  transition: background-color 0.2s ease !important;
}

:deep(.xterm .xterm-scrollable-element > .scrollbar > .slider:hover) {
  background: rgba(255, 255, 255, 0.48) !important;
}

:deep(.xterm .xterm-scrollable-element > .scrollbar > .slider.active) {
  background: rgba(255, 255, 255, 0.65) !important;
}
</style>
