<!-- ScreenshotToolbar.vue: 截屏触发、显示器选择、隐藏主窗口与自动复制设置栏 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  capturing: { type: Boolean, default: false },
  countdown: { type: Number, default: 0 },
  displays: { type: Array, default: () => [] },
  hideWindow: { type: Boolean, default: true },
  delaySec: { type: Number, default: 0 },
  autoCopy: { type: Boolean, default: true },
  overlayEdit: { type: Boolean, default: true },
  hasCapture: { type: Boolean, default: false },
})

defineEmits([
  'capture-region',
  'capture-scroll',
  'capture-fullscreen',
  'cancel-capture',
  'update:hideWindow',
  'update:delaySec',
  'update:autoCopy',
  'update:overlayEdit',
  'clear-history',
])
</script>

<template>
  <div class="shot-toolbar">
    <div class="shot-toolbar-left">
      <button
        type="button"
        class="shot-btn primary"
        :disabled="capturing"
        title="冻结桌面并使用鼠标拖拽框选区域截图（全局快捷键 Alt+Q）"
        @click="$emit('capture-region')"
      >
        <IconBase name="crop" :size="13" />
        <span>{{ countdown > 0 ? `框选 (${countdown}s)` : '框选截屏' }}</span>
        <kbd v-if="countdown === 0" class="shot-kbd">Alt+Q</kbd>
      </button>

      <button
        type="button"
        class="shot-btn"
        :disabled="capturing"
        title="框选区域后手动向下滚轮拼接长图（浮窗可切自动滚动）"
        @click="$emit('capture-scroll')"
      >
        <IconBase name="scroll" :size="13" />
        <span>长截屏</span>
      </button>

      <button
        type="button"
        class="shot-btn"
        :disabled="capturing"
        title="捕获全部显示器桌面"
        @click="$emit('capture-fullscreen', -1)"
      >
        <IconBase name="monitor" :size="13" />
        <span>全屏</span>
      </button>

      <template v-if="displays.length > 1">
        <button
          v-for="d in displays"
          :key="d.index"
          type="button"
          class="shot-btn subtle"
          :disabled="capturing"
          :title="`仅捕获屏幕 ${d.index + 1} (${d.width}×${d.height})`"
          @click="$emit('capture-fullscreen', d.index)"
        >
          <span>屏{{ d.index + 1 }}{{ d.isPrimary ? '·主' : '' }}</span>
        </button>
      </template>

      <button
        v-if="countdown > 0"
        type="button"
        class="shot-btn danger"
        @click="$emit('cancel-capture')"
      >
        <IconBase name="close" :size="12" />
        <span>取消</span>
      </button>
    </div>

    <div class="shot-toolbar-right">
      <label class="shot-select-wrap" title="延迟截屏秒数">
        <IconBase name="clock" :size="12" />
        <select
          :value="delaySec"
          class="shot-select"
          :disabled="capturing"
          @change="$emit('update:delaySec', Number($event.target.value))"
        >
          <option :value="0">立即</option>
          <option :value="1">1s</option>
          <option :value="3">3s</option>
          <option :value="5">5s</option>
        </select>
      </label>

      <label class="shot-check-pill" :class="{ active: hideWindow }" title="框选/捕获前自动隐藏工具箱主窗口，完成后自动恢复">
        <input
          :checked="hideWindow"
          type="checkbox"
          :disabled="capturing"
          @change="$emit('update:hideWindow', $event.target.checked)"
        />
        <span>隐藏窗口</span>
      </label>

      <label class="shot-check-pill" :class="{ active: autoCopy }" title="截图完成时自动写入系统剪贴板，可直接 Ctrl+V 粘贴">
        <input
          :checked="autoCopy"
          type="checkbox"
          :disabled="capturing"
          @change="$emit('update:autoCopy', $event.target.checked)"
        />
        <span>自动复制</span>
      </label>

      <label class="shot-check-pill" :class="{ active: overlayEdit }" title="开启后框选松手直接在桌面画面上画框/马赛克/文字/序号并复制；关闭则松手立即完成">
        <input
          :checked="overlayEdit"
          type="checkbox"
          :disabled="capturing"
          @change="$emit('update:overlayEdit', $event.target.checked)"
        />
        <span>桌面直编</span>
      </label>

      <button
        v-if="hasCapture"
        type="button"
        class="shot-btn icon-only"
        title="清空当前截图记录"
        @click="$emit('clear-history')"
      >
        <IconBase name="trash" :size="13" />
      </button>
    </div>
  </div>
</template>
