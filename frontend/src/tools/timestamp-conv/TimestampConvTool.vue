<script setup>
import { onMounted, onUnmounted, reactive, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run } = useToolRunner('timestamp-conv')
const { copy } = useClipboard()

const isLiveTicking = ref(true)
let liveTimer = null

const nowState = reactive({
  sec: 0,
  ms: 0,
  us: 0,
  ns: 0,
  formatted: '',
})

// 时间戳 -> 日期
const tsState = reactive({
  input: '',
  unit: 'auto', // 'auto' | 's' | 'ms' | 'us' | 'ns'
  timezone: 'local',
  result: null,
  error: '',
})

// 日期 -> 时间戳
const dateState = reactive({
  input: '',
  timezone: 'local',
  result: null,
  error: '',
})

const copyToast = ref('')

async function updateLiveClock() {
  if (!isLiveTicking.value) return
  const now = new Date()
  const ms = now.getTime()
  nowState.sec = Math.floor(ms / 1000)
  nowState.ms = ms
  nowState.us = ms * 1000
  nowState.ns = ms * 1000000

  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  const hh = String(now.getHours()).padStart(2, '0')
  const mm = String(now.getMinutes()).padStart(2, '0')
  const ss = String(now.getSeconds()).padStart(2, '0')
  const mss = String(now.getMilliseconds()).padStart(3, '0')
  nowState.formatted = `${y}-${m}-${d} ${hh}:${mm}:${ss}.${mss}`
}

function toggleLiveClock() {
  isLiveTicking.value = !isLiveTicking.value
  if (isLiveTicking.value) {
    updateLiveClock()
  }
}

async function convertTsToDate() {
  tsState.error = ''
  tsState.result = null
  if (!tsState.input.trim()) {
    tsState.error = '请输要转换的 Unix 时间戳'
    return
  }

  runner.running = true
  runner.status = 'running'
  runner.statusText = '正在转换时间戳...'

  try {
    const res = await run({
      action: 'timestamp-to-date',
      timestamp: tsState.input.trim(),
      unit: tsState.unit,
      timezone: tsState.timezone,
    })
    if (res && res.formatted) {
      tsState.result = res
      runner.running = false
      runner.status = 'ok'
      runner.statusText = '时间戳转换完成'
    } else {
      tsState.error = '转换失败，未获得有效结果'
      runner.running = false
      runner.status = 'error'
    }
  } catch (e) {
    tsState.error = e?.message || String(e)
    runner.running = false
    runner.status = 'error'
    runner.statusText = `转换失败: ${tsState.error}`
  }
}

async function convertDateToTs() {
  dateState.error = ''
  dateState.result = null
  if (!dateState.input.trim()) {
    dateState.error = '请输入要转换的日期时间字符串'
    return
  }

  runner.running = true
  runner.status = 'running'
  runner.statusText = '正在转换日期时间...'

  try {
    const res = await run({
      action: 'date-to-timestamp',
      dateStr: dateState.input.trim(),
      timezone: dateState.timezone,
    })
    if (res && res.timestampSec) {
      dateState.result = res
      runner.running = false
      runner.status = 'ok'
      runner.statusText = '日期时间转换完成'
    } else {
      dateState.error = '转换失败，未获得有效结果'
      runner.running = false
      runner.status = 'error'
    }
  } catch (e) {
    dateState.error = e?.message || String(e)
    runner.running = false
    runner.status = 'error'
    runner.statusText = `转换失败: ${dateState.error}`
  }
}

function useCurrentTsForInput() {
  tsState.input = String(nowState.sec)
  convertTsToDate()
}

function useCurrentDateForInput() {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  const hh = String(now.getHours()).padStart(2, '0')
  const mm = String(now.getMinutes()).padStart(2, '0')
  const ss = String(now.getSeconds()).padStart(2, '0')
  dateState.input = `${y}-${m}-${d} ${hh}:${mm}:${ss}`
  convertDateToTs()
}

function setDatePreset(presetType) {
  const now = new Date()
  if (presetType === 'today_start') {
    now.setHours(0, 0, 0, 0)
  } else if (presetType === 'today_end') {
    now.setHours(23, 59, 59, 999)
  } else if (presetType === 'add_1h') {
    now.setHours(now.getHours() + 1)
  } else if (presetType === 'add_1d') {
    now.setDate(now.getDate() + 1)
  }

  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  const hh = String(now.getHours()).padStart(2, '0')
  const mm = String(now.getMinutes()).padStart(2, '0')
  const ss = String(now.getSeconds()).padStart(2, '0')
  dateState.input = `${y}-${m}-${d} ${hh}:${mm}:${ss}`
  convertDateToTs()
}

async function handleCopy(text, label = '内容') {
  if (!text) return
  const ok = await copy(String(text))
  if (ok) {
    copyToast.value = `已成功复制 ${label} 到剪贴板`
    setTimeout(() => {
      copyToast.value = ''
    }, 1800)
  }
}

onMounted(() => {
  updateLiveClock()
  liveTimer = setInterval(updateLiveClock, 1000)

  // 初始预填
  tsState.input = String(Math.floor(Date.now() / 1000))
  useCurrentDateForInput()
  convertTsToDate()
})

onUnmounted(() => {
  if (liveTimer) {
    clearInterval(liveTimer)
    liveTimer = null
  }
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    @run="convertTsToDate"
  >
    <template #toolbar>
      <div class="ts-toolbar">
        <div class="live-clock-badge">
          <span class="live-dot" :class="{ paused: !isLiveTicking }"></span>
          <span>当前本地时间: </span>
          <span class="font-mono time-str">{{ nowState.formatted }}</span>
        </div>
        <div class="toolbar-actions">
          <button class="ghost small" type="button" @click="toggleLiveClock">
            {{ isLiveTicking ? '⏸ 暂停跳动' : '▶ 恢复跳动' }}
          </button>
          <button class="ghost small" type="button" @click="handleCopy(nowState.sec, '当前秒级时间戳')">
            复制秒戳
          </button>
          <button class="ghost small" type="button" @click="handleCopy(nowState.ms, '当前毫秒时间戳')">
            复制毫秒戳
          </button>
        </div>
      </div>
    </template>

    <div class="ts-container">
      <!-- 复制 Toast 提示框 -->
      <transition name="toast-fade">
        <div v-if="copyToast" class="copy-toast-tip">
          ✓ {{ copyToast }}
        </div>
      </transition>

      <!-- 模块 1：Unix 时间戳 => 日期时间 -->
      <div class="card-box">
        <div class="card-head">
          <div class="card-title">
            <span class="card-icon">⌛</span>
            <span>Unix 时间戳 ➔ 日期时间 (Timestamp to Date)</span>
          </div>
          <button class="ghost small" type="button" @click="useCurrentTsForInput">
            填入当前时间戳
          </button>
        </div>

        <div class="card-body">
          <div class="form-row">
            <label class="field-label">时间戳：</label>
            <input
              v-model="tsState.input"
              type="text"
              class="ts-input"
              placeholder="请输入 10 位(秒) / 13 位(毫秒) 时间戳..."
              @keyup.enter="convertTsToDate"
            />

            <label class="field-label">单位：</label>
            <select v-model="tsState.unit" class="ts-select" @change="convertTsToDate">
              <option value="auto">⚡ 自动识别</option>
              <option value="s">秒 (s)</option>
              <option value="ms">毫秒 (ms)</option>
              <option value="us">微秒 (µs)</option>
              <option value="ns">纳秒 (ns)</option>
            </select>

            <label class="field-label">时区：</label>
            <select v-model="tsState.timezone" class="ts-select" @change="convertTsToDate">
              <option value="local">本地时区 (Local)</option>
              <option value="UTC">UTC (协调世界时)</option>
              <option value="Asia/Shanghai">北京时间 (UTC+8)</option>
              <option value="Asia/Tokyo">东京 (UTC+9)</option>
              <option value="Europe/London">伦敦 (UTC+0)</option>
              <option value="America/New_York">纽约 (UTC-5)</option>
            </select>

            <button class="btn-primary" type="button" @click="convertTsToDate">
              转换 =>
            </button>
          </div>

          <div v-if="tsState.error" class="error-tip">
            ⚠️ {{ tsState.error }}
          </div>

          <!-- 转换结果网格 -->
          <div v-if="tsState.result" class="result-grid">
            <div class="res-item">
              <span class="res-label">格式化日期时间 (Y-m-d H:i:s.ms)</span>
              <div class="res-val-box">
                <span class="res-val font-mono highlight">{{ tsState.result.formatted }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(tsState.result.formatted, '格式化日期时间')">复制</button>
              </div>
            </div>

            <div class="res-item">
              <span class="res-label">ISO 8601 (RFC 3339)</span>
              <div class="res-val-box">
                <span class="res-val font-mono">{{ tsState.result.iso8601 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(tsState.result.iso8601, 'ISO 8601')">复制</button>
              </div>
            </div>

            <div class="res-item">
              <span class="res-label">RFC 2822 / 1123 格式</span>
              <div class="res-val-box">
                <span class="res-val font-mono">{{ tsState.result.rfc2822 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(tsState.result.rfc2822, 'RFC 2822')">复制</button>
              </div>
            </div>

            <div class="res-item">
              <span class="res-label">星期 / 年中第几天</span>
              <div class="res-val-box">
                <span class="res-val">{{ tsState.result.dayOfWeek }} (第 {{ tsState.result.dayOfYear }} 天) · 时区标识 [{{ tsState.result.timezoneName }}]</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 模块 2：日期时间 => Unix 时间戳 -->
      <div class="card-box">
        <div class="card-head">
          <div class="card-title">
            <span class="card-icon">📅</span>
            <span>日期时间 ➔ Unix 时间戳 (Date to Timestamp)</span>
          </div>
          <div class="preset-btns">
            <button class="ghost small" type="button" @click="useCurrentDateForInput">当前时间</button>
            <button class="ghost small" type="button" @click="setDatePreset('today_start')">今日 00:00:00</button>
            <button class="ghost small" type="button" @click="setDatePreset('today_end')">今日 23:59:59</button>
            <button class="ghost small" type="button" @click="setDatePreset('add_1h')">+1小时</button>
            <button class="ghost small" type="button" @click="setDatePreset('add_1d')">+1天</button>
          </div>
        </div>

        <div class="card-body">
          <div class="form-row">
            <label class="field-label">日期字符串：</label>
            <input
              v-model="dateState.input"
              type="text"
              class="ts-input date-input"
              placeholder="如 2026-09-15 16:59:48 或 2026/09/15..."
              @keyup.enter="convertDateToTs"
            />

            <label class="field-label">目标时区：</label>
            <select v-model="dateState.timezone" class="ts-select" @change="convertDateToTs">
              <option value="local">本地时区 (Local)</option>
              <option value="UTC">UTC (协调世界时)</option>
              <option value="Asia/Shanghai">北京时间 (UTC+8)</option>
              <option value="Asia/Tokyo">东京 (UTC+9)</option>
              <option value="Europe/London">伦敦 (UTC+0)</option>
              <option value="America/New_York">纽约 (UTC-5)</option>
            </select>

            <button class="btn-primary" type="button" @click="convertDateToTs">
              <= 转换
            </button>
          </div>

          <div v-if="dateState.error" class="error-tip">
            ⚠️ {{ dateState.error }}
          </div>

          <!-- 转换结果网格 -->
          <div v-if="dateState.result" class="result-grid grid-4">
            <div class="res-item">
              <span class="res-label">秒 (s) - 10 位</span>
              <div class="res-val-box">
                <span class="res-val font-mono highlight">{{ dateState.result.timestampSec }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(dateState.result.timestampSec, '秒级时间戳')">复制</button>
              </div>
            </div>

            <div class="res-item">
              <span class="res-label">毫秒 (ms) - 13 位</span>
              <div class="res-val-box">
                <span class="res-val font-mono highlight">{{ dateState.result.timestampMS }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(dateState.result.timestampMS, '毫秒时间戳')">复制</button>
              </div>
            </div>

            <div class="res-item">
              <span class="res-label">微秒 (µs) - 16 位</span>
              <div class="res-val-box">
                <span class="res-val font-mono">{{ dateState.result.timestampUS }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(dateState.result.timestampUS, '微秒时间戳')">复制</button>
              </div>
            </div>

            <div class="res-item">
              <span class="res-label">纳秒 (ns) - 19 位</span>
              <div class="res-val-box">
                <span class="res-val font-mono">{{ dateState.result.timestampNS }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(dateState.result.timestampNS, '纳秒时间戳')">复制</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.ts-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.live-clock-badge {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text-dim, #94a3b8);
}

.time-str {
  color: var(--accent, #38bdf8);
  font-weight: 600;
  font-size: 14px;
}

.live-dot {
  width: 8px;
  height: 8px;
  background: #10b981;
  border-radius: 50%;
  display: inline-block;
  animation: pulse-dot 1s infinite alternate;
}
.live-dot.paused {
  background: #64748b;
  animation: none;
}

@keyframes pulse-dot {
  0% { opacity: 0.3; transform: scale(0.8); }
  100% { opacity: 1; transform: scale(1.1); }
}

.toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.ts-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 12px;
  position: relative;
}

.card-box {
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border, #2a384b);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
}

.card-head {
  padding: 12px 16px;
  background: var(--bg-header, #192333);
  border-bottom: 1px solid var(--border, #2a384b);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--text, #f1f5f9);
}

.card-icon { font-size: 16px; }

.preset-btns {
  display: flex;
  gap: 6px;
}

.card-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.field-label {
  font-size: 13px;
  color: var(--text-dim, #94a3b8);
  white-space: nowrap;
}

.ts-input {
  background: var(--bg-input, #0f172a);
  border: 1px solid var(--border, #2d3e52);
  color: var(--text, #f1f5f9);
  font-size: 13px;
  padding: 6px 10px;
  height: 32px;
  border-radius: 6px;
  box-sizing: border-box;
  flex: 1;
  min-width: 200px;
  font-family: monospace, sans-serif;
  outline: none;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.ts-input:focus {
  border-color: var(--accent, #38bdf8);
  box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.2);
}

.ts-select {
  background: var(--bg-input, #0f172a);
  border: 1px solid var(--border, #2d3e52);
  color: var(--text, #f1f5f9);
  font-size: 13px;
  padding: 0 8px;
  height: 32px;
  border-radius: 6px;
  outline: none;
  cursor: pointer;
}

.btn-primary {
  background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
  color: #ffffff;
  border: none;
  padding: 0 16px;
  height: 32px;
  border-radius: 6px;
  font-weight: 600;
  font-size: 13px;
  cursor: pointer;
  box-shadow: 0 2px 6px rgba(24, 144, 255, 0.3);
  transition: all 0.2s ease;
}

.btn-primary:hover {
  background: linear-gradient(135deg, #40a9ff 0%, #1890ff 100%);
}

.error-tip {
  background: rgba(239, 68, 68, 0.15);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #ef4444;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 13px;
}

.result-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 12px;
  margin-top: 4px;
}

.result-grid.grid-4 {
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
}

.res-item {
  background: var(--bg-elevated, rgba(255, 255, 255, 0.02));
  border: 1px solid var(--border, #243447);
  padding: 10px 12px;
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: background-color 0.2s ease, border-color 0.2s ease;
}

.res-label {
  font-size: 12px;
  color: var(--text-dim, #64748b);
  font-weight: 500;
}

.res-val-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.res-val {
  font-size: 13.5px;
  color: var(--text, #f1f5f9);
  word-break: break-all;
}

.res-val.highlight {
  color: var(--code-color, #10b981);
  font-weight: 700;
}

.copy-btn {
  background: var(--code-bg, transparent);
  border: 1px solid var(--border, #334155);
  color: var(--accent, #38bdf8);
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.2s ease;
}

.copy-btn:hover {
  background: var(--btn-active-bg, rgba(56, 189, 248, 0.15));
  border-color: var(--accent, #38bdf8);
}

.font-mono {
  font-family: Consolas, Monaco, monospace;
}

.copy-toast-tip {
  position: absolute;
  top: 0;
  right: 12px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.4);
  z-index: 2500;
}

.toast-fade-enter-active, .toast-fade-leave-active {
  transition: all 0.3s ease;
}
.toast-fade-enter-from, .toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-12px);
}
</style>
