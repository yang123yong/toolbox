<!-- ToolLayout.vue: 工具通用五段式/自定义容器，支持标题栏折叠紧凑模式、状态栏、快捷键与独立窗口唤起 -->
<script setup>
import {computed, inject, onMounted, onUnmounted, ref, useSlots} from 'vue'
import IconBase from '@/components/IconBase.vue'
import StatusBar from '@/components/StatusBar.vue'
import {useClipboard} from '@/composables/useClipboard.js'
import {usePreferences} from '@/composables/usePreferences.js'
import {useStandaloneLauncher} from '@/composables/useStandaloneLauncher.js'
import {useToolFeedback} from '@/composables/toolFeedback.js'
import {collectDiagnosticsReport, downloadDiagnosticsReport} from '@/utils/diagnostics.js'

// 工具页五段式容器：A 标题栏 / B 输入区 / C 操作栏 / D 输出区 / E 状态栏。
//
// 两种用法：
//  1. 结构化模式：提供 #input / #output 插槽，B、C、D 三段垂直排列，
//     D 段自带「复制 / 清空」，工具无需重复实现；
//  2. 自定义模式：只提供默认插槽（多面板工具，如 HJ212），容器只保证
//     A 段（含返回 / 收藏）、C 段位置与 E 段一致。
const props = defineProps({
    tool: {
        type: Object,
        required: true,
    },
    hideHeader: {
        type: Boolean,
        default: false,
    },
    hideFooter: {
        type: Boolean,
        default: false,
    },
    status: {
        type: String,
        default: '',
    },
    statusLevel: {
        type: String,
        default: '',
    },
    elapsed: {
        type: Number,
        default: 0,
    },
    outputText: {
        type: String,
        default: '',
    },
    inputLabel: {
        type: String,
        default: '输入',
    },
    outputLabel: {
        type: String,
        default: '输出',
    },
})

const emit = defineEmits(['back', 'run', 'clear', 'open-doc'])

const slots = useSlots()
const feedback = computed(() => useToolFeedback(props.tool?.id))
const displayStatus = computed(() => feedback.value.status === 'error' ? feedback.value.statusText : (props.status || feedback.value.statusText))
const displayLevel = computed(() => feedback.value.status === 'error' ? 'error' : (props.statusLevel || feedback.value.status))
async function exportDiagnostics() {
    const report = await collectDiagnosticsReport()
    downloadDiagnosticsReport(report)
}
const {favorites, toggleFavorite, theme, toggleTheme, compactHeader, toggleCompactHeader} = usePreferences()
const {copied, copy} = useClipboard()

const isStandalone = inject('isStandalone', ref(false))
const previousTool = inject('previousTool', ref(null))
const backTitle = computed(() =>
    previousTool.value ? `返回上一个工具：${previousTool.value.name}` : '返回主页'
)
const { isLaunching, launchTool, isTargetLaunching } = useStandaloneLauncher()

async function popOutWindow() {
    if (!props.tool?.id) return
    await launchTool(props.tool.id, props.tool.name)
}

const isFavorite = computed(() => favorites.value.includes(props.tool?.id))
const hasToolbar = computed(() => !!slots.toolbar)
const structured = computed(() => !!slots.input || !!slots.output)
const stageText = computed(() => {
    if (props.tool?.stage === 'beta') {
        return '实验'
    }
    if (props.tool?.stage === 'planned') {
        return '规划中'
    }
    return ''
})
const runtimeText = computed(() => {
    const map = {frontend: '前端执行', backend: '后端执行', hybrid: '混合执行'}
    return map[props.tool?.runtime] || ''
})
function scrollToolbar(event) {
    if (Math.abs(event.deltaX) >= Math.abs(event.deltaY)) return
    const bar = event.target.closest('.tool-actions, .tool-head-meta, .sidebar-top-bar, .pane-toolbar, .sidebar-actions-row, .conn-actions-wrap, .hub-tools-box')
    if (bar && bar.scrollWidth > bar.clientWidth) bar.scrollLeft += event.deltaY
}

// 统一快捷键：Ctrl/Cmd + Shift + C 复制输出
function onKeydown(event) {
    const accel = event.ctrlKey || event.metaKey
    if (accel && event.shiftKey && String(event.key).toLowerCase() === 'c' && props.outputText) {
        event.preventDefault()
        copy(props.outputText)
    }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <section class="tool-page" :class="{ 'standalone-mode': isStandalone }" :data-tool-id="tool.id" @wheel.passive="scrollToolbar">
    <!-- A 标题栏（独立窗口模式下隐藏，只保留主体功能） -->
    <header v-if="!hideHeader && !isStandalone" class="tool-head" :class="{ 'is-compact': compactHeader }">
      <button v-if="!isStandalone" class="icon-btn" type="button" :title="backTitle" @click="$emit('back')">
        <IconBase name="back" :size="16"/>
      </button>

      <span class="tool-head-icon" :title="compactHeader ? tool.name : ''">
        <IconBase :name="tool.icon" :size="compactHeader ? 15 : 18"/>
      </span>

      <div class="tool-head-text">
        <h2 :title="tool.name + (tool.description ? ('：' + tool.description) : '')">
          {{ tool.name }}
          <span v-if="stageText" :class="['badge', tool.stage === 'beta' ? 'badge-beta' : 'badge-plain']">
            {{ stageText }}
          </span>
        </h2>
        <p v-if="!compactHeader">{{ tool.description }}</p>
        <span v-else-if="tool.description" class="tool-head-inline-desc" :title="tool.description">
          {{ tool.description }}
        </span>
      </div>

      <div class="tool-head-meta">
        <span class="chip chip-compact">{{ tool.categoryName }}</span>
        <span v-if="runtimeText && !compactHeader" class="chip">{{ runtimeText }}</span>
        <span v-if="tool.version" class="chip chip-mono chip-compact">v{{ tool.version }}</span>
        <button
            v-if="tool.docPath"
            class="ghost small"
            type="button"
            title="打开使用说明"
            @click="$emit('open-doc', tool.docPath)"
        >
          使用说明
        </button>
        <button
            v-if="!isStandalone"
            class="icon-btn popout-trigger-btn"
            :class="{ 'is-launching': isTargetLaunching(tool.id) }"
            :disabled="isLaunching"
            type="button"
            :title="isTargetLaunching(tool.id) ? '正在唤起独立窗口...' : '在独立窗口中打开'"
            @click="popOutWindow"
        >
          <span v-if="isTargetLaunching(tool.id)" class="spin-ring"></span>
          <IconBase v-else name="popout" :size="16"/>
        </button>
        <button
            :class="['icon-btn', {on: isFavorite}]"
            type="button"
            :title="isFavorite ? '取消收藏' : '收藏'"
            @click="toggleFavorite(tool.id)"
        >
          <IconBase :name="isFavorite ? 'star-on' : 'star'" :size="16"/>
        </button>
        <button
            class="icon-btn collapse-toggle-btn"
            type="button"
            :title="compactHeader ? '展开工具说明' : '收起工具说明 (紧凑模式)'"
            @click="toggleCompactHeader"
        >
          <IconBase :name="compactHeader ? 'chevron-down' : 'chevron-up'" :size="15"/>
        </button>
      </div>
    </header>

    <!-- 结构化模式：B 输入区 -> C 操作栏 -> D 输出区 -->
    <template v-if="structured">
      <section class="tool-section">
        <header class="section-head"><span>{{ inputLabel }}</span></header>
        <div class="section-body"><slot name="input"/></div>
      </section>

      <footer class="tool-actions">
        <slot name="toolbar"/>
      </footer>

      <section class="tool-section">
        <header class="section-head">
          <span>{{ outputLabel }}</span>
          <span class="section-actions">
            <button
                class="ghost small"
                type="button"
                :disabled="!outputText"
                @click="copy(outputText)"
            >
              <IconBase :name="copied ? 'check' : 'copy'" :size="13"/>
              {{ copied ? '已复制' : '复制' }}
            </button>
            <button
                class="ghost small"
                type="button"
                :disabled="!outputText"
                @click="$emit('clear')"
            >
              <IconBase name="trash" :size="13"/>清空
            </button>
          </span>
        </header>
        <div class="section-body"><slot name="output"/></div>
      </section>
    </template>

    <!-- 自定义模式：C 操作栏 + 自由内容 -->
    <template v-else>
      <footer v-if="hasToolbar" class="tool-actions">
        <slot name="toolbar"/>
      </footer>
      <div class="tool-body"><slot/></div>
    </template>

    <!-- E 状态栏（独立窗口模式下隐藏） -->
    <StatusBar v-if="!hideFooter" :status="displayStatus" :level="displayLevel" :elapsed="elapsed || feedback.elapsed"
      :save-state="feedback.saveState" :save-error="feedback.saveError"
      :connection="feedback.connection" :connection-text="feedback.connectionText"
      @export-diagnostics="exportDiagnostics"/>
  </section>
</template>
