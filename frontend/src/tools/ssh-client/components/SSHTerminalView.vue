<!-- SSHTerminalView.vue: Xterm.js 交互式终端容器组件 -->
<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'

const props = defineProps({
  sessionId: { type: String, required: true },
})

const emit = defineEmits(['input', 'resize'])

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
  fitAddon.fit()

  // 监听前端击键输入并派发给后端
  terminal.onData((data) => {
    emit('input', data)
  })

  // 监听终端行列变化并同步通知后端
  terminal.onResize(({ cols, rows }) => {
    emit('resize', { cols, rows })
  })

  // 监听容器尺寸调整自适应
  if (window.ResizeObserver) {
    resizeObserver = new ResizeObserver(() => {
      try {
        fitAddon?.fit()
      } catch (e) {}
    })
    resizeObserver.observe(terminalContainerRef.value)
  }

  // 首次聚焦并向后端上报尺寸
  terminal.focus()
  emit('resize', { cols: terminal.cols, rows: terminal.rows })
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
  fitAddon?.fit()
}

defineExpose({
  write,
  clear,
  focus,
  fit,
})

onMounted(() => {
  initTerminal()
})

onBeforeUnmount(() => {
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
  <div class="ssh-terminal-view">
    <div ref="terminalContainerRef" class="xterm-mount-container" @click="focus"></div>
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
  padding: 4px 6px;
  box-sizing: border-box;
}

:deep(.xterm) {
  height: 100%;
}

:deep(.xterm .xterm-viewport) {
  overflow-y: auto !important;
}

:deep(.xterm .xterm-viewport::-webkit-scrollbar) {
  width: 6px;
}
:deep(.xterm .xterm-viewport::-webkit-scrollbar-thumb) {
  background: #30363d;
  border-radius: 3px;
}
:deep(.xterm .xterm-viewport::-webkit-scrollbar-thumb:hover) {
  background: #484f58;
}
:deep(.xterm .xterm-viewport::-webkit-scrollbar-track) {
  background: transparent;
}
</style>
