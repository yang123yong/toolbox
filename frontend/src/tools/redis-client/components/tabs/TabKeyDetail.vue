<!-- Redis 键数据详情与结构化编辑器视图：支持 String (Text/JSON/Hex/Base64/JSON Tree)、Hash、List、Set、ZSet、Stream 的可视化编辑与防截断保存 -->
<template>
  <div class="ardm-key-viewport">
    <!-- Key 头部工具栏 -->
    <div class="key-meta-toolbar">
      <div :class="['ardm-type-badge', 'font-mono', activeKeyDetail.type]">
        {{ activeKeyDetail.type.toUpperCase() }}
      </div>

      <div class="key-name-input-group">
        <input
          v-model="editingKeyName"
          class="ardm-key-input font-mono"
          @keydown.enter="executeRename"
        />
        <button class="btn-inline-apply" title="确认重命名该 Key" @click="executeRename">
          <svg class="mini-svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="20 6 9 17 4 12"></polyline>
          </svg>
        </button>
      </div>

      <div class="ttl-control-group">
        <span class="ttl-label font-mono">TTL</span>
        <input
          v-model.number="editTtlVal"
          type="number"
          class="ardm-ttl-input font-mono"
          @keydown.enter="updateTtl(editTtlVal)"
        />
        <button class="btn-ttl-action clear" title="设为永久 (-1)" @click="editTtlVal = -1; updateTtl(-1)">
          ✕
        </button>
        <button class="btn-ttl-action confirm" title="更新 TTL" @click="updateTtl(editTtlVal)">
          ✓
        </button>
      </div>

      <div class="meta-right-buttons">
        <button
          class="btn-tool-square red"
          title="删除该 Key (Delete)"
          @click="deleteKey(activeKeyName)"
        >
          <svg class="square-tool-svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="3 6 5 6 21 6"></polyline>
            <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
            <line x1="10" y1="11" x2="10" y2="17"></line>
            <line x1="14" y1="11" x2="14" y2="17"></line>
          </svg>
        </button>
        <button
          class="btn-tool-square green"
          :class="{ 'is-loading': isReloading }"
          :disabled="isReloading"
          title="重新加载 (Reload)"
          @click="refreshActiveKey ? refreshActiveKey(activeKeyName) : selectKey(activeKeyName)"
        >
          <svg
            class="square-tool-svg"
            :class="{ 'spin-rotate': isReloading }"
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <polyline points="23 4 23 10 17 10"></polyline>
            <polyline points="1 20 1 14 7 14"></polyline>
            <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
          </svg>
        </button>
        <button
          class="btn-tool-square blue"
          title="复制原始数据"
          @click="copy(stringEditValue || JSON.stringify(activeKeyDetail.value), '已复制原始数据')"
        >
          <svg class="square-tool-svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
            <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
          </svg>
        </button>
      </div>
    </div>

    <!-- 子工具栏 (格式切换、JSON专属美化压缩、大小标识、复制) -->
    <div class="key-sub-format-bar">
      <div class="format-dropdown-wrap">
        <span class="fmt-ico">
          <svg class="sub-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
            <line x1="3" y1="9" x2="21" y2="9"></line>
            <line x1="9" y1="21" x2="9" y2="9"></line>
          </svg>
        </span>
        <select v-model="stringFormat" class="format-select font-mono">
          <option value="Text">Text</option>
          <option value="JSON">JSON</option>
          <option value="Hex">Hex</option>
          <option value="Base64">Base64</option>
        </select>
      </div>

      <!-- JSON 专属格式化工具按钮组 -->
      <template v-if="activeKeyDetail.type === 'string' && stringFormat === 'JSON'">
        <!-- 视图模式切换: Tree 树状 vs Code 代码 -->
        <div class="view-mode-toggle">
          <button
            :class="['btn-toggle-item', { active: jsonViewMode === 'tree' }]"
            title="层级可折叠展开的 JSON 树状图"
            @click="jsonViewMode = 'tree'"
          >
            <svg class="toggle-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M4 6h16M4 12h10M4 18h6"></path>
            </svg>
            <span>树状</span>
          </button>
          <button
            :class="['btn-toggle-item', { active: jsonViewMode === 'code' }]"
            title="文本源码编辑"
            @click="jsonViewMode = 'code'"
          >
            <svg class="toggle-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <polyline points="16 18 22 12 16 6"></polyline>
              <polyline points="8 6 2 12 8 18"></polyline>
            </svg>
            <span>代码</span>
          </button>
        </div>

        <!-- Tree 模式下的展开全部与折叠全部 -->
        <template v-if="jsonViewMode === 'tree' && parsedJsonObject !== null">
          <button class="btn-fmt-action" title="展开全部层级" @click="expandAllJson">
            <svg class="fmt-btn-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="6 9 12 15 18 9"></polyline>
            </svg>
            <span>全部展开</span>
          </button>
          <button class="btn-fmt-action" title="折叠全部层级" @click="collapseAllJson">
            <svg class="fmt-btn-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="9 18 15 12 9 6"></polyline>
            </svg>
            <span>全部折叠</span>
          </button>
        </template>

        <!-- Code 模式下的格式化与压缩 -->
        <template v-else>
          <button class="btn-fmt-action" title="格式化为缩进美化 JSON (2 空格)" @click="formatJsonValue(2)">
            <svg class="fmt-btn-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <line x1="21" y1="10" x2="7" y2="10"></line>
              <line x1="21" y1="6" x2="3" y2="6"></line>
              <line x1="21" y1="14" x2="3" y2="14"></line>
              <line x1="21" y1="18" x2="7" y2="18"></line>
            </svg>
            <span>格式化</span>
          </button>
          <button class="btn-fmt-action" title="压缩为单行紧凑 JSON" @click="compactJsonValue">
            <svg class="fmt-btn-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <polyline points="4 14 10 14 10 20"></polyline>
              <polyline points="20 10 14 10 14 4"></polyline>
            </svg>
            <span>压缩</span>
          </button>
        </template>

        <span v-if="jsonValidateState" :class="['json-status-pill', jsonValidateState.valid ? 'valid' : 'invalid']" :title="jsonValidateState.error">
          {{ jsonValidateState.valid ? '✓ JSON 合法' : '✕ JSON 语法错误' }}
        </span>
      </template>

      <div class="size-pill font-mono">
        大小: {{ activeKeyDetail.type === 'string' ? `${activeKeyDetail.size}B` : `${activeKeyDetail.size}项` }}
      </div>

      <button
        class="btn-link-copy"
        @click="copy(stringEditValue || JSON.stringify(activeKeyDetail.value, null, 2), '已复制内容')"
      >
        <svg class="copy-svg-mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
          <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
        </svg>
        <span>复制</span>
      </button>

      <span v-if="activeKeyDetail.truncated" class="trunc-pill">
        <IconBase name="alert" :size="12" />
        <span>仅展示前部分项，保存将受截断保护</span>
      </span>
    </div>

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
          <button class="btn-switch-code" @click="jsonViewMode = 'code'">切换至 Code 视图排查修改</button>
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
          <button class="btn-table-add" @click="() => { if (newHashField.field.trim()) { hashFields.push({ field: newHashField.field.trim(), value: newHashField.value }); newHashField.field = ''; newHashField.value = ''; } }">
            + 添加字段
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
                  <button class="btn-cell-del" title="删除字段" @click="hashFields = hashFields.filter(f => f !== item)">✕</button>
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
          <button class="btn-table-add" @click="() => { if (newListItem) { listItems.unshift(newListItem); newListItem = ''; } }">LPush (头部)</button>
          <button class="btn-table-add" @click="() => { if (newListItem) { listItems.push(newListItem); newListItem = ''; } }">RPush (尾部)</button>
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
                  <button class="btn-cell-del" title="删除元素" @click="listItems.splice(idx, 1)">✕</button>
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
          <button class="btn-table-add" @click="() => { if (newSetMember && !setMembers.includes(newSetMember)) { setMembers.push(newSetMember); newSetMember = ''; } }">+ 添加 Member</button>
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
                  <button class="btn-cell-del" title="移除成员" @click="setMembers.splice(idx, 1)">✕</button>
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
          <button class="btn-table-add" @click="() => { if (newZSet.member) { zsetMembers.push({ member: newZSet.member, score: Number(newZSet.score) || 0 }); newZSet.member = ''; newZSet.score = 0; } }">+ 添加有序成员</button>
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
                  <button class="btn-cell-del" title="删除成员" @click="zsetMembers.splice(idx, 1)">✕</button>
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
                  <button class="btn-link-copy" @click="copy(JSON.stringify(entry.values, null, 2), '已复制')">复制</button>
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
        @click="saveActiveKey(false)"
      >
        <span v-if="isSaving" class="inline-spinner white"></span>
        <span>{{ isSaving ? '保存中…' : '保存修改 (Save)' }}</span>
      </button>
    </div>
  </div>
</template>

<script setup>
import JsonTreeNode from '../../JsonTreeNode.vue'
import IconBase from '@/components/IconBase.vue'

defineProps({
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
