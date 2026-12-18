// 业务逻辑组合式函数：负责可视化表设计器的列类型推导、默认长度映射、索引联动与 ALTER TABLE 变更差量 DDL 生成算法
import {
  MYSQL_DEFAULT_LENGTH_MAP,
  MYSQL_NO_LENGTH_TYPES,
  MYSQL_TYPE_GROUPS,
  MYSQL_INDEX_TYPES,
  MYSQL_ENGINES,
  MYSQL_CHARSETS,
  ALL_KNOWN_MYSQL_TYPES,
  onDesignColTypeChange,
} from './tableDesignerTypes.js'
import { generateDesignSql } from './tableDesignerSql.js'
import { createDesignerTabs } from './tableDesignerTabs.js'
import { createDesignerColumns } from './tableDesignerColumns.js'

export {
  MYSQL_DEFAULT_LENGTH_MAP,
  MYSQL_NO_LENGTH_TYPES,
  MYSQL_TYPE_GROUPS,
  ALL_KNOWN_MYSQL_TYPES,
  MYSQL_INDEX_TYPES,
  MYSQL_ENGINES,
  MYSQL_CHARSETS,
}

export function useTableDesigner({
  openTabs,
  activeRightTabId,
  silentRun,
  executeToolAction,
  loadTables,
  selectedTreeKey,
  showToast,
  getConnState,
}) {
  const runAction = executeToolAction || silentRun

  const {
    openNewTableDesignTab,
    openTableDesignTab,
    loadTableDesignData,
  } = createDesignerTabs({
    openTabs,
    activeRightTabId,
    runAction,
    showToast,
    selectedTreeKey,
  })

  const {
    onDesignColumnNameChange,
    onDesignAutoIncChange,
    addDesignColumn,
    removeDesignColumn,
    moveDesignColumnUp,
    moveDesignColumnDown,
    handleDesignColPkChange,
    addDesignIndex,
    removeDesignIndex,
    toggleIndexColumnSelection,
  } = createDesignerColumns({ showToast })

  function onDesignCharsetChange(tab) {
    if (tab.options.charset === 'utf8') {
      tab.options.collation = 'utf8_general_ci'
    } else if (tab.options.charset === 'utf8mb4') {
      tab.options.collation = 'utf8mb4_general_ci'
    } else if (tab.options.charset === 'latin1') {
      tab.options.collation = 'latin1_swedish_ci'
    } else if (tab.options.charset === 'gbk') {
      tab.options.collation = 'gbk_chinese_ci'
    }
    refreshDesignModalSql(tab)
  }

  function refreshDesignModalSql(tab) {
    const tblName = (tab.table || '').trim()
    if (!tblName) {
      tab.previewModal.sqlList = []
      tab.previewModal.sqlText = '-- 提示: 请先在上方填写数据表名称以生成 DDL 语句'
      return
    }
    try {
      const sqlList = generateDesignSql(tab)
      tab.previewModal.sqlList = sqlList
      tab.previewModal.sqlText = sqlList.length > 0 ? sqlList.join('\n\n') : '-- 提示: 未检测到任何结构或属性变动'
    } catch (err) {
      tab.previewModal.sqlList = []
      tab.previewModal.sqlText = `-- 错误: 无法生成 DDL: ${err.message}`
    }
  }

  function handleSaveDesignTab(tab) {
    if (!tab.columns || !tab.columns.length) {
      showToast('数据表至少需包含一个字段', 'warning')
      return
    }
    for (let i = 0; i < tab.columns.length; i++) {
      const col = tab.columns[i]
      if (!col.name || !col.name.trim()) {
        showToast(`第 ${i + 1} 行字段名不能为空`, 'warning')
        return
      }
      if (!col.type || !col.type.trim()) {
        showToast(`字段「${col.name}」的数据类型不能为空`, 'warning')
        return
      }
    }

    refreshDesignModalSql(tab)
    tab.previewModal.visible = true
  }

  async function confirmExecuteDesignSql(tab) {
    const tblName = (tab.table || '').trim()
    if (!tblName) {
      showToast('请先输入数据表名称', 'warning')
      return
    }

    let sqlList = []
    try {
      sqlList = generateDesignSql(tab)
    } catch (err) {
      showToast(err.message, 'warning')
      return
    }

    if (!sqlList.length) {
      showToast('未检测到任何结构变动，无需保存', 'info')
      return
    }

    tab.saving = true
    try {
      for (const sql of sqlList) {
        await runAction({
          action: 'exec-sql',
          connId: tab.connId,
          database: tab.database,
          sql: sql,
        })
      }

      showToast(tab.isNew ? '数据表创建成功！' : '表结构与索引保存成功！', 'success')
      tab.previewModal.visible = false

      // 刷新左侧库的表清单
      if (typeof loadTables === 'function') {
        loadTables(tab.connId, tab.database)
      }

      if (tab.isNew) {
        tab.isNew = false
        tab.originalTableName = tab.table
        tab.title = `设计: ${tab.table}`
      } else if (tab.originalTableName !== tab.table) {
        tab.originalTableName = tab.table
        tab.title = `设计: ${tab.table}`
      }
      await loadTableDesignData(tab)
    } catch (err) {
      console.error('执行 DDL 失败:', err)
      showToast(`执行 DDL 失败: ${err.message || err}`, 'error')
    } finally {
      tab.saving = false
    }
  }

  function moveDesignColumn(tab, idx, direction) {
    if (direction === 'up' || direction === -1) {
      moveDesignColumnUp(tab, idx)
    } else {
      moveDesignColumnDown(tab, idx)
    }
  }

  function toggleIndexColumn(idx, colName) {
    toggleIndexColumnSelection(idx, colName)
  }

  function generateTableDDL(tab) {
    return generateDesignSql(tab)
  }

  function generateAlterTableDDL(tab) {
    return generateDesignSql(tab)
  }

  function applyDesignChanges(tab) {
    return handleSaveDesignTab(tab)
  }

  return {
    MYSQL_DEFAULT_LENGTH_MAP,
    MYSQL_NO_LENGTH_TYPES,
    MYSQL_TYPE_GROUPS,
    MYSQL_ENGINES,
    MYSQL_INDEX_TYPES,
    MYSQL_CHARSETS,
    openNewTableDesignTab,
    openTableDesignTab,
    addDesignColumn,
    removeDesignColumn,
    moveDesignColumn,
    moveDesignColumnUp,
    moveDesignColumnDown,
    addDesignIndex,
    removeDesignIndex,
    toggleIndexColumn,
    toggleIndexColumnSelection,
    generateTableDDL,
    generateAlterTableDDL,
    applyDesignChanges,
    handleSaveDesignTab,
    onDesignColumnNameChange,
    onDesignColTypeChange,
    handleDesignColPkChange,
    onDesignAutoIncChange,
    onDesignCharsetChange,
    refreshDesignModalSql,
    confirmExecuteDesignSql,
  }
}
