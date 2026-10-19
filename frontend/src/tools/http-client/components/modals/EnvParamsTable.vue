<!-- 环境全局参数与环境变量键值对编辑表格组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  items: {
    type: Array,
    required: true,
  },
  keyPlaceholder: {
    type: String,
    default: '参数名 (Key)',
  },
  valPlaceholder: {
    type: String,
    default: '参数值 (Value)',
  },
  tip: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['param-input', 'remove-row', 'save'])
</script>

<template>
  <div class="env-tab-content">
    <div v-if="tip" class="env-content-tip">
      <IconBase name="sparkle" :size="13" class="tip-icon" />
      <span v-html="tip"></span>
    </div>
    <div class="env-table-wrapper">
      <table class="env-params-table font-mono">
        <thead>
          <tr>
            <th style="width: 44px">启用</th>
            <th style="width: 32%">参数名</th>
            <th style="width: 38%">参数值</th>
            <th>说明</th>
            <th style="width: 44px"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, idx) in items" :key="idx">
            <td style="text-align: center">
              <input v-model="item.enabled" type="checkbox" @change="emit('save')" />
            </td>
            <td>
              <input
                v-model="item.key"
                type="text"
                :placeholder="keyPlaceholder"
                @input="emit('param-input', items, idx)"
                @change="emit('save')"
              />
            </td>
            <td>
              <input
                v-model="item.value"
                type="text"
                :placeholder="valPlaceholder"
                @input="emit('param-input', items, idx)"
                @change="emit('save')"
              />
            </td>
            <td>
              <input
                v-model="item.desc"
                type="text"
                placeholder="说明"
                @change="emit('save')"
              />
            </td>
            <td style="text-align: center">
              <button class="row-del-btn" title="删除当前行" @click="emit('remove-row', items, idx)">
                <IconBase name="close" :size="11" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
