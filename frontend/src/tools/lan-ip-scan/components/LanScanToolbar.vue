<!-- LanScanToolbar.vue: 局域网扫描顶部工具栏组件，包含网卡/网段选择、单次与持续监测启停、图例与统计 -->
<script setup>
defineProps({
  interfaces: {
    type: Array,
    default: () => [],
  },
  selectedIface: {
    type: String,
    default: '',
  },
  prefix: {
    type: String,
    default: '',
  },
  intervalSec: {
    type: [Number, String],
    default: 5,
  },
  isScanning: {
    type: Boolean,
    default: false,
  },
  isMonitoring: {
    type: Boolean,
    default: false,
  },
  runnerRunning: {
    type: Boolean,
    default: false,
  },
  viewMode: {
    type: String,
    default: 'grid',
  },
  totalOnline: {
    type: Number,
    default: 0,
  },
  totalOffline: {
    type: Number,
    default: 0,
  },
})

defineEmits([
  'update:selectedIface',
  'update:prefix',
  'update:intervalSec',
  'update:viewMode',
  'iface-change',
  'prefix-change',
  'start-scan',
  'toggle-monitor',
  'export-csv',
])
</script>

<template>
  <div class="scan-toolbar">
    <div class="toolbar-group">
      <!-- 网卡下拉选择 -->
      <label class="inline-field">
        <span>网卡：</span>
        <select
          :value="selectedIface"
          @change="$emit('update:selectedIface', $event.target.value); $emit('iface-change')"
        >
          <option v-for="iface in interfaces" :key="iface.name" :value="iface.name">
            {{ iface.name }} ({{ iface.ip }})
          </option>
        </select>
      </label>

      <!-- 网段前缀 -->
      <label class="inline-field">
        <span>网段：</span>
        <input
          :value="prefix"
          type="text"
          class="prefix-input"
          placeholder="如 192.168.11"
          @input="$emit('update:prefix', $event.target.value)"
          @change="$emit('prefix-change', $event.target.value)"
        />
      </label>

      <!-- 单次扫描按钮 -->
      <button
        class="btn-start"
        :disabled="isScanning || runnerRunning || isMonitoring"
        type="button"
        @click="$emit('start-scan')"
      >
        {{ (isScanning || runnerRunning) && !isMonitoring ? '扫描中...' : '开始扫描' }}
      </button>

      <!-- 监测间隔 (秒) -->
      <label class="inline-field">
        <span>间隔：</span>
        <div class="interval-input-wrapper">
          <input
            :value="intervalSec"
            type="number"
            class="interval-input"
            min="0.1"
            step="1"
            placeholder="5"
            :disabled="(isScanning || runnerRunning) && !isMonitoring"
            @input="$emit('update:intervalSec', Number($event.target.value) || 5)"
          />
          <span class="interval-unit">秒</span>
        </div>
      </label>

      <!-- 实时监测控制按钮 -->
      <button
        :class="['btn-monitor', { active: isMonitoring }]"
        type="button"
        :disabled="(isScanning || runnerRunning) && !isMonitoring"
        @click="$emit('toggle-monitor')"
      >
        <span class="monitor-dot" v-if="isMonitoring"></span>
        {{ isMonitoring ? '停止实时监测' : '开启实时监测' }}
      </button>
    </div>

    <div class="toolbar-group meta-group">
      <!-- 图例 -->
      <div class="legend-bar">
        <span>图例：</span>
        <span class="legend-tag tag-offline"><i class="box-dot red"></i> 下线</span>
        <span class="legend-tag tag-online"><i class="box-dot green"></i> 上线</span>
        <span class="legend-tag tag-changed"><i class="box-dot yellow"></i> 状态变动</span>
      </div>

      <!-- 视图切换 -->
      <div class="view-toggle">
        <button
          :class="['toggle-btn', { active: viewMode === 'grid' }]"
          type="button"
          @click="$emit('update:viewMode', 'grid')"
        >
          网格显示
        </button>
        <button
          :class="['toggle-btn', { active: viewMode === 'list' }]"
          type="button"
          @click="$emit('update:viewMode', 'list')"
        >
          列表展示
        </button>
      </div>

      <!-- 导出按钮 -->
      <button class="ghost small" type="button" @click="$emit('export-csv')">
        导出 CSV
      </button>

      <!-- 数量统计 -->
      <div class="summary-counter">
        数量合计：<span class="txt-green">上线 {{ totalOnline }}</span>，<span class="txt-red">下线 {{ totalOffline }}</span>
      </div>
    </div>
  </div>
</template>
