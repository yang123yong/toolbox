// 数据库级管理操作：基于库右键菜单触发复制库名、刷新、折叠/展开、新建数据库与删除数据库
import { reactive } from 'vue'

export function createDatabaseManagement({
  silentRun,
  showToast,
  copy,
  dbContextMenu,
  closeDbContextMenu,
  getConnState,
  loadDatabases,
  loadTables,
  refreshDatabaseTables,
  openTabs,
  activeRightTabId,
}) {
  // 新建数据库弹窗状态
  const createDbModal = reactive({
    visible: false,
    conn: null,
    name: '',
    charset: 'utf8mb4',
    collation: 'utf8mb4_general_ci',
    submitting: false,
  })

  // 删除数据库二次确认弹窗
  const dropDbModal = reactive({
    visible: false,
    conn: null,
    database: '',
    inputName: '',
    loading: false,
  })

  // 复制库名
  function copyDatabaseNameFromMenu() {
    const { database } = dbContextMenu
    closeDbContextMenu()
    if (!database) return
    copy(database)
    showToast(`已复制数据库名「${database}」到剪贴板`, 'success')
  }

  // 刷新库
  function refreshDatabaseFromMenu() {
    const { conn, database } = dbContextMenu
    closeDbContextMenu()
    if (!conn || !database) return
    loadTables(conn.id, database)
    showToast(`已刷新数据库「${database}」`, 'info')
  }

  // 折叠 / 展开当前数据库节点
  function toggleDatabaseExpandFromMenu() {
    const { conn, database } = dbContextMenu
    closeDbContextMenu()
    if (!conn || !database || typeof getConnState !== 'function') return
    const connId = typeof conn === 'object' ? conn?.id : conn
    const state = getConnState(connId)
    if (!state) return
    if (!state.expandedDbs) state.expandedDbs = {}
    const next = !state.expandedDbs[database]
    state.expandedDbs[database] = next
    if (next && !state.tablesMap?.[database] && typeof loadTables === 'function') {
      loadTables(connId, database)
    }
  }

  // 收起该连接下全部已展开的数据库节点
  function collapseAllDatabasesFromMenu() {
    const { conn } = dbContextMenu
    closeDbContextMenu()
    if (!conn || typeof getConnState !== 'function') return
    const connId = typeof conn === 'object' ? conn?.id : conn
    const state = getConnState(connId)
    if (!state) return
    state.expandedDbs = {}
  }

  function openCreateDbModal(conn) {
    createDbModal.conn = conn
    createDbModal.name = ''
    createDbModal.charset = 'utf8mb4'
    createDbModal.collation = 'utf8mb4_general_ci'
    createDbModal.submitting = false
    createDbModal.visible = true
  }

  function onCharsetChange() {
    if (createDbModal.charset === 'utf8mb4') {
      createDbModal.collation = 'utf8mb4_general_ci'
    } else if (createDbModal.charset === 'utf8') {
      createDbModal.collation = 'utf8_general_ci'
    } else if (createDbModal.charset === 'gbk') {
      createDbModal.collation = 'gbk_chinese_ci'
    } else if (createDbModal.charset === 'latin1') {
      createDbModal.collation = 'latin1_swedish_ci'
    }
  }

  async function submitCreateDb() {
    const dbName = createDbModal.name.trim()
    if (!dbName) {
      showToast('请输入数据库名称', 'warning')
      return
    }
    createDbModal.submitting = true
    try {
      const res = await silentRun({
        action: 'create-database',
        connId: createDbModal.conn.id,
        database: dbName,
        charset: createDbModal.charset,
        collation: createDbModal.collation,
      })
      const isOk = res && (res.ok === true || !res.error)
      if (isOk) {
        showToast(`数据库「${dbName}」创建成功！`, 'success')
        createDbModal.visible = false
        if (typeof loadDatabases === 'function') {
          await loadDatabases(createDbModal.conn.id)
        }
        const cState = getConnState(createDbModal.conn.id)
        if (!cState.expandedDbs) cState.expandedDbs = {}
        cState.expandedDbs[dbName] = true
        if (typeof loadTables === 'function') {
          await loadTables(createDbModal.conn.id, dbName)
        } else if (typeof refreshDatabaseTables === 'function') {
          await refreshDatabaseTables(createDbModal.conn.id, dbName)
        }
      } else {
        showToast(`创建数据库失败: ${res?.error || res?.message || '未知错误'}`, 'error')
      }
    } catch (err) {
      showToast(`创建数据库异常: ${err?.message || err}`, 'error')
    } finally {
      createDbModal.submitting = false
    }
  }

  function openDropDbModalFromMenu() {
    const { conn, database } = dbContextMenu
    closeDbContextMenu()
    if (!conn || !database) return
    dropDbModal.conn = conn
    dropDbModal.database = database
    dropDbModal.inputName = ''
    dropDbModal.loading = false
    dropDbModal.visible = true
  }

  async function submitDropDatabase() {
    const { conn, database, inputName } = dropDbModal
    if (!conn || !database) return
    if (inputName.trim() !== database) {
      showToast('输入的数据库名称不匹配，请重新输入', 'warning')
      return
    }

    dropDbModal.loading = true
    try {
      const res = await silentRun({
        action: 'drop-database',
        connId: conn.id,
        database,
      })
      const isOk = res && (res.ok === true || !res.error)
      if (isOk) {
        showToast(`数据库「${database}」已彻底删除`, 'success')
        const cState = getConnState(conn.id)
        if (cState?.expandedDbs) {
          delete cState.expandedDbs[database]
        }
        const removedIds = openTabs.value
          .filter(t => t.connId === conn.id && t.database === database)
          .map(t => t.id)
        openTabs.value = openTabs.value.filter(t => !removedIds.includes(t.id))
        if (removedIds.includes(activeRightTabId.value)) {
          activeRightTabId.value = openTabs.value[0]?.id || ''
        }
        if (typeof loadDatabases === 'function') {
          await loadDatabases(conn.id)
        }
        dropDbModal.visible = false
      } else {
        showToast(`删除数据库失败: ${res?.error || res?.message || '未知错误'}`, 'error')
      }
    } catch (err) {
      showToast(`删除数据库异常: ${err?.message || err}`, 'error')
    } finally {
      dropDbModal.loading = false
    }
  }

  return {
    createDbModal,
    dropDbModal,
    onCharsetChange,
    copyDatabaseNameFromMenu,
    refreshDatabaseFromMenu,
    toggleDatabaseExpandFromMenu,
    collapseAllDatabasesFromMenu,
    openCreateDbModal,
    submitCreateDb,
    openDropDbModalFromMenu,
    submitDropDatabase,
  }
}
