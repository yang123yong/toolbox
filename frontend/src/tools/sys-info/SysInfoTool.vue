<!-- 系统硬件、运行状态与网卡磁盘信息查看工具主入口 -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useSysInfo } from './composables/useSysInfo.js'
import SysInfoToolbar from './components/SysInfoToolbar.vue'
import MetricsOverview from './components/MetricsOverview.vue'
import HardwareSection from './components/HardwareSection.vue'
import DisksSection from './components/DisksSection.vue'
import NetworkSection from './components/NetworkSection.vue'
import './styles/sys-info.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const {
  runner,
  sysData,
  activeTab,
  autoRefresh,
  errorMsg,
  fetchSysInfo,
  getMemoryStatusColor,
  copyReport,
  copyJson,
  copyFieldValue,
} = useSysInfo()
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    @run="fetchSysInfo"
  >
    <template #toolbar>
      <SysInfoToolbar
        :runner="runner"
        :sys-data="sysData"
        v-model:active-tab="activeTab"
        v-model:auto-refresh="autoRefresh"
        @refresh="fetchSysInfo"
        @copy-report="copyReport"
        @copy-json="copyJson"
      />
    </template>

    <div class="sys-container">
      <div v-if="!sysData && runner.running" class="loading-state">
        <div class="spinner"></div>
        <span>正在读取本地硬件及系统配置...</span>
      </div>

      <div v-else-if="!sysData && errorMsg" class="sys-error-state">
        <IconBase name="alert-circle" :size="24" />
        <span>{{ errorMsg }}</span>
        <button class="btn-refresh" type="button" @click="fetchSysInfo()">重新采集</button>
      </div>

      <template v-else-if="sysData">
        <!-- 顶部核心指标速览面板 -->
        <MetricsOverview
          :sys-data="sysData"
          :get-memory-status-color="getMemoryStatusColor"
        />

        <!-- TAB 1: 系统与硬件 -->
        <HardwareSection
          v-if="activeTab === 'overview'"
          :sys-data="sysData"
          @copy-value="copyFieldValue"
        />

        <!-- TAB 2: 磁盘存储 -->
        <DisksSection
          v-else-if="activeTab === 'disks'"
          :disks="sysData.disks"
          :get-memory-status-color="getMemoryStatusColor"
        />

        <!-- TAB 3: 网卡设备 -->
        <NetworkSection
          v-else-if="activeTab === 'net'"
          :net-ifs="sysData.netIfs"
          @copy-value="copyFieldValue"
        />
      </template>
    </div>
  </ToolLayout>
</template>
