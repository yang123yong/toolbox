<!-- 日期时间转换为 Unix 时间戳卡片组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  dateState: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['convert', 'use-current-date', 'clear', 'set-preset', 'copy'])
</script>

<template>
  <div class="ts-card-box card-box">
    <div class="ts-card-head card-head">
      <div class="ts-card-title card-title">
        <span class="ts-card-icon card-icon">
          <IconBase name="clock" :size="15" />
        </span>
        <span>日期时间 → Unix 时间戳 (Date to Timestamp)</span>
      </div>
      <div class="ts-preset-btns preset-btns">
        <button class="ghost small" type="button" @click="emit('use-current-date')">当前时间</button>
        <button class="ghost small" type="button" @click="emit('set-preset', 'today_start')">今日 00:00</button>
        <button class="ghost small" type="button" @click="emit('set-preset', 'today_end')">今日 23:59</button>
        <button class="ghost small" type="button" @click="emit('set-preset', 'sub_1h')">-1小时</button>
        <button class="ghost small" type="button" @click="emit('set-preset', 'add_1h')">+1小时</button>
        <button class="ghost small" type="button" @click="emit('set-preset', 'sub_1d')">-1天</button>
        <button class="ghost small" type="button" @click="emit('set-preset', 'add_1d')">+1天</button>
        <button v-if="dateState.input" class="ghost small" type="button" @click="emit('clear')">清空</button>
      </div>
    </div>

    <div class="ts-card-body card-body">
      <div class="ts-form-row form-row">
        <label class="ts-field-label field-label">日期时间：</label>
        <input
          v-model="dateState.input"
          type="text"
          class="ts-input date-input"
          placeholder="如 2026-09-15 16:59:48、2026-09-15T16:59:48 或 20260915165948..."
          @keyup.enter="emit('convert')"
        />

        <label class="ts-field-label field-label">时区：</label>
        <select v-model="dateState.timezone" class="ts-select" @change="emit('convert')">
          <option value="local">本地时区 (Local)</option>
          <option value="UTC">UTC (协调世界时)</option>
          <option value="Asia/Shanghai">北京时间 (UTC+8)</option>
          <option value="Asia/Tokyo">东京 (UTC+9)</option>
          <option value="Europe/London">伦敦 (UTC+0)</option>
          <option value="America/New_York">纽约 (UTC-5)</option>
        </select>

        <button class="ts-submit-btn btn-primary" type="button" @click="emit('convert')">
          <IconBase name="arrow-up" :size="13" />
          <span>转换戳值</span>
        </button>
      </div>

      <div v-if="dateState.error" class="error-tip">
        <IconBase name="alert-circle" :size="14" />
        <span>{{ dateState.error }}</span>
      </div>

      <!-- 转换结果网格 (2x2 对称四宫格，微秒/纳秒使用精确字符串无损展示) -->
      <div v-if="dateState.result" class="ts-result-grid result-grid">
        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">秒 (s) - 10 位</span>
          <div class="ts-res-val-box res-val-box">
            <span class="ts-res-val res-val font-mono highlight">{{ dateState.result.timestampSecStr ?? dateState.result.timestampSec }}</span>
            <button
              class="copy-btn"
              type="button"
              @click="emit('copy', dateState.result.timestampSecStr ?? dateState.result.timestampSec, '秒级时间戳')"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
          </div>
        </div>

        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">毫秒 (ms) - 13 位</span>
          <div class="ts-res-val-box res-val-box">
            <span class="ts-res-val res-val font-mono highlight">{{ dateState.result.timestampMSStr ?? dateState.result.timestampMS }}</span>
            <button
              class="copy-btn"
              type="button"
              @click="emit('copy', dateState.result.timestampMSStr ?? dateState.result.timestampMS, '毫秒时间戳')"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
          </div>
        </div>

        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">微秒 (µs) - 16 位</span>
          <div class="ts-res-val-box res-val-box">
            <span class="ts-res-val res-val font-mono" :title="dateState.result.timestampUSStr ?? dateState.result.timestampUS">{{ dateState.result.timestampUSStr ?? dateState.result.timestampUS }}</span>
            <button
              class="copy-btn"
              type="button"
              @click="emit('copy', dateState.result.timestampUSStr ?? dateState.result.timestampUS, '微秒时间戳')"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
          </div>
        </div>

        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">纳秒 (ns) - 19 位</span>
          <div class="ts-res-val-box res-val-box">
            <span class="ts-res-val res-val font-mono" :title="dateState.result.timestampNSStr ?? dateState.result.timestampNS">{{ dateState.result.timestampNSStr ?? dateState.result.timestampNS }}</span>
            <button
              class="copy-btn"
              type="button"
              @click="emit('copy', dateState.result.timestampNSStr ?? dateState.result.timestampNS, '纳秒时间戳')"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
