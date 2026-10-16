<!-- 数据库概览标签页组件：负责展示所选数据库的表对象清单、行数统计、搜索过滤与快速批量操作入口 -->
<template>
            <div
              class="tab-pane db-overview-pane"
            >
              <!-- 顶部概览操作条 -->
              <div class="pane-toolbar">
                <div class="tool-group">
                  <div class="db-meta-badge">
                    <span class="db-meta-icon">
                      <svg class="db-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                        <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                        <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
                      </svg>
                    </span>
                    <span class="db-meta-name">{{ currentTab.database }}</span>
                    <span class="db-meta-count">{{ (getConnState(currentTab.connId).tablesMap[currentTab.database] || []).length }} 个表/视图</span>
                  </div>
                  <button class="tb-btn" title="刷新表列表" @click="refreshDbOverviewTables(currentTab)">
                    <IconBase name="refresh" :size="13" />
                    <span>刷新</span>
                  </button>
                  <button class="tb-btn primary" title="在此库新建查询" @click="openSqlConsoleTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database)">
                    <IconBase name="lightning" :size="13" />
                    <span>新建查询</span>
                  </button>
                  <button
                    v-if="getConnectionById(currentTab.connId)?.type === 'mysql'"
                    class="tb-btn"
                    title="在此库下设计新建数据表"
                    @click="openNewTableDesignTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database)"
                  >
                    <IconBase name="plus" :size="13" />
                    <span>新建数据表</span>
                  </button>
                  <button
                    class="tb-btn"
                    title="导出数据库 SQL 脚本（结构与数据）"
                    @click="openExportDatabaseSqlModal({ id: currentTab.connId, name: currentTab.connName }, currentTab.database)"
                  >
                    <IconBase name="download" :size="13" />
                    <span>导出 SQL</span>
                  </button>
                  <button
                    class="tb-btn"
                    title="运行本地 .sql 脚本文件"
                    @click="openExecSqlScriptModal({ id: currentTab.connId, name: currentTab.connName }, currentTab.database)"
                  >
                    <IconBase name="file" :size="13" />
                    <span>运行 SQL 脚本</span>
                  </button>
                </div>

                <div class="tool-group ml-auto">
                  <div class="filter-box">
                    <span class="filter-label">
                      <IconBase name="search" :size="12" />
                    </span>
                    <input
                      v-model="currentTab.filter"
                      type="text"
                      placeholder="快速过滤表名 / 注释..."
                      class="filter-input"
                      style="width: 200px;"
                    />
                  </div>
                </div>
              </div>

              <!-- 表对象清单数据表格 -->
              <div class="data-grid-wrap">
                <table class="db-data-table">
                  <thead>
                    <tr>
                      <th style="min-width: 140px; cursor: pointer;" @click="setDbOverviewSort('name')">
                        表名 <span v-if="dbOverviewSortKey === 'name'">{{ dbOverviewSortAsc ? '▲' : '▼' }}</span>
                      </th>
                      <th style="min-width: 130px; cursor: pointer;" @click="setDbOverviewSort('comment')">
                        注释 <span v-if="dbOverviewSortKey === 'comment'">{{ dbOverviewSortAsc ? '▲' : '▼' }}</span>
                      </th>
                      <th style="width: 80px;">引擎</th>
                      <th style="width: 80px; text-align: right; cursor: pointer;" @click="setDbOverviewSort('rows')">
                        估计行数 <span v-if="dbOverviewSortKey === 'rows'">{{ dbOverviewSortAsc ? '▲' : '▼' }}</span>
                      </th>
                      <th style="width: 90px; text-align: right;">自动递增值</th>
                      <th style="width: 90px; text-align: right; cursor: pointer;" @click="setDbOverviewSort('dataLength')">
                        数据长度 <span v-if="dbOverviewSortKey === 'dataLength'">{{ dbOverviewSortAsc ? '▲' : '▼' }}</span>
                      </th>
                      <th style="width: 90px; text-align: right;">索引长度</th>
                      <th style="width: 135px;">修改日期</th>
                      <th style="width: 135px;">创建日期</th>
                      <th style="width: 110px;">字符集排序</th>
                      <th style="width: 140px; text-align: center;">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="tbl in filteredOverviewTables(currentTab)"
                      :key="tbl.name"
                      class="overview-row"
                      @contextmenu.stop.prevent="openTableContextMenu($event, { id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                    >
                      <td
                        class="tbl-overview-name"
                        title="双击或点击查看数据"
                        @click="openTableDataTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                      >
                        <span class="tbl-icon" :class="{ 'is-view': tbl.type === 'view' }">
                          <svg v-if="tbl.type === 'view'" class="view-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                            <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8z"></path>
                            <circle cx="12" cy="12" r="3"></circle>
                          </svg>
                          <svg v-else class="table-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                            <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                            <line x1="3" y1="9" x2="21" y2="9"></line>
                            <line x1="9" y1="9" x2="9" y2="20"></line>
                          </svg>
                        </span>
                        <span class="tbl-link-name">{{ tbl.name }}</span>
                      </td>
                      <td class="tbl-comment-cell" :title="tbl.comment || '-'">{{ tbl.comment || '-' }}</td>
                      <td><code>{{ tbl.engine || '-' }}</code></td>
                      <td style="text-align: right;"><b>{{ tbl.rows?.toLocaleString() ?? 0 }}</b></td>
                      <td style="text-align: right;">{{ tbl.autoIncrement > 0 ? tbl.autoIncrement.toLocaleString() : '-' }}</td>
                      <td style="text-align: right;">{{ formatBytes(tbl.dataLength) }}</td>
                      <td style="text-align: right;">{{ formatBytes(tbl.indexLength) }}</td>
                      <td>{{ tbl.updateTime || '-' }}</td>
                      <td>{{ tbl.createTime || '-' }}</td>
                      <td><span class="collation-tag">{{ tbl.collation || '-' }}</span></td>
                      <td class="overview-actions-cell" style="text-align: center;">
                        <button
                          class="tiny-btn"
                          title="浏览数据"
                          @click="openTableDataTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                        >
                          数据
                        </button>
                        <button
                          class="tiny-btn"
                          title="查看表结构"
                          @click="openTableSchemaTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                        >
                          结构
                        </button>
                        <button
                          v-if="getConnectionById(currentTab.connId)?.type === 'mysql'"
                          class="tiny-btn"
                          title="可视化设计表字段、类型与索引"
                          @click="openTableDesignTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                        >
                          设计
                        </button>
                        <button
                          class="tiny-btn"
                          title="管理表: 重命名 / 复制 / 清空 / 删除 (也可直接鼠标右键)"
                          @click.stop="openTableContextMenu($event, { id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                        >
                          <IconBase name="settings" :size="12" />
                        </button>
                      </td>
                    </tr>
                    <tr v-if="!filteredOverviewTables(currentTab).length">
                      <td colspan="11" class="empty-td">
                        当前数据库下暂无数据表，或无符合过滤条件的表
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <!-- 概览底栏汇总统计 -->
              <div class="pane-pagination">
                <div class="page-stats">
                  共 <b>{{ filteredOverviewTables(currentTab).length }}</b> 张表 / 视图 | 
                  总容量: <b>{{ formatBytes(getDatabaseTotalSize(currentTab.connId, currentTab.database)) }}</b> |
                  总估算记录数: <b>{{ getDatabaseTotalRows(currentTab.connId, currentTab.database).toLocaleString() }}</b>
                </div>
              </div>
            </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  currentTab: { type: Object, required: true },
  getConnState: { type: Function, required: true },
  getConnectionById: { type: Function, required: true },
  dbOverviewFilter: { type: String, default: '' },
  filteredDbOverviewTables: { type: Array, default: () => [] },
  dbOverviewSortKey: { type: String, default: 'name' },
  dbOverviewSortAsc: { type: Boolean, default: true },
  dbOverviewSelectedCount: { type: Number, default: 0 },
  isDbOverviewAllSelected: { type: Boolean, default: false },
  isDbOverviewIndeterminate: { type: Boolean, default: false },
  refreshDbOverviewTables: { type: Function, default: () => {} },
  toggleDbOverviewSelectAll: { type: Function, default: () => {} },
  openBatchExportModal: { type: Function, default: () => {} },
  openBatchTruncateModal: { type: Function, default: () => {} },
  openBatchDropModal: { type: Function, default: () => {} },
  setDbOverviewSort: { type: Function, default: () => {} },
  openTableDataTab: { type: Function, default: () => {} },
  openTableSchemaTab: { type: Function, default: () => {} },
  openTableDesignTab: { type: Function, default: () => {} },
  openTableContextMenu: { type: Function, default: () => {} },
  openExecSqlScriptModal: { type: Function, default: () => {} },
  openExportDatabaseSqlModal: { type: Function, default: () => {} },
  openNewTableDesignTab: { type: Function, default: () => {} },
  openSqlConsoleTab: { type: Function, default: () => {} },
  formatBytes: { type: Function, default: () => '' },
})

defineEmits(['update:dbOverviewFilter'])

function filteredOverviewTables(tab) {
  if (!tab || !tab.connId || !tab.database) return []
  const tables = props.getConnState(tab.connId)?.tablesMap?.[tab.database] || []
  const q = (tab.filter || '').trim().toLowerCase()
  let list = tables
  if (q) {
    list = list.filter(t => {
      return (t.name && t.name.toLowerCase().includes(q)) || (t.comment && t.comment.toLowerCase().includes(q))
    })
  }
  const sortKey = props.dbOverviewSortKey || 'name'
  return [...list].sort((a, b) => {
    let va = a[sortKey] ?? ''
    let vb = b[sortKey] ?? ''
    if (typeof va === 'string') va = va.toLowerCase()
    if (typeof vb === 'string') vb = vb.toLowerCase()
    if (va < vb) return props.dbOverviewSortAsc ? -1 : 1
    if (va > vb) return props.dbOverviewSortAsc ? 1 : -1
    return 0
  })
}

function getDatabaseTotalSize(connId, dbName) {
  const tables = props.getConnState(connId)?.tablesMap?.[dbName] || []
  return tables.reduce((acc, t) => acc + (t.size || t.dataLength || 0), 0)
}

function getDatabaseTotalRows(connId, dbName) {
  const tables = props.getConnState(connId)?.tablesMap?.[dbName] || []
  return tables.reduce((acc, t) => acc + (t.rows || 0), 0)
}
</script>
