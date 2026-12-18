// 表设计器标签页：新建/打开设计标签页与从后端加载表结构快照
import { reactive, nextTick } from 'vue'
import { nextDesignColId, nextDesignIdxId } from './tableDesignerIds.js'

export function createDesignerTabs({
  openTabs,
  activeRightTabId,
  runAction,
  showToast,
  selectedTreeKey,
}) {
  function openNewTableDesignTab(conn, dbName) {
    const tabId = `design_${conn.id}_${dbName}_new_${Date.now()}`
    const newTab = reactive({
      id: tabId,
      connId: conn.id,
      connName: conn.name,
      type: 'table-design',
      title: '新建表: (未命名)',
      database: dbName,
      table: '',
      originalTableName: '',
      isNew: true,
      loading: false,
      saving: false,
      activeSubTab: 'columns', // 'columns' | 'indexes' | 'options'
      columns: [
        {
          _id: nextDesignColId(),
          name: 'id',
          type: 'BIGINT',
          length: '20',
          isNullable: false,
          isPrimaryKey: true,
          isAutoInc: true,
          defaultVal: '',
          comment: '主键ID',
          _originName: '',
        },
        {
          _id: nextDesignColId(),
          name: 'created_at',
          type: 'DATETIME',
          length: '',
          isNullable: true,
          isPrimaryKey: false,
          isAutoInc: false,
          defaultVal: 'CURRENT_TIMESTAMP',
          comment: '创建时间',
          _originName: '',
        }
      ],
      indexes: [
        {
          _id: nextDesignIdxId(),
          name: 'PRIMARY',
          type: 'PRIMARY',
          columns: ['id'],
          method: 'BTREE',
          comment: '',
          _originName: '',
        }
      ],
      options: {
        engine: 'InnoDB',
        charset: 'utf8mb4',
        collation: 'utf8mb4_general_ci',
        comment: '',
      },
      _originSnapshot: null,
      previewModal: {
        visible: false,
        sqlList: [],
        sqlText: '',
      }
    })
    openTabs.value.push(newTab)
    activeRightTabId.value = tabId
  }

  function openTableDesignTab(conn, dbName, tableName) {
    if (selectedTreeKey) {
      selectedTreeKey.value = `${conn.id}:${dbName}:${tableName}`
    }
    const tabId = `design_${conn.id}_${dbName}_${tableName}`
    const existing = openTabs.value.find(t => t.id === tabId)
    if (existing) {
      activeRightTabId.value = tabId
      return
    }
    const newTab = reactive({
      id: tabId,
      connId: conn.id,
      connName: conn.name,
      type: 'table-design',
      title: `设计: ${tableName}`,
      database: dbName,
      table: tableName,
      originalTableName: tableName,
      isNew: false,
      loading: true,
      saving: false,
      activeSubTab: 'columns',
      columns: [],
      indexes: [],
      options: {
        engine: 'InnoDB',
        charset: 'utf8mb4',
        collation: 'utf8mb4_general_ci',
        comment: '',
      },
      _originSnapshot: null,
      previewModal: {
        visible: false,
        sqlList: [],
        sqlText: '',
      }
    })
    openTabs.value.push(newTab)
    activeRightTabId.value = tabId
    nextTick(() => {
      loadTableDesignData(newTab)
    })
  }

  async function loadTableDesignData(tab) {
    tab.loading = true
    try {
      const res = await runAction({
        action: 'get-table-schema',
        connId: tab.connId,
        database: tab.database,
        table: tab.originalTableName,
      })
      if (!res || !res.columns) {
        showToast('获取表结构失败', 'error')
        tab.loading = false
        return
      }

      // 1. 解析字段列表
      const cols = []
      for (const col of res.columns) {
        let typeName = 'VARCHAR'
        let length = ''
        const rawType = (col.type || '').trim()
        const match = rawType.match(/^([a-zA-Z]+)(?:\(([^)]+)\))?/i)
        if (match) {
          typeName = match[1].toUpperCase()
          length = match[2] || ''
        } else {
          typeName = rawType.toUpperCase()
        }

        cols.push({
          _id: nextDesignColId(),
          name: col.name,
          type: typeName,
          length: length,
          isNullable: !!col.isNullable,
          isPrimaryKey: !!col.isPrimaryKey,
          isAutoInc: !!col.isAutoInc,
          defaultVal: col.defaultVal ?? '',
          comment: col.comment || '',
          _originName: col.name,
        })
      }
      tab.columns = cols

      // 2. 解析索引列表
      const idxList = []
      if (res.indexes && res.indexes.length) {
        for (const idx of res.indexes) {
          let idxType = 'INDEX'
          if (idx.isPrimary || idx.name === 'PRIMARY') {
            idxType = 'PRIMARY'
          } else if (idx.isUnique) {
            idxType = 'UNIQUE'
          }
          idxList.push({
            _id: nextDesignIdxId(),
            name: idx.name,
            type: idxType,
            columns: [...(idx.columns || [])],
            method: 'BTREE',
            comment: '',
            _originName: idx.name,
          })
        }
      }
      tab.indexes = idxList

      // 3. 填充表属性
      tab.options = {
        engine: res.engine || 'InnoDB',
        charset: res.charset || 'utf8mb4',
        collation: res.collation || 'utf8mb4_general_ci',
        comment: res.comment || '',
      }

      // 4. 保存原始快照（深拷贝）
      tab._originSnapshot = JSON.parse(JSON.stringify({
        table: tab.table,
        columns: tab.columns,
        indexes: tab.indexes,
        options: tab.options,
      }))
    } catch (err) {
      console.error('加载设计表数据异常:', err)
      showToast(`加载设计表失败: ${err.message || err}`, 'error')
    } finally {
      tab.loading = false
    }
  }

  return {
    openNewTableDesignTab,
    openTableDesignTab,
    loadTableDesignData,
  }
}
