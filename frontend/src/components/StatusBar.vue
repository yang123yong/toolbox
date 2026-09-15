<script setup>
import {computed} from 'vue'
import IconBase from '@/components/IconBase.vue'
import {useClipboard} from '@/composables/useClipboard.js'

// E 段：状态栏。展示执行状态与耗时，失败时提供一键复制错误信息。
const props = defineProps({
    status: {
        type: String,
        default: '就绪',
    },
    level: {
        type: String,
        default: 'idle', // idle | running | ok | error
    },
    elapsed: {
        type: Number,
        default: 0,
    },
    hint: {
        type: String,
        default: 'Ctrl + Enter 执行 · Esc 返回',
    },
})

const {copied, copy} = useClipboard()

const dotClass = computed(() => `status-dot status-${props.level}`)
</script>

<template>
  <footer class="status-bar">
    <span :class="dotClass"></span>
    <span class="status-text">{{ status }}</span>

    <span v-if="level === 'ok' && elapsed" class="status-meta">耗时 {{ elapsed }} ms</span>

    <span class="status-spacer"></span>

    <button
        v-if="level === 'error' && status"
        class="status-action"
        type="button"
        @click="copy(status)"
    >
      <IconBase :name="copied ? 'check' : 'copy'" :size="13"/>
      {{ copied ? '已复制' : '复制错误' }}
    </button>

    <span class="status-hint">{{ hint }}</span>
  </footer>
</template>
