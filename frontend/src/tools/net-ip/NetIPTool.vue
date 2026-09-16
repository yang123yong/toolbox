<script setup>
import {computed, reactive} from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import {useToolRunner} from '@/composables/useToolRunner.js'
import {useClipboard} from '@/composables/useClipboard.js'

// 页面骨架（标题栏 / 操作栏 / 状态栏）与返回、收藏能力由 ToolLayout 统一提供；
// 本组件负责左侧「统一输出面板」与右侧七个网络工具区块。
defineProps({
    tool: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits(['back', 'open-doc'])

// 与附图一致的默认值：ipv4 / Long 为一组互为转换结果的值，IP 默认本机环回地址
const DEFAULT_IPV4 = '192.168.1.3'
const DEFAULT_LONG = '3232235779'
const DEFAULT_IP = '127.0.0.1'

// 各执行动作在统一输出面板中的区块标题（与附图区块名一致）
const OUTPUT_TITLES = {
    ipconfig: 'Windows IP 配置',
    'my-ip': '我的公网 IP 查询',
    ping: 'PING',
    flushdns: 'DNS',
    'local-ipv4': '获取本机ipv4列表',
    'local-ipv6': '获取本机ipv6列表',
    resolve: '通过域名获取IP',
    whois: 'WHOIS 查询',
}

// emptyOutput 返回统一输出面板的初始状态。
// ipconfig、PING、DNS、本机 IPv4/IPv6 列表、域名解析、WHOIS 的结果都写入这一个面板，
// 每次执行按动作整体替换，不再各自独立成块。
function emptyOutput() {
    return {
        key: '',
        title: OUTPUT_TITLES.ipconfig,
        command: '',
        message: '',
        level: 'idle',
        text: '',
        blocks: [],
    }
}

const state = reactive({
    loading: false,
    error: '',

    // IPv4 / Long 互转（结果就地展示，不进统一输出面板）
    ipv4: DEFAULT_IPV4,
    long: DEFAULT_LONG,
    convert: null,

    // 右侧各区块的输入
    pingHost: '',
    domain: '',
    ip: DEFAULT_IP,
    whoisTarget: '',

    // 统一输出面板
    output: emptyOutput(),
})

// 统一走后端工具调度：工具 ID 与后端 tools.Info.ID 一致
const {state: runner, run} = useToolRunner('net-ip')
const {copied, copy} = useClipboard()

// 最近一次执行的动作，供 Ctrl + Enter 重跑
let lastRun = () => refreshIPConfig('basic')

// call 执行一次后端调用，成功时把结果交给 apply 落到界面上
async function call(payload, okText, apply) {
    lastRun = () => call(payload, okText, apply)

    state.loading = true
    state.error = ''

    const result = await run(payload, okText)
    if (runner.error) {
        state.error = runner.error
        state.loading = false
        return null
    }

    state.loading = false
    if (apply && result) {
        apply(result)
    }
    return result
}

function rerun() {
    lastRun()
}

// setOutput 用一次执行的结果整体刷新统一输出面板
function setOutput(key, patch) {
    Object.assign(state.output, emptyOutput(), {
        key,
        title: OUTPUT_TITLES[key] || '',
    }, patch)
}

// —— 各区块动作 ——

// ipconfig（基础 / all，只读查询）
function refreshIPConfig(mode) {
    return call({action: 'ipconfig', mode}, mode === 'all' ? '已读取 ipconfig /all' : '已读取 ipconfig', (result) => {
        const text = result.output || ''
        setOutput('ipconfig', {
            command: result.command,
            message: result.message,
            level: result.ok ? 'ok' : 'error',
            text,
            blocks: parseIPConfig(text),
        })
    })
}

// 查询我的公网 IP
function queryMyIP() {
    return call({action: 'my-ip'}, '已获取公网 IP', (result) => {
        setOutput('my-ip', {
            message: result.location
                ? `公网 IP: ${result.ip}（${result.location} / ${result.isp}）`
                : `公网 IP: ${result.ip}`,
            level: 'ok',
            text: result.text || '',
        })
    })
}

// 两个方向的转换都回填对方输入框，便于连续核对
function ipv4ToLong() {
    return call({action: 'ipv4-to-long', ipv4: state.ipv4}, 'IPv4 转 Long 完成', (result) => {
        state.convert = result
        state.long = String(result.long)
    })
}

function longToIPv4() {
    return call({action: 'long-to-ipv4', long: state.long}, 'Long 转 IPv4 完成', (result) => {
        state.convert = result
        state.ipv4 = result.ipv4
    })
}

function doPing() {
    return call({action: 'ping', host: state.pingHost}, 'Ping 完成', (result) => {
        setOutput('ping', {
            command: result.command,
            message: result.summary || result.message,
            level: result.ok ? 'ok' : 'error',
            text: result.output || '',
        })
    })
}

function flushDNS() {
    return call({action: 'flushdns'}, '已刷新 DNS 解析缓存', (result) => {
        setOutput('flushdns', {
            command: result.command,
            message: result.message,
            level: result.ok ? 'ok' : 'error',
            text: result.output || '',
        })
    })
}

function refreshLocalIPv4() {
    return call({action: 'local-ipv4'}, '已获取本机 IPv4 列表', (result) => {
        setOutput('local-ipv4', {
            message: `共 ${result.count} 个地址 · 采集时间 ${result.collectedAt}`,
            level: 'ok',
            text: result.text || '',
        })
    })
}

function refreshLocalIPv6() {
    return call({action: 'local-ipv6'}, '已获取本机 IPv6 列表', (result) => {
        setOutput('local-ipv6', {
            message: `共 ${result.count} 个地址 · 采集时间 ${result.collectedAt}`,
            level: 'ok',
            text: result.text || '',
        })
    })
}

function resolveDomain() {
    return call({action: 'resolve', domain: state.domain}, '域名解析完成', (result) => {
        if (result.primary) {
            state.ip = result.primary
        }
        setOutput('resolve', {
            message: result.primary
                ? `主地址 ${result.primary} 已回填到右侧「IP」输入框`
                : '解析完成，未取到可回填的地址',
            level: 'ok',
            text: result.text || '',
        })
    })
}

function lookupWhois() {
    return call({action: 'whois', target: state.whoisTarget}, 'WHOIS 查询完成', (result) => {
        setOutput('whois', {
            command: (result.servers || []).map((hop) => hop.server).join(' → '),
            message: result.message,
            level: result.ok ? 'ok' : 'error',
            text: result.output || '',
        })
    })
}

// —— 展示文本 ——

const outputText = computed(() => state.output.text)
const hasOutput = computed(() => !!state.output.text || state.output.blocks.length > 0)
const outputLevelClass = computed(() => (state.output.level === 'error' ? 'tip-error' : 'tip-ok'))

const idleHint = computed(() => {
    return '统一输出面板：点击上方「刷新 (ipconfig)」、「查询我的IP (公网)」，或右侧 PING / DNS / 获取本机ipv4列表 / '
        + '获取本机ipv6列表 / 通过域名获取IP / WHOIS 查询 的按钮，执行结果都会显示在这里（按动作更新，不各自独立成块）。'
})

const convertText = computed(() => {
    const item = state.convert
    if (!item) {
        return ''
    }
    return [
        `IPv4：${item.ipv4}`,
        `Long：${item.long}`,
        `十六进制：${item.hex}`,
        `二进制：${item.binary}`,
        `地址类型：${item.scope}${item.note ? '（' + item.note + '）' : ''}`,
    ].join('\n')
})

// parseIPConfig 把 ipconfig 输出拆成「块 + 字段」结构，便于按附图分行展示。
// 规则：顶格的空行分隔块名（如「Windows IP 配置」「以太网适配器 以太网」），
// 缩进行为字段（标签 ... : 值），缩进且无冒号的行为上一字段的续行（如多个 DNS 服务器）。
// 解析不出结构时由模板回落到原始文本展示。
function parseIPConfig(text) {
    if (!text) {
        return []
    }

    const blocks = []
    let current = null
    let lastField = null

    for (const rawLine of String(text).split('\n')) {
        const line = rawLine.replace(/\s+$/, '')
        if (!line.trim()) {
            continue
        }

        const trimmed = line.trim()
        if (!/^\s/.test(line)) {
            const name = trimmed.endsWith(':') ? trimmed.slice(0, -1).trim() : trimmed
            current = {name, fields: []}
            blocks.push(current)
            lastField = null
            continue
        }

        const separator = trimmed.indexOf(':')
        if (separator <= 0) {
            if (lastField && trimmed) {
                lastField.value = lastField.value ? `${lastField.value} ${trimmed}` : trimmed
            }
            continue
        }

        // 标签与冒号之间有连续的点 / 空格（中英文输出均如此），一并去掉
        const label = trimmed.slice(0, separator).replace(/[\s.]+$/, '')
        const field = {label, value: trimmed.slice(separator + 1).trim()}
        if (!current) {
            current = {name: '', fields: []}
            blocks.push(current)
        }
        current.fields.push(field)
        lastField = field
    }

    return blocks.filter((block) => block.fields.length > 0)
}

function copyOutput() {
    if (hasOutput.value) {
        copy(outputText.value)
    }
}
</script>

<template>
  <ToolLayout
      :elapsed="runner.elapsed"
      :status="runner.statusText"
      :status-level="runner.status"
      :tool="tool"
      @back="emit('back')"
      @open-doc="emit('open-doc', $event)"
      @run="rerun"
  >
    <!-- C 段：ipconfig 的两种读取模式（只读查询） -->
    <template #toolbar>
      <button :disabled="state.loading" type="button" @click="refreshIPConfig('basic')">刷新 (ipconfig)</button>
      <button :disabled="state.loading" class="ghost" type="button" @click="refreshIPConfig('all')">刷新 (ipconfig /all)</button>
      <button :disabled="state.loading" class="ghost" type="button" @click="queryMyIP">查询我的IP (公网)</button>
    </template>

    <p v-if="state.error" class="tip tip-error">{{ state.error }}</p>

    <div class="netip-body">
      <!-- 左列：统一输出面板（ipconfig / PING / DNS / 本机地址列表 / 域名解析 / WHOIS 共用） -->
      <section class="netip-panel">
        <div class="block-head">
          <span class="netip-title">{{ state.output.title }}</span>
          <span class="section-actions">
            <span v-if="state.output.command" class="chip chip-mono">{{ state.output.command }}</span>
            <button class="ghost small" :disabled="!hasOutput" type="button" @click="copyOutput">
              {{ copied ? '已复制' : '复制' }}
            </button>
          </span>
        </div>

        <p v-if="state.output.message" class="tip" :class="outputLevelClass">{{ state.output.message }}</p>

        <!-- ipconfig 输出按适配器分块展示 -->
        <div v-if="state.output.blocks.length" class="adapter-list">
          <div v-for="(block, i) in state.output.blocks" :key="'ad' + i" class="adapter">
            <div class="adapter-name">{{ block.name || '—' }}</div>
            <div v-for="(field, j) in block.fields" :key="'fd' + j" class="adapter-row">
              <span class="adapter-label">{{ field.label }}</span>
              <span class="adapter-value">{{ field.value || '—' }}</span>
            </div>
          </div>
        </div>

        <!-- 其余动作的结果统一按等宽文本展示 -->
        <pre v-else-if="state.output.text" class="mono-box netip-out tall">{{ state.output.text }}</pre>

        <p v-else class="tip">{{ idleHint }}</p>
      </section>

      <!-- 右列：转换 / 诊断 / 查询的控制区 -->
      <section class="netip-col">
        <!-- IPv4 与 Long 互转 -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">IPv4地址和Long值互转</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span>ipv4</span>
              <input v-model="state.ipv4" spellcheck="false" @keyup.enter="ipv4ToLong"/>
            </label>
            <button :disabled="state.loading" type="button" @click="ipv4ToLong">↓ 转换</button>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span>Long</span>
              <input v-model="state.long" spellcheck="false" @keyup.enter="longToIPv4"/>
            </label>
            <button :disabled="state.loading" type="button" @click="longToIPv4">↑ 转换</button>
          </div>

          <pre v-if="convertText" class="mono-box netip-out">{{ convertText }}</pre>
        </div>

        <!-- PING -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">PING</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span>目标</span>
              <input v-model="state.pingHost" placeholder="ping" spellcheck="false" @keyup.enter="doPing"/>
            </label>
            <button :disabled="state.loading" type="button" @click="doPing">Ping</button>
          </div>
        </div>

        <!-- DNS -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">DNS</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <button :disabled="state.loading" type="button" @click="flushDNS">刷新DNS缓存</button>
            <span class="netip-hint">清空本机 DNS 解析缓存（系统会自动重建，需管理员权限）</span>
          </div>
        </div>

        <!-- 获取本机 IPv4 列表 -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">获取本机ipv4列表</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <button :disabled="state.loading" type="button" @click="refreshLocalIPv4">刷新</button>
          </div>
        </div>

        <!-- 获取本机 IPv6 列表 -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">获取本机ipv6列表</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <button :disabled="state.loading" type="button" @click="refreshLocalIPv6">刷新</button>
          </div>
        </div>

        <!-- 通过域名获取 IP -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">通过域名获取IP</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span>域名</span>
              <input v-model="state.domain" placeholder="www.example.com" spellcheck="false"
                     @keyup.enter="resolveDomain"/>
            </label>
            <button :disabled="state.loading" type="button" @click="resolveDomain">获取</button>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span>IP</span>
              <input v-model="state.ip" spellcheck="false"/>
            </label>
          </div>
        </div>

        <!-- WHOIS 查询 -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">WHOIS 查询</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span>域名 / IP</span>
              <input v-model="state.whoisTarget" placeholder="example.com" spellcheck="false"
                     @keyup.enter="lookupWhois"/>
            </label>
            <button :disabled="state.loading" type="button" @click="lookupWhois">查阅</button>
          </div>
        </div>
      </section>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* 两列布局：左「统一输出面板」，右各功能区块的控制区 */
.netip-body {
    display: grid;
    grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
    gap: 14px;
    align-items: start;
}

.netip-panel,
.netip-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
    padding: 12px;
    border: 1px solid var(--border);
    border-radius: 10px;
    background-color: var(--bg-panel);
}

/* 右列较长时，左侧统一输出面板跟随滚动保持在可视区 */
.netip-panel {
    position: sticky;
    top: 0;
}

.netip-col {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-width: 0;
}

.netip-title {
    color: var(--text);
    font-size: 13px;
    font-weight: 600;
}

.netip-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
}

.netip-field {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 8px;
    min-width: 0;
    color: var(--text-dim);
    font-size: 12.5px;
}

.netip-field > span {
    flex-shrink: 0;
}

.netip-field input {
    flex: 1;
    min-width: 0;
    padding: 6px 10px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background-color: var(--bg);
    color: var(--text);
    font-family: Consolas, "Cascadia Mono", monospace;
    font-size: 12.5px;
    outline: none;
}

.netip-field input:focus {
    border-color: var(--accent);
}

.netip-hint {
    color: var(--text-dim);
    font-size: 11.5px;
}

.netip-out {
    max-height: 180px;
}

/* 统一输出面板的结果区：内容再多也不撑破布局，内部滚动 */
.netip-out.tall {
    max-height: max(260px, calc(100vh - 420px));
}

.adapter-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
    max-height: max(260px, calc(100vh - 420px));
    overflow: auto;
}

.adapter {
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background-color: var(--bg-elevated);
}

.adapter-name {
    margin-bottom: 6px;
    color: var(--accent);
    font-size: 12.5px;
    font-weight: 600;
    word-break: break-all;
}

.adapter-row {
    display: grid;
    grid-template-columns: minmax(110px, 36%) 1fr;
    gap: 8px;
    padding: 3px 0;
    font-size: 12.5px;
}

.adapter-label {
    color: var(--text-dim);
    word-break: break-all;
}

.adapter-value {
    font-family: Consolas, "Cascadia Mono", monospace;
    word-break: break-all;
}

@media (max-width: 1100px) {
    .netip-body {
        grid-template-columns: 1fr;
    }

    .netip-panel {
        position: static;
    }
}
</style>
