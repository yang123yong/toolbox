import { ref, computed } from 'vue'
import { writeStorage } from '../../../utils/storage.js'
import { buildHistoryRows, parseHistoryPage } from '../../../utils/sqliteStore.js'

// SQL 执行历史记录持久化与抽屉控制：优先 SQLite 工具历史，回退本地缓存
export function useSqlConsoleHistory({ showToast, currentTab, updateSelectedSql }) {
  const STORAGE_KEY_SQL_HISTORY = 'toolbox_db_sql_history'
  const SQL_HISTORY_MODULE = 'sql_history'
  const SQL_HISTORY_LIMIT = 500
  const globalSqlHistory = ref([])
  const showSqlHistoryDrawer = ref(false)
  const sqlHistoryKeyword = ref('')

  function appHistoryApi() {
    return globalThis.window?.go?.main?.App || null
  }

  function loadSqlHistoryFromLocal() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY_SQL_HISTORY)
      if (raw) return JSON.parse(raw)
    } catch (e) {}
    return []
  }

  async function loadSqlHistory() {
    const api = appHistoryApi()
    if (api?.GetToolHistory) {
      try {
        const page = await api.GetToolHistory(SQL_HISTORY_MODULE, '', SQL_HISTORY_LIMIT, 0)
        globalSqlHistory.value = parseHistoryPage(page, { attachDbId: true })
        return
      } catch (e) {
        console.warn('读取 SQLite SQL 历史失败，使用本地缓存:', e)
      }
    }
    const localList = loadSqlHistoryFromLocal()
    globalSqlHistory.value = Array.isArray(localList) ? localList : []
  }

  function saveSqlHistoryLocalCache() {
    try {
      writeStorage('database-client', STORAGE_KEY_SQL_HISTORY, JSON.stringify(globalSqlHistory.value.slice(0, 100)))
    } catch (e) {}
  }

  function saveSqlHistory() {
    saveSqlHistoryLocalCache()
    const api = appHistoryApi()
    if (api?.ReplaceToolHistory) {
      const rows = buildHistoryRows(SQL_HISTORY_MODULE, globalSqlHistory.value, {
        limit: SQL_HISTORY_LIMIT,
        timestampField: 'timestamp',
        stripDbId: true,
      })
      Promise.resolve(api.ReplaceToolHistory(SQL_HISTORY_MODULE, rows)).catch((e) =>
        console.warn('同步 SQL 历史到 SQLite 失败:', e),
      )
    }
  }

  function clearSqlHistory() {
    globalSqlHistory.value = []
    saveSqlHistoryLocalCache()
    const api = appHistoryApi()
    if (api?.ClearToolHistory) {
      Promise.resolve(api.ClearToolHistory(SQL_HISTORY_MODULE)).catch(() => {})
    }
    showToast('已清空所有 SQL 执行历史', 'info')
  }

  function removeSqlHistoryItem(idx) {
    const [removed] = globalSqlHistory.value.splice(idx, 1)
    saveSqlHistoryLocalCache()
    const api = appHistoryApi()
    if (removed?._dbId && api?.DeleteToolHistoryItem) {
      Promise.resolve(api.DeleteToolHistoryItem(SQL_HISTORY_MODULE, removed._dbId)).catch(() => {})
    } else {
      saveSqlHistory()
    }
  }

  function applySqlHistory(sql, mode = 'replace') {
    if (!currentTab.value || currentTab.value.type !== 'sql-console') return
    if (mode === 'append' && currentTab.value.sqlText.trim()) {
      currentTab.value.sqlText = currentTab.value.sqlText.trim() + '\n\n' + sql
      showToast('已将历史 SQL 追加到编辑器末尾', 'success')
    } else {
      currentTab.value.sqlText = sql
      showToast('已将历史 SQL 填入编辑器', 'success')
    }
    updateSelectedSql(currentTab.value)
  }

  // 追加一条新的 SQL 执行历史：写入内存列表、本地缓存并异步追加到 SQLite
  function appendSqlHistoryItem(historyItem) {
    globalSqlHistory.value.unshift(historyItem)
    if (globalSqlHistory.value.length > SQL_HISTORY_LIMIT) {
      globalSqlHistory.value.length = SQL_HISTORY_LIMIT
    }
    saveSqlHistoryLocalCache()
    const api = appHistoryApi()
    if (api?.AppendToolHistory) {
      Promise.resolve(
        api.AppendToolHistory(SQL_HISTORY_MODULE, historyItem.id, JSON.stringify(historyItem), SQL_HISTORY_LIMIT),
      )
        .then((dbId) => {
          if (dbId) historyItem._dbId = dbId
        })
        .catch(() => {})
    }
  }

  const filteredSqlHistory = computed(() => {
    const kw = sqlHistoryKeyword.value.trim().toLowerCase()
    if (!kw) return globalSqlHistory.value
    return globalSqlHistory.value.filter(item => {
      return (item.sql && item.sql.toLowerCase().includes(kw)) ||
        (item.connName && item.connName.toLowerCase().includes(kw)) ||
        (item.database && item.database.toLowerCase().includes(kw))
    })
  })

  return {
    globalSqlHistory,
    showSqlHistoryDrawer,
    sqlHistoryKeyword,
    filteredSqlHistory,
    loadSqlHistory,
    saveSqlHistory,
    clearSqlHistory,
    removeSqlHistoryItem,
    applySqlHistory,
    appendSqlHistoryItem,
  }
}
