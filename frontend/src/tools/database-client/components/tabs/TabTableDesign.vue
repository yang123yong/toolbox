<!-- 表结构与索引设计器总装组件：汇聚字段定义、索引管理、表属性配置及变更 DDL 确认执行弹窗 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import DesignColumnsTab from './table-design/DesignColumnsTab.vue'
import DesignIndexesTab from './table-design/DesignIndexesTab.vue'
import DesignOptionsTab from './table-design/DesignOptionsTab.vue'
import DesignSqlModal from './table-design/DesignSqlModal.vue'

defineProps({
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
</script>

<template>
  <div class="tab-pane table-design-pane">
    <!-- 顶部设计操作栏 -->
    <div class="design-toolbar">
      <div class="design-tabs-capsule">
        <button
          class="capsule-btn"
          :class="{ active: currentTab.activeSubTab === 'columns' }"
          type="button"
          @click="currentTab.activeSubTab = 'columns'"
        >
          <IconBase name="table" :size="13" />
          <span>字段定义 ({{ currentTab.columns.length }})</span>
        </button>
        <button
          class="capsule-btn"
          :class="{ active: currentTab.activeSubTab === 'indexes' }"
          type="button"
          @click="currentTab.activeSubTab = 'indexes'"
        >
          <IconBase name="lightning" :size="13" />
          <span>索引管理 ({{ currentTab.indexes.length }})</span>
        </button>
        <button
          class="capsule-btn"
          :class="{ active: currentTab.activeSubTab === 'options' }"
          type="button"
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
          type="button"
          @click="addDesignColumn(currentTab)"
        >
          <IconBase name="plus" :size="13" />
          <span>添加字段</span>
        </button>
        <button
          v-if="currentTab.activeSubTab === 'indexes'"
          class="tb-btn"
          title="创建新索引"
          type="button"
          @click="addDesignIndex(currentTab)"
        >
          <IconBase name="plus" :size="13" />
          <span>添加索引</span>
        </button>
        <button
          class="tb-btn primary"
          title="保存表结构与属性 (Ctrl + S)"
          type="button"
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
      <DesignColumnsTab
        v-if="currentTab.activeSubTab === 'columns'"
        :current-tab="currentTab"
        :add-design-column="addDesignColumn"
        :remove-design-column="removeDesignColumn"
        :move-design-column-up="moveDesignColumnUp"
        :move-design-column-down="moveDesignColumnDown"
        :on-design-column-name-change="onDesignColumnNameChange"
        :on-design-col-type-change="onDesignColTypeChange"
        :handle-design-col-pk-change="handleDesignColPkChange"
        :on-design-auto-inc-change="onDesignAutoIncChange"
      />

      <!-- 2. 索引管理 -->
      <DesignIndexesTab
        v-if="currentTab.activeSubTab === 'indexes'"
        :current-tab="currentTab"
        :remove-design-index="removeDesignIndex"
        :toggle-index-column-selection="toggleIndexColumnSelection"
      />

      <!-- 3. 表属性面板 -->
      <DesignOptionsTab
        v-if="currentTab.activeSubTab === 'options'"
        :current-tab="currentTab"
        :on-design-charset-change="onDesignCharsetChange"
      />
    </div>

    <!-- 保存表结构弹窗 (表名、表属性设置与 DDL 预览) -->
    <DesignSqlModal
      :current-tab="currentTab"
      :refresh-design-modal-sql="refreshDesignModalSql"
      :on-design-charset-change="onDesignCharsetChange"
      :confirm-execute-design-sql="confirmExecuteDesignSql"
      :copy="copy"
      :show-toast="showToast"
    />
  </div>
</template>
