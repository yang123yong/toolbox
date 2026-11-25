<!-- SQL 查询控制台标签页组件：负责 SQL 语句编辑、分词光标执行、EXPLAIN 性能诊断分析与多结果集表格导出 -->
<template>
            <!-- 场景 3：SQL 查询控制台 Tab (type: 'sql-console') -->
            <div
              class="tab-pane sql-console-pane"
            >
              <!-- 顶部 SQL 操作条 -->
              <div class="console-toolbar">
                <button
                  class="tb-btn primary"
                  :disabled="currentTab.loading"
                  :title="currentTab.selectedSql ? `执行选中的 SQL (${currentTab.selectedSql.length} 字符)` : '执行 SQL (Ctrl+Enter)'"
                  @click="executeSql(currentTab)"
                >
                  <IconBase name="lightning" :size="13" />
                  <span v-if="currentTab.selectedSql">执行选中 ({{ currentTab.selectedSql.length }}字)</span>
                  <span v-else>执行 (Ctrl+Enter)</span>
                </button>
                <button
                  class="tb-btn"
                  title="格式化与美化当前 SQL 语句"
                  @click="prettifySql(currentTab)"
                >
                  <IconBase name="sparkle" :size="13" />
                  <span>美化 SQL</span>
                </button>
                <button class="tb-btn" @click="currentTab.sqlText = ''; updateSelectedSql(currentTab)">
                  <IconBase name="trash" :size="13" />
                  <span>清空</span>
                </button>
                <button
                  class="tb-btn"
                  :class="{ active: showSqlHistoryDrawer }"
                  title="查看与复用执行历史"
                  @click="$emit('toggleHistory')"
                >
                  <IconBase name="history" :size="13" />
                  <span>历史记录</span>
                  <span v-if="globalSqlHistory.length" class="history-count-badge">{{ globalSqlHistory.length }}</span>
                </button>
                <button
                  class="tb-btn"
                  title="运行本地 .sql 脚本文件"
                  @click="openExecSqlScriptModal({ id: currentTab.connId, name: currentTab.connName }, currentTab.database)"
                >
                  <IconBase name="file" :size="13" />
                  <span>运行 SQL 脚本</span>
                </button>

                <div class="sql-templates ml-auto">
                  <span class="tpl-label">常用模板:</span>
                  <button class="tb-btn small" @click="insertTemplate(currentTab, 'select')">SELECT 100</button>
                  <button class="tb-btn small" @click="insertTemplate(currentTab, 'count')">COUNT(*)</button>
                  <button class="tb-btn small" @click="insertTemplate(currentTab, 'explain')">EXPLAIN</button>
                </div>
              </div>

              <!-- SQL 编辑框 -->
              <div class="sql-editor-wrap">
                <textarea
                  :ref="el => { if (el) sqlEditorRefs[currentTab.id] = el }"
                  v-model="currentTab.sqlText"
                  class="sql-textarea"
                  placeholder="请输入 SQL 语句... 划选局部文本可仅执行选中片段，支持按 Ctrl + Enter 快捷执行"
                  @select="updateSelectedSql(currentTab)"
                  @mouseup="updateSelectedSql(currentTab)"
                  @keyup="updateSelectedSql(currentTab)"
                  @keydown="handleSqlKeydown($event, currentTab)"
                ></textarea>
              </div>

              <!-- 执行结果区 -->
              <div class="console-result-wrap">
                <div v-if="currentTab.result" class="result-box">
                  <!-- 报错信息 -->
                  <div v-if="currentTab.result.error" class="result-error" style="display: flex; align-items: center; gap: 6px;">
                    <IconBase name="close" :size="14" />
                    <span>执行错误: {{ currentTab.result.error }}</span>
                  </div>

                  <!-- 非 SELECT 结果 -->
                  <div v-else-if="!currentTab.result.isQuery" class="result-summary" style="display: flex; align-items: center; gap: 6px;">
                    <IconBase name="check" :size="14" />
                    <span>执行成功！影响行数: <b>{{ currentTab.result.affectedRows }}</b>，最后插入 ID: <b>{{ currentTab.result.lastInsertId }}</b>，耗时: <b>{{ currentTab.result.executionMs }} ms</b></span>
                  </div>

                  <!-- SELECT 结果表格 -->
                  <div v-else class="result-table-wrap">
                    <!-- EXPLAIN 性能诊断解析卡片 -->
                    <div v-if="getExplainDiagnostic(currentTab.result)" class="explain-diagnostic-card" :class="getExplainDiagnostic(currentTab.result).level">
                      <div class="explain-diagnostic-header">
                        <span class="diagnostic-badge" :class="getExplainDiagnostic(currentTab.result).level">
                          <IconBase
                            :name="getExplainDiagnostic(currentTab.result).level === 'good' ? 'check' : (getExplainDiagnostic(currentTab.result).level === 'warning' ? 'alert' : 'close')"
                            :size="12"
                            style="margin-right: 4px;"
                          />
                          <span>
                            {{ getExplainDiagnostic(currentTab.result).level === 'good' ? '性能优异' : (getExplainDiagnostic(currentTab.result).level === 'warning' ? '存在优化空间' : '发现性能风险') }}
                          </span>
                        </span>
                        <span class="diagnostic-summary">{{ getExplainDiagnostic(currentTab.result).summary }}</span>
                        <button
                          class="diagnostic-guide-btn"
                          title="点击查看 EXPLAIN 执行计划深度解读指南"
                          @click="openExplainGuide"
                        >
                          <IconBase name="alert-circle" :size="12" class="guide-btn-icon" />
                          <span>解读指南</span>
                        </button>
                      </div>
                    </div>
                    <div class="result-stat-bar">
                      <span>
                        返回 <b>{{ currentTab.result.totalRows }}</b> 条记录，耗时 <b>{{ currentTab.result.executionMs }} ms</b>
                        <template v-if="currentTab.result.truncated">
                          （已安全截断前 {{ currentTab.result.maxRows || 2000 }} 条展示，建议补充 LIMIT）
                        </template>
                      </span>
                      <div class="result-stat-actions ml-auto">
                        <template v-if="resultTotalPages > 1">
                          <button
                            class="tb-btn small"
                            :disabled="resultPage <= 1"
                            @click="resultPage--"
                          >
                            上一页
                          </button>
                          <span style="font-size: 11px; color: var(--text-secondary, #64748b); padding: 0 4px;">
                            {{ resultPage }} / {{ resultTotalPages }}
                          </span>
                          <button
                            class="tb-btn small"
                            :disabled="resultPage >= resultTotalPages"
                            @click="resultPage++"
                          >
                            下一页
                          </button>
                        </template>
                        <button
                          class="tb-btn small"
                          title="导出查询结果为 CSV 文件"
                          @click="exportQueryResult(currentTab, 'csv')"
                        >
                          <IconBase name="download" :size="13" />
                          <span>导出 CSV</span>
                        </button>
                        <!-- 复制 INSERT 下拉菜单 (含主键 / 不含主键) -->
                        <div class="insert-dropdown-wrap">
                          <button
                            class="tb-btn small insert-dropdown-trigger"
                            title="复制查询结果为 SQL INSERT 语句"
                            @click.stop="toggleQueryResultInsertDropdown(currentTab)"
                          >
                            <IconBase name="copy" :size="13" />
                            <span>复制 INSERT</span>
                            <span class="dropdown-caret">▾</span>
                          </button>
                          <div
                            v-if="activeQueryResultInsertDropdownTabId === currentTab.id"
                            class="insert-dropdown-menu right-aligned"
                            @click.stop
                          >
                            <button class="dropdown-item" @click="handleCopyQueryResultInsert(currentTab, true)">
                              <IconBase name="key" :size="13" class="item-icon" />
                              <div class="item-text">
                                <span class="item-title">含主键 (完整数据)</span>
                                <span class="item-desc">包含所有列与原主键值</span>
                              </div>
                            </button>
                            <button class="dropdown-item" @click="handleCopyQueryResultInsert(currentTab, false)">
                              <IconBase name="lightning" :size="13" class="item-icon" />
                              <div class="item-text">
                                <span class="item-title">不含主键 (供自增插入)</span>
                                <span class="item-desc">自动排除主键/自增ID列</span>
                              </div>
                            </button>
                          </div>
                        </div>
                        <button
                          class="tb-btn small"
                          title="导出查询结果为 JSON 文件"
                          @click="exportQueryResult(currentTab, 'json')"
                        >
                          <IconBase name="file" :size="13" />
                          <span>导出 JSON</span>
                        </button>
                      </div>
                    </div>
                    <table class="db-data-table">
                      <thead>
                        <tr>
                          <th v-for="col in currentTab.result.columns" :key="col">
                            {{ col }}
                          </th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(row, rIdx) in pagedResultRows" :key="rIdx">
                          <td v-for="col in currentTab.result.columns" :key="col">
                            <span v-if="row[col] === null" class="null-tag">NULL</span>
                            <span v-else>{{ row[col] }}</span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </div>

                <div v-else class="console-idle-tip">
                  在上方输入 SQL 并点击「执行」或按 Ctrl+Enter 查看结果
                </div>
              </div>
            </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  currentTab: { type: Object, required: true },
  getConnectionById: { type: Function, required: true },
  executeSql: { type: Function, default: () => {} },
  prettifySql: { type: Function, default: () => {} },
  openExecSqlScriptModal: { type: Function, default: () => {} },
  insertTemplate: { type: Function, default: () => {} },
  updateSelectedSql: { type: Function, default: () => {} },
  handleSqlKeydown: { type: Function, default: () => {} },
  exportQueryResult: { type: Function, default: () => {} },
  toggleQueryResultInsertDropdown: { type: Function, default: () => {} },
  handleCopyQueryResultInsert: { type: Function, default: () => {} },
  getExplainDiagnostic: { type: Function, default: () => '' },
  openExplainGuide: { type: Function, default: () => {} },
  copy: { type: Function, default: () => {} },
  showToast: { type: Function, default: () => {} },
  sqlEditorRefs: { type: Object, default: () => ({}) },
  showSqlHistoryDrawer: { type: Boolean, default: false },
  globalSqlHistory: { type: Array, default: () => [] },
  activeQueryResultInsertDropdownTabId: { type: String, default: '' },
})

defineEmits(['openHistory', 'toggleHistory'])

const RESULT_PAGE_SIZE = 100
const resultPage = ref(1)

watch(() => props.currentTab?.result, () => {
  resultPage.value = 1
})

const resultTotalPages = computed(() => {
  const len = props.currentTab?.result?.rows?.length || 0
  return Math.max(1, Math.ceil(len / RESULT_PAGE_SIZE))
})

const pagedResultRows = computed(() => {
  const rows = props.currentTab?.result?.rows
  if (!Array.isArray(rows) || rows.length <= RESULT_PAGE_SIZE) {
    return rows || []
  }
  const start = (resultPage.value - 1) * RESULT_PAGE_SIZE
  return rows.slice(start, start + RESULT_PAGE_SIZE)
})
</script>
