<!-- Redis 键数据详情与结构化编辑器视图：支持 String、Hash、List、Set、ZSet、Stream 的可视化编辑与防截断保存 -->
<script setup>
import JsonTreeNode from '../../JsonTreeNode.vue'
import IconBase from '@/components/IconBase.vue'
import KeyMetaToolbar from './KeyMetaToolbar.vue'
import KeySubFormatBar from './KeySubFormatBar.vue'

const props = defineProps({
  activeKeyName: { type: String, required: true },
  activeKeyDetail: { type: Object, required: true },
  isSaving: { type: Boolean, default: false },
  isReloading: { type: Boolean, default: false },

  // 数据格式与状态
  copy: { type: Function, required: true },
  selectKey: { type: Function, required: true },
  refreshActiveKey: { type: Function, default: null },
  deleteKey: { type: Function, required: true },
  updateTtl: { type: Function, required: true },
  executeRename: { type: Function, required: true },
  saveActiveKey: { type: Function, required: true },
  formatJsonValue: { type: Function, required: true },
  compactJsonValue: { type: Function, required: true },
  toggleJsonPath: { type: Function, required: true },
  expandAllJson: { type: Function, required: true },
  collapseAllJson: { type: Function, required: true },
  parsedJsonObject: { type: [Object, Array, null], default: null },
  jsonValidateState: { type: [Object, null], default: null },
})

// 双向绑定的 refs/reactives
const editingKeyName = defineModel('editingKeyName', { type: String, default: '' })
const editTtlVal = defineModel('editTtlVal', { type: Number, default: -1 })
const stringFormat = defineModel('stringFormat', { type: String, default: 'Text' })
const stringEditValue = defineModel('stringEditValue', { type: String, default: '' })
const stringHexView = defineModel('stringHexView', { type: String, default: '' })
const stringBase64View = defineModel('stringBase64View', { type: String, default: '' })
const jsonViewMode = defineModel('jsonViewMode', { type: String, default: 'tree' })
const jsonCollapsedPaths = defineModel('jsonCollapsedPaths', { type: Object, required: true })

const hashFilter = defineModel('hashFilter', { type: String, default: '' })
const hashFields = defineModel('hashFields', { type: Array, default: () => [] })
const newHashField = defineModel('newHashField', { type: Object, required: true })
const filteredHashFields = defineModel('filteredHashFields', { type: Array, default: () => [] })

const listItems = defineModel('listItems', { type: Array, default: () => [] })
const newListItem = defineModel('newListItem', { type: String, default: '' })

const setMembers = defineModel('setMembers', { type: Array, default: () => [] })
const newSetMember = defineModel('newSetMember', { type: String, default: '' })

const zsetMembers = defineModel('zsetMembers', { type: Array, default: () => [] })
const newZSet = defineModel('newZSet', { type: Object, required: true })

const streamEntries = defineModel('streamEntries', { type: Array, default: () => [] })
</script>

<template>
  <div class="ardm-key-viewport">
    <!-- Key 头部工具栏 -->
    <KeyMetaToolbar
      v-model:editing-key-name="editingKeyName"
      v-model:edit-ttl-val="editTtlVal"
      :active-key-detail="activeKeyDetail"
      :active-key-name="activeKeyName"
      :is-reloading="isReloading"
      :string-edit-value="stringEditValue"
      @execute-rename="executeRename"
      @update-ttl="updateTtl"
      @delete-key="deleteKey"
      @refresh-key="refreshActiveKey ? refreshActiveKey(activeKeyName) : selectKey(activeKeyName)"
      @copy-raw="copy(stringEditValue || JSON.stringify(activeKeyDetail.value), '已复制原始数据')"
    />

    <!-- 子工具栏 (格式切换、JSON 专属美化压缩、大小标识、复制) -->
    <KeySubFormatBar
      v-model:string-format="stringFormat"
      v-model:json-view-mode="jsonViewMode"
      :active-key-detail="activeKeyDetail"
      :parsed-json-object="parsedJsonObject"
      :json-validate-state="jsonValidateState"
      @expand-all-json="expandAllJson"
      @collapse-all-json="collapseAllJson"
      @format-json="formatJsonValue"
      @compact-json="compactJsonValue"
      @copy-content="copy(stringEditValue || JSON.stringify(activeKeyDetail.value, null, 2), '已复制内容')"
    />

    <!-- 编辑器主体内容 -->
    <div class="ardm-editor-canvas">
      <!-- 1. String -->
      <div v-if="activeKeyDetail.type === 'string'" class="editor-string-wrapper">
        <!-- JSON 树状交互视图 -->
        <div
          v-if="stringFormat === 'JSON' && jsonViewMode === 'tree' && parsedJsonObject !== null"
          class="json-tree-container"
        >
          <JsonTreeNode
            :value="parsedJsonObject"
            :collapsed-paths="jsonCollapsedPaths"
            path="$"
            @toggle-path="toggleJsonPath"
            @copy="copy($event, '已复制到剪贴板')"
          />
        </div>

        <!-- JSON 语法异常错误回退引导 -->
        <div
          v-else-if="stringFormat === 'JSON' && jsonViewMode === 'tree' && parsedJsonObject === null"
          class="json-error-fallback"
        >
          <div class="json-err-title">
            <IconBase name="alert" :size="14" />
            <span>当前内容无法解析为有效的 JSON 树</span>
          </div>
          <div class="json-err-desc font-mono">{{ jsonValidateState?.error || 'JSON 语法错误' }}</div>
          <button class="btn-switch-code" type="button" @click="jsonViewMode = 'code'">切换至 Code 视图排查修改</button>
        </div>

        <!-- 常规文本/代码编辑器 -->
        <textarea
          v-else-if="stringFormat === 'Text' || stringFormat === 'JSON'"
          v-model="stringEditValue"
          class="ardm-textarea font-mono"
          spellcheck="false"
        ></textarea>
        <textarea
          v-else-if="stringFormat === 'Hex'"
          v-model="stringHexView"
          class="ardm-textarea font-mono"
          spellcheck="false"
        ></textarea>
        <textarea
          v-else-if="stringFormat === 'Base64'"
          v-model="stringBase64View"
          class="ardm-textarea font-mono"
          spellcheck="false"
        ></textarea>
      </div>

      <!-- 2. Hash -->
      <div v-else-if="activeKeyDetail.type === 'hash'" class="editor-table-wrapper">
        <div class="table-action-row">
          <input v-model="hashFilter" placeholder="过滤字段 (Field/Value)..." class="table-filter-input font-mono" />
          <input v-model="newHashField.field" placeholder="新增字段 Field" class="table-add-input font-mono" />
          <input v-model="newHashField.value" placeholder="新增值 Value" class="table-add-input font-mono" />
          <button
            class="btn-table-add"
            type="button"
            @click="() => { if (newHashField.field.trim()) { hashFields.push({ field: newHashField.field.trim(), value: newHashField.value }); newHashField.field = ''; newHashField.value = ''; } }"
          >
            <IconBase name="plus" :size="12" />
            <span>添加字段</span>
          </button>
        </div>
        <div class="ardm-table-scroll">
          <table class="ardm-data-table">
            <thead>
              <tr><th style="width: 35%">Field</th><th>Value</th><th style="width: 50px"></th></tr>
            </thead>
            <tbody>
              <tr v-for="(item, idx) in filteredHashFields" :key="idx">
                <td><input v-model="item.field" class="cell-inp font-mono" /></td>
                <td><input v-model="item.value" class="cell-inp font-mono" /></td>
                <td style="text-align: center">
                  <button class="btn-cell-del" title="删除字段" @click="hashFields = hashFields.filter(f => f !== item)">
                    <IconBase name="close" :size="11" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 3. List -->
      <div v-else-if="activeKeyDetail.type === 'list'" class="editor-table-wrapper">
        <div class="table-action-row">
          <input v-model="newListItem" placeholder="输入待压入的列表元素值..." class="table-add-input font-mono" style="flex: 1" />
          <button class="btn-table-add" type="button" @click="() => { if (newListItem) { listItems.unshift(newListItem); newListItem = ''; } }">LPush (头部)</button>
          <button class="btn-table-add" type="button" @click="() => { if (newListItem) { listItems.push(newListItem); newListItem = ''; } }">RPush (尾部)</button>
        </div>
        <div class="ardm-table-scroll">
          <table class="ardm-data-table">
            <thead>
              <tr><th style="width: 80px">Index</th><th>Value</th><th style="width: 50px"></th></tr>
            </thead>
            <tbody>
              <tr v-for="(val, idx) in listItems" :key="idx">
                <td class="font-mono text-dim">#{{ idx }}</td>
                <td><input v-model="listItems[idx]" class="cell-inp font-mono" /></td>
                <td style="text-align: center">
                  <button class="btn-cell-del" title="删除元素" @click="listItems.splice(idx, 1)">
                    <IconBase name="close" :size="11" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 4. Set -->
      <div v-else-if="activeKeyDetail.type === 'set'" class="editor-table-wrapper">
        <div class="table-action-row">
          <input v-model="newSetMember" placeholder="输入待添加的集合成员 Member..." class="table-add-input font-mono" style="flex: 1" />
          <button
            class="btn-table-add"
            type="button"
            @click="() => { if (newSetMember && !setMembers.includes(newSetMember)) { setMembers.push(newSetMember); newSetMember = ''; } }"
          >
            <IconBase name="plus" :size="12" />
            <span>添加 Member</span>
          </button>
        </div>
        <div class="ardm-table-scroll">
          <table class="ardm-data-table">
            <thead>
              <tr><th>Member</th><th style="width: 50px"></th></tr>
            </thead>
            <tbody>
              <tr v-for="(m, idx) in setMembers" :key="idx">
                <td><input v-model="setMembers[idx]" class="cell-inp font-mono" /></td>
                <td style="text-align: center">
                  <button class="btn-cell-del" title="移除成员" @click="setMembers.splice(idx, 1)">
                    <IconBase name="close" :size="11" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 5. ZSet -->
      <div v-else-if="activeKeyDetail.type === 'zset'" class="editor-table-wrapper">
        <div class="table-action-row">
          <input v-model.number="newZSet.score" type="number" placeholder="分值 Score" class="table-add-input font-mono" style="width: 120px" />
          <input v-model="newZSet.member" placeholder="成员 Member" class="table-add-input font-mono" style="flex: 1" />
          <button
            class="btn-table-add"
            type="button"
            @click="() => { if (newZSet.member) { zsetMembers.push({ member: newZSet.member, score: Number(newZSet.score) || 0 }); newZSet.member = ''; newZSet.score = 0; } }"
          >
            <IconBase name="plus" :size="12" />
            <span>添加有序成员</span>
          </button>
        </div>
        <div class="ardm-table-scroll">
          <table class="ardm-data-table">
            <thead>
              <tr><th style="width: 140px">Score</th><th>Member</th><th style="width: 50px"></th></tr>
            </thead>
            <tbody>
              <tr v-for="(zm, idx) in zsetMembers" :key="idx">
                <td><input v-model.number="zm.score" type="number" class="cell-inp font-mono" /></td>
                <td><input v-model="zm.member" class="cell-inp font-mono" /></td>
                <td style="text-align: center">
                  <button class="btn-cell-del" title="删除成员" @click="zsetMembers.splice(idx, 1)">
                    <IconBase name="close" :size="11" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 6. Stream -->
      <div v-else-if="activeKeyDetail.type === 'stream'" class="editor-table-wrapper">
        <div class="ardm-table-scroll">
          <table class="ardm-data-table">
            <thead>
              <tr><th style="width: 220px">Entry ID</th><th>Fields / Values</th><th style="width: 60px"></th></tr>
            </thead>
            <tbody>
              <tr v-for="(entry, eIdx) in streamEntries" :key="eIdx">
                <td class="font-mono db-cell-text">{{ entry.id }}</td>
                <td class="font-mono text-dim">{{ JSON.stringify(entry.values) }}</td>
                <td style="text-align: center">
                  <button class="btn-link-copy" type="button" @click="copy(JSON.stringify(entry.values, null, 2), '已复制')">
                    <IconBase name="copy" :size="12" />
                    <span>复制</span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- ARDM 底部右下角 Save 按钮 -->
    <div class="ardm-bottom-action-bar">
      <button
        :disabled="isSaving"
        class="ardm-btn-save"
        type="button"
        @click="saveActiveKey(false)"
      >
        <span v-if="isSaving" class="inline-spinner white"></span>
        <span>{{ isSaving ? '保存中…' : '保存修改 (Save)' }}</span>
      </button>
    </div>
  </div>
</template>
