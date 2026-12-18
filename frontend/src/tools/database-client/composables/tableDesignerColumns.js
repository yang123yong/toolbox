// 表设计器字段与索引编辑：列增删移动、主键/自增联动、索引列勾选
import { nextDesignColId, nextDesignIdxId } from './tableDesignerIds.js'

export function createDesignerColumns({ showToast }) {
  function onDesignColumnNameChange(tab, col) {
    if (!col || !col.name) return
    const name = col.name.trim().toLowerCase()

    if (name === 'id') {
      col.type = 'BIGINT'
      col.length = '20'
      col.isPrimaryKey = true
      col.isAutoInc = true
      col.isNullable = false
      col.defaultVal = ''
      col.comment = col.comment || '主键ID'
      return
    }
    if (name.endsWith('_id') || name.endsWith('id')) {
      if (!col.type || col.type === 'VARCHAR') {
        col.type = 'BIGINT'
        col.length = '20'
        col.isNullable = false
        col.defaultVal = '0'
      }
      return
    }
    if (/^(status|state|is_|has_|flag|type)/.test(name)) {
      if (!col.type || col.type === 'VARCHAR') {
        col.type = 'TINYINT'
        col.length = '1'
        col.defaultVal = '0'
        col.isNullable = false
      }
      return
    }
    if (/(price|amount|money|cost|balance|fee|total)/.test(name)) {
      if (!col.type || col.type === 'VARCHAR') {
        col.type = 'DECIMAL'
        col.length = '10,2'
        col.defaultVal = '0.00'
        col.isNullable = false
      }
      return
    }
    if (name.endsWith('_at') || name.endsWith('_time') || /(time|date|create_at|update_at|created_at|updated_at)/.test(name)) {
      if (!col.type || col.type === 'VARCHAR') {
        col.type = 'DATETIME'
        col.length = ''
        col.defaultVal = ''
      }
      return
    }
    if (/(content|detail|remark|description|intro|body|notes|html|text)/.test(name)) {
      if (!col.type || col.type === 'VARCHAR') {
        col.type = 'TEXT'
        col.length = ''
        col.defaultVal = ''
      }
      return
    }
    if (name.endsWith('_json') || /(json|config|payload|extra|metadata|settings)/.test(name)) {
      if (!col.type || col.type === 'VARCHAR') {
        col.type = 'JSON'
        col.length = ''
        col.defaultVal = ''
      }
      return
    }
  }

  function onDesignAutoIncChange(col) {
    if (col.isAutoInc) {
      col.isPrimaryKey = true
      col.isNullable = false
      if (!/INT/i.test(col.type)) {
        col.type = 'BIGINT'
        col.length = '20'
      }
    }
  }

  function addDesignColumn(tab, afterIdx = -1) {
    const newCol = {
      _id: nextDesignColId(),
      name: `col_${tab.columns.length + 1}`,
      type: 'VARCHAR',
      length: '255',
      isNullable: true,
      isPrimaryKey: false,
      isAutoInc: false,
      defaultVal: '',
      comment: '',
      _originName: '',
    }
    if (afterIdx >= 0 && afterIdx < tab.columns.length) {
      tab.columns.splice(afterIdx + 1, 0, newCol)
    } else {
      tab.columns.push(newCol)
    }
  }

  function removeDesignColumn(tab, idx) {
    if (tab.columns.length <= 1) {
      showToast('表至少保留一个字段', 'warning')
      return
    }
    const removed = tab.columns[idx]
    tab.columns.splice(idx, 1)
    if (removed.isPrimaryKey) {
      syncPrimaryIndexFromColumns(tab)
    }
  }

  function moveDesignColumnUp(tab, idx) {
    if (idx <= 0) return
    const temp = tab.columns[idx]
    tab.columns.splice(idx, 1)
    tab.columns.splice(idx - 1, 0, temp)
  }

  function moveDesignColumnDown(tab, idx) {
    if (idx >= tab.columns.length - 1) return
    const temp = tab.columns[idx]
    tab.columns.splice(idx, 1)
    tab.columns.splice(idx + 1, 0, temp)
  }

  function handleDesignColPkChange(tab, col) {
    if (col.isPrimaryKey) {
      col.isNullable = false
    }
    syncPrimaryIndexFromColumns(tab)
  }

  function syncPrimaryIndexFromColumns(tab) {
    const pkCols = tab.columns.filter(c => c.isPrimaryKey).map(c => c.name)
    const pkIdx = tab.indexes.find(i => i.type === 'PRIMARY' || i.name === 'PRIMARY')
    if (pkCols.length > 0) {
      if (pkIdx) {
        pkIdx.columns = [...pkCols]
      } else {
        tab.indexes.unshift({
          _id: nextDesignIdxId(),
          name: 'PRIMARY',
          type: 'PRIMARY',
          columns: [...pkCols],
          method: 'BTREE',
          comment: '',
          _originName: '',
        })
      }
    } else {
      if (pkIdx) {
        const idxPos = tab.indexes.indexOf(pkIdx)
        if (idxPos !== -1) tab.indexes.splice(idxPos, 1)
      }
    }
  }

  function addDesignIndex(tab) {
    const defaultCol = tab.columns[0]?.name || ''
    const idxName = `idx_${defaultCol || 'col'}_${tab.indexes.length + 1}`
    tab.indexes.push({
      _id: nextDesignIdxId(),
      name: idxName,
      type: 'INDEX',
      columns: defaultCol ? [defaultCol] : [],
      method: 'BTREE',
      comment: '',
      _originName: '',
    })
  }

  function removeDesignIndex(tab, idx) {
    tab.indexes.splice(idx, 1)
  }

  function toggleIndexColumnSelection(idx, colName) {
    if (!idx.columns) idx.columns = []
    const pos = idx.columns.indexOf(colName)
    if (pos !== -1) {
      idx.columns.splice(pos, 1)
    } else {
      idx.columns.push(colName)
    }
  }

  return {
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
  }
}
