// Unix 时间戳与标准日期时间双向转换及实时时钟 Composable
import { onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import {
  loadTimestampPrefs,
  saveTimestampPrefs,
  formatDateTimeInput,
} from '../utils/timestampPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useTimestampConv({ isActive } = {}) {
  const { state: runner, run } = useToolRunner('timestamp-conv')
  const { copy } = useClipboard()
  const savedPrefs = loadTimestampPrefs()

  const isLiveTicking = ref(true)
  let liveTimer = null
  let tsReqSeq = 0
  let dateReqSeq = 0
  let isMounted = true
  const visibilityGate = createVisibilityGate()
  const isActiveCheck = () => !isActive || Boolean(isActive.value)

  const nowState = reactive({
    sec: 0,
    ms: 0,
    us: '0',
    ns: '0',
    formatted: '',
  })

  // 时间戳 -> 日期状态
  const tsState = reactive({
    input: '',
    unit: savedPrefs.unit || 'auto', // 'auto' | 's' | 'ms' | 'us' | 'ns'
    timezone: savedPrefs.tsTimezone || 'local',
    result: null,
    error: '',
  })

  // 日期 -> 时间戳状态
  const dateState = reactive({
    input: '',
    timezone: savedPrefs.dateTimezone || 'local',
    result: null,
    error: '',
  })

  watch([() => tsState.unit, () => tsState.timezone, () => dateState.timezone], ([unit, tsTimezone, dateTimezone]) => {
    saveTimestampPrefs({ unit, tsTimezone, dateTimezone })
  })

  function updateLiveClock() {
    if (!isLiveTicking.value) return
    const now = new Date()
    const ms = now.getTime()
    const msBig = BigInt(ms)
    nowState.sec = Math.floor(ms / 1000)
    nowState.ms = ms
    nowState.us = (msBig * 1000n).toString()
    nowState.ns = (msBig * 1000000n).toString()
    nowState.formatted = formatDateTimeInput(now, true)
  }

  function stopLiveTimer() {
    visibilityGate.dispose()
    if (liveTimer) {
      clearInterval(liveTimer)
      liveTimer = null
    }
  }

  function startLiveTimer() {
    stopLiveTimer()
    if (!isMounted || !isLiveTicking.value || !isActiveCheck()) return
    if (isPageHidden()) {
      // 页面隐藏或标签失活时暂停 1s 时钟，恢复后立即刷新并继续
      visibilityGate.pause(() => {
        if (!isMounted || !isLiveTicking.value || !isActiveCheck()) return
        startLiveTimer()
      })
      return
    }
    updateLiveClock()
    liveTimer = setInterval(() => {
      if (!isActiveCheck() || isPageHidden()) {
        stopLiveTimer()
        startLiveTimer()
        return
      }
      updateLiveClock()
    }, 1000)
  }

  function toggleLiveClock() {
    isLiveTicking.value = !isLiveTicking.value
    if (isLiveTicking.value) {
      startLiveTimer()
    } else {
      stopLiveTimer()
    }
  }

  if (isActive) {
    watch(isActive, (active) => {
      if (active) {
        startLiveTimer()
      } else {
        stopLiveTimer()
      }
    })
  }

  async function convertTsToDate() {
    tsState.error = ''
    tsState.result = null
    if (!tsState.input.trim()) {
      tsState.error = '请输入要转换的 Unix 时间戳'
      return
    }

    const seq = ++tsReqSeq
    const res = await run({
      action: 'timestamp-to-date',
      timestamp: tsState.input.trim(),
      unit: tsState.unit,
      timezone: tsState.timezone,
    }, '时间戳转换完成')

    if (!isMounted || seq !== tsReqSeq) return
    if (res && res.formatted) {
      tsState.result = res
    } else {
      tsState.error = runner.error || '转换失败，请检查时间戳格式'
    }
  }

  async function convertDateToTs() {
    dateState.error = ''
    dateState.result = null
    if (!dateState.input.trim()) {
      dateState.error = '请输入要转换的日期时间字符串'
      return
    }

    const seq = ++dateReqSeq
    const res = await run({
      action: 'date-to-timestamp',
      dateStr: dateState.input.trim(),
      timezone: dateState.timezone,
    }, '日期时间转换完成')

    if (!isMounted || seq !== dateReqSeq) return
    if (res && (res.timestampSecStr !== undefined || res.timestampSec !== undefined)) {
      dateState.result = res
    } else {
      dateState.error = runner.error || '转换失败，请检查日期时间格式'
    }
  }

  function useCurrentTsForInput() {
    tsState.input = String(nowState.sec)
    convertTsToDate()
  }

  function clearTsInput() {
    tsState.input = ''
    tsState.result = null
    tsState.error = ''
  }

  function useCurrentDateForInput() {
    dateState.input = formatDateTimeInput(new Date(), false)
    convertDateToTs()
  }

  function clearDateInput() {
    dateState.input = ''
    dateState.result = null
    dateState.error = ''
  }

  function setDatePreset(presetType) {
    const now = new Date()
    let includeMs = false
    if (presetType === 'today_start') {
      now.setHours(0, 0, 0, 0)
    } else if (presetType === 'today_end') {
      now.setHours(23, 59, 59, 999)
      includeMs = true
    } else if (presetType === 'sub_1h') {
      now.setHours(now.getHours() - 1)
    } else if (presetType === 'add_1h') {
      now.setHours(now.getHours() + 1)
    } else if (presetType === 'sub_1d') {
      now.setDate(now.getDate() - 1)
    } else if (presetType === 'add_1d') {
      now.setDate(now.getDate() + 1)
    }

    dateState.input = formatDateTimeInput(now, includeMs)
    convertDateToTs()
  }

  async function handleCopy(text, label = '内容') {
    if (text === undefined || text === null || text === '') return
    await copy(String(text), `已成功复制 ${label} 到剪贴板`)
  }

  onMounted(async () => {
    updateLiveClock()
    startLiveTimer()

    // 顺序初始化预填与转换，避免并发覆盖 runner 状态
    tsState.input = String(Math.floor(Date.now() / 1000))
    dateState.input = formatDateTimeInput(new Date(), false)
    await convertTsToDate()
    await convertDateToTs()
  })

  onUnmounted(() => {
    isMounted = false
    tsReqSeq++
    dateReqSeq++
    stopLiveTimer()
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
    clearTsInput,
    useCurrentDateForInput,
    clearDateInput,
    setDatePreset,
    handleCopy,
  }
}
