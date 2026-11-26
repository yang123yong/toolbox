<!-- Hj212ComparePanel.vue: HJ212 报文批量回归对照与格式合规性诊断面板 -->
<script setup>
defineProps({
  compareInput: {
    type: String,
    default: '',
  },
  compareFilter: {
    type: String,
    default: 'all',
  },
  compare: {
    type: Object,
    default: null,
  },
  filteredItems: {
    type: Array,
    default: () => [],
  },
  loading: {
    type: Boolean,
    default: false,
  },
  sampleBatch: {
    type: String,
    required: true,
  },
})

const emit = defineEmits([
  'update:compareInput',
  'update:compareFilter',
  'compare',
  'fillSample',
  'clear',
  'inspectItem',
])
</script>

<template>
  <div class="panel panel-compare">
    <div class="tool-toolbar">
      <button :disabled="loading" type="button" @click="emit('compare')">开始对照</button>
      <button class="ghost" type="button" @click="emit('fillSample')">填入示例</button>
      <button class="ghost" type="button" @click="emit('clear')">清空</button>
    </div>

    <label class="tool-field compact">
      <span>报文列表（每行一条完整通讯包，支持 ASCII 与十六进制混排，空行自动忽略）</span>
      <textarea
        :value="compareInput"
        spellcheck="false"
        placeholder="##0134QN=...;ST=32;CN=2011;MN=...;Flag=5;CP=&&...&&6B80"
        @input="emit('update:compareInput', $event.target.value)"
      ></textarea>
    </label>

    <template v-if="compare">
      <div class="compare-summary-bar">
        <p class="tip" :class="compare.failed ? 'tip-warn' : 'tip-ok'">
          共 {{ compare.total }} 条：通过 {{ compare.passed }} 条，失败 {{ compare.failed }} 条
        </p>
        <div class="compare-filter-pills">
          <button
            type="button"
            class="ghost small"
            :class="{ active: compareFilter === 'all' }"
            @click="emit('update:compareFilter', 'all')"
          >
            全部 ({{ compare.total }})
          </button>
          <button
            type="button"
            class="ghost small"
            :class="{ active: compareFilter === 'passed' }"
            @click="emit('update:compareFilter', 'passed')"
          >
            通过 ({{ compare.passed }})
          </button>
          <button
            type="button"
            class="ghost small"
            :class="{ active: compareFilter === 'failed' }"
            @click="emit('update:compareFilter', 'failed')"
          >
            失败 ({{ compare.failed }})
          </button>
        </div>
      </div>

      <div class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th style="width: 46px;">行</th>
              <th style="width: 70px;">结果</th>
              <th style="width: 64px;">形态</th>
              <th>QN</th>
              <th>ST</th>
              <th>CN</th>
              <th>MN</th>
              <th>Flag</th>
              <th style="width: 150px;">长度字段（写法）/ 实际</th>
              <th style="width: 110px;">CRC / 计算值</th>
              <th style="width: 24%;">错误原因</th>
              <th style="width: 82px;">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in filteredItems" :key="item.line">
              <td>{{ item.line }}</td>
              <td>
                <span class="badge" :class="item.valid ? 'badge-ok' : 'badge-error'">
                  {{ item.valid ? '通过' : '失败' }}
                </span>
              </td>
              <td class="mono">{{ item.inputEncoding === 'hex' ? 'HEX' : 'ASCII' }}</td>
              <td class="mono">{{ item.qn || '—' }}</td>
              <td class="mono">{{ item.st || '—' }}</td>
              <td class="mono">{{ item.cn || '—' }}</td>
              <td class="mono">{{ item.mn || '—' }}</td>
              <td class="mono">{{ item.flag || '—' }}</td>
              <td class="mono">
                {{ item.lenField || '—' }}
                <span v-if="item.lengthMode === 'dec'">（十进制）</span>
                <span v-else-if="item.lengthMode === 'hex'">（历史十六进制）</span>
                <span v-else>（未匹配）</span>
                / {{ item.actualLen }} 字节
              </td>
              <td class="mono">
                {{ item.crcField || '—' }}
                <template v-if="!item.crcOk && item.crcExpect"> / {{ item.crcExpect }}</template>
              </td>
              <td class="reason">
                {{ item.reason || '—' }}
                <span v-for="(warn, i) in item.warnings" :key="'cw' + i" class="warn-inline">{{ warn }}</span>
              </td>
              <td>
                <button class="ghost small" type="button" @click="emit('inspectItem', item)">
                  送入解析
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>
