<script setup>
import { reactive, onUnmounted } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { ClipboardSetText } from '@wailsjs/runtime/runtime'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const TABS = [
  { key: 'codec', label: 'URL 编解码' },
  { key: 'parse', label: 'URL 结构与 Query 拆解' },
  { key: 'build', label: 'URL 参数构建器' },
]

const SAMPLE_URLS = [
  { label: '带 Query 参数的 URL', url: 'https://api.example.com:8080/v1/user/search?keyword=golang+%E5%B7%A5%E5%85%B7%E7%AE%B1&page=1&limit=20#result' },
  { label: '带中文与特殊符号', url: 'https://example.com/search?q=开发者工具箱&category=网络&debug=true' },
]

const state = reactive({
  tab: 'codec',
  loading: false,
  error: '',
  copiedKey: '',

  // Codec 面板
  codecInput: 'https://api.example.com:8080/v1/search?q=开发者工具箱&tag=go#list',
  codecMode: 'query', // query | component
  codecResult: '',

  // Parse 面板
  parseInput: 'https://api.example.com:8080/v1/user/search?keyword=golang+%E5%B7%A5%E5%85%B7%E7%AE%B1&page=1&limit=20#result',
  parsedURL: null,

  // Build 面板
  build: {
    scheme: 'https',
    host: 'api.example.com',
    port: '8080',
    path: '/v1/user/search',
    params: [
      { key: 'keyword', value: 'golang 工具箱' },
      { key: 'page', value: '1' },
      { key: 'limit', value: '20' },
    ],
    fragment: 'result',
  },
  builtURL: '',
})

const { state: runner, run } = useToolRunner('url-encoder')

let copyTimer = null
async function copyText(text, key = 'default') {
  if (!text) return
  try {
    await ClipboardSetText(text)
    state.copiedKey = key
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      state.copiedKey = ''
    }, 1800)
  } catch (e) {
    state.error = '复制失败：' + String(e)
  }
}

onUnmounted(() => {
  if (copyTimer) clearTimeout(copyTimer)
})

async function callEncode() {
  state.loading = true
  state.error = ''
  const res = await run({ action: 'encode', raw: state.codecInput, mode: state.codecMode }, '编码完成')
  if (runner.error) state.error = runner.error
  else if (res) state.codecResult = res.result
  state.loading = false
}

async function callDecode() {
  state.loading = true
  state.error = ''
  const res = await run({ action: 'decode', raw: state.codecInput }, '解码完成')
  if (runner.error) state.error = runner.error
  else if (res) state.codecResult = res.result
  state.loading = false
}

async function callParse() {
  state.loading = true
  state.error = ''
  const res = await run({ action: 'parse', raw: state.parseInput }, '解析完成')
  if (runner.error) state.error = runner.error
  else if (res) state.parsedURL = res
  state.loading = false
}

async function callBuild() {
  state.loading = true
  state.error = ''
  const res = await run({ action: 'build', buildReq: { ...state.build } }, '构建完成')
  if (runner.error) state.error = runner.error
  else if (res) state.builtURL = res.result
  state.loading = false
}

function addBuildParam() {
  state.build.params.push({ key: '', value: '' })
}

function removeBuildParam(index) {
  state.build.params.splice(index, 1)
}

function fillSample(url) {
  state.parseInput = url
  state.codecInput = url
  callParse()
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
  >
    <template #toolbar>
      <button
        v-for="t in TABS"
        :key="t.key"
        type="button"
        class="tab"
        :class="{ active: state.tab === t.key }"
        @click="state.tab = t.key"
      >
        {{ t.label }}
      </button>
    </template>

    <p v-if="state.error" class="tip tip-error">{{ state.error }}</p>

    <!-- 1. URL 编解码面板 -->
    <div v-if="state.tab === 'codec'" class="panel">
      <div class="tool-toolbar">
        <label>
          <span>编码模式</span>
          <select v-model="state.codecMode">
            <option value="query">QueryEscape (参数值编码，空格转 +)</option>
            <option value="component">PathEscape (路径编码，空格转 %20)</option>
          </select>
        </label>
        <button :disabled="state.loading" type="button" @click="callEncode">URL Encode (编码)</button>
        <button :disabled="state.loading" class="ghost" type="button" @click="callDecode">URL Decode (解码)</button>
        <button class="ghost" type="button" @click="state.codecInput = ''; state.codecResult = ''">清空</button>
      </div>

      <label class="tool-field compact">
        <span>输入字符串 / 原始 URL</span>
        <textarea
          v-model="state.codecInput"
          placeholder="在此输入要 Encode 或 Decode 的 URL 或字符串..."
          spellcheck="false"
          rows="4"
        ></textarea>
      </label>

      <template v-if="state.codecResult">
        <div class="sub-title block-head">
          <span>编解码结果</span>
          <button class="ghost small" type="button" @click="copyText(state.codecResult, 'codecRes')">
            {{ state.copiedKey === 'codecRes' ? '已复制' : '复制结果' }}
          </button>
        </div>
        <pre class="mono-box">{{ state.codecResult }}</pre>
      </template>
    </div>

    <!-- 2. URL 结构与 Query 拆解面板 -->
    <div v-if="state.tab === 'parse'" class="panel">
      <div class="tool-toolbar">
        <button :disabled="state.loading" type="button" @click="callParse">解析 URL 结构</button>
        <button
          v-for="(s, idx) in SAMPLE_URLS"
          :key="idx"
          class="ghost sample-btn"
          type="button"
          @click="fillSample(s.url)"
        >
          {{ s.label }}
        </button>
        <button class="ghost" type="button" @click="state.parseInput = ''; state.parsedURL = null">清空</button>
      </div>

      <label class="tool-field compact">
        <span>完整 URL 字符串</span>
        <textarea
          v-model="state.parseInput"
          placeholder="例如：https://api.example.com:8080/v1/user/search?id=1001#profile"
          spellcheck="false"
          rows="3"
        ></textarea>
      </label>

      <template v-if="state.parsedURL">
        <div class="kv-grid">
          <div class="kv-item">
            <span class="kv-label">协议 (Scheme)</span>
            <span class="kv-value mono">{{ state.parsedURL.scheme || 'http / https' }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">主机域名 (Host)</span>
            <span class="kv-value mono">{{ state.parsedURL.host || '—' }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">端口 (Port)</span>
            <span class="kv-value mono">{{ state.parsedURL.port || '默认 (80/443)' }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">路径 (Path)</span>
            <span class="kv-value mono">{{ state.parsedURL.path || '/' }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">哈希 (Fragment)</span>
            <span class="kv-value mono">{{ state.parsedURL.fragment ? '#' + state.parsedURL.fragment : '—' }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">Query 参数个数</span>
            <span class="kv-value mono">{{ state.parsedURL.params ? state.parsedURL.params.length : 0 }} 个</span>
          </div>
        </div>

        <div v-if="state.parsedURL.params && state.parsedURL.params.length" class="sub-title">Query 参数拆解明细表</div>
        <div v-if="state.parsedURL.params && state.parsedURL.params.length" class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 220px">参数名 (Key)</th>
                <th>参数值 (Value)</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(p, idx) in state.parsedURL.params" :key="idx">
                <td class="mono param-key">{{ p.key }}</td>
                <td class="mono param-val">{{ p.value }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="sub-title">原始 Query 字符串</div>
        <pre class="mono-box">{{ state.parsedURL.rawQuery || '（无 Query 参数）' }}</pre>
      </template>
    </div>

    <!-- 3. URL 参数构建器面板 -->
    <div v-if="state.tab === 'build'" class="panel">
      <div class="tool-toolbar">
        <button :disabled="state.loading" type="button" @click="callBuild">构建 URL</button>
      </div>

      <div class="form-grid">
        <label>
          <span>协议 (Scheme)</span>
          <select v-model="state.build.scheme">
            <option value="https">https</option>
            <option value="http">http</option>
            <option value="ws">ws</option>
            <option value="wss">wss</option>
          </select>
        </label>
        <label>
          <span>主机域名 (Host)</span>
          <input v-model="state.build.host" placeholder="例如: api.example.com" spellcheck="false" />
        </label>
        <label>
          <span>端口 (Port, 可空)</span>
          <input v-model="state.build.port" placeholder="例如: 8080" spellcheck="false" />
        </label>
        <label>
          <span>路径 (Path)</span>
          <input v-model="state.build.path" placeholder="例如: /v1/user/search" spellcheck="false" />
        </label>
        <label class="full">
          <span>锚点 (Fragment #, 可空)</span>
          <input v-model="state.build.fragment" placeholder="例如: result" spellcheck="false" />
        </label>
      </div>

      <div class="sub-title block-head">
        <span>Query 查询参数列表</span>
        <button class="ghost small" type="button" @click="addBuildParam">+ 新增参数</button>
      </div>

      <div class="params-builder">
        <div v-for="(item, idx) in state.build.params" :key="idx" class="param-row">
          <input v-model="item.key" placeholder="参数名 (Key)" spellcheck="false" />
          <input v-model="item.value" placeholder="参数值 (Value)" spellcheck="false" />
          <button class="ghost small danger" type="button" @click="removeBuildParam(idx)">删除</button>
        </div>
      </div>

      <template v-if="state.builtURL">
        <div class="sub-title block-head">
          <span>构建出的完整 URL</span>
          <button class="ghost small" type="button" @click="copyText(state.builtURL, 'builtUrl')">
            {{ state.copiedKey === 'builtUrl' ? '已复制' : '复制 URL' }}
          </button>
        </div>
        <pre class="mono-box main-url">{{ state.builtURL }}</pre>
      </template>
    </div>
  </ToolLayout>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sample-btn {
  font-size: 12px;
  padding: 3px 8px;
}

.sub-title {
  font-size: 13px;
  font-weight: 600;
  color: #94a3b8;
  margin-top: 8px;
}

.block-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
}

.form-grid label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: #cbd5e1;
}

.form-grid label.full {
  grid-column: 1 / -1;
}

.form-grid input,
.form-grid select {
  background: rgba(15, 23, 42, 0.6);
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  padding: 8px 12px;
  color: #f8fafc;
  font-size: 14px;
  outline: none;
  transition: border-color 0.2s;
}

.form-grid input:focus,
.form-grid select:focus {
  border-color: #38bdf8;
}

.params-builder {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.param-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.param-row input {
  flex: 1;
  background: rgba(15, 23, 42, 0.6);
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  padding: 6px 12px;
  color: #f8fafc;
  font-size: 13px;
  outline: none;
}

.param-key {
  color: #38bdf8;
}

.param-val {
  color: #a855f7;
}

.mono-box {
  background: rgba(15, 23, 42, 0.8);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 6px;
  padding: 10px 14px;
  font-family: monospace;
  font-size: 13px;
  color: #e2e8f0;
  word-break: break-all;
  white-space: pre-wrap;
  margin: 0;
}

.main-url {
  color: #38bdf8;
  font-size: 14px;
}
</style>
