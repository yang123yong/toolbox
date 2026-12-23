// 系统信息采集与硬件指标状态管理 Composable
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToolActive } from '@/composables/useToolActive.js'
import {
  buildSystemTextReport,
  loadSysInfoPrefs,
  saveSysInfoPrefs,
} from '../utils/sysInfoPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useSysInfo() {
  const { state: runner, run, silentRun } = useToolRunner('sys-info')
  const { copied, copy } = useClipboard()
  const isActive = useToolActive('sys-info')
  const initialPrefs = loadSysInfoPrefs()

  const sysData = ref(null)
  const activeTab = ref(initialPrefs.activeTab) // 'overview' | 'disks' | 'net'
  const autoRefresh = ref(initialPrefs.autoRefresh)
  const errorMsg = ref('')

  let fetchSeq = 0
  let refreshTimer = null
  let unmounted = false
  const visibilityGate = createVisibilityGate()

  watch(activeTab, (tab) => {
    saveSysInfoPrefs({ activeTab: tab })
  })

  watch(autoRefresh, (enabled) => {
    saveSysInfoPrefs({ autoRefresh: enabled })
    syncAutoRefreshTimer()
  })

  function stopAutoRefreshTimer() {
    visibilityGate.dispose()
    if (refreshTimer) {
      clearInterval(refreshTimer)
      refreshTimer = null
    }
  }

  function syncAutoRefreshTimer() {
    stopAutoRefreshTimer()
    if (!autoRefresh.value || unmounted || !isActive.value) return
    if (isPageHidden()) {
      // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
      visibilityGate.pause(() => {
        if (!autoRefresh.value || unmounted || !isActive.value) return
        syncAutoRefreshTimer()
        fetchSysInfo({ silent: true })
      })
      return
    }
    refreshTimer = setInterval(() => {
      if (isPageHidden()) {
        stopAutoRefreshTimer()
        syncAutoRefreshTimer()
        return
      }
      fetchSysInfo({ silent: true })
    }, 5000)
  }

  // 后台标签失活时停止轮询，切回本工具后恢复并立即补拉一次
  watch(isActive, (active) => {
    if (active) {
      syncAutoRefreshTimer()
      if (autoRefresh.value) fetchSysInfo({ silent: true })
    } else {
      stopAutoRefreshTimer()
    }
  })

  async function fetchSysInfo({ silent = false } = {}) {
    const seq = ++fetchSeq
    if (!silent) {
      errorMsg.value = ''
    }

    try {
      const res = silent
        ? await silentRun({ action: 'get-sys-info' }, { throwOnError: true })
        : await run({ action: 'get-sys-info' })
      if (unmounted || seq !== fetchSeq) return

      if (res && res.os) {
        sysData.value = res
        errorMsg.value = ''
        runner.statusText = `系统信息已更新 · ${res.timeNow}`
      } else if (!silent) {
        errorMsg.value = runner.error || '采集系统信息失败'
      }
    } catch (e) {
      if (unmounted || seq !== fetchSeq) return
      if (!silent) {
        errorMsg.value = e?.message || String(e)
      }
    }
  }

  function getMemoryStatusColor(pct) {
    if (pct >= 85) return '#ef4444' // red
    if (pct >= 70) return '#f59e0b' // yellow
    return '#10b981' // green
  }

  async function copyReport() {
    if (!sysData.value) return
    const report = buildSystemTextReport(sysData.value)
    await copy(report, '系统报告已成功复制到剪贴板！')
  }

  async function copyJson() {
    if (!sysData.value) return
    await copy(JSON.stringify(sysData.value, null, 2), '系统 JSON 数据已复制到剪贴板！')
  }

  async function copyFieldValue(val, label = '内容') {
    const text = String(val ?? '').trim()
    if (!text || text === '-') return
    await copy(text, `已复制 ${label}: ${text}`)
  }

  onMounted(() => {
    unmounted = false
    fetchSysInfo()
    syncAutoRefreshTimer()
  })

  onUnmounted(() => {
    unmounted = true
    fetchSeq += 1
    stopAutoRefreshTimer()
  })

  return {
    runner,
    copied,
    sysData,
    activeTab,
    autoRefresh,
    errorMsg,
    fetchSysInfo,
    getMemoryStatusColor,
    copyReport,
    copyJson,
    copyFieldValue,
  }
}
