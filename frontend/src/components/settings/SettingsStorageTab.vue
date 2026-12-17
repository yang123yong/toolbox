<!-- SettingsStorageTab.vue: 设置弹窗 - 全局数据存储路径自定义、数据安全迁移与运行诊断选项卡 -->
<script setup>
import { computed, onMounted, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'
import { reloadPreferences } from '@/composables/usePreferences.js'
import { bootstrapSQLiteStore } from '@/utils/sqliteStore.js'
import { getDiagnostics, clearDiagnostics } from '@/composables/toolFeedback.js'
import { collectDiagnosticsReport, downloadDiagnosticsReport } from '@/utils/diagnostics.js'

const { showToast } = useToast()

const loading = ref(false)
const saving = ref(false)
const compacting = ref(false)
const info = ref({
  currentDir: '',
  defaultDir: '',
  isCustom: false,
  dataSize: '0 B',
  fileCount: 0,
  freeSpace: '未知',
})
const dbStats = ref({
  dbPath: '',
  dbSizeBytes: 0,
  dbSizeText: '0 B',
  kvCount: 0,
  historyCount: 0,
  secureProfileCount: 0,
  journalMode: 'wal',
})

const targetPath = ref('')
const migrateData = ref(true)

// 运行日志与诊断状态
const diagInfo = ref({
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
const diagLoading = ref(false)
const logsLoading = ref(false)
const exportingDiagnostics = ref(false)
const showLogs = ref(false)

const rotatedSummary = computed(() => {
  if (!diagInfo.value.rotatedCount) return '无'
  return `${diagInfo.value.rotatedCount} 份 · ${diagInfo.value.rotatedSize || '0 B'}`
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
  diagLoading.value = true
  try {
    const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
    if (appApi?.GetDiagnosticsInfo) {
      const data = await appApi.GetDiagnosticsInfo()
      if (data) diagInfo.value = { ...diagInfo.value, ...data }
    }
    refreshFrontendErrors()
    if (showLogs.value) await loadRecentLogs()
  } catch (err) {
    showToast(`获取诊断信息失败: ${err?.message || err}`, 'error')
  } finally {
    diagLoading.value = false
  }
}

async function loadRecentLogs() {
  const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
  if (!appApi?.ReadRecentLogs) {
    recentLogs.value = ''
    return
  }
  logsLoading.value = true
  try {
    recentLogs.value = (await appApi.ReadRecentLogs(120)) || ''
  } catch (err) {
    showToast(`读取运行日志失败: ${err?.message || err}`, 'error')
  } finally {
    logsLoading.value = false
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

function handleCopyLogPath() {
  if (!diagInfo.value.logPath) return
  try {
    navigator.clipboard.writeText(diagInfo.value.logPath)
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

async function handleExportDiagnostics() {
  if (exportingDiagnostics.value) return
  exportingDiagnostics.value = true
  try {
    const report = await collectDiagnosticsReport()
    downloadDiagnosticsReport(report)
    showToast('诊断报告已导出', 'success')
  } catch (err) {
    showToast(`导出诊断失败: ${err?.message || err}`, 'error')
  } finally {
    exportingDiagnostics.value = false
  }
}

async function loadStorageInfo() {
  loading.value = true
  try {
    const appApi = window?.go?.main?.App
    if (appApi?.GetStorageInfo) {
      const [data, stats] = await Promise.all([
        appApi.GetStorageInfo(),
        appApi.GetDBStats ? appApi.GetDBStats().catch(() => null) : Promise.resolve(null),
      ])
      if (data) {
        info.value = data
        targetPath.value = data.currentDir || ''
      }
      if (stats) {
        dbStats.value = stats
      }
    }
  } catch (err) {
    showToast(`获取存储信息失败: ${err?.message || err}`, 'error')
  } finally {
    loading.value = false
  }
}

async function handleCompactDB() {
  if (compacting.value) return
  compacting.value = true
  try {
    if (window?.go?.main?.App?.CompactConfigDB) {
      const stats = await window.go.main.App.CompactConfigDB()
      if (stats) dbStats.value = stats
      await loadStorageInfo()
      showToast('配置数据库已完成 WAL 落盘与空间整理', 'success')
    }
  } catch (err) {
    showToast(`整理数据库失败: ${err?.message || err}`, 'error')
  } finally {
    compacting.value = false
  }
}

async function handleBrowse() {
  try {
    if (window?.go?.main?.App?.SelectStorageDir) {
      const selected = await window.go.main.App.SelectStorageDir()
      if (selected) {
        targetPath.value = selected
      }
    } else {
      showToast('当前环境不支持文件夹选择', 'warn')
    }
  } catch (err) {
    showToast(`选择目录失败: ${err?.message || err}`, 'error')
  }
}

async function handleApply() {
  const path = targetPath.value.trim()
  if (!path) {
    showToast('请输入或选择存储路径', 'warn')
    return
  }
  if (path === info.value.currentDir) {
    showToast('选择的路径与当前路径相同，无需更改', 'info')
    return
  }

  saving.value = true
  try {
    if (window?.go?.main?.App?.SetStorageDir) {
      await window.go.main.App.SetStorageDir(path, migrateData.value)
      await bootstrapSQLiteStore({ force: true, clearMissing: !migrateData.value })
      reloadPreferences()
      window.dispatchEvent(new CustomEvent('toolbox:data-restored', { detail: { mode: 'overwrite', modules: [] } }))
      showToast(
        migrateData.value
          ? '数据存储路径已更新，原有数据已完整迁移！'
          : '数据存储路径已更新！',
        'success'
      )
      await loadStorageInfo()
    }
  } catch (err) {
    showToast(`设置存储路径失败: ${err?.message || err}`, 'error')
  } finally {
    saving.value = false
  }
}

async function handleResetDefault() {
  if (!info.value.isCustom) return

  saving.value = true
  try {
    if (window?.go?.main?.App?.ResetStorageDir) {
      await window.go.main.App.ResetStorageDir(migrateData.value)
      await bootstrapSQLiteStore({ force: true, clearMissing: !migrateData.value })
      reloadPreferences()
      window.dispatchEvent(new CustomEvent('toolbox:data-restored', { detail: { mode: 'overwrite', modules: [] } }))
      showToast(
        migrateData.value
          ? '已恢复为默认存储路径，数据已回迁！'
          : '已恢复为默认存储路径！',
        'success'
      )
      await loadStorageInfo()
    }
  } catch (err) {
    showToast(`恢复默认路径失败: ${err?.message || err}`, 'error')
  } finally {
    saving.value = false
  }
}

async function handleOpenExplorer() {
  try {
    if (window?.go?.main?.App?.OpenStorageDir) {
      await window.go.main.App.OpenStorageDir()
    }
  } catch (err) {
    showToast(`打开目录失败: ${err?.message || err}`, 'error')
  }
}

function handleCopyPath() {
  if (!info.value.currentDir) return
  try {
    navigator.clipboard.writeText(info.value.currentDir)
    showToast('存储路径已复制到剪贴板', 'success')
  } catch {
    showToast('复制路径失败，请手动选取', 'warn')
  }
}

onMounted(() => {
  loadStorageInfo()
  loadDiagnosticsInfo()
})
</script>

<template>
  <div class="tab-content-panel custom-scroll">
    <div class="storage-tab-container">
      <!-- 1. 当前存储路径与健康统计 -->
    <div class="storage-section">
      <div class="storage-section-title">
        <IconBase name="folder" :size="15" />
        <span>当前生效的数据存储路径</span>
      </div>
      <p class="storage-section-desc">
        Toolbox 全部内置工具产生的草稿、笔记、数据库凭据与配置均统一存放于该目录中
      </p>

      <div class="storage-current-card">
        <div class="storage-path-header">
          <span
            class="storage-path-pill"
            :class="info.isCustom ? 'pill-custom' : 'pill-default'"
          >
            <IconBase :name="info.isCustom ? 'check' : 'server'" :size="12" />
            <span>{{ info.isCustom ? '自定义路径 (Custom)' : '默认系统路径 (AppData)' }}</span>
          </span>

          <div class="storage-path-actions">
            <button
              class="storage-action-btn"
              type="button"
              title="在系统文件资源管理器中打开该文件夹"
              @click="handleOpenExplorer"
            >
              <IconBase name="external" :size="12" />
              <span>打开文件夹</span>
            </button>
            <button
              class="storage-action-btn"
              type="button"
              title="复制路径到剪贴板"
              @click="handleCopyPath"
            >
              <IconBase name="copy" :size="12" />
              <span>复制路径</span>
            </button>
          </div>
        </div>

        <div class="storage-path-display-box">
          <IconBase name="folder" :size="16" class="storage-path-icon" />
          <span>{{ info.currentDir || '正在读取存储路径...' }}</span>
        </div>

        <!-- 空间统计指标 -->
        <div class="storage-stat-grid">
          <div class="storage-stat-box">
            <span class="storage-stat-label">已存数据大小</span>
            <span class="storage-stat-val">{{ info.dataSize }}</span>
          </div>
          <div class="storage-stat-box">
            <span class="storage-stat-label">数据文件总数</span>
            <span class="storage-stat-val">{{ info.fileCount }} 个</span>
          </div>
          <div class="storage-stat-box">
            <span class="storage-stat-label">所在磁盘可用空间</span>
            <span class="storage-stat-val">{{ info.freeSpace }}</span>
          </div>
        </div>

        <!-- 统一 SQLite 配置库诊断条 -->
        <div v-if="dbStats.dbPath || dbStats.kvCount || dbStats.historyCount || dbStats.secureProfileCount" class="storage-db-strip">
          <div class="storage-db-meta">
            <span class="storage-db-badge">toolbox.db · {{ (dbStats.journalMode || 'wal').toUpperCase() }}</span>
            <span class="storage-db-detail">
              配置项 {{ dbStats.kvCount }} 个 · 历史记录 {{ dbStats.historyCount }} 条 · 加密凭据 {{ dbStats.secureProfileCount || 0 }} 组 · 占用 {{ dbStats.dbSizeText }}
            </span>
          </div>
          <button
            class="storage-action-btn"
            type="button"
            :disabled="compacting || saving"
            title="执行 WAL 落盘检查点并压缩清理碎片"
            @click="handleCompactDB"
          >
            <IconBase name="refresh" :size="12" />
            <span>{{ compacting ? '整理中...' : '整理数据库' }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 2. 自定义修改存储路径 -->
    <div class="storage-section">
      <div class="storage-section-title">
        <IconBase name="edit" :size="15" />
        <span>自定义新存储位置</span>
      </div>
      <p class="storage-section-desc">
        可将数据迁移至非系统盘（如 D 盘、E 盘）或便携移动设备，系统将自动保持后续数据同步写入
      </p>

      <div class="storage-edit-card">
        <div class="storage-input-row">
          <input
            v-model="targetPath"
            type="text"
            class="storage-input-field"
            placeholder="输入或点击右侧按钮选择目标文件夹路径..."
            :disabled="saving"
          />
          <button
            class="storage-browse-btn"
            type="button"
            :disabled="saving"
            @click="handleBrowse"
          >
            <IconBase name="folder-open" :size="13" />
            <span>浏览文件夹...</span>
          </button>
        </div>

        <label class="storage-options-row">
          <input
            v-model="migrateData"
            type="checkbox"
            class="storage-checkbox"
            :disabled="saving"
          />
          <span>将当前目录下的已有数据完整同步迁移到新路径（保留所有随手记与配置）</span>
        </label>

        <div class="storage-btn-group">
          <button
            class="storage-btn-primary"
            type="button"
            :disabled="saving || !targetPath || targetPath === info.currentDir"
            @click="handleApply"
          >
            <IconBase :name="saving ? 'refresh' : 'check'" :size="13" />
            <span>{{ saving ? '正在迁移并保存...' : '应用并保存新路径' }}</span>
          </button>

          <button
            v-if="info.isCustom"
            class="storage-btn-secondary"
            type="button"
            :disabled="saving"
            @click="handleResetDefault"
          >
            <span>恢复默认路径 (AppData)</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 3. 运行日志与诊断 -->
    <div class="storage-section">
      <div class="storage-section-title">
        <IconBase name="activity" :size="15" />
        <span>运行日志与诊断</span>
      </div>
      <p class="storage-section-desc">
        后端日志位于当前数据目录的 logs/ 下（按 2 MiB 轮转、保留 3 份，不记录工具输入载荷），前端在内存中保留最近 100 条工具错误（已脱敏）；两者可统一导出为同一份诊断报告。
      </p>

      <!-- 后端运行日志 -->
      <div class="storage-current-card">
        <div class="storage-path-header">
          <div class="diag-card-heading">
            <IconBase name="terminal" :size="14" />
            <span>后端运行日志</span>
            <span class="storage-path-pill" :class="diagInfo.logPath ? 'pill-custom' : 'pill-default'">
              <IconBase :name="diagInfo.logPath ? 'check' : 'info'" :size="12" />
              <span>{{ diagInfo.logPath ? '日志已启用' : '日志尚未初始化' }}</span>
            </span>
          </div>
          <div class="storage-path-actions">
            <button
              class="storage-action-btn"
              type="button"
              :disabled="!diagInfo.logPath"
              title="在系统文件资源管理器中打开日志目录"
              @click="handleOpenLogDir"
            >
              <IconBase name="folder-open" :size="12" />
              <span>打开日志目录</span>
            </button>
            <button
              class="storage-action-btn"
              type="button"
              :disabled="!diagInfo.logPath"
              title="复制日志文件完整路径"
              @click="handleCopyLogPath"
            >
              <IconBase name="copy" :size="12" />
              <span>复制路径</span>
            </button>
            <button
              class="storage-action-btn"
              type="button"
              :disabled="diagLoading"
              @click="loadDiagnosticsInfo"
            >
              <IconBase name="refresh" :size="12" />
              <span>{{ diagLoading ? '刷新中...' : '刷新' }}</span>
            </button>
          </div>
        </div>

        <div class="storage-path-display-box">
          <IconBase name="file" :size="16" class="storage-path-icon" />
          <span>{{ diagInfo.logPath || '日志文件将在桌面应用启动后创建' }}</span>
        </div>

        <div class="storage-stat-grid">
          <div class="storage-stat-box">
            <span class="storage-stat-label">当前日志大小</span>
            <span class="storage-stat-val">{{ diagInfo.logSizeText || '—' }}</span>
          </div>
          <div class="storage-stat-box">
            <span class="storage-stat-label">最近写入时间</span>
            <span class="storage-stat-val diag-stat-small">{{ diagInfo.logUpdatedAt || '—' }}</span>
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
            :disabled="!diagInfo.logPath || logsLoading"
            @click="toggleLogs"
          >
            <IconBase name="terminal" :size="12" />
            <span>{{ showLogs ? '收起最近日志' : '查看最近日志' }}</span>
          </button>
          <button
            v-if="showLogs"
            class="storage-action-btn"
            type="button"
            :disabled="logsLoading"
            @click="loadRecentLogs"
          >
            <IconBase name="refresh" :size="12" />
            <span>{{ logsLoading ? '读取中...' : '刷新日志' }}</span>
          </button>
          <span v-if="showLogs" class="diag-log-hint">显示末尾 120 行（最多读取 128 KiB）</span>
        </div>

        <pre v-if="showLogs" class="diag-log-viewer">{{ logsLoading ? '正在读取运行日志...' : (recentLogs || '暂无日志内容') }}</pre>
      </div>

      <!-- 前端错误记录 -->
      <div class="storage-current-card">
        <div class="storage-path-header">
          <div class="diag-card-heading">
            <IconBase name="alert" :size="14" />
            <span>前端错误记录</span>
            <span class="storage-path-pill" :class="frontendErrors.length ? 'pill-warn' : 'pill-default'">
              <IconBase name="activity" :size="12" />
              <span>最近 {{ frontendErrors.length }} 条错误</span>
            </span>
          </div>
          <div class="storage-path-actions">
            <button
              class="storage-action-btn"
              type="button"
              :disabled="exportingDiagnostics"
              title="导出包含前端错误与后端日志尾部的诊断报告"
              @click="handleExportDiagnostics"
            >
              <IconBase name="download" :size="12" />
              <span>{{ exportingDiagnostics ? '导出中...' : '导出诊断报告' }}</span>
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

    <!-- 4. 安全提示说明 -->
    <div class="storage-tips-card">
      <IconBase name="info" :size="16" class="storage-tips-icon" />
      <div class="storage-tips-content">
        <span class="storage-tips-title">数据安全性与跨盘保护说明</span>
        <span>
          • 全局偏好、工具状态与 SQL/HTTP 历史统一持久于 <code>toolbox.db</code>（SQLite WAL 模式，跨窗口并发安全且支持自定义路径迁移）。<br />
          • SSH 远程主机、数据库连接凭据等使用系统级加密保护（Windows DPAPI / Linux AES-256-GCM），跨设备迁移请使用「数据备份」导出。<br />
          • 禁止选择磁盘根目录（如 C:\ 或 /）或系统敏感目录，以保护系统稳定性。<br />
          • 「运行日志与诊断」导出的 <code>toolbox-diagnostics.json</code> 同时包含后端日志路径、日志尾部与前端错误记录，并会隐藏常见令牌/密码字段。
        </span>
      </div>
    </div>
    </div>
  </div>
</template>

