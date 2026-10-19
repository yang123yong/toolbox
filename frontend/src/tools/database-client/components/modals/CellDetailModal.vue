<!-- 单元格详情弹窗：负责长文本大视窗查看与编辑、JSON 智能格式化/压缩、空值置位与暂存修改 -->
<script setup>
import { reactive } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  copy: { type: Function, default: null },
  showToast: { type: Function, default: null },
})

const emit = defineEmits(['save'])

const fallbackToast = useToast()
const fallbackClipboard = useClipboard()

const showToast = props.showToast || fallbackToast.showToast
const copy = props.copy || fallbackClipboard.copy

const modal = reactive({
  visible: false,
  tab: null,
  rowIdx: -1,
  col: '',
  val: '',
  isNull: false,
  isValidJson: false,
  originalVal: null,
})

function checkCellJsonValidity(text) {
  if (!text || typeof text !== 'string') return false
  const trimmed = text.trim()
  if (!trimmed.startsWith('{') && !trimmed.startsWith('[')) return false
  try {
    JSON.parse(trimmed)
    return true
  } catch {
    return false
  }
}

function open(arg1, arg2, arg3, arg4) {
  let tab, rowIdx, col, initialVal
  if (typeof arg1 === 'object' && arg1 !== null && ('tab' in arg1 || 'col' in arg1)) {
    tab = arg1.tab
    rowIdx = arg1.rowIdx
    col = arg1.col
    initialVal = arg1.val
  } else {
    tab = arg1
    if (typeof arg2 === 'number') {
      rowIdx = arg2
      col = arg3
      initialVal = arg4
    } else {
      col = arg2
      rowIdx = arg3
      initialVal = arg4
    }
  }

  if (!tab || rowIdx === undefined || rowIdx === null || rowIdx < 0 || !col) return

  let curVal
  if (initialVal !== undefined) {
    curVal = initialVal
  } else if (tab.dirtyCells?.[rowIdx] && tab.dirtyCells[rowIdx][col] !== undefined) {
    curVal = tab.dirtyCells[rowIdx][col]
  } else if (tab.rows?.[rowIdx]) {
    curVal = tab.rows[rowIdx][col]
  } else {
    const draftIdx = rowIdx - (tab.rows?.length || 0)
    if (tab.newDraftRows?.[draftIdx]) {
      curVal = tab.newDraftRows[draftIdx][col]
    }
  }

  modal.tab = tab
  modal.rowIdx = rowIdx
  modal.col = col
  modal.originalVal = curVal
  modal.isNull = curVal === null || curVal === undefined
  modal.val = modal.isNull ? '' : String(curVal)
  modal.isValidJson = !modal.isNull && checkCellJsonValidity(modal.val)
  modal.visible = true
}

function onCellDetailInput() {
  modal.isNull = false
  modal.isValidJson = checkCellJsonValidity(modal.val)
}

function setCellDetailNull() {
  modal.isNull = true
  modal.val = ''
  modal.isValidJson = false
}

function setCellDetailEmptyStr() {
  modal.isNull = false
  modal.val = ''
  modal.isValidJson = false
}

function formatCellDetailJson() {
  try {
    const parsed = JSON.parse(modal.val)
    modal.val = JSON.stringify(parsed, null, 2)
    modal.isValidJson = true
    showToast('JSON 已成功格式化', 'success')
  } catch (err) {
    showToast('当前文本不是有效的 JSON，无法格式化', 'warning')
  }
}

function minifyCellDetailJson() {
  try {
    const parsed = JSON.parse(modal.val)
    modal.val = JSON.stringify(parsed)
    modal.isValidJson = true
    showToast('JSON 已压缩为单行', 'success')
  } catch (err) {
    showToast('当前文本不是有效的 JSON，无法压缩', 'warning')
  }
}

function copyCellDetailContent() {
  if (modal.isNull) {
    copy('NULL')
    showToast('已复制 NULL 到剪贴板', 'success')
  } else {
    copy(modal.val)
    showToast('已复制内容到剪贴板', 'success')
  }
}

function applyCellDetailModal() {
  const { tab, rowIdx, col, isNull, val } = modal
  if (!tab || rowIdx < 0 || !col) return

  const finalVal = isNull ? null : val
  if (!tab.dirtyCells) {
    tab.dirtyCells = {}
  }
  if (!tab.dirtyCells[rowIdx]) {
    tab.dirtyCells[rowIdx] = {}
  }
  tab.dirtyCells[rowIdx][col] = finalVal

  if (tab.rows?.[rowIdx]) {
    tab.rows[rowIdx][col] = finalVal
  } else {
    const draftIdx = rowIdx - (tab.rows?.length || 0)
    if (tab.newDraftRows?.[draftIdx]) {
      tab.newDraftRows[draftIdx][col] = finalVal
    }
  }

  emit('save', { tab, col, rowIdx, val: finalVal })
  showToast(`已暂存第 ${rowIdx + 1} 行「${col}」的修改`, 'success')
  modal.visible = false
}

defineExpose({
  open,
  close: () => { modal.visible = false },
})
</script>

<template>
  <div
    v-if="modal.visible"
    class="db-modal-mask"
    @click.self="modal.visible = false"
  >
    <div class="db-modal-card large cell-detail-modal-card">
      <div class="modal-header">
        <div class="header-title-wrap">
          <h4 style="display: inline-flex; align-items: center; gap: 6px;">
            <IconBase name="search" :size="15" />
            <span>单元格详情: <code>{{ modal.col }}</code> (第 {{ modal.rowIdx + 1 }} 行)</span>
          </h4>
          <span class="cell-status-tag" :class="modal.isNull ? 'null-status' : 'val-status'">
            {{ modal.isNull ? 'NULL (空值)' : `${modal.val.length} 字符` }}
          </span>
          <span v-if="modal.isValidJson" class="cell-status-tag json-status">合法 JSON</span>
        </div>
        <button class="modal-close" @click="modal.visible = false">
          <IconBase name="close" :size="14" />
        </button>
      </div>
      <div class="cell-detail-toolbar">
        <button class="tb-btn small" title="格式化多行 JSON 缩进" :disabled="modal.isNull" @click="formatCellDetailJson">
          <IconBase name="sparkle" :size="12" />
          <span>格式化 JSON</span>
        </button>
        <button class="tb-btn small" title="压缩为单行 JSON" :disabled="modal.isNull" @click="minifyCellDetailJson">
          <IconBase name="package" :size="12" />
          <span>压缩 JSON</span>
        </button>
        <button class="tb-btn small" title="设为数据库 NULL 空值" @click="setCellDetailNull">
          ∅ 设为 NULL
        </button>
        <button class="tb-btn small" title="设为空文本字符串" @click="setCellDetailEmptyStr">
          ＂＂ 设为空文本 ("")
        </button>
        <button class="tb-btn small ml-auto" title="复制当前文本内容" @click="copyCellDetailContent">
          <IconBase name="copy" :size="12" />
          <span>复制全文</span>
        </button>
      </div>
      <div class="modal-body">
        <div v-if="modal.isNull" class="null-cell-notice">
          当前单元格为 <b>NULL</b> 空值。若要录入数据，请在下方点击「设为空文本」或直接输入。
        </div>
        <textarea
          v-model="modal.val"
          class="cell-detail-textarea"
          :class="{ 'is-null-area': modal.isNull }"
          placeholder="请输入单元格内容..."
          @input="onCellDetailInput"
        ></textarea>
      </div>
      <div class="modal-footer">
        <button class="tb-btn" @click="modal.visible = false">取消</button>
        <button class="tb-btn primary" @click="applyCellDetailModal">应用更改</button>
      </div>
    </div>
  </div>
</template>
