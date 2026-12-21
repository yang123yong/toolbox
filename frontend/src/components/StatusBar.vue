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
        default: 'Esc 关闭弹层',
    },
    saveState: {type: String, default: ''},
    saveError: {type: String, default: ''},
    connection: {type: String, default: ''},
    connectionText: {type: String, default: ''},
})
defineEmits(['export-diagnostics'])

const {copied, copy} = useClipboard()

const dotClass = computed(() => `status-dot status-${props.level}`)
</script>

<template>
  <footer class="status-bar" :class="{'has-error': level === 'error' || saveState === 'error'}" role="status" aria-live="polite" aria-atomic="true">
    <span v-if="connection" class="connection-badge" :data-state="connection">
      <span class="connection-dot"></span>{{ connectionText }}
    </span>
    <span :class="dotClass"></span>
    <span class="status-text" :title="status">{{ status }}</span>
    <span v-if="saveState" class="save-feedback" :data-state="saveState" :title="saveError">
      {{ saveState === 'saving' ? '保存中…' : saveState === 'dirty' ? '未保存' : saveState === 'saved' ? '已保存' : (saveError || '保存失败') }}
    </span>

    <span v-if="level === 'ok' && elapsed" class="status-meta">耗时 {{ elapsed }} ms</span>

    <span class="status-spacer"></span>

    <button
        v-if="(level === 'error' && status) || saveError"
        class="status-action"
        type="button"
        @click="copy(saveError || status)"
    >
      <IconBase :name="copied ? 'check' : 'copy'" :size="13"/>
      {{ copied ? '已复制' : '复制错误' }}
    </button>
    <button v-if="level === 'error' || saveError" class="status-action" type="button" @click="$emit('export-diagnostics')">导出诊断</button>

    <span class="status-hint">{{ hint }}</span>
  </footer>
</template>
