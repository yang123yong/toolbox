<!-- SettingsDiagnosticsTab.vue: 设置弹窗 - 后端运行日志与前端错误记录统一诊断选项卡 -->
<script setup>
import { computed, onMounted, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'
import { getDiagnostics, clearDiagnostics } from '@/composables/toolFeedback.js'
import { collectDiagnosticsReport, downloadDiagnosticsReport } from '@/utils/diagnostics.js'

const { showToast } = useToast()

const info = ref({
  logPath: '',
  logDir: '',
  logExists: false,
  logSizeText: '',
  logUpdatedAt: '',
  rotatedCount: 0,
  rotatedSize: '',
})
const frontendErrors = ref([])
const recentLogs = ref('')
const loading = ref(false)
const loadingLogs = ref(false)
const exporting = ref(false)
const showLogs = ref(false)

const rotatedSummary = computed(() => {
  if (!info.value.rotatedCount) return '无'
  return `${info.value.rotatedCount} 份 · ${info.value.rotatedSize || '0 B'}`
})

function refreshFrontendErrors() {
  frontendErrors.value = getDiagnostics()
}

function formatErrorTime(time) {
  if (!time) return ''
  const date = new Date(time)
  return Number.isNaN(date.getTime()) ? String(time) : date.toLocaleString()
}

async function loadDiagnosticsInfo() {
  loading.value = true
  try {
    const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
    if (appApi?.GetDiagnosticsInfo) {
      const data = await appApi.GetDiagnosticsInfo()
      if (data) info.value = { ...info.value, ...data }
    }
    refreshFrontendErrors()
    if (showLogs.value) await loadRecentLogs()
  } catch (err) {
    showToast(`获取诊断信息失败: ${err?.message || err}`, 'error')
  } finally {
    loading.value = false
  }
}

async function loadRecentLogs() {
  const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
  if (!appApi?.ReadRecentLogs) {
    recentLogs.value = ''
    return
  }
  loadingLogs.value = true
  try {
    recentLogs.value = (await appApi.ReadRecentLogs(120)) || ''
  } catch (err) {
    showToast(`读取运行日志失败: ${err?.message || err}`, 'error')
  } finally {
    loadingLogs.value = false
  }
}

async function toggleLogs() {
  showLogs.value = !showLogs.value
  if (showLogs.value) await loadRecentLogs()
}

async function handleOpenLogDir() {
  try {
    const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
    if (appApi?.OpenLogDir) {
      await appApi.OpenLogDir()
    } else {
      showToast('当前环境不支持打开日志目录', 'warn')
    }
  } catch (err) {
    showToast(`打开日志目录失败: ${err?.message || err}`, 'error')
  }
}

function handleCopyPath() {
  if (!info.value.logPath) return
  try {
    navigator.clipboard.writeText(info.value.logPath)
    showToast('日志路径已复制到剪贴板', 'success')
  } catch {
    showToast('复制路径失败，请手动选取', 'warn')
  }
}

function handleClearErrors() {
  clearDiagnostics()
  refreshFrontendErrors()
  showToast('已清空前端错误记录', 'success')
}

async function handleExport() {
  if (exporting.value) return
  exporting.value = true
  try {
    const report = await collectDiagnosticsReport()
    downloadDiagnosticsReport(report)
    showToast('诊断报告已导出', 'success')
  } catch (err) {
    showToast(`导出诊断失败: ${err?.message || err}`, 'error')
  } finally {
    exporting.value = false
  }
}

onMounted(() => {
  loadDiagnosticsInfo()
})
</script>

<template>
  <div class="tab-content-panel custom-scroll">
    <div class="storage-tab-container">
      <!-- 1. 后端运行日志 -->
      <div class="storage-section">
        <div class="storage-section-title">
          <IconBase name="terminal" :size="15" />
          <span>后端运行日志</span>
        </div>
        <p class="storage-section-desc">
          后端日志按 2 MiB 自动轮转并保留 3 份历史，记录启动、工具失败与慢调用、panic 等诊断信息，不记录工具输入载荷。
        </p>

        <div class="storage-current-card">
          <div class="storage-path-header">
            <span class="storage-path-pill" :class="info.logPath ? 'pill-custom' : 'pill-default'">
              <IconBase :name="info.logPath ? 'check' : 'info'" :size="12" />
              <span>{{ info.logPath ? '日志已启用' : '日志尚未初始化' }}</span>
            </span>
            <div class="storage-path-actions">
              <button
                class="storage-action-btn"
                type="button"
                :disabled="!info.logPath"
                title="在系统文件资源管理器中打开日志目录"
                @click="handleOpenLogDir"
              >
                <IconBase name="folder-open" :size="12" />
                <span>打开日志目录</span>
              </button>
              <button
                class="storage-action-btn"
                type="button"
                :disabled="!info.logPath"
                title="复制日志文件完整路径"
                @click="handleCopyPath"
              >
                <IconBase name="copy" :size="12" />
                <span>复制路径</span>
              </button>
              <button
                class="storage-action-btn"
                type="button"
                :disabled="loading"
                @click="loadDiagnosticsInfo"
              >
                <IconBase name="refresh" :size="12" />
                <span>{{ loading ? '刷新中...' : '刷新' }}</span>
              </button>
            </div>
          </div>

          <div class="storage-path-display-box">
            <IconBase name="file" :size="16" class="storage-path-icon" />
            <span>{{ info.logPath || '日志文件将在桌面应用启动后创建' }}</span>
          </div>

          <div class="storage-stat-grid">
            <div class="storage-stat-box">
              <span class="storage-stat-label">当前日志大小</span>
              <span class="storage-stat-val">{{ info.logSizeText || '—' }}</span>
            </div>
            <div class="storage-stat-box">
              <span class="storage-stat-label">最近写入时间</span>
              <span class="storage-stat-val diag-stat-small">{{ info.logUpdatedAt || '—' }}</span>
            </div>
            <div class="storage-stat-box">
              <span class="storage-stat-label">历史轮转文件</span>
              <span class="storage-stat-val diag-stat-small">{{ rotatedSummary }}</span>
            </div>
          </div>

          <div class="diag-log-toolbar">
            <button
              class="storage-action-btn"
              type="button"
              :disabled="!info.logPath || loadingLogs"
              @click="toggleLogs"
            >
              <IconBase name="terminal" :size="12" />
              <span>{{ showLogs ? '收起最近日志' : '查看最近日志' }}</span>
            </button>
            <button
              v-if="showLogs"
              class="storage-action-btn"
              type="button"
              :disabled="loadingLogs"
              @click="loadRecentLogs"
            >
              <IconBase name="refresh" :size="12" />
              <span>{{ loadingLogs ? '读取中...' : '刷新日志' }}</span>
            </button>
            <span v-if="showLogs" class="diag-log-hint">显示末尾 120 行（最多读取 128 KiB）</span>
          </div>

          <pre v-if="showLogs" class="diag-log-viewer">{{ loadingLogs ? '正在读取运行日志...' : (recentLogs || '暂无日志内容') }}</pre>
        </div>
      </div>

      <!-- 2. 前端错误记录 -->
      <div class="storage-section">
        <div class="storage-section-title">
          <IconBase name="alert" :size="15" />
          <span>前端错误记录</span>
        </div>
        <p class="storage-section-desc">
          前端在内存中保留最近 100 条工具错误（已脱敏），与后端日志统一汇总到同一份诊断报告中。
        </p>

        <div class="storage-current-card">
          <div class="storage-path-header">
            <span class="storage-path-pill" :class="frontendErrors.length ? 'pill-warn' : 'pill-default'">
              <IconBase name="activity" :size="12" />
              <span>最近 {{ frontendErrors.length }} 条错误</span>
            </span>
            <div class="storage-path-actions">
              <button
                class="storage-action-btn"
                type="button"
                :disabled="exporting"
                title="导出包含前端错误与后端日志尾部的诊断报告"
                @click="handleExport"
              >
                <IconBase name="download" :size="12" />
                <span>{{ exporting ? '导出中...' : '导出诊断报告' }}</span>
              </button>
              <button
                class="storage-action-btn"
                type="button"
                :disabled="!frontendErrors.length"
                @click="handleClearErrors"
              >
                <IconBase name="trash" :size="12" />
                <span>清空记录</span>
              </button>
            </div>
          </div>

          <div v-if="!frontendErrors.length" class="diag-empty">
            暂无前端错误记录
          </div>
          <div v-else class="diag-error-list">
            <div
              v-for="(item, index) in frontendErrors"
              :key="`${item.time}-${index}`"
              class="diag-error-item"
            >
              <div class="diag-error-meta">
                <span class="diag-error-tool">{{ item.tool }}</span>
                <span v-if="item.action" class="diag-error-action">{{ item.action }}</span>
                <span class="diag-error-time">{{ formatErrorTime(item.time) }}</span>
              </div>
              <div class="diag-error-msg">{{ item.message }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 3. 说明 -->
      <div class="storage-tips-card">
        <IconBase name="info" :size="16" class="storage-tips-icon" />
        <div class="storage-tips-content">
          <span class="storage-tips-title">诊断报告包含什么</span>
          <span>
            • 导出文件 <code>toolbox-diagnostics.json</code> 同时包含后端日志路径、日志尾部（末尾 120 行）与前端错误记录，排查问题无需再分别收集。<br />
            • 前端错误与日志尾部会隐藏常见令牌/密码字段；后端日志本身不记录工具输入载荷。<br />
            • 日志目录位于当前数据存储目录的 <code>logs/</code> 下，在应用启动时确定。
          </span>
        </div>
      </div>
    </div>
  </div>
</template>
