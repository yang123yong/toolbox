<!-- 导出 SQL 脚本弹窗：负责数据库与数据表转储配置（支持按表多选、每表独立配置结构/数据/两者、包含建库语句等）及文件下载 -->
<script setup>
import { computed, reactive } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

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
    const res = await props.silentRun({
      action: 'dump-database-sql',
      connId: conn.id,
      database,
      tableConfigs,
      tables: [...selectedTables],
      dumpType,
      dropTable,
      createDb,
    })
    if (res?.error) {
      showToast(`导出 SQL 失败: ${res.error}`, 'error')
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
    const now = new Date()
    const pad = n => String(n).padStart(2, '0')
    const timeStr = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
    const prefix = selectedTables.length === 1 ? selectedTables[0] : database
    a.href = url
    a.download = `${prefix}_dump_${timeStr}.sql`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)

    const rowCountText = res?.rowCount !== undefined ? ` (共 ${Number(res.rowCount).toLocaleString()} 条记录)` : ''
    showToast(`已成功导出 ${selectedTables.length} 张表${rowCountText}为 .sql 文件！`, 'success')
    modal.visible = false
  } catch (err) {
    showToast(`导出 SQL 异常: ${err?.message || err}`, 'error')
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
        <button class="modal-close" @click="modal.visible = false">✕</button>
      </div>

      <div class="modal-body export-sql-modal-body">
        <!-- 导出内容设置 (单选) -->
        <div class="dump-section">
          <div class="dump-section-header">
            <label class="dump-section-title">1. 全局预设导出内容 (支持一键批量应用)</label>
          </div>
          <div class="dump-type-grid">
            <div
              class="dump-type-card"
              :class="{ active: modal.dumpType === 'both' }"
              @click="batchSetDumpType('both')"
            >
              <div class="dump-card-header">
                <input type="radio" :checked="modal.dumpType === 'both'" name="dumpType" />
                <IconBase name="sparkle" :size="16" class="dump-card-icon" />
                <span class="dump-card-title">表结构 + 表数据</span>
              </div>
              <div class="dump-card-desc">完整备份：导出建表 DDL 与 INSERT 数据行</div>
            </div>

            <div
              class="dump-type-card"
              :class="{ active: modal.dumpType === 'structure' }"
              @click="batchSetDumpType('structure')"
            >
              <div class="dump-card-header">
                <input type="radio" :checked="modal.dumpType === 'structure'" name="dumpType" />
                <IconBase name="table" :size="16" class="dump-card-icon" />
                <span class="dump-card-title">仅导出表结构</span>
              </div>
              <div class="dump-card-desc">仅导出 CREATE TABLE 建表 DDL，无数据</div>
            </div>

            <div
              class="dump-type-card"
              :class="{ active: modal.dumpType === 'data' }"
              @click="batchSetDumpType('data')"
            >
              <div class="dump-card-header">
                <input type="radio" :checked="modal.dumpType === 'data'" name="dumpType" />
                <IconBase name="file" :size="16" class="dump-card-icon" />
                <span class="dump-card-title">仅导出表数据</span>
              </div>
              <div class="dump-card-desc">仅生成 INSERT INTO 数据语句，不含建表</div>
            </div>
          </div>

          <!-- 高级选项 (如 CREATE DATABASE & DROP TABLE) -->
          <div class="dump-extra-options">
            <label v-if="modal.conn?.type === 'mysql'" class="dump-checkbox-label">
              <input v-model="modal.createDb" type="checkbox" />
              <span>包含 <code>CREATE DATABASE IF NOT EXISTS</code> 建库语句与 <code>USE</code> 切换语句</span>
            </label>
            <label class="dump-checkbox-label">
              <input v-model="modal.dropTable" type="checkbox" />
              <span>导出表结构时包含 <code>DROP TABLE IF EXISTS</code> 语句 (推荐)</span>
            </label>
          </div>
        </div>

        <!-- 数据表勾选与单表独立配置区域 -->
        <div class="dump-section">
          <div class="dump-table-header">
            <label class="dump-section-title">
              2. 选择数据表并独立配置每表导出类型
              <span class="dump-count-badge">已选 {{ modal.selectedTables.length }} / {{ modal.availableTables.length }}</span>
            </label>
            <div class="dump-table-actions">
              <button type="button" class="dump-link-btn" @click="selectAllExportTables">全选</button>
              <span class="dump-sep">|</span>
              <button type="button" class="dump-link-btn" @click="deselectAllExportTables">清空</button>
              <span class="dump-sep">|</span>
              <button type="button" class="dump-link-btn" @click="invertExportTableSelection">反选</button>
            </div>
          </div>

          <!-- 搜索过滤条与快捷批量设置条 -->
          <div class="dump-filter-and-batch">
            <div class="dump-search-bar">
              <IconBase name="search" :size="13" class="dump-search-icon" />
              <input
                v-model="modal.tableSearch"
                type="text"
                class="dump-search-input"
                placeholder="过滤表名或表备注..."
              />
              <button
                v-if="modal.tableSearch"
                class="dump-search-clear"
                @click="modal.tableSearch = ''"
              >✕</button>
            </div>
            <div class="dump-batch-tags">
              <span class="dump-batch-hint">快捷批量设为:</span>
              <button
                type="button"
                class="dump-batch-pill"
                :class="{ active: modal.dumpType === 'both' }"
                @click="batchSetDumpType('both')"
              >
                <IconBase name="sparkle" :size="11" />
                <span>结构+数据</span>
              </button>
              <button
                type="button"
                class="dump-batch-pill"
                :class="{ active: modal.dumpType === 'structure' }"
                @click="batchSetDumpType('structure')"
              >
                <IconBase name="table" :size="11" />
                <span>仅结构</span>
              </button>
              <button
                type="button"
                class="dump-batch-pill"
                :class="{ active: modal.dumpType === 'data' }"
                @click="batchSetDumpType('data')"
              >
                <IconBase name="file" :size="11" />
                <span>仅数据</span>
              </button>
            </div>
          </div>

          <!-- 表格列表容器 -->
          <div class="dump-table-list-wrap">
            <div v-if="modal.loadingTables" class="dump-table-loading">
              <div class="tb-loading-spinner mini"></div>
              <span>正在读取数据表列表...</span>
            </div>
            <div v-else-if="!modal.availableTables.length" class="dump-table-empty">
              <span>当前数据库下暂无可导出的数据表</span>
            </div>
            <div v-else-if="!filteredExportTables.length" class="dump-table-empty">
              <span>未匹配到符合「{{ modal.tableSearch }}」的数据表</span>
            </div>
            <div v-else class="dump-table-list">
              <div
                v-for="tbl in filteredExportTables"
                :key="tbl.name"
                class="dump-table-item"
                :class="{ selected: modal.selectedTables.includes(tbl.name) }"
                @click="toggleExportTable(tbl.name)"
              >
                <input
                  type="checkbox"
                  :checked="modal.selectedTables.includes(tbl.name)"
                  @click.stop="toggleExportTable(tbl.name)"
                />
                <span class="dump-table-icon">
                  <svg class="table-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                    <line x1="3" y1="9" x2="21" y2="9"></line>
                    <line x1="9" y1="9" x2="9" y2="20"></line>
                  </svg>
                </span>
                <div class="dump-table-info-col">
                  <div class="dump-table-main-row">
                    <span class="dump-table-name" :title="tbl.name">{{ tbl.name }}</span>
                    <span v-if="tbl.type === 'view'" class="dump-table-badge view">VIEW</span>
                    <span class="dump-table-rows" v-if="tbl.rows !== undefined">{{ Number(tbl.rows).toLocaleString() }} 行</span>
                  </div>
                  <div v-if="tbl.comment" class="dump-table-comment" :title="tbl.comment">{{ tbl.comment }}</div>
                </div>

                <!-- 针对该单表独立的导出模式分段切换器 -->
                <div class="dump-item-seg-wrap" @click.stop>
                  <button
                    type="button"
                    class="dump-seg-btn"
                    :class="{ active: getTableDumpType(tbl.name) === 'both' }"
                    title="导出表结构和数据"
                    @click="setTableDumpType(tbl.name, 'both')"
                  >
                    结构+数据
                  </button>
                  <button
                    type="button"
                    class="dump-seg-btn"
                    :class="{ active: getTableDumpType(tbl.name) === 'structure' }"
                    title="仅导出表结构 (DDL)"
                    @click="setTableDumpType(tbl.name, 'structure')"
                  >
                    仅结构
                  </button>
                  <button
                    type="button"
                    class="dump-seg-btn"
                    :class="{ active: getTableDumpType(tbl.name) === 'data' }"
                    title="仅导出表数据 (INSERT)"
                    @click="setTableDumpType(tbl.name, 'data')"
                  >
                    仅数据
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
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
          <button class="tb-btn" @click="modal.visible = false">取消</button>
          <button
            class="tb-btn primary"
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
