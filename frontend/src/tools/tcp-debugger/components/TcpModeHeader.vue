<!-- TcpModeHeader.vue: TCP 调试工具顶部模式切换选项卡与独立窗口弹出控制栏 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'

const { isTargetLaunching } = useStandaloneLauncher()

defineProps({
  showModeTabs: {
    type: Boolean,
    default: true,
  },
  activeMode: {
    type: String,
    required: true,
  },
  clientConnected: {
    type: Boolean,
    default: false,
  },
  serverRunning: {
    type: Boolean,
    default: false,
  },
  isStandalone: {
    type: Boolean,
    default: false,
  },
  subMode: {
    type: String,
    default: '',
  },
  isLaunching: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['switch-mode', 'popout-client', 'popout-server'])
</script>

<template>
  <div v-if="showModeTabs" class="mode-header-tabs">
    <button
      class="mode-tab-btn"
      :class="{ active: activeMode === 'client' }"
      @click="$emit('switch-mode', 'client')"
    >
      <IconBase name="monitor" :size="15" />
      <span>TCP 客户端 (Client)</span>
      <span class="status-indicator" :class="{ online: clientConnected }"></span>
    </button>
    <button
      class="mode-tab-btn"
      :class="{ active: activeMode === 'server' }"
      @click="$emit('switch-mode', 'server')"
    >
      <IconBase name="server" :size="15" />
      <span>TCP 服务端 (Server)</span>
      <span class="status-indicator" :class="{ online: serverRunning }"></span>
    </button>

    <!-- 独立子窗口弹出快捷入口 -->
    <div class="mode-header-actions">
      <button
        v-if="!isStandalone || subMode !== 'client'"
        class="popout-btn"
        :class="{ 'is-launching': isTargetLaunching('tcp-debugger:client') }"
        :disabled="isLaunching"
        type="button"
        title="在独立窗口中单独打开 TCP 客户端，适合左右分屏联动调试"
        @click="$emit('popout-client')"
      >
        <span v-if="isTargetLaunching('tcp-debugger:client')" class="spin-ring-sm"></span>
        <IconBase v-else name="popout" :size="13"/>
        <span>{{ isTargetLaunching('tcp-debugger:client') ? '正在打开...' : '独立打开客户端' }}</span>
      </button>
      <button
        v-if="!isStandalone || subMode !== 'server'"
        class="popout-btn"
        :class="{ 'is-launching': isTargetLaunching('tcp-debugger:server') }"
        :disabled="isLaunching"
        type="button"
        title="在独立窗口中单独打开 TCP 服务端，适合左右分屏联动调试"
        @click="$emit('popout-server')"
      >
        <span v-if="isTargetLaunching('tcp-debugger:server')" class="spin-ring-sm"></span>
        <IconBase v-else name="popout" :size="13"/>
        <span>{{ isTargetLaunching('tcp-debugger:server') ? '正在打开...' : '独立打开服务端' }}</span>
      </button>
    </div>
  </div>
</template>
