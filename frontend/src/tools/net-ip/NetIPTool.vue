<script setup>
import {computed, reactive} from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import {useToolRunner} from '@/composables/useToolRunner.js'
import {useClipboard} from '@/composables/useClipboard.js'

// 页面骨架（标题栏 / 操作栏 / 状态栏）与返回、收藏能力由 ToolLayout 统一提供；
// 本组件负责顶部快捷操作栏、左侧「统一诊断输出面板」与右侧交互式网络工具。
defineProps({
    tool: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits(['back', 'open-doc'])

// 默认值：ipv4 / Long 为一组互为转换结果的值，IP 默认本机环回地址
const DEFAULT_IPV4 = '192.168.1.3'
const DEFAULT_LONG = '3232235779'
const DEFAULT_IP = '127.0.0.1'

// 各执行动作在统一输出面板中的标题
const OUTPUT_TITLES = {
    ipconfig: 'Windows IP 配置 (ipconfig)',
    'my-ip': '公网 IP 与归属地查询',
    ping: 'PING 连通性测试',
    flushdns: 'DNS 解析缓存清理',
    'local-ipv4': '本机 IPv4 地址列表',
    'local-ipv6': '本机 IPv6 地址列表',
    resolve: '域名 DNS 解析结果',
    whois: 'WHOIS 注册信息查询',
}

// emptyOutput 返回统一输出面板的初始状态
function emptyOutput() {
    return {
        key: '',
        title: '',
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
    ipconfigMode: 'basic', // 'basic' | 'all'

    // IPv4 / Long 互转（结果就地展示，不进统一输出面板）
    ipv4: DEFAULT_IPV4,
    long: DEFAULT_LONG,
    convert: null,

    // 右侧各交互区块的输入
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

function clearOutput() {
    state.output = emptyOutput()
}

// —— 各区块动作 ——

// ipconfig（基础 / all，只读查询）
function refreshIPConfig(mode) {
    state.ipconfigMode = mode
    return call({action: 'ipconfig', mode}, mode === 'all' ? '已读取 ipconfig /all' : '已读取 ipconfig', (result) => {
        const text = result.output || ''
        setOutput('ipconfig', {
            command: result.command || (mode === 'all' ? 'ipconfig /all' : 'ipconfig'),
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
            command: 'HTTP Public IP Query',
            message: result.location
                ? `公网 IP: ${result.ip}（${result.location} / ${result.isp || '未知运营商'}）`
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
    const target = state.pingHost.trim() || '127.0.0.1'
    return call({action: 'ping', host: target}, 'Ping 测试完成', (result) => {
        setOutput('ping', {
            command: result.command || `ping ${target}`,
            message: result.summary || result.message,
            level: result.ok ? 'ok' : 'error',
            text: result.output || '',
        })
    })
}

function flushDNS() {
    return call({action: 'flushdns'}, '已刷新 DNS 解析缓存', (result) => {
        setOutput('flushdns', {
            command: result.command || 'ipconfig /flushdns',
            message: result.message || '已成功刷新并重置本机 DNS 解析缓存',
            level: result.ok ? 'ok' : 'error',
            text: result.output || '',
        })
    })
}

function refreshLocalIPv4() {
    return call({action: 'local-ipv4'}, '已获取本机 IPv4 列表', (result) => {
        setOutput('local-ipv4', {
            command: 'Local IPv4 Addresses',
            message: `共 ${result.count || 0} 个 IPv4 地址 · 采集时间 ${result.collectedAt || '刚刚'}`,
            level: 'ok',
            text: result.text || '',
        })
    })
}

function refreshLocalIPv6() {
    return call({action: 'local-ipv6'}, '已获取本机 IPv6 列表', (result) => {
        setOutput('local-ipv6', {
            command: 'Local IPv6 Addresses',
            message: `共 ${result.count || 0} 个 IPv6 地址 · 采集时间 ${result.collectedAt || '刚刚'}`,
            level: 'ok',
            text: result.text || '',
        })
    })
}

function resolveDomain() {
    const dom = state.domain.trim() || 'example.com'
    return call({action: 'resolve', domain: dom}, '域名解析完成', (result) => {
        if (result.primary) {
            state.ip = result.primary
        }
        setOutput('resolve', {
            command: `nslookup ${dom}`,
            message: result.primary
                ? `主地址 ${result.primary} 已回填到下方「回填 IP」框`
                : '解析完成，未提取到主地址',
            level: 'ok',
            text: result.text || '',
        })
    })
}

function lookupWhois() {
    const target = state.whoisTarget.trim() || 'example.com'
    return call({action: 'whois', target}, 'WHOIS 查询完成', (result) => {
        setOutput('whois', {
            command: (result.servers || []).map((hop) => hop.server).join(' → ') || `whois ${target}`,
            message: result.message || '已获取 WHOIS 注册与归属记录',
            level: result.ok ? 'ok' : 'error',
            text: result.output || '',
        })
    })
}

// —— 快捷预设填充并执行 ——
function setPingPreset(host) {
    state.pingHost = host
    doPing()
}

function setDomainPreset(dom) {
    state.domain = dom
    resolveDomain()
}

function setWhoisPreset(target) {
    state.whoisTarget = target
    lookupWhois()
}

function setIpv4Preset(ip) {
    state.ipv4 = ip
    ipv4ToLong()
}

// —— 展示计算属性 ——

const outputText = computed(() => state.output.text)
const hasOutput = computed(() => !!state.output.text || state.output.blocks.length > 0)
const outputLevelClass = computed(() => (state.output.level === 'error' ? 'tip-error' : 'tip-ok'))

const convertText = computed(() => {
    const item = state.convert
    if (!item) {
        return ''
    }
    return [
        `IPv4 地址：${item.ipv4}`,
        `Long 整数：${item.long}`,
        `十六进制：${item.hex}`,
        `二进制表示：${item.binary}`,
        `地址属性：${item.scope}${item.note ? '（' + item.note + '）' : ''}`,
    ].join('\n')
})

// parseIPConfig 把 ipconfig 输出拆成「适配器块 + 字段」结构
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
    <!-- 顶部快捷操作栏：整合 ipconfig、IPv4/IPv6 列表、DNS 缓存、公网 IP 查询 -->
    <template #toolbar>
      <div class="netip-toolbar-actions">
        <!-- 分组 1：本机网络适配器 -->
        <button
          :class="['net-act-btn', { active: state.output.key === 'ipconfig' && state.ipconfigMode === 'basic' }]"
          :disabled="state.loading"
          type="button"
          @click="refreshIPConfig('basic')"
        >
          🔄 刷新 (ipconfig)
        </button>
        <button
          :class="['net-act-btn ghost', { active: state.output.key === 'ipconfig' && state.ipconfigMode === 'all' }]"
          :disabled="state.loading"
          type="button"
          @click="refreshIPConfig('all')"
        >
          📋 ipconfig /all
        </button>

        <span class="toolbar-sep"></span>

        <!-- 分组 2：本机 IP 列表 -->
        <button
          :class="['net-act-btn ghost', { active: state.output.key === 'local-ipv4' }]"
          :disabled="state.loading"
          type="button"
          @click="refreshLocalIPv4"
        >
          🌐 本机 IPv4 列表
        </button>
        <button
          :class="['net-act-btn ghost', { active: state.output.key === 'local-ipv6' }]"
          :disabled="state.loading"
          type="button"
          @click="refreshLocalIPv6"
        >
          🔢 本机 IPv6 列表
        </button>

        <span class="toolbar-sep"></span>

        <!-- 分组 3：DNS 缓存与公网 IP -->
        <button
          :class="['net-act-btn ghost', { active: state.output.key === 'flushdns' }]"
          :disabled="state.loading"
          type="button"
          title="清空本机 DNS 解析缓存（系统会自动重建，需管理员权限）"
          @click="flushDNS"
        >
          🧹 刷新 DNS 缓存
        </button>
        <button
          :class="['net-act-btn ghost', { active: state.output.key === 'my-ip' }]"
          :disabled="state.loading"
          type="button"
          @click="queryMyIP"
        >
          🌍 查询我的公网 IP
        </button>
      </div>
    </template>

    <p v-if="state.error" class="tip tip-error">{{ state.error }}</p>

    <div class="netip-body">
      <!-- 左列：统一输出面板 -->
      <section class="netip-panel">
        <div class="block-head">
          <div class="panel-title-group">
            <span class="netip-title">{{ state.output.title || '统一诊断输出面板' }}</span>
            <span v-if="state.output.command" class="chip chip-mono">{{ state.output.command }}</span>
          </div>
          <span class="section-actions">
            <button
              v-if="hasOutput"
              class="ghost small"
              type="button"
              title="清空面板输出"
              @click="clearOutput"
            >
              清空
            </button>
            <button
              class="ghost small"
              :disabled="!hasOutput"
              type="button"
              @click="copyOutput"
            >
              {{ copied ? '已复制' : '复制内容' }}
            </button>
          </span>
        </div>

        <p v-if="state.output.message" class="tip" :class="outputLevelClass">{{ state.output.message }}</p>

        <!-- ipconfig 结构化分块适配器展示 -->
        <div v-if="state.output.blocks.length" class="adapter-list">
          <div v-for="(block, i) in state.output.blocks" :key="'ad' + i" class="adapter">
            <div class="adapter-name">{{ block.name || '—' }}</div>
            <div v-for="(field, j) in block.fields" :key="'fd' + j" class="adapter-row">
              <span class="adapter-label">{{ field.label }}</span>
              <span class="adapter-value font-mono">{{ field.value || '—' }}</span>
            </div>
          </div>
        </div>

        <!-- 纯文本/命令行等宽输出 -->
        <pre v-else-if="state.output.text" class="mono-box netip-out tall font-mono">{{ state.output.text }}</pre>

        <!-- 空闲引导卡片 -->
        <div v-else class="idle-panel">
          <div class="idle-icon">🌐</div>
          <div class="idle-title">暂无诊断输出</div>
          <p class="idle-desc">
            点击顶部操作栏按钮（如 <code>刷新 ipconfig</code>、<code>本机 IPv4/IPv6</code>、<code>刷新 DNS</code>、<code>公网 IP</code>）或右侧工具发起测试，结果将实时汇聚在此处。
          </p>
        </div>
      </section>

      <!-- 右列：核心交互工具区块 -->
      <section class="netip-col">
        <!-- 1. IPv4 与 Long 互转 -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">IPv4 地址与 Long 整数互转</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span class="field-tag">IPv4</span>
              <input v-model="state.ipv4" placeholder="192.168.1.1" spellcheck="false" @keyup.enter="ipv4ToLong"/>
            </label>
            <button :disabled="state.loading" type="button" @click="ipv4ToLong">↓ 转为 Long</button>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span class="field-tag">Long</span>
              <input v-model="state.long" placeholder="3232235777" spellcheck="false" @keyup.enter="longToIPv4"/>
            </label>
            <button :disabled="state.loading" type="button" @click="longToIPv4">↑ 转为 IPv4</button>
          </div>

          <div class="preset-row">
            <span class="preset-label">常用示例:</span>
            <button class="preset-pill" type="button" @click="setIpv4Preset('127.0.0.1')">127.0.0.1</button>
            <button class="preset-pill" type="button" @click="setIpv4Preset('192.168.1.1')">192.168.1.1</button>
            <button class="preset-pill" type="button" @click="setIpv4Preset('10.0.0.1')">10.0.0.1</button>
            <button class="preset-pill" type="button" @click="setIpv4Preset('114.114.114.114')">114.114.114.114</button>
          </div>

          <pre v-if="convertText" class="mono-box netip-out font-mono">{{ convertText }}</pre>
        </div>

        <!-- 2. PING 网络连通性测试 -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">PING 网络连通性测试</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span class="field-tag">目标</span>
              <input
                v-model="state.pingHost"
                placeholder="输入 IP 或域名 (如 127.0.0.1, 223.5.5.5, baidu.com)"
                spellcheck="false"
                @keyup.enter="doPing"
              />
            </label>
            <button :disabled="state.loading" type="button" @click="doPing">Ping 测试</button>
          </div>

          <div class="preset-row">
            <span class="preset-label">快捷测试:</span>
            <button class="preset-pill" type="button" @click="setPingPreset('127.0.0.1')">本机 127.0.0.1</button>
            <button class="preset-pill" type="button" @click="setPingPreset('223.5.5.5')">阿里 223.5.5.5</button>
            <button class="preset-pill" type="button" @click="setPingPreset('114.114.114.114')">114.114.114.114</button>
            <button class="preset-pill" type="button" @click="setPingPreset('baidu.com')">百度 baidu.com</button>
          </div>
        </div>

        <!-- 3. 通过域名获取 IP (DNS 解析) -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">通过域名获取 IP (DNS 解析)</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span class="field-tag">域名</span>
              <input
                v-model="state.domain"
                placeholder="输入待解析域名 (如 www.example.com)"
                spellcheck="false"
                @keyup.enter="resolveDomain"
              />
            </label>
            <button :disabled="state.loading" type="button" @click="resolveDomain">域名解析</button>
          </div>

          <div class="preset-row">
            <span class="preset-label">快捷示例:</span>
            <button class="preset-pill" type="button" @click="setDomainPreset('baidu.com')">baidu.com</button>
            <button class="preset-pill" type="button" @click="setDomainPreset('qq.com')">qq.com</button>
            <button class="preset-pill" type="button" @click="setDomainPreset('github.com')">github.com</button>
          </div>

          <div class="netip-row" style="margin-top: 4px;">
            <label class="netip-field">
              <span class="field-tag">回填 IP</span>
              <input v-model="state.ip" placeholder="解析成功后自动回填主 IP" spellcheck="false" readonly/>
            </label>
            <button
              v-if="state.ip && state.ip !== DEFAULT_IP"
              class="ghost small"
              type="button"
              @click="setPingPreset(state.ip)"
            >
              Ping 此 IP
            </button>
          </div>
        </div>

        <!-- 4. WHOIS 查询 -->
        <div class="netip-card">
          <div class="block-head">
            <span class="netip-title">WHOIS 域名 / IP 注册信息查询</span>
            <span class="netip-hint">结果输出到左侧面板</span>
          </div>

          <div class="netip-row">
            <label class="netip-field">
              <span class="field-tag">目标</span>
              <input
                v-model="state.whoisTarget"
                placeholder="输入域名或 IP (如 example.com)"
                spellcheck="false"
                @keyup.enter="lookupWhois"
              />
            </label>
            <button :disabled="state.loading" type="button" @click="lookupWhois">WHOIS 查阅</button>
          </div>

          <div class="preset-row">
            <span class="preset-label">快捷示例:</span>
            <button class="preset-pill" type="button" @click="setWhoisPreset('baidu.com')">baidu.com</button>
            <button class="preset-pill" type="button" @click="setWhoisPreset('qq.com')">qq.com</button>
            <button class="preset-pill" type="button" @click="setWhoisPreset('aliyun.com')">aliyun.com</button>
          </div>
        </div>
      </section>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* 顶部操作工具条 */
.netip-toolbar-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    width: 100%;
}

.toolbar-sep {
    width: 1px;
    height: 18px;
    background: var(--border, rgba(255, 255, 255, 0.15));
    margin: 0 4px;
}

.net-act-btn {
    padding: 5px 12px;
    font-size: 12.5px;
    border-radius: 6px;
    cursor: pointer;
    transition: all 0.18s ease;
    white-space: nowrap;
}

.net-act-btn.active {
    background: var(--accent, #38bdf8) !important;
    color: #ffffff !important;
    border-color: var(--accent, #38bdf8) !important;
    font-weight: 600;
    box-shadow: 0 2px 6px rgba(56, 189, 248, 0.25);
}

/* 两列布局：左「统一诊断输出面板」，右各功能区块 */
.netip-body {
    display: grid;
    grid-template-columns: minmax(0, 1.15fr) minmax(0, 0.85fr);
    gap: 14px;
    align-items: start;
}

.netip-panel,
.netip-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
    padding: 12px 14px;
    border: 1px solid var(--border);
    border-radius: 10px;
    background-color: var(--bg-panel);
    transition: box-shadow 0.2s;
}

/* 左侧输出面板吸顶贴随 */
.netip-panel {
    position: sticky;
    top: 0;
}

.panel-title-group {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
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

.field-tag {
    font-weight: 600;
    font-size: 12px;
    width: 46px;
    flex-shrink: 0;
    color: var(--text);
}

.netip-field input {
    flex: 1;
    min-width: 0;
    padding: 6px 10px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background-color: var(--bg);
    color: var(--text);
    font-family: Consolas, "Cascadia Mono", monospace;
    font-size: 12.5px;
    outline: none;
    transition: border-color 0.15s, box-shadow 0.15s;
}

.netip-field input:focus {
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.15);
}

.netip-hint {
    color: var(--text-dim);
    font-size: 11.5px;
}

/* 快捷预设标签行 */
.preset-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 2px;
}

.preset-label {
    font-size: 11px;
    color: var(--text-dim);
    margin-right: 2px;
}

.preset-pill {
    padding: 2px 7px;
    font-size: 11px;
    font-family: Consolas, monospace;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-dim);
    cursor: pointer;
    transition: all 0.15s;
}

.preset-pill:hover {
    border-color: var(--accent);
    color: var(--accent);
    background: rgba(56, 189, 248, 0.08);
}

.netip-out {
    max-height: 120px;
    overflow-y: auto;
}

.netip-out.tall {
    max-height: max(200px, calc(100vh - 590px));
    margin: 0;
    white-space: pre-wrap;
    word-break: break-all;
    padding-right: 4px;
}

/* 适配器结构化列表 */
.adapter-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-height: max(200px, calc(100vh - 590px));
    overflow-y: auto;
    padding-right: 4px;
}

.adapter {
    padding: 8px 12px;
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
    grid-template-columns: minmax(120px, 36%) 1fr;
    gap: 8px;
    padding: 3px 0;
    font-size: 12px;
}

.adapter-label {
    color: var(--text-dim);
    word-break: break-all;
}

.adapter-value {
    word-break: break-all;
    color: var(--text);
}

/* 空闲引导 */
.idle-panel {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 50px 20px;
    text-align: center;
    color: var(--text-dim);
}

.idle-icon {
    font-size: 36px;
    margin-bottom: 12px;
    opacity: 0.8;
}

.idle-title {
    font-size: 14px;
    font-weight: 600;
    color: var(--text);
    margin-bottom: 6px;
}

.idle-desc {
    font-size: 12px;
    line-height: 1.6;
    max-width: 380px;
    margin: 0;
}

.idle-desc code {
    background: var(--bg-elevated);
    padding: 1px 5px;
    border-radius: 3px;
    font-size: 11px;
    color: var(--accent);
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

<!-- 浅色主题保障适配 (Light Theme Customization) -->
<style>
html[data-theme="light"] .netip-panel,
html[data-theme="light"] .netip-card {
    background-color: #ffffff;
    border-color: #e2e8f0;
    box-shadow: 0 1px 3px rgba(15, 23, 42, 0.05);
}

html[data-theme="light"] .toolbar-sep {
    background: #cbd5e1;
}

html[data-theme="light"] .net-act-btn.ghost {
    background: #ffffff;
    border: 1px solid #cbd5e1;
    color: #334155;
}

html[data-theme="light"] .net-act-btn.ghost:hover {
    background: #f0f9ff;
    color: #0284c7;
    border-color: #0284c7;
}

html[data-theme="light"] .net-act-btn.active {
    background: #0284c7 !important;
    color: #ffffff !important;
    border-color: #0284c7 !important;
    box-shadow: 0 2px 6px rgba(2, 132, 199, 0.25);
}

html[data-theme="light"] .netip-field input {
    background-color: #ffffff;
    border-color: #cbd5e1;
    color: #0f172a;
}

html[data-theme="light"] .netip-field input:focus {
    border-color: #0284c7;
    box-shadow: 0 0 0 2px rgba(2, 132, 199, 0.15);
}

html[data-theme="light"] .preset-pill {
    background: #f1f5f9;
    border-color: #e2e8f0;
    color: #475569;
}

html[data-theme="light"] .preset-pill:hover {
    background: #e0f2fe;
    border-color: #bae6fd;
    color: #0284c7;
}

html[data-theme="light"] .adapter {
    background-color: #f8fafc;
    border-color: #e2e8f0;
}

html[data-theme="light"] .adapter-name {
    color: #0284c7;
}

html[data-theme="light"] .netip-out {
    background-color: #f8fafc;
    border-color: #e2e8f0;
    color: #0f172a;
}
</style>
