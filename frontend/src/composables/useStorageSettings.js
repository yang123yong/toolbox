// useStorageSettings.js: 设置弹窗 - 全局数据存储路径、迁移与 SQLite 配置库整理
import { ref } from 'vue'
import { reloadPreferences } from './usePreferences.js'
import { bootstrapSQLiteStore } from '../utils/sqliteStore.js'

export function useStorageSettings({ showToast }) {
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

  return {
    loading,
    saving,
    compacting,
    info,
    dbStats,
    targetPath,
    migrateData,
    loadStorageInfo,
    handleCompactDB,
    handleBrowse,
    handleApply,
    handleResetDefault,
    handleOpenExplorer,
    handleCopyPath,
  }
}
