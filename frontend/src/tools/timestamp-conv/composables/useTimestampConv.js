// Unix 时间戳与标准日期时间双向转换及实时时钟 Composable
import { onMounted, onUnmounted, reactive, ref } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

export function useTimestampConv() {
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

  // 时间戳 -> 日期状态
  const tsState = reactive({
    input: '',
    unit: 'auto', // 'auto' | 's' | 'ms' | 'us' | 'ns'
    timezone: 'local',
    result: null,
    error: '',
  })

  // 日期 -> 时间戳状态
  const dateState = reactive({
    input: '',
    timezone: 'local',
    result: null,
    error: '',
  })

  function updateLiveClock() {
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
      tsState.error = '请输入要转换的 Unix 时间戳'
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
    await copy(String(text), `已成功复制 ${label} 到剪贴板`)
  }

  onMounted(() => {
    updateLiveClock()
    liveTimer = setInterval(updateLiveClock, 1000)

    // 初始预填并转换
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

  return {
    runner,
    isLiveTicking,
    nowState,
    tsState,
    dateState,
    toggleLiveClock,
    convertTsToDate,
    convertDateToTs,
    useCurrentTsForInput,
    useCurrentDateForInput,
    setDatePreset,
    handleCopy,
  }
}
