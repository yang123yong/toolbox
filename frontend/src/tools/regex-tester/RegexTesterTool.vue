<script setup>
import { reactive, computed, onUnmounted } from 'vue'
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
  { key: 'match', label: '正则匹配' },
  { key: 'replace', label: '正则替换' },
  { key: 'cheatsheet', label: '正则常用速查' },
]

// 预设常用正则表达式
const PRESETS = [
  { label: '手机号码 (中国)', pattern: '^1[3-9]\\d{9}$', text: '13812345678\n10086\n19999999999' },
  { label: '电子邮箱 (Email)', pattern: '^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$', text: 'admin@example.com\ninvalid-email\ntest.user+tag@domain.co.uk' },
  { label: 'IPv4 地址', pattern: '^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$', text: '192.168.1.1\n256.0.0.1\n10.0.0.255' },
  { label: 'URL 网址', pattern: 'https?://[a-zA-Z0-9.-]+(?:\\:[0-9]+)?(?:/[^\\s]*)?', text: 'https://github.com/wailsapp/wails\nhttp://127.0.0.1:8080/api/v1' },
  { label: '中文字符', pattern: '[\\u4e00-\\u9fa5]+', text: 'Hello 世界！Welcome to 开发者工具箱' },
  { label: '身份证号 (18位)', pattern: '^[1-9]\\d{5}(?:18|19|20)\\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\\d|3[01])\\d{3}[0-9Xx]$', text: '110101199003072345' },
  { label: '数字 (整数/浮点数)', pattern: '-?\\d+(?:\\.\\d+)?', text: 'Price: 99.5, Count: -10, Total: 1000' },
  { label: 'HTML 标签', pattern: '<[^>]+>', text: '<div class="card"><p>Hello World</p></div>' },
]

// 正则速查表数据
const CHEATSHEET = [
  { cat: '元字符', items: [
    { code: '.', desc: '匹配除换行符外的任意单个字符' },
    { code: '\\w', desc: '匹配字母、数字、下划线 (相当于 [a-zA-Z0-9_])' },
    { code: '\\W', desc: '匹配非单字字符' },
    { code: '\\d', desc: '匹配任意数字 (相当于 [0-9])' },
    { code: '\\D', desc: '匹配任意非数字字符' },
    { code: '\\s', desc: '匹配任意空白符 (空格、制表符、换页符等)' },
    { code: '\\S', desc: '匹配任意非空白符' },
  ]},
  { cat: '边界量词', items: [
    { code: '^', desc: '匹配输入的开始位置' },
    { code: '$', desc: '匹配输入的结束位置' },
    { code: '\\b', desc: '匹配单词边界' },
    { code: '\\B', desc: '匹配非单词边界' },
  ]},
  { cat: '重复量词', items: [
    { code: '*', desc: '重复 0 次或多次' },
    { code: '+', desc: '重复 1 次或多次' },
    { code: '?', desc: '重复 0 次或 1 次' },
    { code: '{n}', desc: '精确重复 n 次' },
    { code: '{n,}', desc: '至少重复 n 次' },
    { code: '{n,m}', desc: '重复 n 到 m 次' },
  ]},
  { cat: '分组与捕获', items: [
    { code: '(expr)', desc: '分组并捕获，创建编号捕获组' },
    { code: '(?P<name>expr)', desc: '命名捕获组' },
    { code: '(?:expr)', desc: '非捕获组 (只分组不捕获)' },
    { code: 'a|b', desc: '逻辑或：匹配 a 或 b' },
  ]},
]

const state = reactive({
  tab: 'match',
  loading: false,
  error: '',
  copiedKey: '',

  pattern: '(\\d{4})-(\\d{2})-(\\d{2})',
  flags: {
    i: false, // ignore case
    m: true,  // multiline
    s: false, // dotAll
  },
  text: 'Today is 2026-09-16 and tomorrow is 2026-09-17.\nDeadline was 2025-12-31.',
  replaceWith: '$1/$2/$3',

  matchResult: null,
  replaceResult: null,
})

const { state: runner, run } = useToolRunner('regex-tester')

const flagsString = computed(() => {
  let f = ''
  if (state.flags.i) f += 'i'
  if (state.flags.m) f += 'm'
  if (state.flags.s) f += 's'
  return f
})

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

async function call(action) {
  if (!state.pattern) {
    state.error = '请输入正则表达式'
    return
  }
  state.loading = true
  state.error = ''

  const res = await run(
    {
      action,
      pattern: state.pattern,
      text: state.text,
      replaceWith: state.replaceWith,
      flags: flagsString.value,
    },
    action === 'match' ? '匹配完成' : '替换完成'
  )

  if (runner.error) {
    state.error = runner.error
  } else {
    if (action === 'match') {
      state.matchResult = res
    } else {
      state.replaceResult = res
    }
  }
  state.loading = false
}

function applyPreset(p) {
  state.pattern = p.pattern
  state.text = p.text
  call('match')
}

function applyCheatItem(code) {
  state.pattern += code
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

    <!-- 1 & 2. 匹配 / 替换通用正则表达式输入区 -->
    <div v-if="state.tab !== 'cheatsheet'" class="panel">
      <!-- 预设示例标签 -->
      <div class="preset-bar">
        <span class="bar-title">常用预设正则：</span>
        <button
          v-for="(p, idx) in PRESETS"
          :key="idx"
          type="button"
          class="ghost sample-btn"
          @click="applyPreset(p)"
        >
          {{ p.label }}
        </button>
      </div>

      <!-- 正则表达式输入框与修饰符开关 -->
      <div class="regex-box">
        <span class="regex-slash">/</span>
        <input
          v-model="state.pattern"
          class="regex-input"
          placeholder="请输入正则表达式，如 (\d{4})-(\d{2})-(\d{2})"
          spellcheck="false"
          @keyup.enter="call(state.tab === 'replace' ? 'replace' : 'match')"
        />
        <span class="regex-slash">/{{ flagsString }}</span>

        <div class="flags-group">
          <label class="flag-chk" title="忽略大小写 (i)">
            <input v-model="state.flags.i" type="checkbox" />
            <span>i</span>
          </label>
          <label class="flag-chk" title="多行模式 (m)">
            <input v-model="state.flags.m" type="checkbox" />
            <span>m</span>
          </label>
          <label class="flag-chk" title="单行模式 (s - dotAll 点匹配换行)">
            <input v-model="state.flags.s" type="checkbox" />
            <span>s</span>
          </label>
        </div>

        <button
          v-if="state.tab === 'match'"
          :disabled="state.loading"
          type="button"
          @click="call('match')"
        >
          执行匹配
        </button>
        <button
          v-else
          :disabled="state.loading"
          type="button"
          @click="call('replace')"
        >
          执行替换
        </button>
      </div>

      <!-- 待测试文本区域 -->
      <label class="tool-field compact">
        <span>待测试文本 (Input Text)</span>
        <textarea
          v-model="state.text"
          placeholder="在此输入要测试正则匹配或替换的文本..."
          spellcheck="false"
          rows="5"
        ></textarea>
      </label>

      <!-- 匹配结果面板 -->
      <template v-if="state.tab === 'match' && state.matchResult">
        <div class="res-summary">
          <span class="badge" :class="state.matchResult.matched ? 'badge-ok' : 'badge-warn'">
            {{ state.matchResult.matched ? `匹配成功: 共 ${state.matchResult.totalCount} 处` : '未匹配到结果' }}
          </span>
          <span class="elapsed">耗时: {{ state.matchResult.elapsedMs.toFixed(2) }} ms</span>
        </div>

        <div v-if="state.matchResult.matches && state.matchResult.matches.length" class="matches-list">
          <div
            v-for="(m, idx) in state.matchResult.matches"
            :key="idx"
            class="match-card"
          >
            <div class="card-head">
              <span class="match-no">#{{ idx + 1 }} 匹配项</span>
              <span class="match-idx mono">索引 [{{ m.index }} : {{ m.end }}]</span>
              <button
                class="ghost small"
                type="button"
                @click="copyText(m.content, 'match_' + idx)"
              >
                {{ state.copiedKey === 'match_' + idx ? '已复制' : '复制' }}
              </button>
            </div>
            <pre class="match-val mono">{{ m.content }}</pre>

            <!-- 捕获组明细 -->
            <div v-if="m.groups && m.groups.length" class="groups-wrap">
              <div class="groups-title">捕获组拆解 ({{ m.groups.length }} 个组)</div>
              <table class="data-table">
                <thead>
                  <tr>
                    <th style="width: 70px">组号</th>
                    <th style="width: 140px">命名组</th>
                    <th>捕获内容</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="g in m.groups" :key="g.index">
                    <td class="mono">${{ g.index }}</td>
                    <td class="mono">{{ g.name || '—' }}</td>
                    <td class="mono val-cell">{{ g.content }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </template>

      <!-- 替换模式面板 -->
      <template v-if="state.tab === 'replace'">
        <label class="tool-field compact">
          <span>替换为 (Replacement Pattern, 支持 $1, $2 等占位符)</span>
          <input
            v-model="state.replaceWith"
            placeholder="例如 $1/$2/$3 或 custom_text"
            spellcheck="false"
          />
        </label>

        <template v-if="state.replaceResult">
          <div class="sub-title block-head">
            <span>替换后的文本结果</span>
            <button
              class="ghost small"
              type="button"
              @click="copyText(state.replaceResult.replaced, 'replacedText')"
            >
              {{ state.copiedKey === 'replacedText' ? '已复制' : '复制文本' }}
            </button>
          </div>
          <pre class="mono-box">{{ state.replaceResult.replaced }}</pre>
        </template>
      </template>
    </div>

    <!-- 3. 正则表达式常用速查表面板 -->
    <div v-if="state.tab === 'cheatsheet'" class="panel">
      <div class="cheatsheet-grid">
        <div v-for="section in CHEATSHEET" :key="section.cat" class="cheat-card">
          <div class="cheat-cat">{{ section.cat }}</div>
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 140px">语法符号</th>
                <th>功能说明</th>
                <th style="width: 80px">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in section.items" :key="item.code">
                <td class="mono symbol">{{ item.code }}</td>
                <td>{{ item.desc }}</td>
                <td>
                  <button class="ghost small" type="button" @click="applyCheatItem(item.code)">
                    + 插入
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.preset-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  background: rgba(255, 255, 255, 0.03);
  padding: 8px 12px;
  border-radius: 6px;
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.08));
}

.bar-title {
  font-size: 13px;
  color: #94a3b8;
}

.sample-btn {
  font-size: 12px;
  padding: 3px 8px;
}

.regex-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(15, 23, 42, 0.6);
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.15));
  border-radius: 8px;
  padding: 6px 12px;
}

.regex-slash {
  font-family: monospace;
  font-size: 16px;
  color: #38bdf8;
  font-weight: bold;
}

.regex-input {
  flex: 1;
  background: transparent;
  border: none;
  color: #f8fafc;
  font-family: monospace;
  font-size: 14px;
  outline: none;
}

.flags-group {
  display: flex;
  align-items: center;
  gap: 12px;
  border-left: 1px solid rgba(255, 255, 255, 0.1);
  padding-left: 12px;
  margin-right: 8px;
}

.flag-chk {
  display: flex;
  align-items: center;
  gap: 4px;
  font-family: monospace;
  font-size: 13px;
  color: #cbd5e1;
  cursor: pointer;
}

.flag-chk input {
  cursor: pointer;
}

.res-summary {
  display: flex;
  align-items: center;
  gap: 16px;
}

.elapsed {
  font-size: 12px;
  color: #64748b;
}

.matches-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.match-card {
  background: var(--bg-card, rgba(30, 41, 59, 0.5));
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.1));
  border-radius: 8px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.match-no {
  font-weight: 600;
  font-size: 14px;
  color: #38bdf8;
}

.match-idx {
  font-size: 12px;
  color: #94a3b8;
}

.match-val {
  background: rgba(15, 23, 42, 0.8);
  border: 1px solid rgba(56, 189, 248, 0.2);
  border-radius: 6px;
  padding: 8px 12px;
  color: #38bdf8;
  font-size: 13px;
  margin: 0;
  word-break: break-all;
  white-space: pre-wrap;
}

.groups-wrap {
  margin-top: 6px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.groups-title {
  font-size: 12px;
  color: #94a3b8;
  font-weight: 600;
}

.val-cell {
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

.cheatsheet-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  gap: 16px;
}

.cheat-card {
  background: var(--bg-card, rgba(30, 41, 59, 0.5));
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.1));
  border-radius: 8px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cheat-cat {
  font-weight: 600;
  font-size: 14px;
  color: #38bdf8;
}

.symbol {
  color: #f43f5e;
  font-weight: bold;
}
</style>
