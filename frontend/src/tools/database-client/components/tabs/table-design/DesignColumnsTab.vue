<!-- 表设计器字段定义面板组件：可视化维护数据表各字段名称、数据类型、长度精度、主键、允许NULL、自增序列、默认值与注释说明 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { MYSQL_TYPE_GROUPS, ALL_KNOWN_MYSQL_TYPES } from '../../../composables/useTableDesigner.js'

defineProps({
  currentTab: {
    type: Object,
    required: true,
  },
  addDesignColumn: {
    type: Function,
    required: true,
  },
  removeDesignColumn: {
    type: Function,
    required: true,
  },
  moveDesignColumnUp: {
    type: Function,
    required: true,
  },
  moveDesignColumnDown: {
    type: Function,
    required: true,
  },
  onDesignColumnNameChange: {
    type: Function,
    required: true,
  },
  onDesignColTypeChange: {
    type: Function,
    required: true,
  },
  handleDesignColPkChange: {
    type: Function,
    required: true,
  },
  onDesignAutoIncChange: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="design-grid-wrap">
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
              <button class="mini-tool-btn" title="在此行后插入" type="button" @click="addDesignColumn(currentTab, idx)">
                <IconBase name="plus" :size="11" />
              </button>
              <button class="mini-tool-btn danger" title="删除该字段" type="button" @click="removeDesignColumn(currentTab, idx)">
                <IconBase name="trash" :size="11" />
              </button>
              <button
                class="mini-tool-btn"
                :disabled="idx === 0"
                title="上移"
                type="button"
                @click="moveDesignColumnUp(currentTab, idx)"
              >
                <IconBase name="arrow-up" :size="11" />
              </button>
              <button
                class="mini-tool-btn"
                :disabled="idx === currentTab.columns.length - 1"
                title="下移"
                type="button"
                @click="moveDesignColumnDown(currentTab, idx)"
              >
                <IconBase name="arrow-down" :size="11" />
              </button>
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
</template>
