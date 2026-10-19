<!-- 抓包过滤规则主对话框组件，管理端口与数据块复合过滤配置 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import PortFilterTab from './filter/PortFilterTab.vue'
import DataBlockFilterTab from './filter/DataBlockFilterTab.vue'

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
        <button class="dialog-close" type="button" @click="emit('close')">
          <IconBase name="close" :size="14" />
        </button>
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
            <span class="tab-icon">
              <IconBase name="plug" :size="15" />
            </span>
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
            <span class="tab-icon">
              <IconBase name="search" :size="15" />
            </span>
            <span>数据块过滤</span>
            <span v-if="checkDataBlockEnabled()" class="nav-badge">
              {{ activeFilterCount }}
            </span>
          </button>
        </div>

        <!-- 右侧内容区 -->
        <div class="dialog-content sniffer-dialog-content">
          <!-- Tab 1: 端口过滤 -->
          <PortFilterTab
            v-if="filterActiveTab === 'port'"
            :filter-draft="filterDraft"
            :port-input="portInput"
            :common-ports="commonPorts"
            :selected-port-rule-id="selectedPortRuleId"
            @update:selected-port-rule-id="emit('update:selectedPortRuleId', $event)"
            @add-port-rule="emit('add-port-rule')"
            @delete-selected-port-rule="emit('delete-selected-port-rule')"
            @clear-all-port-rules="emit('clear-all-port-rules')"
            @apply-common-port="emit('apply-common-port', $event)"
          />

          <!-- Tab 2: 数据块过滤 -->
          <DataBlockFilterTab
            v-else-if="filterActiveTab === 'datablock'"
            :filter-draft="filterDraft"
            :get-slot-line-count="getSlotLineCount"
            :get-slot-line-offset-str="getSlotLineOffsetStr"
            @slot-offset-change="emit('slot-offset-change', $event)"
            @slot-hex-input="(item, e) => emit('slot-hex-input', item, e)"
            @slot-text-input="(item, e) => emit('slot-text-input', item, e)"
          />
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
