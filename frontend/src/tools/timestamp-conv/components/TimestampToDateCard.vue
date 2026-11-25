<!-- Unix 时间戳转换为日期时间卡片组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { UNIT_LABELS } from '../utils/timestampPrefs.js'

defineProps({
  tsState: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['convert', 'use-current-ts', 'clear', 'copy'])
</script>

<template>
  <div class="ts-card-box card-box">
    <div class="ts-card-head card-head">
      <div class="ts-card-title card-title">
        <span class="ts-card-icon card-icon">
          <IconBase name="clock" :size="15" />
        </span>
        <span>Unix 时间戳 → 日期时间 (Timestamp to Date)</span>
      </div>
      <div class="ts-preset-btns preset-btns">
        <button class="ghost small" type="button" @click="emit('use-current-ts')">
          <IconBase name="clock" :size="12" />
          <span>填入当前时间戳</span>
        </button>
        <button v-if="tsState.input" class="ghost small" type="button" @click="emit('clear')">
          <span>清空</span>
        </button>
      </div>
    </div>

    <div class="ts-card-body card-body">
      <div class="ts-form-row form-row">
        <label class="ts-field-label field-label">时间戳：</label>
        <input
          v-model="tsState.input"
          type="text"
          class="ts-input"
          placeholder="请输入 10 位(秒) / 13 位(毫秒) 时间戳..."
          @keyup.enter="emit('convert')"
        />

        <label class="ts-field-label field-label">单位：</label>
        <select v-model="tsState.unit" class="ts-select" @change="emit('convert')">
          <option value="auto">自动识别 (Auto)</option>
          <option value="s">秒 (s)</option>
          <option value="ms">毫秒 (ms)</option>
          <option value="us">微秒 (µs)</option>
          <option value="ns">纳秒 (ns)</option>
        </select>

        <label class="ts-field-label field-label">时区：</label>
        <select v-model="tsState.timezone" class="ts-select" @change="emit('convert')">
          <option value="local">本地时区 (Local)</option>
          <option value="UTC">UTC (协调世界时)</option>
          <option value="Asia/Shanghai">北京时间 (UTC+8)</option>
          <option value="Asia/Tokyo">东京 (UTC+9)</option>
          <option value="Europe/London">伦敦 (UTC+0)</option>
          <option value="America/New_York">纽约 (UTC-5)</option>
        </select>

        <button class="ts-submit-btn btn-primary" type="button" @click="emit('convert')">
          <IconBase name="arrow-down" :size="13" />
          <span>转换日期</span>
        </button>
      </div>

      <div v-if="tsState.error" class="error-tip">
        <IconBase name="alert-circle" :size="14" />
        <span>{{ tsState.error }}</span>
      </div>

      <!-- 识别精度与相对时间条 -->
      <div v-if="tsState.result" class="ts-meta-bar">
        <span class="ts-meta-chip">
          识别单位: <strong>{{ UNIT_LABELS[tsState.result.detectedUnit] || tsState.result.detectedUnit }}</strong>
        </span>
        <span v-if="tsState.result.relative" class="ts-meta-chip accent">
          相对当前: <strong>{{ tsState.result.relative }}</strong>
        </span>
      </div>

      <!-- 转换结果网格 (2x2 对称四宫格) -->
      <div v-if="tsState.result" class="ts-result-grid result-grid">
        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">格式化日期时间 (Y-m-d H:i:s.ms)</span>
          <div class="ts-res-val-box res-val-box">
            <span class="ts-res-val res-val font-mono highlight" :title="tsState.result.formatted">{{ tsState.result.formatted }}</span>
            <button
              class="copy-btn"
              type="button"
              @click="emit('copy', tsState.result.formatted, '格式化日期时间')"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
          </div>
        </div>

        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">ISO 8601 (RFC 3339)</span>
          <div class="ts-res-val-box res-val-box">
            <span class="ts-res-val res-val font-mono" :title="tsState.result.iso8601">{{ tsState.result.iso8601 }}</span>
            <button
              class="copy-btn"
              type="button"
              @click="emit('copy', tsState.result.iso8601, 'ISO 8601')"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
          </div>
        </div>

        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">RFC 2822 / 1123 格式</span>
          <div class="ts-res-val-box res-val-box">
            <span class="ts-res-val res-val font-mono" :title="tsState.result.rfc2822">{{ tsState.result.rfc2822 }}</span>
            <button
              class="copy-btn"
              type="button"
              @click="emit('copy', tsState.result.rfc2822, 'RFC 2822')"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
          </div>
        </div>

        <div class="ts-res-item res-item">
          <span class="ts-res-label res-label">星期 / 年中第几天 / 生效时区</span>
          <div class="ts-res-val-box res-val-box">
            <span
              class="ts-res-val res-val"
              :title="`${tsState.result.dayOfWeek} (第 ${tsState.result.dayOfYear} 天) · ${tsState.result.timezoneName}`"
            >
              {{ tsState.result.dayOfWeek }} (第 {{ tsState.result.dayOfYear }} 天) · [{{ tsState.result.timezoneName }}]
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
