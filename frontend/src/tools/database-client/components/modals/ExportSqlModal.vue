<!-- 导出 SQL 脚本弹窗总装组件：汇聚全局转储模式设置、每表独立转储配置清单及 .sql 文件生成下载 -->
<script setup>
import { computed, reactive } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'
import ExportGlobalConfig from './export-sql/ExportGlobalConfig.vue'
import ExportTableList from './export-sql/ExportTableList.vue'

const props = defineProps({
  silentRun: {
    type: Function,
    required: true,
  },
  getConnState: {
    type: Function,
    required: true,
  },
  loadTables: {
    type: Function,
    required: true,
  },
})

const { showToast } = useToast()

const modal = reactive({
  visible: false,
  conn: null,
  database: '',
  availableTables: [],
  selectedTables: [],
  tableTypeMap: {},
  tableSearch: '',
  dumpType: 'both',
  dropTable: true,
  createDb: true,
  loadingTables: false,
  exporting: false,
})

const filteredExportTables = computed(() => {
  const query = (modal.tableSearch || '').trim().toLowerCase()
  if (!query) {
    return modal.availableTables
  }
  return modal.availableTables.filter(t => {
    const nameMatch = (t.name || '').toLowerCase().includes(query)
    const commentMatch = (t.comment || '').toLowerCase().includes(query)
    return nameMatch || commentMatch
  })
})

function getTableDumpType(tableName) {
  return modal.tableTypeMap[tableName] || modal.dumpType || 'both'
}

function setTableDumpType(tableName, type) {
  modal.tableTypeMap[tableName] = type
  if (!modal.selectedTables.includes(tableName)) {
    modal.selectedTables.push(tableName)
  }
}

function batchSetDumpType(type) {
  modal.dumpType = type
  const targetList = modal.selectedTables.length ? modal.selectedTables : modal.availableTables.map(t => t.name)
  for (const name of targetList) {
    modal.tableTypeMap[name] = type
  }
  if (!modal.selectedTables.length) {
    modal.selectedTables = [...targetList]
  }
}

const exportTypeStats = computed(() => {
  let bothCount = 0
  let structCount = 0
  let dataCount = 0
  for (const name of modal.selectedTables) {
    const t = getTableDumpType(name)
    if (t === 'structure') structCount++
    else if (t === 'data') dataCount++
    else bothCount++
  }
  return { bothCount, structCount, dataCount }
})

function selectAllExportTables() {
  modal.selectedTables = modal.availableTables.map(t => t.name)
}

function deselectAllExportTables() {
  modal.selectedTables = []
}

function invertExportTableSelection() {
  const currentSet = new Set(modal.selectedTables)
  modal.selectedTables = modal.availableTables
    .map(t => t.name)
    .filter(name => !currentSet.has(name))
}

function toggleExportTable(tableName) {
  const idx = modal.selectedTables.indexOf(tableName)
  if (idx >= 0) {
    modal.selectedTables.splice(idx, 1)
  } else {
    modal.selectedTables.push(tableName)
  }
}

async function openForDatabase(conn, database) {
  if (!conn || !database) return

  modal.conn = conn
  modal.database = database
  modal.tableSearch = ''
  modal.dumpType = 'both'
  modal.dropTable = true
  modal.createDb = true
  modal.exporting = false
  modal.loadingTables = true
  modal.tableTypeMap = {}
  modal.visible = true

  let tables = props.getConnState(conn.id).tablesMap[database] || []
  if (!tables.length) {
    try {
      await props.loadTables(conn.id, database)
      tables = props.getConnState(conn.id).tablesMap[database] || []
    } catch (err) {
      console.error('加载数据表失败', err)
    }
  }
  modal.availableTables = tables
  modal.selectedTables = tables.map(t => t.name)
  const map = {}
  for (const t of tables) {
    map[t.name] = 'both'
  }
  modal.tableTypeMap = map
  modal.loadingTables = false
}

async function openForTable(conn, database, table) {
  if (!conn || !database || !table) return

  modal.conn = conn
  modal.database = database
  modal.tableSearch = ''
  modal.dumpType = 'both'
  modal.dropTable = true
  modal.createDb = false
  modal.exporting = false
  modal.loadingTables = true
  modal.tableTypeMap = {}
  modal.visible = true

  let tables = props.getConnState(conn.id).tablesMap[database] || []
  if (!tables.length) {
    try {
      await props.loadTables(conn.id, database)
      tables = props.getConnState(conn.id).tablesMap[database] || []
    } catch (err) {
      console.error('加载数据表失败', err)
    }
  }
  modal.availableTables = tables
  modal.selectedTables = [table]
  const map = {}
  for (const t of tables) {
    map[t.name] = 'both'
  }
  modal.tableTypeMap = map
  modal.loadingTables = false
}

async function submitExportSql() {
  const { conn, database, selectedTables, dumpType, dropTable, createDb } = modal
  if (!conn || !database) return
  if (!selectedTables.length) {
    showToast('请至少勾选一张要导出的数据表', 'warning')
    return
  }

  const tableConfigs = selectedTables.map(name => ({
    table: name,
    dumpType: getTableDumpType(name),
  }))

  modal.exporting = true
  try {
    const now = new Date()
    const pad = n => String(n).padStart(2, '0')
    const timeStr = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
    const prefix = selectedTables.length === 1 ? selectedTables[0] : database
    const defaultFilename = `${prefix}_dump_${timeStr}.sql`

    const res = await props.silentRun({
      action: 'dump-database-sql',
      connId: conn.id,
      database,
      tableConfigs,
      tables: [...selectedTables],
      dumpType,
      dropTable,
      createDb,
      saveToFile: true,
      defaultFilename,
    }, { throwOnError: true })
    if (res?.canceled) {
      showToast('已取消 SQL 导出', 'info')
      return
    }
    if (res?.error) {
      showToast(`导出 SQL 失败: ${res.error}`, 'error')
      return
    }

    const rowCountText = res?.rowCount !== undefined ? ` (共 ${Number(res.rowCount).toLocaleString()} 条记录)` : ''
    if (res?.filePath) {
      showToast(`已流式导出 ${selectedTables.length} 张表${rowCountText}至 ${res.filePath}`, 'success')
      modal.visible = false
      return
    }

    const sqlContent = res?.sql || ''
    if (!sqlContent) {
      showToast('导出的 SQL 内容为空', 'warning')
      return
    }

    const blob = new Blob([sqlContent], { type: 'application/sql;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = defaultFilename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)

    showToast(`已成功导出 ${selectedTables.length} 张表${rowCountText}为 .sql 文件！`, 'success')
    modal.visible = false
  } catch (err) {
    showToast(`导出 SQL 失败: ${err?.message || err}`, 'error')
  } finally {
    modal.exporting = false
  }
}

defineExpose({
  openForDatabase,
  openForTable,
  close: () => { modal.visible = false },
})
</script>

<template>
  <div
    v-if="modal.visible"
    class="db-modal-mask"
    @click.self="modal.visible = false"
  >
    <div class="db-modal-card export-sql-modal-card">
      <div class="modal-header">
        <div class="modal-title-with-icon">
          <span class="modal-title-icon">
            <IconBase name="download" :size="18" />
          </span>
          <div>
            <h4>导出 SQL 脚本 (SQL 转储)</h4>
            <div class="modal-subtitle">
              连接: <span class="highlight">{{ modal.conn?.name || modal.conn?.type }}</span>
              <span class="dot-sep">•</span>
              目标库: <span class="highlight">{{ modal.database }}</span>
            </div>
          </div>
        </div>
        <button class="modal-close" type="button" @click="modal.visible = false">
          <IconBase name="close" :size="13" />
        </button>
      </div>

      <div class="modal-body export-sql-modal-body">
        <!-- 1. 导出内容全局预设设置 -->
        <ExportGlobalConfig
          :modal="modal"
          :batch-set-dump-type="batchSetDumpType"
        />

        <!-- 2. 数据表勾选与单表独立配置区域 -->
        <ExportTableList
          :modal="modal"
          :filtered-export-tables="filteredExportTables"
          :select-all-export-tables="selectAllExportTables"
          :deselect-all-export-tables="deselectAllExportTables"
          :invert-export-table-selection="invertExportTableSelection"
          :batch-set-dump-type="batchSetDumpType"
          :toggle-export-table="toggleExportTable"
          :get-table-dump-type="getTableDumpType"
          :set-table-dump-type="setTableDumpType"
        />
      </div>

      <div class="modal-footer export-sql-modal-footer">
        <div class="export-footer-summary">
          已选 <strong class="text-accent">{{ modal.selectedTables.length }}</strong> 张表
          <span v-if="modal.selectedTables.length" class="summary-breakdown">
            (
            <span v-if="exportTypeStats.bothCount" class="stat-badge both">结构+数据: {{ exportTypeStats.bothCount }}</span>
            <span v-if="exportTypeStats.structCount" class="stat-badge struct">仅结构: {{ exportTypeStats.structCount }}</span>
            <span v-if="exportTypeStats.dataCount" class="stat-badge data">仅数据: {{ exportTypeStats.dataCount }}</span>
            )
          </span>
        </div>
        <div class="footer-buttons">
          <button class="tb-btn" type="button" @click="modal.visible = false">取消</button>
          <button
            class="tb-btn primary"
            type="button"
            :disabled="modal.exporting || modal.selectedTables.length === 0"
            @click="submitExportSql"
          >
            <span v-if="modal.exporting" class="btn-spinner"></span>
            <span>{{ modal.exporting ? '正在生成并导出 SQL...' : `导出所选 (${modal.selectedTables.length}) 张表并下载` }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
