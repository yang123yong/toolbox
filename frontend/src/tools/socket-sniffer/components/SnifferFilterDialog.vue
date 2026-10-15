<script setup>
defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  currentTheme: {
    type: String,
    default: 'dark',
  },
  filterActiveTab: {
    type: String,
    default: 'port',
  },
  filterDraft: {
    type: Object,
    required: true,
  },
  portInput: {
    type: Object,
    required: true,
  },
  commonPorts: {
    type: Array,
    required: true,
  },
  selectedPortRuleId: {
    type: String,
    default: '',
  },
  activeFilterCount: {
    type: Number,
    default: 0,
  },
  checkDataBlockEnabled: {
    type: Function,
    required: true,
  },
  getSlotLineCount: {
    type: Function,
    required: true,
  },
  getSlotLineOffsetStr: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'close',
  'update:filterActiveTab',
  'update:selectedPortRuleId',
  'add-port-rule',
  'delete-selected-port-rule',
  'clear-all-port-rules',
  'apply-common-port',
  'slot-offset-change',
  'slot-hex-input',
  'slot-text-input',
  'reset-all-filters',
  'export-filter',
  'import-filter',
  'apply-filters',
])
</script>

<template>
  <div v-if="show" class="filter-modal-overlay" @click.self="emit('close')">
    <div :class="['filter-dialog', `theme-${currentTheme}`]">
      <!-- 弹窗标题 -->
      <div class="dialog-header sniffer-dialog-header">
        <span class="dialog-title">捕包分析过滤</span>
        <button class="dialog-close" type="button" @click="emit('close')">✕</button>
      </div>

      <!-- 弹窗主体：左侧竖向 Tab + 右侧设置区 -->
      <div class="dialog-body sniffer-dialog-body">
        <!-- 左侧导航 -->
        <div class="dialog-nav sniffer-dialog-nav">
          <button
            :class="['nav-item', { active: filterActiveTab === 'port' }]"
            type="button"
            @click="emit('update:filterActiveTab', 'port')"
          >
            <span class="tab-icon">🔌</span>
            <span>端口过滤</span>
            <span v-if="filterDraft.portFilter.rules.length > 0" class="nav-badge">
              {{ filterDraft.portFilter.rules.length }}
            </span>
          </button>

          <button
            :class="['nav-item', { active: filterActiveTab === 'datablock' }]"
            type="button"
            @click="emit('update:filterActiveTab', 'datablock')"
          >
            <span class="tab-icon">🔍</span>
            <span>数据块过滤</span>
            <span v-if="checkDataBlockEnabled()" class="nav-badge">
              {{ activeFilterCount }}
            </span>
          </button>
        </div>

        <!-- 右侧内容区 -->
        <div class="dialog-content sniffer-dialog-content">
          <!-- Tab 1: 端口过滤 -->
          <div v-if="filterActiveTab === 'port'" class="tab-panel port-panel">
            <div class="mode-selector">
              <label class="radio-label">
                <input v-model="filterDraft.portFilter.mode" type="radio" value="include" />
                <span>仅包含 (白名单)</span>
              </label>
              <label class="radio-label">
                <input v-model="filterDraft.portFilter.mode" type="radio" value="exclude" />
                <span>除外 (黑名单)</span>
              </label>
            </div>

            <div class="port-grid">
              <!-- 左侧：已生效规则列表 -->
              <div class="grid-col rules-col">
                <div class="col-title">已配置端口过滤规则</div>
                <div class="rules-box">
                  <div
                    v-for="r in filterDraft.portFilter.rules"
                    :key="r.id"
                    :class="['rule-item font-mono', { selected: selectedPortRuleId === r.id }]"
                    @click="emit('update:selectedPortRuleId', r.id)"
                  >
                    {{ r.label }}
                  </div>
                  <div v-if="filterDraft.portFilter.rules.length === 0" class="rule-empty">
                    暂无端口过滤规则 (放行全部端口)
                  </div>
                </div>
                <div class="col-actions">
                  <button
                    class="dialog-btn small"
                    type="button"
                    :disabled="!selectedPortRuleId"
                    @click="emit('delete-selected-port-rule')"
                  >
                    &lt;&lt; 删除
                  </button>
                  <button
                    class="dialog-btn small"
                    type="button"
                    :disabled="filterDraft.portFilter.rules.length === 0"
                    @click="emit('clear-all-port-rules')"
                  >
                    &lt;&lt; 清空
                  </button>
                </div>
              </div>

              <!-- 中间：端口输入框 -->
              <div class="grid-col input-col">
                <div class="input-fieldset">
                  <div class="field-row">
                    <label class="field-label">开始端口:</label>
                    <input
                      v-model.number="portInput.start"
                      type="number"
                      min="1"
                      max="65535"
                      class="port-num-input font-mono"
                    />
                  </div>
                  <div class="field-row">
                    <label class="field-label">结束端口:</label>
                    <input
                      v-model.number="portInput.end"
                      type="number"
                      min="1"
                      max="65535"
                      :disabled="!portInput.isRange"
                      class="port-num-input font-mono"
                    />
                  </div>
                  <label class="range-checkbox">
                    <input v-model="portInput.isRange" type="checkbox" />
                    <span>取范围端口</span>
                  </label>
                  <button class="dialog-btn primary-btn add-btn" type="button" @click="emit('add-port-rule')">
                    &lt;&lt; 添加到规则
                  </button>
                </div>
              </div>

              <!-- 右侧：常用端口参考表 -->
              <div class="grid-col presets-col">
                <div class="col-title">常用端口速查 (双击一键添加)</div>
                <div class="presets-box">
                  <table class="presets-table">
                    <thead>
                      <tr>
                        <th class="pcol-port">端口</th>
                        <th class="pcol-desc">协议描述</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr
                        v-for="p in commonPorts"
                        :key="p.port"
                        class="preset-row"
                        @click="emit('apply-common-port', p)"
                      >
                        <td class="pcol-port font-mono">{{ p.port }}</td>
                        <td class="pcol-desc">{{ p.desc }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </div>

          <!-- Tab 2: 数据块过滤 -->
          <div v-if="filterActiveTab === 'datablock'" class="tab-panel iptool-datablock-panel">
            <div class="iptool-blue-banner">
              数据块匹配
            </div>

            <div class="iptool-mode-row">
              <label class="iptool-radio">
                <input
                  v-model="filterDraft.dataBlockFilter.matchMode"
                  type="radio"
                  value="specific"
                />
                <span>特定位置的数据块匹配</span>
              </label>
              <label class="iptool-radio">
                <input
                  v-model="filterDraft.dataBlockFilter.matchMode"
                  type="radio"
                  value="anywhere"
                />
                <span>任意位置的数据块匹配</span>
              </label>
            </div>

            <div class="iptool-db-header">
              <span class="db-hdr-offset">◆偏移</span>
              <span class="db-hdr-hex">◆二进制数据区</span>
              <span class="db-hdr-text">◆文本数据区</span>
              <span class="db-hdr-len">长度</span>
            </div>

            <div class="iptool-slots-wrapper">
              <!-- 槽位 0 -->
              <div class="iptool-slot-row">
                <input
                  v-model="filterDraft.dataBlockFilter.items[0].offsetHex"
                  class="iptool-offset-input font-mono"
                  type="text"
                  placeholder="0x0000"
                  @change="emit('slot-offset-change', filterDraft.dataBlockFilter.items[0])"
                />
                <div class="iptool-dark-box">
                  <div class="dark-line-col">
                    <div
                      v-for="lineIdx in getSlotLineCount(filterDraft.dataBlockFilter.items[0])"
                      :key="lineIdx"
                      class="dark-line-num font-mono"
                    >
                      {{ getSlotLineOffsetStr(filterDraft.dataBlockFilter.items[0], lineIdx - 1) }}
                    </div>
                  </div>
                  <textarea
                    v-model="filterDraft.dataBlockFilter.items[0].hexData"
                    class="dark-hex-textarea font-mono"
                    :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[0])"
                    placeholder="73 63 6c 77"
                    wrap="off"
                    spellcheck="false"
                    @input="emit('slot-hex-input', filterDraft.dataBlockFilter.items[0], $event)"
                  />
                  <textarea
                    v-model="filterDraft.dataBlockFilter.items[0].textData"
                    class="dark-text-textarea font-mono"
                    :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[0])"
                    placeholder="sclw"
                    wrap="off"
                    spellcheck="false"
                    @input="emit('slot-text-input', filterDraft.dataBlockFilter.items[0], $event)"
                  />
                  <div
                    v-if="getSlotLineCount(filterDraft.dataBlockFilter.items[0]) === 1"
                    class="dark-scrollbar-mock"
                  >
                    <span class="scroll-arrow">▲</span>
                    <div class="scroll-track"></div>
                    <span class="scroll-arrow">▼</span>
                  </div>
                </div>
                <input
                  v-model.number="filterDraft.dataBlockFilter.items[0].length"
                  class="iptool-len-input font-mono"
                  type="number"
                  min="0"
                  readonly
                />
              </div>

              <!-- 运算符 1: 或者 / 并且 -->
              <div class="iptool-connector-row">
                <div class="connector-box">
                  <label class="iptool-radio small">
                    <input
                      v-model="filterDraft.dataBlockFilter.op1"
                      type="radio"
                      value="or"
                    />
                    <span>或者</span>
                  </label>
                  <label class="iptool-radio small">
                    <input
                      v-model="filterDraft.dataBlockFilter.op1"
                      type="radio"
                      value="and"
                    />
                    <span>并且</span>
                  </label>
                </div>
              </div>

              <!-- 槽位 1 -->
              <div class="iptool-slot-row">
                <input
                  v-model="filterDraft.dataBlockFilter.items[1].offsetHex"
                  class="iptool-offset-input font-mono"
                  type="text"
                  placeholder="0x0000"
                  @change="emit('slot-offset-change', filterDraft.dataBlockFilter.items[1])"
                />
                <div class="iptool-dark-box">
                  <div class="dark-line-col">
                    <div
                      v-for="lineIdx in getSlotLineCount(filterDraft.dataBlockFilter.items[1])"
                      :key="lineIdx"
                      class="dark-line-num font-mono"
                    >
                      {{ getSlotLineOffsetStr(filterDraft.dataBlockFilter.items[1], lineIdx - 1) }}
                    </div>
                  </div>
                  <textarea
                    v-model="filterDraft.dataBlockFilter.items[1].hexData"
                    class="dark-hex-textarea font-mono"
                    :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[1])"
                    placeholder=""
                    wrap="off"
                    spellcheck="false"
                    @input="emit('slot-hex-input', filterDraft.dataBlockFilter.items[1], $event)"
                  />
                  <textarea
                    v-model="filterDraft.dataBlockFilter.items[1].textData"
                    class="dark-text-textarea font-mono"
                    :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[1])"
                    placeholder=""
                    wrap="off"
                    spellcheck="false"
                    @input="emit('slot-text-input', filterDraft.dataBlockFilter.items[1], $event)"
                  />
                  <div
                    v-if="getSlotLineCount(filterDraft.dataBlockFilter.items[1]) === 1"
                    class="dark-scrollbar-mock"
                  >
                    <span class="scroll-arrow">▲</span>
                    <div class="scroll-track"></div>
                    <span class="scroll-arrow">▼</span>
                  </div>
                </div>
                <input
                  v-model.number="filterDraft.dataBlockFilter.items[1].length"
                  class="iptool-len-input font-mono"
                  type="number"
                  min="0"
                  readonly
                />
              </div>

              <!-- 运算符 2: 或者 / 并且 -->
              <div class="iptool-connector-row">
                <div class="connector-box">
                  <label class="iptool-radio small">
                    <input
                      v-model="filterDraft.dataBlockFilter.op2"
                      type="radio"
                      value="or"
                    />
                    <span>或者</span>
                  </label>
                  <label class="iptool-radio small">
                    <input
                      v-model="filterDraft.dataBlockFilter.op2"
                      type="radio"
                      value="and"
                    />
                    <span>并且</span>
                  </label>
                </div>
              </div>

              <!-- 槽位 2 -->
              <div class="iptool-slot-row">
                <input
                  v-model="filterDraft.dataBlockFilter.items[2].offsetHex"
                  class="iptool-offset-input font-mono"
                  type="text"
                  placeholder="0x0000"
                  @change="emit('slot-offset-change', filterDraft.dataBlockFilter.items[2])"
                />
                <div class="iptool-dark-box">
                  <div class="dark-line-col">
                    <div
                      v-for="lineIdx in getSlotLineCount(filterDraft.dataBlockFilter.items[2])"
                      :key="lineIdx"
                      class="dark-line-num font-mono"
                    >
                      {{ getSlotLineOffsetStr(filterDraft.dataBlockFilter.items[2], lineIdx - 1) }}
                    </div>
                  </div>
                  <textarea
                    v-model="filterDraft.dataBlockFilter.items[2].hexData"
                    class="dark-hex-textarea font-mono"
                    :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[2])"
                    placeholder=""
                    wrap="off"
                    spellcheck="false"
                    @input="emit('slot-hex-input', filterDraft.dataBlockFilter.items[2], $event)"
                  />
                  <textarea
                    v-model="filterDraft.dataBlockFilter.items[2].textData"
                    class="dark-text-textarea font-mono"
                    :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[2])"
                    placeholder=""
                    wrap="off"
                    spellcheck="false"
                    @input="emit('slot-text-input', filterDraft.dataBlockFilter.items[2], $event)"
                  />
                  <div
                    v-if="getSlotLineCount(filterDraft.dataBlockFilter.items[2]) === 1"
                    class="dark-scrollbar-mock"
                  >
                    <span class="scroll-arrow">▲</span>
                    <div class="scroll-track"></div>
                    <span class="scroll-arrow">▼</span>
                  </div>
                </div>
                <input
                  v-model.number="filterDraft.dataBlockFilter.items[2].length"
                  class="iptool-len-input font-mono"
                  type="number"
                  min="0"
                  readonly
                />
              </div>
            </div>

            <!-- 底部说明标注 -->
            <div class="iptool-note-text">
              “偏移”：从IP包数据区起点计算的相对位置。“并且”高于“或者”的优先级。
            </div>
          </div>
        </div>
      </div>

      <!-- 弹窗底部操作按钮 -->
      <div class="dialog-footer sniffer-dialog-footer iptool-footer">
        <div class="footer-left">
          <button class="iptool-dialog-btn" type="button" @click="emit('import-filter')">
            导入 (I)
          </button>
          <button class="iptool-dialog-btn" type="button" @click="emit('export-filter')">
            导出 (X)
          </button>
          <button class="iptool-dialog-btn ghost" type="button" @click="emit('reset-all-filters')">
            重置
          </button>
        </div>
        <div class="footer-right">
          <button class="iptool-dialog-btn iptool-btn-primary" type="button" @click="emit('apply-filters')">
            确定 (O)
          </button>
          <button class="iptool-dialog-btn" type="button" @click="emit('close')">
            取消 (C)
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
