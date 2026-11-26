<!-- 系统信息顶部操作栏（刷新硬件数据、复制系统报告与分页切换）组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  runner: {
    type: Object,
    required: true,
  },
  sysData: {
    type: Object,
    default: null,
  },
  activeTab: {
    type: String,
    required: true,
  },
  autoRefresh: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['refresh', 'copy-report', 'copy-json', 'update:activeTab', 'update:autoRefresh'])
</script>

<template>
  <div class="sys-toolbar">
    <div class="toolbar-left">
      <button
        class="btn-refresh"
        type="button"
        :disabled="runner.running"
        @click="emit('refresh')"
      >
        <IconBase
          name="refresh"
          :size="14"
          :class="{ 'spin-rotate': runner.running }"
        />
        <span>刷新系统信息</span>
      </button>
      <button
        class="ghost small"
        :class="{ 'auto-refresh-active': autoRefresh }"
        type="button"
        title="每 5 秒自动采集内存、运行时间与网卡状态"
        @click="emit('update:autoRefresh', !autoRefresh)"
      >
        <IconBase name="clock" :size="13" />
        <span>{{ autoRefresh ? '自动刷新: 开 (5s)' : '自动刷新: 关' }}</span>
      </button>
      <button
        class="ghost small"
        type="button"
        :disabled="!sysData"
        @click="emit('copy-report')"
      >
        <IconBase name="copy" :size="13" />
        <span>复制报告</span>
      </button>
      <button
        class="ghost small"
        type="button"
        :disabled="!sysData"
        @click="emit('copy-json')"
      >
        <IconBase name="braces" :size="13" />
        <span>复制 JSON</span>
      </button>
    </div>

    <div v-if="sysData" class="tab-nav">
      <button
        :class="['tab-btn', { active: activeTab === 'overview' }]"
        type="button"
        @click="emit('update:activeTab', 'overview')"
      >
        <IconBase name="monitor" :size="13" />
        <span>系统与硬件</span>
      </button>
      <button
        :class="['tab-btn', { active: activeTab === 'disks' }]"
        type="button"
        @click="emit('update:activeTab', 'disks')"
      >
        <IconBase name="server" :size="13" />
        <span>磁盘存储 ({{ sysData.disks ? sysData.disks.length : 0 }})</span>
      </button>
      <button
        :class="['tab-btn', { active: activeTab === 'net' }]"
        type="button"
        @click="emit('update:activeTab', 'net')"
      >
        <IconBase name="network" :size="13" />
        <span>网卡设备 ({{ sysData.netIfs ? sysData.netIfs.length : 0 }})</span>
      </button>
    </div>
  </div>
</template>
