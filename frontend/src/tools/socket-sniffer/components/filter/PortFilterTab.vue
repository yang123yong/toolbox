<!-- 抓包端口过滤配置面板组件 (包含/除外黑白名单与常用端口速查) -->
<script setup>
defineProps({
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
})

const emit = defineEmits([
  'update:selectedPortRuleId',
  'add-port-rule',
  'delete-selected-port-rule',
  'clear-all-port-rules',
  'apply-common-port',
])
</script>

<template>
  <div class="tab-panel port-panel">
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
</template>
