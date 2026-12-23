// 数据库客户端：SQL 执行成功刷新、单元格详情暂存、连接弹窗与保存处理
export function createDatabaseClientHandlers({
  connections,
  saveConnections,
  connModalRef,
  showToast,
  connectConn,
  activeConnId,
  getConnState,
  refreshDatabaseTables,
  getConnectionById,
  cellDetailModalRef,
  closeDbContextMenu,
  execSqlScriptModalRef,
}) {
  function handleExecSqlSuccess(database) {
    if (activeConnId.value && database) {
      const state = getConnState(activeConnId.value)
      if (state.isConnected) {
        refreshDatabaseTables(getConnectionById(activeConnId.value), database)
      }
    }
  }

  function handleSaveCellDetail({ tab, col, rowIdx, val }) {
    if (!tab.dirtyCells) tab.dirtyCells = {}
    if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
    tab.dirtyCells[rowIdx][col] = val
    showToast(`已暂存字段「${col}」的修改`, 'info')
  }

  function openCellDetailModal(tab, rowIdx, col) {
    let val = tab?.rows?.[rowIdx]?.[col]
    if (tab?.dirtyCells?.[rowIdx] && tab.dirtyCells[rowIdx][col] !== undefined) {
      val = tab.dirtyCells[rowIdx][col]
    }
    cellDetailModalRef.value?.open(tab, rowIdx, col, val)
  }

  function openAddConnModal(type = 'mysql') {
    connModalRef.value?.openAdd(type)
  }

  function openEditConnModal(conn) {
    connModalRef.value?.openEdit(conn)
  }

  function openExecSqlScriptModal(conn, database) {
    closeDbContextMenu?.()
    execSqlScriptModalRef.value?.open(conn, database)
  }

  let savingConnection = false
  async function handleSaveConnection({ payload, isEditing }) {
    if (savingConnection) return
    savingConnection = true
    const previous = [...connections.value]
    if (isEditing) {
      const idx = connections.value.findIndex((c) => c.id === payload.id)
      if (idx !== -1) connections.value[idx] = payload
    } else {
      connections.value.push(payload)
    }
    try {
      await saveConnections()
    } catch (err) {
      connections.value = previous
      showToast(`保存连接失败：${err?.message || err}`, 'error')
      return
    } finally {
      savingConnection = false
    }
    connModalRef.value?.close()
    showToast('连接已保存，正在尝试连接...', 'info')
    connectConn(payload)
  }

  return {
    handleExecSqlSuccess,
    handleSaveCellDetail,
    openCellDetailModal,
    openAddConnModal,
    openEditConnModal,
    openExecSqlScriptModal,
    handleSaveConnection,
  }
}
