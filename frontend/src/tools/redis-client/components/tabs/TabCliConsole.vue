<!-- Redis CLI 交互式控制台终端视图：支持命令行执行、结果高亮、耗时统计与历史命令快速回溯 -->
<template>
  <div class="ardm-cli-viewport font-mono">
    <div class="cli-top-header">
      <div class="cli-header-left">
        <span class="cli-term-dot red"></span>
        <span class="cli-term-dot yellow"></span>
        <span class="cli-term-dot green"></span>
        <span class="cli-conn-label">Console | {{ connLabel }} (db{{ currentDB }})</span>
      </div>
      <button class="btn-clear-term" title="清空终端屏幕日志" @click="clearCliLogs">
        <svg class="clear-term-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <polyline points="3 6 5 6 21 6"></polyline>
          <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
        </svg>
        <span>清空</span>
      </button>
    </div>

    <div ref="cliOutputRef" class="cli-terminal-body">
      <div v-for="(log, idx) in cliLogs" :key="idx" class="cli-term-line">
        <div class="term-cmd-row">
          <span class="term-arrow">&gt;</span>
          <span class="term-cmd">{{ log.cmd }}</span>
          <span class="term-ms">{{ log.durationMs }}ms</span>
        </div>
        <pre :class="['term-res', log.success ? 'succ' : 'err']">{{ log.result }}</pre>
      </div>
      <div v-if="cliLogs.length === 0" class="cli-empty-text">
        <p>输入任意 Redis 命令（如 PING, INFO MEMORY, DBSIZE, KEYS *）并按回车即可即时执行</p>
        <p class="cli-hint-sub">支持键盘 ↑ / ↓ 上下方向键快速调用历史执行命令</p>
      </div>
    </div>

    <div class="cli-input-wrapper">
      <span class="term-arrow">&gt;</span>
      <input
        :value="cliInput"
        placeholder="输入 Redis 命令并按回车执行..."
        class="term-input"
        @input="$emit('update:cliInput', $event.target.value)"
        @keydown.enter="executeCliCmd"
        @keydown="handleCliKeydown"
      />
      <button class="btn-term-exec" @click="executeCliCmd">
        <span>执行 (Run)</span>
      </button>
    </div>
  </div>
</template>

<script setup>
defineProps({
  connLabel: { type: String, default: '' },
  currentDB: { type: Number, default: 0 },
  cliInput: { type: String, default: '' },
  cliLogs: { type: Array, default: () => [] },
  executeCliCmd: { type: Function, required: true },
  handleCliKeydown: { type: Function, required: true },
  clearCliLogs: { type: Function, required: true },
})

defineEmits(['update:cliInput'])

const cliOutputRef = defineModel('cliOutputRef')
</script>
