// tableRowActions.js: 选中行批量删除与 CSV / JSON / SQL INSERT 数据导出
import { reactive } from 'vue'
import { formatSqlDateTimeString, escapeSqlIdent } from './tableFilter.js'

export function createTableRowActions({ runAction, showToast, fetchTableData, copy }) {
  // 行批量删除状态
  const deleteRowModal = reactive({
    visible: false,
    tab: null,
    count: 0,
    loading: false,
  })

  function openDeleteRowsModal(tab) {
    if (!tab || !tab.selectedRows || !tab.selectedRows.length) return
    const rowCount = tab.rows ? tab.rows.length : 0
    const draftIndices = tab.selectedRows.filter(idx => idx >= rowCount)
    const persistedIndices = tab.selectedRows.filter(idx => idx < rowCount)

    // 如果选中的全部是新增未保存的草稿行，直接移除草稿，无需后端 DELETE 请求
    if (persistedIndices.length === 0 && draftIndices.length > 0) {
      const sortedDraftIdxs = draftIndices.map(idx => idx - rowCount).sort((a, b) => b - a)
      sortedDraftIdxs.forEach(dIdx => {
        if (tab.newDraftRows) tab.newDraftRows.splice(dIdx, 1)
      })
      tab.selectedRows = []
      tab.lastSelectedRowIdx = null
      showToast(`已移除 ${draftIndices.length} 个新增草稿行`, 'info')
      return
    }

    if (!tab.primaryKeys || !tab.primaryKeys.length) {
      showToast('该表未定义主键，不支持精准安全删除', 'warning')
      return
    }
    deleteRowModal.tab = tab
    deleteRowModal.count = persistedIndices.length
    deleteRowModal.loading = false
    deleteRowModal.visible = true
  }

  async function confirmDeleteRows() {
    const tab = deleteRowModal.tab
    if (!tab || !tab.selectedRows || !tab.selectedRows.length) {
      deleteRowModal.visible = false
      return
    }

    deleteRowModal.loading = true
    const rowCount = tab.rows ? tab.rows.length : 0
    const pkList = []
    const draftIndices = []

    tab.selectedRows.forEach(idx => {
      if (idx < rowCount) {
        const row = tab.rows[idx]
        const pks = {}
        tab.primaryKeys.forEach(pk => {
          pks[pk] = row[pk]
        })
        pkList.push(pks)
      } else {
        draftIndices.push(idx - rowCount)
      }
    })

    try {
      let ok = true
      let deletedCount = 0
      if (pkList.length > 0) {
        const res = await runAction({
          action: 'delete-rows',
          connId: tab.connId,
          database: tab.database,
          table: tab.table,
          pkList,
        })
        deletedCount = res?.deletedCount ?? res?.affectedRows ?? (res?.ok ? pkList.length : 0)
        ok = Boolean(res && (res.ok || deletedCount >= 0))
        if (!ok) {
          showToast(`删除失败: ${res?.error || '未影响任何行'}`, 'error')
        }
      }

      if (ok) {
        if (draftIndices.length > 0 && tab.newDraftRows) {
          const sorted = draftIndices.sort((a, b) => b - a)
          sorted.forEach(dIdx => tab.newDraftRows.splice(dIdx, 1))
        }
        const totalRemoved = deletedCount + draftIndices.length
        showToast(`已成功删除 ${totalRemoved || tab.selectedRows.length} 条记录`, 'success')
        deleteRowModal.visible = false
        tab.selectedRows = []
        tab.lastSelectedRowIdx = null
        await fetchTableData(tab)
      }
    } catch (e) {
      showToast(`删除异常: ${e?.message || e}`, 'error')
    } finally {
      deleteRowModal.loading = false
    }
  }

  // 数据导出 (CSV / SQL INSERT / JSON)
  function exportDataAs(tab, format, includePk = true) {
    if (!tab.rows || !tab.rows.length) {
      showToast('暂无数据可导出', 'warning')
      return
    }

    // 优先导出选中的行，若没有选中则导出当前页全部行
    const hasSelected = tab.selectedRows && tab.selectedRows.length > 0
    const targetIndices = hasSelected
      ? [...tab.selectedRows].sort((a, b) => a - b)
      : tab.rows.map((_, i) => i)

    const targetRows = targetIndices.map(i => tab.rows[i]).filter(Boolean)
    if (!targetRows.length) {
      showToast('未找到有效数据行', 'warning')
      return
    }

    if (format === 'csv') {
      const headers = tab.columns.join(',')
      const lines = targetRows.map(r => {
        return tab.columns.map(c => {
          let val = r[c]
          if (val === null || val === undefined) return ''
          val = formatSqlDateTimeString(val)
          val = String(val).replace(/"/g, '""')
          return `"${val}"`
        }).join(',')
      })
      const csvContent = '\uFEFF' + [headers, ...lines].join('\r\n')
      const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${tab.table}_${hasSelected ? `selected_${targetRows.length}` : 'all'}_${Date.now()}.csv`
      a.click()
      URL.revokeObjectURL(url)
      showToast(`已成功导出 ${targetRows.length} 条数据${hasSelected ? ' (选中的行)' : ''} 为 CSV 文件`, 'success')
    } else if (format === 'json') {
      const jsonStr = JSON.stringify(targetRows, null, 2)
      const blob = new Blob([jsonStr], { type: 'application/json;charset=utf-8;' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${tab.table}_${hasSelected ? `selected_${targetRows.length}` : 'all'}_${Date.now()}.json`
      a.click()
      URL.revokeObjectURL(url)
      showToast(`已成功导出 ${targetRows.length} 条数据${hasSelected ? ' (选中的行)' : ''} 为 JSON 文件`, 'success')
    } else if (format === 'sql') {
      // 处理主键包含与排除
      let pks = tab.primaryKeys || []
      if (!pks.length && !includePk) {
        // 容错：若未设置显式主键但包含名为 id 的字段，视为默认候选主键
        const idCol = tab.columns.find(c => c.toLowerCase() === 'id')
        if (idCol) pks = [idCol]
      }

      const cols = includePk ? tab.columns : tab.columns.filter(c => !pks.includes(c))
      if (!cols.length) {
        showToast('排除主键后该表无剩余可用字段', 'warning')
        return
      }

      const lines = targetRows.map((r, rowIdxInTarget) => {
        const origRowIdx = targetIndices[rowIdxInTarget]
        const vals = cols.map(c => {
          let val = (tab.dirtyCells?.[origRowIdx] && c in tab.dirtyCells[origRowIdx])
            ? tab.dirtyCells[origRowIdx][c]
            : r[c]
          if (val === null || val === undefined) return 'NULL'
          if (typeof val === 'number') return val
          val = formatSqlDateTimeString(val)
          return `'${String(val).replace(/'/g, "''")}'`
        })
        return `INSERT INTO ${escapeSqlIdent(tab.table)} (${cols.map(c => escapeSqlIdent(c)).join(', ')}) VALUES (${vals.join(', ')});`
      })
      const sqlContent = lines.join('\n')
      copy(sqlContent)

      const pkTag = includePk ? ' (含主键)' : (pks.length ? ` (不含主键: ${pks.join(', ')})` : ' (不含主键)')
      showToast(
        hasSelected
          ? `已复制选中的 ${targetRows.length} 条记录 INSERT 语句${pkTag}到剪贴板！`
          : `已复制全部 ${targetRows.length} 条记录 INSERT 语句${pkTag}到剪贴板！`,
        'success'
      )
    }
  }

  return {
    deleteRowModal,
    openDeleteRowsModal,
    confirmDeleteRows,
    exportDataAs,
  }
}
