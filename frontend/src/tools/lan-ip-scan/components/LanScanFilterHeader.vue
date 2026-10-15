<!-- LanScanFilterHeader.vue: 扫描结果状态栏组件，负责基准监测复位、上下线复选框联动与监测进度标签 -->
<script setup>
defineProps({
  isBaseline: {
    type: Boolean,
    default: true,
  },
  scannedCount: {
    type: Number,
    default: 0,
  },
  isMonitoring: {
    type: Boolean,
    default: false,
  },
  round: {
    type: Number,
    default: 0,
  },
  showOnline: {
    type: Boolean,
    default: false,
  },
  showOffline: {
    type: Boolean,
    default: false,
  },
  totalOnline: {
    type: Number,
    default: 0,
  },
  totalOffline: {
    type: Number,
    default: 0,
  },
  runnerRunning: {
    type: Boolean,
    default: false,
  },
})

defineEmits([
  'reset-baseline',
  'update:showOnline',
  'update:showOffline',
])
</script>

<template>
  <div class="scan-header">
    <div class="subnet-title">
      <h3>扫描结果</h3>
    </div>

    <!-- 基准监测 | 已监测X个 | [ ] 上线 | [ ] 下线 | 监测中徽章 -->
    <div class="filter-check-group">
      <button
        :class="['link-btn', { active: isBaseline }]"
        type="button"
        @click="$emit('reset-baseline')"
      >
        基准监测
      </button>

      <span v-if="scannedCount > 0" class="scanned-tag">
        已监测{{ scannedCount }}个<template v-if="isMonitoring"> (第{{ round || 1 }}轮)</template>
      </span>

      <label class="checkbox-label">
        <input
          type="checkbox"
          :checked="showOnline"
          @change="$emit('update:showOnline', $event.target.checked)"
        />
        <span>上线 <small v-if="totalOnline > 0">({{ totalOnline }})</small></span>
      </label>

      <label class="checkbox-label">
        <input
          type="checkbox"
          :checked="showOffline"
          @change="$emit('update:showOffline', $event.target.checked)"
        />
        <span>下线 <small v-if="totalOffline > 0">({{ totalOffline }})</small></span>
      </label>

      <span :class="['status-text-badge', runnerRunning || isMonitoring ? 'running' : 'idle']">
        {{ isMonitoring ? '实时监测中' : (runnerRunning ? '扫描中' : (scannedCount === 0 ? '未监测' : '已完成')) }}
      </span>
    </div>
  </div>
</template>
