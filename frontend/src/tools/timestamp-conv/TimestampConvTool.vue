<!-- Unix 时间戳与标准日期时间互转工具主入口组件 -->
<script setup>
import { computed, inject, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useTimestampConv } from './composables/useTimestampConv.js'
import TimestampToolbar from './components/TimestampToolbar.vue'
import TimestampToDateCard from './components/TimestampToDateCard.vue'
import DateToTimestampCard from './components/DateToTimestampCard.vue'
import './styles/timestamp-conv.css'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'timestamp-conv'))

const {
  runner,
  isLiveTicking,
  nowState,
  tsState,
  dateState,
  toggleLiveClock,
  convertTsToDate,
  convertDateToTs,
  useCurrentTsForInput,
  clearTsInput,
  useCurrentDateForInput,
  clearDateInput,
  setDatePreset,
  handleCopy,
} = useTimestampConv({ isActive })
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    @run="convertTsToDate"
  >
    <template #toolbar>
      <TimestampToolbar
        :is-live-ticking="isLiveTicking"
        :now-formatted="nowState.formatted"
        :now-sec="nowState.sec"
        :now-ms="nowState.ms"
        @toggle-clock="toggleLiveClock"
        @copy-sec="handleCopy(nowState.sec, '当前秒级时间戳')"
        @copy-ms="handleCopy(nowState.ms, '当前毫秒时间戳')"
      />
    </template>

    <div class="ts-container">
      <!-- 模块 1：Unix 时间戳 => 日期时间 -->
      <TimestampToDateCard
        :ts-state="tsState"
        @convert="convertTsToDate"
        @use-current-ts="useCurrentTsForInput"
        @clear="clearTsInput"
        @copy="handleCopy"
      />

      <!-- 模块 2：日期时间 => Unix 时间戳 -->
      <DateToTimestampCard
        :date-state="dateState"
        @convert="convertDateToTs"
        @use-current-date="useCurrentDateForInput"
        @clear="clearDateInput"
        @set-preset="setDatePreset"
        @copy="handleCopy"
      />
    </div>
  </ToolLayout>
</template>
