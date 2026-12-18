// 表级管理操作：基于表右键菜单触发重命名、复制、清空、删除、打开表设计及刷新/折叠所属数据库
import { reactive } from 'vue'

export function createTableManagement({
  silentRun,
  showToast,
  copy,
  contextMenu,
  closeContextMenu,
  getConnState,
  openTabs,
  activeRightTabId,
  openTableDesignTab,
  refreshDatabaseTables,
  loadTables,
  fetchTableData,
}) {
  const renameModal = reactive({
    visible: false,
    conn: null,
    database: '',
    oldTable: '',
    newTable: '',
    loading: false,
  })

  const copyModal = reactive({
    visible: false,
    conn: null,
    database: '',
    sourceTable: '',
    targetTable: '',
    withData: true,
    loading: false,
  })

  const truncateModal = reactive({
    visible: false,
    conn: null,
    database: '',
    table: '',
    loading: false,
  })

  const dropModal = reactive({
    visible: false,
    conn: null,
    database: '',
    table: '',
    loading: false,
  })

  // 复制表名
  function copyTableNameFromMenu() {
    const { table } = contextMenu
    closeContextMenu()
    if (!table) return
    copy(table)
    showToast(`已复制表名「${table}」到剪贴板`, 'success')
  }

  // 刷新当前表所在的数据库
  function refreshDatabaseFromTableMenu() {
    const { conn, database } = contextMenu
    closeContextMenu()
    if (!conn || !database) return
    const connId = typeof conn === 'object' ? conn?.id : conn
    if (typeof loadTables === 'function') {
      loadTables(connId, database)
    } else if (typeof refreshDatabaseTables === 'function') {
      refreshDatabaseTables(connId, database)
    }
    showToast(`已刷新数据库「${database}」`, 'info')
  }

  // 折叠当前表所属的数据库节点
  function collapseDatabaseFromTableMenu() {
    const { conn, database } = contextMenu
    closeContextMenu()
    if (!conn || !database || typeof getConnState !== 'function') return
    const connId = typeof conn === 'object' ? conn?.id : conn
    const state = getConnState(connId)
    if (!state) return
    if (!state.expandedDbs) state.expandedDbs = {}
    state.expandedDbs[database] = false
  }

  // 打开设计表结构 Tab
  function openDesignTabFromMenu() {
    const { conn, database, table } = contextMenu
    closeContextMenu()
    if (!conn || !database || !table) return
    openTableDesignTab(conn, database, table)
  }

  // 打开重命名弹窗
  function openRenameModalFromMenu() {
    const { conn, database, table } = contextMenu
    closeContextMenu()
    if (!conn || !database || !table) return
    renameModal.conn = conn
    renameModal.database = database
    renameModal.oldTable = table
    renameModal.newTable = table
    renameModal.loading = false
    renameModal.visible = true
  }

  // 提交重命名
  async function submitRenameTable() {
    const newName = renameModal.newTable.trim()
    if (!newName) {
      showToast('请输入新表名', 'warning')
      return
    }
    if (newName === renameModal.oldTable) {
      showToast('新表名不能与原表名相同', 'warning')
      return
    }

    renameModal.loading = true
    try {
      const res = await silentRun({
        action: 'rename-table',
        connId: renameModal.conn.id,
        database: renameModal.database,
        table: renameModal.oldTable,
        newTable: newName,
      })
      const isOk = res && (res.ok === true || !res.error)
      if (isOk) {
        showToast(`表「${renameModal.oldTable}」已成功重命名为「${newName}」`, 'success')
        // 同步更新打开中的 Tab
        openTabs.value.forEach(tab => {
          if (tab.connId === renameModal.conn.id && tab.database === renameModal.database && tab.table === renameModal.oldTable) {
            tab.table = newName
            if (tab.type === 'table-data') tab.title = newName
            if (tab.type === 'table-schema') tab.title = `结构: ${newName}`
          }
        })
        // 重新加载表列表
        await loadTables(renameModal.conn.id, renameModal.database)
        renameModal.visible = false
      } else {
        showToast(`重命名失败: ${res?.error || res?.message || '未知错误'}`, 'error')
      }
    } catch (err) {
      showToast(`重命名异常: ${err?.message || err}`, 'error')
    } finally {
      renameModal.loading = false
    }
  }

  // 打开复制表弹窗
  function openCopyModalFromMenu() {
    const { conn, database, table } = contextMenu
    closeContextMenu()
    if (!conn || !database || !table) return
    copyModal.conn = conn
    copyModal.database = database
    copyModal.sourceTable = table
    copyModal.targetTable = `${table}_copy`
    copyModal.withData = true
    copyModal.loading = false
    copyModal.visible = true
  }

  // 提交复制表
  async function submitCopyTable() {
    const targetName = copyModal.targetTable.trim()
    if (!targetName) {
      showToast('请输入目标表名', 'warning')
      return
    }
    if (targetName === copyModal.sourceTable) {
      showToast('目标表名不能与原表名相同', 'warning')
      return
    }

    copyModal.loading = true
    try {
      const res = await silentRun({
        action: 'copy-table',
        connId: copyModal.conn.id,
        database: copyModal.database,
        table: copyModal.sourceTable,
        targetTable: targetName,
        withData: copyModal.withData,
      })
      const isOk = res && (res.ok === true || !res.error)
      if (isOk) {
        showToast(`表「${copyModal.sourceTable}」已成功复制为「${targetName}」`, 'success')
        await loadTables(copyModal.conn.id, copyModal.database)
        copyModal.visible = false
      } else {
        showToast(`复制表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
      }
    } catch (err) {
      showToast(`复制表异常: ${err?.message || err}`, 'error')
    } finally {
      copyModal.loading = false
    }
  }

  // 打开清空表二次确认弹窗
  function openTruncateModalFromMenu() {
    const { conn, database, table } = contextMenu
    closeContextMenu()
    if (!conn || !database || !table) return
    truncateModal.conn = conn
    truncateModal.database = database
    truncateModal.table = table
    truncateModal.loading = false
    truncateModal.visible = true
  }

  // 提交清空表数据
  async function submitTruncateTable() {
    const { conn, database, table } = truncateModal
    if (!conn || !database || !table) return

    truncateModal.loading = true
    try {
      const res = await silentRun({
        action: 'truncate-table',
        connId: conn.id,
        database,
        table,
      })
      const isOk = res && (res.ok === true || !res.error)
      if (isOk) {
        showToast(`表「${table}」数据已成功清空`, 'success')
        // 刷新列表和可能打开的表 Tab
        await loadTables(conn.id, database)
        openTabs.value.forEach(tab => {
          if (tab.connId === conn.id && tab.database === database && tab.table === table && tab.type === 'table-data') {
            fetchTableData(tab)
          }
        })
        truncateModal.visible = false
      } else {
        showToast(`清空表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
      }
    } catch (err) {
      showToast(`清空表异常: ${err?.message || err}`, 'error')
    } finally {
      truncateModal.loading = false
    }
  }

  // 打开删除表二次确认弹窗
  function openDropModalFromMenu() {
    const { conn, database, table } = contextMenu
    closeContextMenu()
    if (!conn || !database || !table) return
    dropModal.conn = conn
    dropModal.database = database
    dropModal.table = table
    dropModal.loading = false
    dropModal.visible = true
  }

  // 提交彻底删除表
  async function submitDropTable() {
    const { conn, database, table } = dropModal
    if (!conn || !database || !table) return

    dropModal.loading = true
    try {
      const res = await silentRun({
        action: 'drop-table',
        connId: conn.id,
        database,
        table,
      })
      const isOk = res && (res.ok === true || !res.error)
      if (isOk) {
        showToast(`表「${table}」已彻底删除`, 'success')
        // 移除关联的 Tabs
        const removedIds = openTabs.value
          .filter(t => t.connId === conn.id && t.database === database && t.table === table)
          .map(t => t.id)
        openTabs.value = openTabs.value.filter(t => !removedIds.includes(t.id))
        if (removedIds.includes(activeRightTabId.value)) {
          activeRightTabId.value = openTabs.value[0]?.id || ''
        }
        // 刷新表列表
        await loadTables(conn.id, database)
        dropModal.visible = false
      } else {
        showToast(`删除表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
      }
    } catch (err) {
      showToast(`删除表异常: ${err?.message || err}`, 'error')
    } finally {
      dropModal.loading = false
    }
  }

  return {
    renameModal,
    copyModal,
    truncateModal,
    dropModal,
    copyTableNameFromMenu,
    refreshDatabaseFromTableMenu,
    collapseDatabaseFromTableMenu,
    openDesignTabFromMenu,
    openRenameModalFromMenu,
    submitRenameTable,
    openCopyModalFromMenu,
    submitCopyTable,
    openTruncateModalFromMenu,
    submitTruncateTable,
    openDropModalFromMenu,
    submitDropTable,
  }
}
