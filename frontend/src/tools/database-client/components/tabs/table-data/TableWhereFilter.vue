<!-- 数据表 WHERE 高级筛选器组件：支持多条件组合、字段动态切换、日期时间与文本模式切换、启用禁用与即时应用 -->
<script setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { FILTER_OPERATORS } from '../../../composables/useTableData.js'

const props = defineProps({
  currentTab: {
    type: Object,
    required: true,
  },
  getActiveFilterCount: {
    type: Function,
    required: true,
  },
  toggleFilterPopover: {
    type: Function,
    required: true,
  },
  clearFilter: {
    type: Function,
    required: true,
  },
  onRuleColumnChange: {
    type: Function,
    required: true,
  },
  isTimeField: {
    type: Function,
    required: true,
  },
  toggleRuleDateComponent: {
    type: Function,
    required: true,
  },
  toggleRuleDatePrecision: {
    type: Function,
    required: true,
  },
  applyFilterRules: {
    type: Function,
    required: true,
  },
  toggleRuleEnabled: {
    type: Function,
    required: true,
  },
  removeFilterRule: {
    type: Function,
    required: true,
  },
  addFilterRule: {
    type: Function,
    required: true,
  },
  resetFilterRules: {
    type: Function,
    required: true,
  },
})

const triggerBtnRef = ref(null)
const popoverStyle = ref({})

function updatePopoverPos() {
  if (!triggerBtnRef.value) return
  const rect = triggerBtnRef.value.getBoundingClientRect()
  // 弹窗宽度限制在 660px，窗口较窄时自适应缩小
  const popoverWidth = Math.min(window.innerWidth - 32, 660)
  
  // 确保右侧不超出窗口边界，左侧不小于 16px
  let left = rect.left
  if (left + popoverWidth > window.innerWidth - 16) {
    left = Math.max(16, window.innerWidth - popoverWidth - 16)
  }
  
  let top = rect.bottom + 6
  const availableBottom = window.innerHeight - top - 16
  let maxHeight = 480
  if (availableBottom < 220 && rect.top > 260) {
    top = Math.max(16, rect.top - 360)
    maxHeight = rect.top - 24
  } else {
    maxHeight = Math.max(220, Math.min(availableBottom, 480))
  }

  popoverStyle.value = {
    position: 'fixed',
    top: `${top}px`,
    left: `${left}px`,
    width: `${popoverWidth}px`,
    maxHeight: `${maxHeight}px`,
    zIndex: 99999,
  }
}

function handleToggle() {
  updatePopoverPos()
  props.toggleFilterPopover(props.currentTab)
  if (props.currentTab.showFilterPopover) {
    nextTick(updatePopoverPos)
  }
}

watch(
  () => props.currentTab.showFilterPopover,
  (val) => {
    if (val) {
      nextTick(updatePopoverPos)
    }
  }
)

onMounted(() => {
  window.addEventListener('resize', updatePopoverPos)
  window.addEventListener('scroll', updatePopoverPos, true)
})

onUnmounted(() => {
  window.removeEventListener('resize', updatePopoverPos)
  window.removeEventListener('scroll', updatePopoverPos, true)
})
</script>

<template>
  <div class="filter-popover-anchor">
    <!-- 筛选触发按钮 -->
    <button
      ref="triggerBtnRef"
      class="where-filter-trigger"
      :class="{
        'is-filtered': !!currentTab.filter,
        'is-active': currentTab.showFilterPopover,
      }"
      title="打开数据筛选器"
      type="button"
      @click.stop="handleToggle"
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
      <button class="summary-clear-btn" title="清除筛选" type="button" @click.stop="clearFilter(currentTab)">
        <IconBase name="close" :size="10" />
      </button>
    </div>

    <!-- 展开的筛选浮动面板 (Teleport 挂载到 body，彻底脱离父容器边界与截断问题) -->
    <Teleport to="body">
      <div
        v-if="currentTab.showFilterPopover"
        class="filter-popover-card"
        :style="popoverStyle"
        @click.stop
      >
        <!-- 面板顶部 -->
        <div class="filter-popover-header">
          <span class="popover-title">筛选</span>
          <button class="popover-clear-btn" type="button" @click="clearFilter(currentTab)">
            <IconBase name="trash" :size="13" />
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
            type="button"
            @click="toggleRuleEnabled(rule)"
          >
            <IconBase :name="rule.enabled ? 'eye' : 'eye-off'" :size="14" />
          </button>

          <!-- 5. 删除此行图标 -->
          <button
            class="row-action-icon-btn del-btn"
            title="删除条件"
            type="button"
            @click="removeFilterRule(currentTab, rIdx)"
          >
            <IconBase name="trash" :size="14" />
          </button>
        </div>
      </div>

      <!-- 底部操作栏 -->
      <div class="filter-popover-footer">
        <button class="footer-btn add-btn" type="button" @click="addFilterRule(currentTab)">
          <span>新增条件</span>
        </button>

        <div class="footer-right-actions">
          <button class="footer-btn reset-btn" type="button" @click="resetFilterRules(currentTab)">
            重置条件
          </button>
          <button class="footer-btn apply-btn" type="button" @click="applyFilterRules(currentTab)">
            应用筛选
          </button>
        </div>
      </div>
      </div>
    </Teleport>
  </div>
</template>
