<!-- 数据表数据浏览标签页组件：负责数据表格网格渲染、分页排序、高级WHERE筛选、单元格行内编辑与草稿行管理 -->
<template>
  <div style="display: contents;">
            <!-- 场景 1：数据浏览与操作 Tab (type: 'table-data') -->
            <div
              class="tab-pane table-data-pane"
            >
              <!-- 顶部工具栏 -->
              <div class="pane-toolbar" @wheel.passive="handleToolbarWheel">
                <div class="tool-group">
                  <button class="tb-btn" title="刷新数据" @click="fetchTableData(currentTab)">
                    <IconBase name="refresh" :size="13" />
                    <span>刷新</span>
                  </button>
                  <button class="tb-btn primary" title="在列表底部插入新行" @click="addNewDraftRow(currentTab)">
                    <IconBase name="plus" :size="13" />
                    <span>新增行</span>
                  </button>
                  <button
                    v-if="getPendingChangeCount(currentTab) > 0"
                    class="tb-btn success commit-btn"
                    :title="`提交 ${getPendingChangeCount(currentTab)} 处未保存的变更到数据库`"
                    :disabled="currentTab.loading"
                    @click="submitAllChanges(currentTab)"
                  >
                    <IconBase name="save" :size="13" />
                    <span>提交变更 ({{ getPendingChangeCount(currentTab) }})</span>
                  </button>
                  <button
                    v-if="getPendingChangeCount(currentTab) > 0"
                    class="tb-btn rollback-btn"
                    title="放弃所有未保存修改与草稿行"
                    :disabled="currentTab.loading"
                    @click="discardAllChanges(currentTab)"
                  >
                    <IconBase name="undo" :size="13" />
                    <span>放弃更改</span>
                  </button>
                  <button
                    class="tb-btn"
                    :disabled="!currentTab.selectedRows.length"
                    title="复制选中的多行数据 (支持 Shift 连续多选，或直接使用快捷键 Ctrl+C)"
                    @click="copySelectedRowsData(currentTab)"
                  >
                    <IconBase name="copy" :size="13" />
                    <span>复制行 ({{ currentTab.selectedRows.length }})</span>
                  </button>
                  <button
                    class="tb-btn danger"
                    :disabled="!currentTab.selectedRows.length"
                    title="删除选中行"
                    @click="openDeleteRowsModal(currentTab)"
                  >
                    <IconBase name="trash" :size="13" />
                    <span>删除 ({{ currentTab.selectedRows.length }})</span>
                  </button>
                </div>

                <div class="tool-group">
                  <!-- 现代化可视化 WHERE 筛选器触发框 -->
                  <div class="filter-popover-anchor">
                    <button
                      class="where-filter-trigger"
                      :class="{
                        'is-filtered': !!currentTab.filter,
                        'is-active': currentTab.showFilterPopover,
                      }"
                      title="打开数据筛选器"
                      @click.stop="toggleFilterPopover(currentTab)"
                    >
                      <svg class="funnel-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"></polygon>
                      </svg>
                      <span class="where-text">WHERE</span>
                      <span v-if="getActiveFilterCount(currentTab) > 0" class="filter-count-badge">
                        {{ getActiveFilterCount(currentTab) }}
                      </span>
                    </button>

                    <!-- 筛选条件生效时的快速指示标签 -->
                    <div v-if="currentTab.filter" class="active-filter-summary" :title="`生效条件: ${currentTab.filter}`">
                      <span class="summary-text">{{ currentTab.filter }}</span>
                      <button class="summary-clear-btn" title="清除筛选" @click.stop="clearFilter(currentTab)">✕</button>
                    </div>

                    <!-- 展开的筛选浮动面板 (与用户截图 1:1 完美契合) -->
                    <div
                      v-if="currentTab.showFilterPopover"
                      class="filter-popover-card"
                      @click.stop
                    >
                      <!-- 面板顶部 -->
                      <div class="filter-popover-header">
                        <span class="popover-title">筛选</span>
                        <button class="popover-clear-btn" @click="clearFilter(currentTab)">
                          <svg class="trash-svg" viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                            <polyline points="3 6 5 6 21 6"></polyline>
                            <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                          </svg>
                          <span>清除筛选</span>
                        </button>
                      </div>

                      <!-- 筛选规则行列表 -->
                      <div class="filter-rules-body">
                        <div
                          v-for="(rule, rIdx) in currentTab.filterRules"
                          :key="rule.id"
                          class="filter-rule-row"
                          :class="{ 'is-disabled': !rule.enabled }"
                        >
                          <!-- 1. 字段选择下拉框 -->
                          <div class="select-field-wrap">
                            <select
                              v-model="rule.column"
                              class="popover-select field-select"
                              @change="onRuleColumnChange(rule, currentTab)"
                            >
                              <option v-for="col in currentTab.columns" :key="col" :value="col">
                                {{ col }}
                              </option>
                            </select>
                          </div>

                          <!-- 2. 操作符下拉框 -->
                          <div class="select-op-wrap">
                            <select v-model="rule.operator" class="popover-select op-select">
                              <option v-for="op in FILTER_OPERATORS" :key="op.value" :value="op.value">
                                {{ op.label }}
                              </option>
                            </select>
                          </div>

                          <!-- 3. 值输入框 / 日期选择器 -->
                          <div class="input-val-wrap" :class="{ 'has-between': rule.operator === 'BETWEEN' }">
                            <!-- 空值判断操作符 -->
                            <input
                              v-if="['IS NULL', 'IS NOT NULL'].includes(rule.operator)"
                              type="text"
                              class="popover-input val-input"
                              placeholder="无需值"
                              disabled
                            />

                            <!-- 日期组件模式 -->
                            <template v-else-if="rule.useDateComponent">
                              <div v-if="rule.operator === 'BETWEEN'" class="date-range-wrap">
                                <input
                                  :type="rule.dateMode === 'date' ? 'date' : 'datetime-local'"
                                  step="1"
                                  v-model="rule.value"
                                  class="popover-input val-input date-input"
                                  title="起始时间"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                                <span class="range-sep">至</span>
                                <input
                                  :type="rule.dateMode === 'date' ? 'date' : 'datetime-local'"
                                  step="1"
                                  v-model="rule.valueTo"
                                  class="popover-input val-input date-input"
                                  title="结束时间"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                              </div>
                              <input
                                v-else
                                :type="rule.dateMode === 'date' ? 'date' : 'datetime-local'"
                                step="1"
                                v-model="rule.value"
                                class="popover-input val-input date-input"
                                title="选择日期时间"
                                @keydown.enter="applyFilterRules(currentTab)"
                              />
                            </template>

                            <!-- 普通文本输入模式 -->
                            <template v-else>
                              <div v-if="rule.operator === 'BETWEEN'" class="text-range-wrap">
                                <input
                                  v-model="rule.value"
                                  type="text"
                                  class="popover-input val-input text-range-input"
                                  placeholder="起始值"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                                <span class="range-sep">至</span>
                                <input
                                  v-model="rule.valueTo"
                                  type="text"
                                  class="popover-input val-input text-range-input"
                                  placeholder="结束值"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                              </div>
                              <input
                                v-else
                                v-model="rule.value"
                                type="text"
                                class="popover-input val-input"
                                placeholder="值"
                                @keydown.enter="applyFilterRules(currentTab)"
                              />
                            </template>
                          </div>

                          <!-- 3.1 是否使用日期组件切换胶囊 -->
                          <div
                            v-if="!['IS NULL', 'IS NOT NULL'].includes(rule.operator)"
                            class="rule-type-toggle-group"
                          >
                            <button
                              type="button"
                              class="rule-capsule-btn"
                              :class="{
                                'is-active': rule.useDateComponent,
                                'is-time-col': isTimeField(rule.column, currentTab),
                              }"
                              :title="rule.useDateComponent ? '当前为日期选择组件，点击切换为普通文本输入' : '点击切换为日期选择组件'"
                              @click="toggleRuleDateComponent(rule)"
                            >
                              <IconBase :name="rule.useDateComponent ? 'clock' : 'text'" :size="12" class="capsule-icon" />
                              <span class="capsule-label">{{ rule.useDateComponent ? '日期' : '文本' }}</span>
                            </button>

                            <button
                              v-if="rule.useDateComponent"
                              type="button"
                              class="rule-capsule-btn precision-btn"
                              :title="rule.dateMode === 'date' ? '当前模式: 仅日期，点击切换为含时分秒' : '当前模式: 含时分秒，点击切换为仅日期'"
                              @click="toggleRuleDatePrecision(rule)"
                            >
                              {{ rule.dateMode === 'date' ? '仅日' : '分秒' }}
                            </button>
                          </div>

                          <!-- 4. 启用/禁用眼睛图标 -->
                          <button
                            class="row-action-icon-btn"
                            :class="{ 'is-off': !rule.enabled }"
                            :title="rule.enabled ? '停用此条件' : '启用此条件'"
                            @click="toggleRuleEnabled(rule)"
                          >
                            <svg
                              v-if="rule.enabled"
                              class="eye-svg"
                              viewBox="0 0 24 24"
                              fill="none"
                              stroke="currentColor"
                              stroke-width="2"
                              stroke-linecap="round"
                              stroke-linejoin="round"
                            >
                              <path d="M1 12C1 12 5 4 12 4C19 4 23 12 23 12C23 12 19 20 12 20C5 20 1 12 1 12Z"></path>
                              <circle cx="12" cy="12" r="3" fill="currentColor"></circle>
                            </svg>
                            <svg
                              v-else
                              class="eye-off-svg"
                              viewBox="0 0 24 24"
                              fill="none"
                              stroke="currentColor"
                              stroke-width="2"
                              stroke-linecap="round"
                              stroke-linejoin="round"
                            >
                              <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20C5 20 1 12 1 12A18.45 18.45 0 0 1 6.06 6.06"></path>
                              <path d="M9.9 4.24A9.12 9.12 0 0 1 12 4C19 4 23 12 23 12A18.5 18.5 0 0 1 20.84 15.19"></path>
                              <circle cx="12" cy="12" r="3"></circle>
                              <line x1="2" y1="2" x2="22" y2="22"></line>
                            </svg>
                          </button>

                          <!-- 5. 删除此行叉号图标 -->
                          <button
                            class="row-action-icon-btn del-btn"
                            title="删除条件"
                            @click="removeFilterRule(currentTab, rIdx)"
                          >
                            ✕
                          </button>
                        </div>
                      </div>

                      <!-- 底部操作栏 -->
                      <div class="filter-popover-footer">
                        <button class="footer-btn add-btn" @click="addFilterRule(currentTab)">
                          <span>新增条件</span>
                        </button>

                        <div class="footer-right-actions">
                          <button class="footer-btn reset-btn" @click="resetFilterRules(currentTab)">
                            重置条件
                          </button>
                          <button class="footer-btn apply-btn" @click="applyFilterRules(currentTab)">
                            应用筛选
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="tool-group ml-auto">
                  <!-- 列显示/隐藏筛选下拉卡片 -->
                  <div class="col-visibility-wrap">
                    <button
                      class="tb-btn"
                      :title="`设置列显示状态 (当前显示 ${getDisplayedColumns(currentTab).length}/${currentTab.columns.length} 列)`"
                      @click.stop="toggleColVisibilityDropdown(currentTab)"
                    >
                      <IconBase name="eye" :size="13" />
                      <span>显示列 ({{ getDisplayedColumns(currentTab).length }}/{{ currentTab.columns.length }})</span>
                      <span class="dropdown-caret">▾</span>
                    </button>
                    <div
                      v-if="activeColVisibilityTabId === currentTab.id"
                      class="col-visibility-popover"
                      @click.stop
                    >
                      <div class="col-vis-header">
                        <span class="col-vis-title">自定义显示列</span>
                        <div class="col-vis-quick-actions">
                          <button class="col-vis-text-btn" @click="showAllColumns(currentTab)">全选</button>
                          <span class="sep">|</span>
                          <button class="col-vis-text-btn" @click="hideAllOptionalColumns(currentTab)">仅主键/核心</button>
                        </div>
                      </div>
                      <div class="col-vis-search">
                        <input
                          v-model="colVisibilityFilterText"
                          type="text"
                          class="col-vis-search-input"
                          placeholder="搜索字段名..."
                        />
                      </div>
                      <div class="col-vis-list">
                        <label
                          v-for="col in currentTab.columns.filter(c => !colVisibilityFilterText || c.toLowerCase().includes(colVisibilityFilterText.toLowerCase()))"
                          :key="col"
                          class="col-vis-item"
                          :class="{ 'is-pk': currentTab.primaryKeys.includes(col) }"
                        >
                          <input
                            type="checkbox"
                            :checked="!currentTab.hiddenColumns?.includes(col)"
                            :disabled="currentTab.primaryKeys.includes(col)"
                            @change="toggleColumnVisible(currentTab, col)"
                          />
                          <IconBase v-if="currentTab.primaryKeys.includes(col)" name="key" :size="11" class="pk-icon" title="主键列默认常显" />
                          <span class="col-name" :title="col">{{ col }}</span>
                        </label>
                      </div>
                    </div>
                  </div>

                  <!-- 新建查询 (带筛选条件) -->
                  <button
                    class="tb-btn primary"
                    :title="currentTab.filter ? `基于当前表与筛选条件 (${currentTab.filter}) 打开新建查询` : '基于当前表打开新建 SQL 查询'"
                    @click="openQueryForTable(currentTab)"
                  >
                    <IconBase name="lightning" :size="13" />
                    <span>新建查询</span>
                  </button>

                  <!-- 导出与复制 -->
                  <button
                    class="tb-btn"
                    :title="currentTab.selectedRows?.length ? `导出选中的 ${currentTab.selectedRows.length} 条数据为 CSV` : '导出当前页全部数据为 CSV'"
                    @click="exportDataAs(currentTab, 'csv')"
                  >
                    <IconBase name="download" :size="13" />
                    <span>导出 CSV{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}</span>
                  </button>
                  <button
                    class="tb-btn"
                    :title="currentTab.selectedRows?.length ? `导出选中的 ${currentTab.selectedRows.length} 条数据为 JSON 文件` : '导出当前页全部数据为 JSON 文件'"
                    @click="exportDataAs(currentTab, 'json')"
                  >
                    <IconBase name="file" :size="13" />
                    <span>导出 JSON{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}</span>
                  </button>
                  <!-- 复制 INSERT 下拉菜单 (含主键 / 不含主键) -->
                  <div class="insert-dropdown-wrap">
                    <button
                      class="tb-btn insert-dropdown-trigger"
                      :title="currentTab.selectedRows?.length ? `复制选中的 ${currentTab.selectedRows.length} 条记录 INSERT 语句` : '复制当前页全部数据 INSERT 语句'"
                      @click.stop="toggleInsertDropdown(currentTab)"
                    >
                      <IconBase name="copy" :size="13" />
                      <span>复制 INSERT{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}</span>
                      <span class="dropdown-caret">▾</span>
                    </button>
                    <div
                      v-if="activeInsertDropdownTabId === currentTab.id"
                      class="insert-dropdown-menu"
                      @click.stop
                    >
                      <button class="dropdown-item" @click="handleCopyInsert(currentTab, true)">
                        <IconBase name="key" :size="13" class="item-icon" />
                        <div class="item-text">
                          <span class="item-title">含主键 (完整备份)</span>
                          <span class="item-desc">包含所有字段与主键值，适用于备份或克隆</span>
                        </div>
                      </button>
                      <button class="dropdown-item" @click="handleCopyInsert(currentTab, false)">
                        <IconBase name="lightning" :size="13" class="item-icon" />
                        <div class="item-text">
                          <span class="item-title">不含主键 (供自增插入)</span>
                          <span class="item-desc">自动排除主键列，插入时由数据库自增生成</span>
                        </div>
                      </button>
                    </div>
                  </div>

                  <!-- 表结构切换入口 -->
                  <button
                    class="tb-btn secondary"
                    title="查看此表结构"
                    @click="openTableSchemaTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, currentTab.table)"
                  >
                    <IconBase name="table" :size="13" />
                    <span>表结构</span>
                  </button>
                </div>
              </div>

              <!-- 数据表格容器 -->
              <div class="data-grid-wrap">
                <table class="db-data-table">
                  <thead>
                    <tr>
                      <th class="col-checkbox">
                        <input
                          type="checkbox"
                          :checked="currentTab.selectedRows.length === currentTab.rows.length && currentTab.rows.length > 0"
                          @change="e => {
                            if (e.target.checked) {
                              currentTab.selectedRows = currentTab.rows.map((_, i) => i)
                            } else {
                              currentTab.selectedRows = []
                            }
                          }"
                        />
                      </th>
                      <th
                        v-for="col in getDisplayedColumns(currentTab)"
                        :key="col"
                        class="col-header resizable-th"
                        :class="{ sorted: currentTab.sortCol === col }"
                        :style="tableColWidths[`${currentTab.id}_${col}`] ? { width: tableColWidths[`${currentTab.id}_${col}`] + 'px', minWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px' } : {}"
                        @click="handleSort(currentTab, col)"
                      >
                        <span class="col-title">
                          <IconBase v-if="currentTab.primaryKeys.includes(col)" name="key" :size="11" class="pk-badge" title="主键" />
                          {{ col }}
                        </span>
                        <span v-if="currentTab.sortCol === col" class="sort-icon">
                          {{ currentTab.sortDir === 'ASC' ? '▲' : '▼' }}
                        </span>
                        <span
                          class="col-resizer"
                          title="拖拽调节列宽，双击恢复默认"
                          @click.stop
                          @mousedown.stop.prevent="startColResize($event, currentTab, col)"
                          @dblclick.stop="resetColWidth(currentTab, col)"
                        ></span>
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    <!-- 现有数据行 -->
                    <tr
                      v-for="(row, rowIdx) in currentTab.rows"
                      :key="rowIdx"
                      :class="{
                        selected: currentTab.selectedRows.includes(rowIdx),
                        'has-dirty-cells': currentTab.dirtyCells && currentTab.dirtyCells[rowIdx],
                      }"
                      @click="handleRowClick($event, currentTab, rowIdx)"
                      @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')"
                    >
                      <td class="col-checkbox" @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')">
                        <input
                          type="checkbox"
                          :checked="currentTab.selectedRows.includes(rowIdx)"
                          @click.stop="handleRowCheckboxClick($event, currentTab, rowIdx)"
                        />
                      </td>
                      <td
                        v-for="col in getDisplayedColumns(currentTab)"
                        :key="col"
                        class="cell-val"
                        :class="{ 'is-dirty': isCellDirty(currentTab, rowIdx, col) }"
                        :style="tableColWidths[`${currentTab.id}_${col}`] ? { width: tableColWidths[`${currentTab.id}_${col}`] + 'px', minWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px', maxWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px' } : {}"
                        @dblclick.stop="startCellEdit(currentTab, rowIdx, col)"
                        @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, col)"
                      >
                        <!-- 行内编辑输入状态 -->
                        <input
                          v-if="inlineEditing.tabId === currentTab.id && inlineEditing.rowIdx === rowIdx && inlineEditing.col === col"
                          :id="'inline-input-' + rowIdx + '-' + col"
                          v-model="inlineEditing.val"
                          class="inline-cell-input"
                          @click.stop
                          @blur="finishCellEdit(currentTab, true)"
                          @keydown.enter.prevent="finishCellEdit(currentTab, true)"
                          @keydown.esc.prevent="finishCellEdit(currentTab, false)"
                        />
                        <!-- 正常或已修改展示状态 -->
                        <template v-else>
                          <span v-if="getCellDisplayVal(currentTab, rowIdx, col) === null || getCellDisplayVal(currentTab, rowIdx, col) === undefined" class="null-tag">NULL</span>
                          <span v-else-if="getCellDisplayVal(currentTab, rowIdx, col) === ''" class="empty-str-tag">(空文本)</span>
                          <span
                            v-else
                            class="cell-text"
                            :title="isCellDirty(currentTab, rowIdx, col) ? `[未提交修改] 原值: ${row[col] ?? 'NULL'}` : String(row[col])"
                          >
                            {{ getCellDisplayVal(currentTab, rowIdx, col) }}
                          </span>
                          <span v-if="isCellDirty(currentTab, rowIdx, col)" class="dirty-marker" title="该单元格已修改，待提交"></span>
                          <button
                            class="cell-detail-hover-btn"
                            title="查看/编辑大文本或格式化 JSON (也可双击单元格)"
                            @click.stop="openCellDetailModal(currentTab, rowIdx, col)"
                          >
                            <IconBase name="search" :size="12" />
                          </button>
                        </template>
                      </td>
                    </tr>

                    <!-- 列表下方的新增草稿行 (Draft Rows) -->
                    <tr
                      v-for="(draftRow, dIdx) in currentTab.newDraftRows"
                      :key="draftRow._draftId"
                      class="draft-new-row"
                    >
                      <td class="col-checkbox draft-lead-col">
                        <button
                          class="del-draft-btn"
                          title="移除此未提交的新增行"
                          @click.stop="removeDraftRow(currentTab, dIdx)"
                        >
                          ✕
                        </button>
                      </td>
                      <td
                        v-for="col in getDisplayedColumns(currentTab)"
                        :key="col"
                        class="cell-val draft-cell"
                        :style="tableColWidths[`${currentTab.id}_${col}`] ? { width: tableColWidths[`${currentTab.id}_${col}`] + 'px', minWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px' } : {}"
                      >
                        <input
                          :id="'draft-input-' + dIdx + '-' + col"
                          v-model="draftRow[col]"
                          class="draft-cell-input"
                          :placeholder="currentTab.primaryKeys.includes(col) ? '(自增/主键)' : '输入值...'"
                          @keydown.enter="addNewDraftRow(currentTab)"
                        />
                      </td>
                    </tr>

                    <tr v-if="currentTab.loading">
                      <td :colspan="(getDisplayedColumns(currentTab).length || 4) + 1" class="loading-td">
                        ⏳ 正在查询数据库并加载行数据...
                      </td>
                    </tr>
                    <tr v-else-if="!currentTab.rows.length && (!currentTab.newDraftRows || !currentTab.newDraftRows.length)">
                      <td :colspan="(getDisplayedColumns(currentTab).length || 4) + 1" class="empty-td">
                        暂无符合条件的数据行 (可点击上方“新增行”添加)
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <!-- 分页与统计底栏 -->
              <div class="pane-pagination">
                <div class="page-stats">
                  总记录数: <b>{{ currentTab.totalRows }}</b> | 耗时: <b>{{ currentTab.executionMs }} ms</b>
                </div>

                <div class="page-controls">
                  <span class="page-label">每页:</span>
                  <select
                    :value="currentTab.pageSize"
                    class="page-select"
                    @change="handlePageSizeChange(currentTab, $event.target.value)"
                  >
                    <option :value="20">20 条</option>
                    <option :value="50">50 条</option>
                    <option :value="100">100 条</option>
                    <option :value="200">200 条</option>
                  </select>

                  <button
                    class="page-nav-btn"
                    :disabled="currentTab.page <= 1"
                    @click="handlePageChange(currentTab, currentTab.page - 1)"
                  >
                    ‹ 上一页
                  </button>
                  <span class="page-indicator">第 {{ currentTab.page }} 页</span>
                  <button
                    class="page-nav-btn"
                    :disabled="currentTab.page * currentTab.pageSize >= currentTab.totalRows"
                    @click="handlePageChange(currentTab, currentTab.page + 1)"
                  >
                    下一页 ›
                  </button>
                </div>
              </div>
            </div>

      <!-- 2. 单元格双击行内就地修改弹窗 -->
      <div
        v-if="currentTab?.editCellModal?.visible"
        class="db-modal-mask"
        @click.self="currentTab.editCellModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>修改字段: {{ currentTab.editCellModal.col }}</h4>
            <button class="modal-close" @click="currentTab.editCellModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <textarea
              v-model="currentTab.editCellModal.val"
              class="db-textarea"
              rows="4"
              placeholder="请输入新的单元格值..."
            ></textarea>
          </div>
          <div class="modal-footer">
            <button class="tb-btn small" @click="currentTab.editCellModal.visible = false">取消</button>
            <button class="tb-btn small primary" @click="saveCellEdit(currentTab)">保存更改</button>
          </div>
        </div>
      </div>

      <!-- 3. 新增数据行弹窗 -->
      <div
        v-if="currentTab?.insertModal?.visible"
        class="db-modal-mask"
        @click.self="currentTab.insertModal.visible = false"
      >
        <div class="db-modal-card">
          <div class="modal-header">
            <h4>在表「{{ currentTab.table }}」中插入新记录</h4>
            <button class="modal-close" @click="currentTab.insertModal.visible = false">✕</button>
          </div>
          <div class="modal-body scrollable">
            <div
              v-for="col in currentTab.columns"
              :key="col"
              class="form-row"
            >
              <label>{{ col }}</label>
              <input
                v-model="currentTab.insertModal.data[col]"
                type="text"
                class="db-input"
                :placeholder="currentTab.primaryKeys.includes(col) ? '主键 (自增列可留空)' : '输入字段值'"
              />
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="currentTab.insertModal.visible = false">取消</button>
            <button class="tb-btn primary" @click="submitInsertRow(currentTab)">提交插入</button>
          </div>
        </div>
      </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { FILTER_OPERATORS } from '../../composables/useTableData.js'

const colVisibilityFilterText = ref('')

defineProps({
  currentTab: { type: Object, required: true },
  getConnectionById: { type: Function, required: true },

  tableColWidths: { type: Object, default: () => ({}) },
  inlineEditing: { type: Object, default: () => ({ tabId: '', rowIdx: -1, col: '', val: '' }) },
  activeColVisibilityTabId: { type: String, default: '' },
  activeInsertDropdownTabId: { type: String, default: '' },
  isTimeField: { type: Function, default: () => false },

  fetchTableData: { type: Function, default: () => {} },
  addNewDraftRow: { type: Function, default: () => {} },
  removeDraftRow: { type: Function, default: () => {} },
  getPendingChangeCount: { type: Function, default: () => 0 },
  submitAllChanges: { type: Function, default: () => {} },
  discardAllChanges: { type: Function, default: () => {} },
  copySelectedRowsData: { type: Function, default: () => {} },
  openDeleteRowsModal: { type: Function, default: () => {} },

  toggleFilterPopover: { type: Function, default: () => {} },
  getActiveFilterCount: { type: Function, default: () => 0 },
  clearFilter: { type: Function, default: () => {} },
  onRuleColumnChange: { type: Function, default: () => {} },
  applyFilterRules: { type: Function, default: () => {} },
  toggleRuleDateComponent: { type: Function, default: () => {} },
  toggleRuleDatePrecision: { type: Function, default: () => {} },
  toggleRuleEnabled: { type: Function, default: () => {} },
  removeFilterRule: { type: Function, default: () => {} },
  addFilterRule: { type: Function, default: () => {} },
  resetFilterRules: { type: Function, default: () => {} },

  toggleColVisibilityDropdown: { type: Function, default: () => {} },
  getDisplayedColumns: { type: Function, default: (tab) => tab?.columns || [] },
  showAllColumns: { type: Function, default: () => {} },
  hideAllOptionalColumns: { type: Function, default: () => {} },
  toggleColumnVisible: { type: Function, default: () => {} },
  startColResize: { type: Function, default: () => {} },
  resetColWidth: { type: Function, default: () => {} },

  openQueryForTable: { type: Function, default: () => {} },
  exportDataAs: { type: Function, default: () => {} },
  toggleInsertDropdown: { type: Function, default: () => {} },
  handleCopyInsert: { type: Function, default: () => {} },
  openTableSchemaTab: { type: Function, default: () => {} },

  handleSort: { type: Function, default: () => {} },
  handleRowClick: { type: Function, default: () => {} },
  handleRowCheckboxClick: { type: Function, default: () => {} },
  openRowContextMenu: { type: Function, default: () => {} },

  startCellEdit: { type: Function, default: () => {} },
  finishCellEdit: { type: Function, default: () => {} },
  saveCellEdit: { type: Function, default: () => {} },
  submitInsertRow: { type: Function, default: () => {} },
  getCellDisplayVal: { type: Function, default: (val) => String(val ?? '') },
  isCellDirty: { type: Function, default: () => false },
  openCellDetailModal: { type: Function, default: () => {} },

  handlePageSizeChange: { type: Function, default: () => {} },
  handlePageChange: { type: Function, default: () => {} },
})

function handleToolbarWheel(e) {
  const el = e.currentTarget
  if (!el) return
  if (e.deltaY !== 0) {
    el.scrollLeft += e.deltaY
  }
}
</script>
