<!-- 表结构与索引设计器组件：负责可视化新增/设计表字段、索引定义、表引擎/字符集属性配置及 DDL 变更差量计算预览 -->
<template>
            <!-- 场景 2.5：表结构与索引设计器 Tab (type: 'table-design') -->
            <div
              class="tab-pane table-design-pane"
            >
              <!-- 顶部设计操作栏 -->
              <div class="design-toolbar">
                <div class="design-tabs-capsule">
                  <button
                    class="capsule-btn"
                    :class="{ active: currentTab.activeSubTab === 'columns' }"
                    @click="currentTab.activeSubTab = 'columns'"
                  >
                    <IconBase name="table" :size="13" />
                    <span>字段定义 ({{ currentTab.columns.length }})</span>
                  </button>
                  <button
                    class="capsule-btn"
                    :class="{ active: currentTab.activeSubTab === 'indexes' }"
                    @click="currentTab.activeSubTab = 'indexes'"
                  >
                    <IconBase name="lightning" :size="13" />
                    <span>索引管理 ({{ currentTab.indexes.length }})</span>
                  </button>
                  <button
                    class="capsule-btn"
                    :class="{ active: currentTab.activeSubTab === 'options' }"
                    @click="currentTab.activeSubTab = 'options'"
                  >
                    <IconBase name="settings" :size="13" />
                    <span>表属性</span>
                  </button>
                </div>

                <div class="design-actions ml-auto">
                  <button
                    v-if="currentTab.activeSubTab === 'columns'"
                    class="tb-btn"
                    title="在末尾追加新字段"
                    @click="addDesignColumn(currentTab)"
                  >
                    <IconBase name="plus" :size="13" />
                    <span>添加字段</span>
                  </button>
                  <button
                    v-if="currentTab.activeSubTab === 'indexes'"
                    class="tb-btn"
                    title="创建新索引"
                    @click="addDesignIndex(currentTab)"
                  >
                    <IconBase name="plus" :size="13" />
                    <span>添加索引</span>
                  </button>
                  <button
                    class="tb-btn primary"
                    title="保存表结构与属性 (Ctrl + S)"
                    :disabled="currentTab.saving"
                    @click="handleSaveDesignTab(currentTab)"
                  >
                    <IconBase name="save" :size="13" />
                    <span>保存结构 (Ctrl+S)</span>
                  </button>
                </div>
              </div>

              <!-- 主体区域 -->
              <div class="design-body scrollable">
                <!-- 1. 字段定义列表 -->
                <div v-if="currentTab.activeSubTab === 'columns'" class="design-grid-wrap">
                  <table class="design-table">
                    <thead>
                      <tr>
                        <th style="width: 44px; text-align: center;">#</th>
                        <th style="width: 100px; text-align: center;">操作</th>
                        <th style="width: 180px;">字段名 *</th>
                        <th style="width: 180px;">数据类型 *</th>
                        <th style="width: 100px;">长度/精度</th>
                        <th style="width: 65px; text-align: center;" title="主键 (PRIMARY KEY)">主键</th>
                        <th style="width: 75px; text-align: center;" title="允许存储 NULL 值">允许 NULL</th>
                        <th style="width: 65px; text-align: center;" title="自增序列 (AUTO_INCREMENT)">自增</th>
                        <th style="width: 160px;">默认值</th>
                        <th style="width: 220px;">字段注释</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(col, idx) in currentTab.columns" :key="col._id">
                        <td class="col-seq">{{ idx + 1 }}</td>
                        <td class="col-actions">
                          <div class="col-actions-wrap">
                            <button class="mini-tool-btn" title="在此行后插入" @click="addDesignColumn(currentTab, idx)">
                              <IconBase name="plus" :size="11" />
                            </button>
                            <button class="mini-tool-btn danger" title="删除该字段" @click="removeDesignColumn(currentTab, idx)">
                              <IconBase name="trash" :size="11" />
                            </button>
                            <button class="mini-tool-btn" :disabled="idx === 0" title="上移" @click="moveDesignColumnUp(currentTab, idx)">▲</button>
                            <button class="mini-tool-btn" :disabled="idx === currentTab.columns.length - 1" title="下移" @click="moveDesignColumnDown(currentTab, idx)">▼</button>
                          </div>
                        </td>
                        <td>
                          <input
                            v-model="col.name"
                            type="text"
                            class="cell-input"
                            placeholder="字段名称 (支持智能联动)"
                            @input="onDesignColumnNameChange(currentTab, col)"
                          />
                        </td>
                        <td>
                          <select
                            v-model="col.type"
                            class="cell-select"
                            @change="onDesignColTypeChange(col)"
                          >
                            <optgroup
                              v-for="group in MYSQL_TYPE_GROUPS"
                              :key="group.group"
                              :label="group.group"
                            >
                              <option
                                v-for="t in group.types"
                                :key="group.group + '_' + t.value"
                                :value="t.value"
                              >
                                {{ t.label }}
                              </option>
                            </optgroup>
                            <option
                              v-if="col.type && !ALL_KNOWN_MYSQL_TYPES.has(col.type.toUpperCase())"
                              :value="col.type"
                            >
                              {{ col.type }} (自定义类型)
                            </option>
                          </select>
                        </td>
                        <td>
                          <input v-model="col.length" type="text" class="cell-input" placeholder="如 255" />
                        </td>
                        <td style="text-align: center;">
                          <input
                            v-model="col.isPrimaryKey"
                            type="checkbox"
                            class="cell-check"
                            @change="handleDesignColPkChange(currentTab, col)"
                          />
                        </td>
                        <td style="text-align: center;">
                          <input
                            v-model="col.isNullable"
                            type="checkbox"
                            class="cell-check"
                            :disabled="col.isPrimaryKey"
                          />
                        </td>
                        <td style="text-align: center;">
                          <input
                            v-model="col.isAutoInc"
                            type="checkbox"
                            class="cell-check"
                            @change="onDesignAutoIncChange(col)"
                          />
                        </td>
                        <td>
                          <input v-model="col.defaultVal" type="text" class="cell-input" placeholder="如 NULL 或 0" />
                        </td>
                        <td>
                          <input v-model="col.comment" type="text" class="cell-input" placeholder="说明注释" />
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 2. 索引管理 -->
                <div v-if="currentTab.activeSubTab === 'indexes'" class="design-grid-wrap">
                  <div v-if="!currentTab.indexes.length" class="design-empty-hint">
                    暂无索引，请点击上方「添加索引」建立单列或多列联合索引。
                  </div>
                  <table v-else class="design-table">
                    <thead>
                      <tr>
                        <th style="width: 44px; text-align: center;">#</th>
                        <th style="width: 60px; text-align: center;">操作</th>
                        <th style="width: 180px;">索引名称 *</th>
                        <th style="width: 130px;">索引类型 *</th>
                        <th style="width: 300px;">包含字段 (按序组合) *</th>
                        <th style="width: 100px;">方法</th>
                        <th style="width: 240px;">说明注释</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(idxItem, idxIndex) in currentTab.indexes" :key="idxItem._id">
                        <td class="col-seq">{{ idxIndex + 1 }}</td>
                        <td class="col-actions">
                          <div class="col-actions-wrap">
                            <button
                              class="mini-tool-btn danger"
                              :disabled="idxItem.type === 'PRIMARY' || idxItem.name === 'PRIMARY'"
                              title="删除该索引"
                              @click="removeDesignIndex(currentTab, idxIndex)"
                            >
                              <IconBase name="trash" :size="11" />
                            </button>
                          </div>
                        </td>
                        <td>
                          <input
                            v-model="idxItem.name"
                            type="text"
                            class="cell-input"
                            :disabled="idxItem.type === 'PRIMARY' || idxItem.name === 'PRIMARY'"
                            placeholder="如 idx_user_id"
                          />
                        </td>
                        <td>
                          <select
                            v-model="idxItem.type"
                            class="cell-select"
                            :disabled="idxItem.type === 'PRIMARY' || idxItem.name === 'PRIMARY'"
                          >
                            <option value="INDEX">NORMAL (普通)</option>
                            <option value="UNIQUE">UNIQUE (唯一)</option>
                            <option value="FULLTEXT">FULLTEXT (全文)</option>
                            <option v-if="idxItem.type === 'PRIMARY'" value="PRIMARY">PRIMARY (主键)</option>
                          </select>
                        </td>
                        <td class="col-idx-columns">
                          <div class="idx-cols-summary">
                            <div v-if="(idxItem.columns || []).length" class="idx-selected-tags">
                              <span
                                v-for="(colName, cOrder) in idxItem.columns"
                                :key="colName"
                                class="idx-selected-chip"
                                :title="`第 ${cOrder + 1} 顺序列: ${colName}`"
                              >
                                <span class="chip-order">{{ cOrder + 1 }}</span>
                                <span class="chip-name">{{ colName }}</span>
                                <span
                                  class="chip-remove"
                                  title="移除该字段"
                                  @click.stop="toggleIndexColumnSelection(idxItem, colName)"
                                >✕</span>
                              </span>
                            </div>
                            <span v-else class="idx-empty-hint">未选择任何字段</span>

                            <button
                              type="button"
                              class="idx-picker-trigger-btn"
                              :class="{ 'is-empty': !(idxItem.columns || []).length }"
                              title="点击勾选或搜索包含字段"
                              @click.stop="openIndexColPicker(idxItem, $event)"
                            >
                              <IconBase name="settings" :size="12" class="trigger-icon" />
                              <span class="trigger-text">{{ (idxItem.columns || []).length ? '配置字段' : '选择字段' }}</span>
                              <span class="badge-count">{{ (idxItem.columns || []).length }}/{{ currentTab.columns.length }}</span>
                            </button>
                          </div>
                        </td>
                        <td class="col-method">
                          <select v-model="idxItem.method" class="cell-select">
                            <option value="BTREE">BTREE</option>
                            <option value="HASH">HASH</option>
                          </select>
                        </td>
                        <td class="col-idx-comment">
                          <input v-model="idxItem.comment" type="text" class="cell-input" placeholder="索引说明注释" />
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 3. 表属性面板 (与保存弹窗保持一致) -->
                <div v-if="currentTab.activeSubTab === 'options'" class="design-options-form">
                  <div class="design-modal-options-section design-options-pane-card">
                    <div class="section-badge-title">
                      <IconBase name="package" :size="13" />
                      <span>表基本信息与属性设置</span>
                    </div>
                    <div class="save-options-grid">
                      <div class="modal-form-item col-span-2">
                        <label class="modal-form-lbl">
                          数据表名 (Table Name) <span class="required-star">*</span>
                        </label>
                        <input
                          v-model="currentTab.table"
                          type="text"
                          class="db-input"
                          :placeholder="currentTab.isNew ? '请输入表名，如 sys_user (建议英文或下划线)' : '数据表名称'"
                        />
                      </div>

                      <div class="modal-form-item">
                        <label class="modal-form-lbl">存储引擎 (Engine)</label>
                        <select
                          v-model="currentTab.options.engine"
                          class="db-input"
                        >
                          <option v-for="eng in MYSQL_ENGINES" :key="eng" :value="eng">{{ eng }}</option>
                        </select>
                      </div>

                      <div class="modal-form-item">
                        <label class="modal-form-lbl">字符集 (Charset)</label>
                        <select
                          v-model="currentTab.options.charset"
                          class="db-input"
                          @change="onDesignCharsetChange(currentTab)"
                        >
                          <option value="utf8mb4">utf8mb4 (推荐，支持完整 Emoji 与所有 Unicode)</option>
                          <option value="utf8">utf8 (标准 UTF-8)</option>
                          <option value="latin1">latin1</option>
                          <option value="gbk">gbk (中文 GBK)</option>
                        </select>
                      </div>

                      <div class="modal-form-item">
                        <label class="modal-form-lbl">排序规则 (Collation)</label>
                        <select
                          v-model="currentTab.options.collation"
                          class="db-input"
                        >
                          <option value="utf8mb4_general_ci">utf8mb4_general_ci (通用大小写不敏感)</option>
                          <option value="utf8mb4_unicode_ci">utf8mb4_unicode_ci (国际化标准排序)</option>
                          <option value="utf8mb4_bin">utf8mb4_bin (二进制大小写敏感)</option>
                          <option value="utf8mb4_0900_ai_ci">utf8mb4_0900_ai_ci (MySQL 8.0 默认推荐)</option>
                          <option value="utf8_general_ci">utf8_general_ci</option>
                          <option value="latin1_swedish_ci">latin1_swedish_ci</option>
                          <option value="gbk_chinese_ci">gbk_chinese_ci</option>
                        </select>
                      </div>

                      <div class="modal-form-item col-span-2">
                        <label class="modal-form-lbl">表注释说明 (Comment)</label>
                        <input
                          v-model="currentTab.options.comment"
                          type="text"
                          class="db-input"
                          placeholder="请输入数据表的业务用途注释说明..."
                        />
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- 保存表结构弹窗 (表名、表属性设置与 DDL 预览) -->
              <div
                v-if="currentTab.previewModal?.visible"
                class="db-modal-mask"
                @click.self="currentTab.previewModal.visible = false"
              >
                <div class="db-modal-card preview-sql-modal-card design-save-modal-card">
                  <div class="modal-header">
                    <h4>{{ currentTab.isNew ? '新建表 - 保存结构与属性' : '保存表结构与属性变更' }}</h4>
                    <button class="modal-close" @click="currentTab.previewModal.visible = false">✕</button>
                  </div>
                  <div class="modal-body design-save-modal-body">
                    <!-- 表基本信息与属性配置 -->
                    <div class="design-modal-options-section">
                      <div class="section-badge-title">
                        <IconBase name="package" :size="13" />
                        <span>表基本信息与属性设置</span>
                      </div>
                      <div class="save-options-grid">
                        <div class="modal-form-item col-span-2">
                          <label class="modal-form-lbl">
                            数据表名 (Table Name) <span class="required-star">*</span>
                          </label>
                          <input
                            v-model="currentTab.table"
                            type="text"
                            class="db-input"
                            :placeholder="currentTab.isNew ? '请输入表名，如 sys_user (建议英文或下划线)' : '数据表名称'"
                            @input="refreshDesignModalSql(currentTab)"
                          />
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">存储引擎 (Engine)</label>
                          <select
                            v-model="currentTab.options.engine"
                            class="db-input"
                            @change="refreshDesignModalSql(currentTab)"
                          >
                            <option v-for="eng in MYSQL_ENGINES" :key="eng" :value="eng">{{ eng }}</option>
                          </select>
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">字符集 (Charset)</label>
                          <select
                            v-model="currentTab.options.charset"
                            class="db-input"
                            @change="onDesignCharsetChange(currentTab)"
                          >
                            <option value="utf8mb4">utf8mb4 (推荐，支持完整 Emoji 与所有 Unicode)</option>
                            <option value="utf8">utf8 (标准 UTF-8)</option>
                            <option value="latin1">latin1</option>
                            <option value="gbk">gbk (中文 GBK)</option>
                          </select>
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">排序规则 (Collation)</label>
                          <select
                            v-model="currentTab.options.collation"
                            class="db-input"
                            @change="refreshDesignModalSql(currentTab)"
                          >
                            <option value="utf8mb4_general_ci">utf8mb4_general_ci (通用大小写不敏感)</option>
                            <option value="utf8mb4_unicode_ci">utf8mb4_unicode_ci (国际化标准排序)</option>
                            <option value="utf8mb4_bin">utf8mb4_bin (二进制大小写敏感)</option>
                            <option value="utf8mb4_0900_ai_ci">utf8mb4_0900_ai_ci (MySQL 8.0 默认推荐)</option>
                            <option value="utf8_general_ci">utf8_general_ci</option>
                            <option value="latin1_swedish_ci">latin1_swedish_ci</option>
                            <option value="gbk_chinese_ci">gbk_chinese_ci</option>
                          </select>
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">表注释说明 (Comment)</label>
                          <input
                            v-model="currentTab.options.comment"
                            type="text"
                            class="db-input"
                            placeholder="请输入数据表的业务用途注释说明..."
                            @input="refreshDesignModalSql(currentTab)"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- DDL 变更预览区域 -->
                    <div class="design-modal-sql-section">
                      <div class="sql-preview-tip">
                        即将向数据库「<b>{{ currentTab.database }}</b>」执行以下 <b>{{ currentTab.previewModal.sqlList.length }}</b> 条 DDL 变更语句：
                      </div>
                      <div class="sql-preview-code-box">
                        <pre><code>{{ currentTab.previewModal.sqlText || '-- 暂无待执行变更 --' }}</code></pre>
                      </div>
                    </div>
                  </div>
                  <div class="modal-footer">
                    <button
                      class="tb-btn"
                      :disabled="!currentTab.previewModal.sqlText"
                      @click="copy(currentTab.previewModal.sqlText); showToast('已复制待执行 DDL', 'success')"
                    >
                      <IconBase name="copy" :size="13" />
                      <span>复制 SQL</span>
                    </button>
                    <button class="tb-btn" @click="currentTab.previewModal.visible = false">取消</button>
                    <button
                      class="tb-btn primary"
                      :disabled="currentTab.saving"
                      @click="confirmExecuteDesignSql(currentTab)"
                    >
                      <IconBase v-if="!currentTab.saving" name="lightning" :size="13" />
                      <span>{{ currentTab.saving ? '执行中...' : '确认保存 / 执行' }}</span>
                    </button>
                  </div>
                </div>
              </div>
            </div>

    <!-- 索引包含字段浮动选择器 (Teleport 挂载到 body) -->
    <Teleport to="body">
      <div
        v-if="colPickerState.visible && colPickerState.idxItem"
        class="idx-picker-popover-mask"
        @click="closeColPicker"
      >
        <div
          class="idx-picker-popover-card"
          :style="{ left: colPickerState.x + 'px', top: colPickerState.y + 'px' }"
          @click.stop
        >
          <div class="popover-header">
            <div class="popover-title">
              <IconBase name="lightning" :size="13" class="popover-icon" />
              <span>配置索引包含字段</span>
              <span class="idx-target-name">[{{ colPickerState.idxItem.name || '未命名索引' }}]</span>
            </div>
            <button class="popover-close-btn" title="关闭" @click="closeColPicker">✕</button>
          </div>

          <div class="popover-search-bar">
            <input
              ref="pickerSearchInputRef"
              v-model="colPickerState.search"
              type="text"
              class="popover-search-input"
              placeholder="搜索字段名 / 类型 / 说明..."
            />
            <span v-if="colPickerState.search" class="clear-search-btn" title="清空搜索" @click="colPickerState.search = ''">✕</span>
          </div>

          <div class="popover-toolbar">
            <span class="selected-status">
              已选 <strong>{{ (colPickerState.idxItem.columns || []).length }}</strong> / {{ currentTab.columns.length }} 列
            </span>
            <div class="toolbar-actions">
              <button type="button" class="btn-text" @click="selectAllColumnsForCurrentIndex">全选</button>
              <button type="button" class="btn-text" @click="clearColumnsForCurrentIndex">清空</button>
            </div>
          </div>

          <div class="popover-col-list">
            <div v-if="!filteredColumnsForPicker.length" class="empty-col-hint">
              未找到与「{{ colPickerState.search }}」匹配的字段
            </div>
            <div
              v-for="col in filteredColumnsForPicker"
              :key="col.name"
              class="col-option-item"
              :class="{ selected: isColSelected(col.name) }"
              @click="toggleIndexColumnSelection(colPickerState.idxItem, col.name)"
            >
              <div class="col-checkbox">
                <input
                  type="checkbox"
                  :checked="isColSelected(col.name)"
                  @click.stop="toggleIndexColumnSelection(colPickerState.idxItem, col.name)"
                />
              </div>
              <div class="col-info">
                <div class="col-name-row">
                  <span class="col-name">{{ col.name }}</span>
                  <span v-if="col.isPrimaryKey" class="col-pk-badge">PK</span>
                  <span v-if="isColSelected(col.name)" class="col-order-badge">
                    #{{ getColOrder(col.name) }}
                  </span>
                </div>
                <div class="col-meta-row">
                  <span class="col-type">{{ col.type }}{{ col.length ? `(${col.length})` : '' }}</span>
                  <span v-if="col.comment" class="col-comment" :title="col.comment">{{ col.comment }}</span>
                </div>
              </div>
            </div>
          </div>

          <div class="popover-footer">
            <div class="footer-tip">提示: 勾选顺序决定联合索引字段顺序</div>
            <button class="tb-btn primary sm" @click="closeColPicker">完成</button>
          </div>
        </div>
      </div>
    </Teleport>
</template>

<script setup>
import { ref, reactive, computed, nextTick } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { MYSQL_TYPE_GROUPS, MYSQL_ENGINES, ALL_KNOWN_MYSQL_TYPES } from '../../composables/useTableDesigner.js'

const props = defineProps({
  currentTab: { type: Object, required: true },
  addDesignColumn: { type: Function, default: () => {} },
  removeDesignColumn: { type: Function, default: () => {} },
  moveDesignColumnUp: { type: Function, default: () => {} },
  moveDesignColumnDown: { type: Function, default: () => {} },
  addDesignIndex: { type: Function, default: () => {} },
  removeDesignIndex: { type: Function, default: () => {} },
  toggleIndexColumnSelection: { type: Function, default: () => {} },
  handleSaveDesignTab: { type: Function, default: () => {} },
  onDesignColumnNameChange: { type: Function, default: () => {} },
  onDesignColTypeChange: { type: Function, default: () => {} },
  handleDesignColPkChange: { type: Function, default: () => {} },
  onDesignAutoIncChange: { type: Function, default: () => {} },
  onDesignCharsetChange: { type: Function, default: () => {} },
  refreshDesignModalSql: { type: Function, default: () => {} },
  confirmExecuteDesignSql: { type: Function, default: () => {} },
  copy: { type: Function, default: () => {} },
  showToast: { type: Function, default: () => {} },
})

const colPickerState = reactive({
  visible: false,
  idxItem: null,
  search: '',
  x: 0,
  y: 0,
})

const pickerSearchInputRef = ref(null)

function openIndexColPicker(idxItem, e) {
  colPickerState.idxItem = idxItem
  colPickerState.search = ''

  const triggerEl = e?.currentTarget || e?.target
  const rect = triggerEl?.getBoundingClientRect ? triggerEl.getBoundingClientRect() : { left: 200, bottom: 200, top: 150 }

  const popoverWidth = 320
  const popoverHeight = 360

  let left = rect.left
  let top = rect.bottom + 6

  if (typeof window !== 'undefined') {
    if (left + popoverWidth > window.innerWidth - 16) {
      left = window.innerWidth - popoverWidth - 16
    }
    if (left < 16) left = 16

    if (top + popoverHeight > window.innerHeight - 16) {
      top = Math.max(16, rect.top - popoverHeight - 6)
    }
  }

  colPickerState.x = Math.max(10, Math.round(left))
  colPickerState.y = Math.max(10, Math.round(top))
  colPickerState.visible = true

  nextTick(() => {
    pickerSearchInputRef.value?.focus()
  })
}

function closeColPicker() {
  colPickerState.visible = false
  colPickerState.idxItem = null
}

const filteredColumnsForPicker = computed(() => {
  if (!props.currentTab || !props.currentTab.columns) return []
  const q = (colPickerState.search || '').trim().toLowerCase()
  if (!q) return props.currentTab.columns
  return props.currentTab.columns.filter(col => {
    return (
      (col.name || '').toLowerCase().includes(q) ||
      (col.type || '').toLowerCase().includes(q) ||
      (col.comment || '').toLowerCase().includes(q)
    )
  })
})

function isColSelected(colName) {
  if (!colPickerState.idxItem || !colPickerState.idxItem.columns) return false
  return colPickerState.idxItem.columns.includes(colName)
}

function getColOrder(colName) {
  if (!colPickerState.idxItem || !colPickerState.idxItem.columns) return 0
  return colPickerState.idxItem.columns.indexOf(colName) + 1
}

function selectAllColumnsForCurrentIndex() {
  if (!colPickerState.idxItem || !props.currentTab?.columns) return
  colPickerState.idxItem.columns = props.currentTab.columns.map(c => c.name)
}

function clearColumnsForCurrentIndex() {
  if (!colPickerState.idxItem) return
  colPickerState.idxItem.columns = []
}
</script>
