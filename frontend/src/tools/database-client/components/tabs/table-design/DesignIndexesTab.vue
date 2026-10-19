<!-- 表设计器索引管理面板组件：负责单列/多列联合索引定义、索引算法选择与字段勾选浮层交互 -->
<script setup>
import { ref, reactive, computed, nextTick } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  currentTab: {
    type: Object,
    required: true,
  },
  removeDesignIndex: {
    type: Function,
    required: true,
  },
  toggleIndexColumnSelection: {
    type: Function,
    required: true,
  },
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

<template>
  <div class="design-grid-wrap">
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
                type="button"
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
                  >
                    <IconBase name="close" :size="9" />
                  </span>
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
            <button class="popover-close-btn" title="关闭" type="button" @click="closeColPicker">
              <IconBase name="close" :size="13" />
            </button>
          </div>

          <div class="popover-search-bar">
            <input
              ref="pickerSearchInputRef"
              v-model="colPickerState.search"
              type="text"
              class="popover-search-input"
              placeholder="搜索字段名 / 类型 / 说明..."
            />
            <span
              v-if="colPickerState.search"
              class="clear-search-btn"
              title="清空搜索"
              @click="colPickerState.search = ''"
            >
              <IconBase name="close" :size="10" />
            </span>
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
            <button class="tb-btn primary sm" type="button" @click="closeColPicker">完成</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
