<!-- 系统基本环境、登录用户与硬件内存详情面板组件 -->
<script setup>
defineProps({
  sysData: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['copy-value'])
</script>

<template>
  <div class="tab-pane">
    <div class="info-section">
      <div class="section-head">
        <h3>基本环境与用户（点击数值可快速复制）</h3>
      </div>
      <div class="info-grid">
        <div class="info-row clickable-row" @click="emit('copy-value', sysData.os.caption, '操作系统')">
          <span class="info-label">操作系统</span>
          <span class="info-val font-mono">{{ sysData.os.caption }}</span>
        </div>
        <div class="info-row clickable-row" @click="emit('copy-value', sysData.os.hostname, '主机名称')">
          <span class="info-label">主机名称 (Hostname)</span>
          <span class="info-val font-mono">{{ sysData.os.hostname }}</span>
        </div>
        <div class="info-row clickable-row" @click="emit('copy-value', sysData.env.computerName, '计算机名')">
          <span class="info-label">计算机名 (COMPUTERNAME)</span>
          <span class="info-val font-mono">{{ sysData.env.computerName || '-' }}</span>
        </div>
        <div class="info-row clickable-row" @click="emit('copy-value', sysData.os.username, '登录用户')">
          <span class="info-label">当前登录用户</span>
          <span class="info-val font-mono">{{ sysData.os.username }}</span>
        </div>
        <div class="info-row">
          <span class="info-label">系统内核/架构</span>
          <span class="info-val font-mono">{{ sysData.os.goos }} / {{ sysData.os.goarch }}</span>
        </div>
        <div class="info-row">
          <span class="info-label">Go 运行环境</span>
          <span class="info-val font-mono">{{ sysData.os.goVersion }}</span>
        </div>
        <div class="info-row clickable-row" @click="emit('copy-value', sysData.env.systemRoot, '系统目录')">
          <span class="info-label">系统目录 (SystemRoot)</span>
          <span class="info-val font-mono">{{ sysData.env.systemRoot || '-' }}</span>
        </div>
        <div class="info-row clickable-row" @click="emit('copy-value', sysData.env.tempDir, '临时目录')">
          <span class="info-label">临时目录 (TempDir)</span>
          <span class="info-val font-mono">{{ sysData.env.tempDir }}</span>
        </div>
      </div>
    </div>

    <div class="info-section">
      <div class="section-head">
        <h3>处理器与物理内存</h3>
      </div>
      <div class="info-grid">
        <div class="info-row">
          <span class="info-label">CPU 完整型号</span>
          <span class="info-val font-mono">{{ sysData.cpu.model }}</span>
        </div>
        <div class="info-row">
          <span class="info-label">逻辑 CPU 核心数</span>
          <span class="info-val font-mono">{{ sysData.cpu.logicalCores }} 核心</span>
        </div>
        <div class="info-row">
          <span class="info-label">物理内存总量</span>
          <span class="info-val font-mono">{{ sysData.memory.totalMB }} MB ({{ (sysData.memory.totalBytes / (1024*1024*1024)).toFixed(2) }} GB)</span>
        </div>
        <div class="info-row">
          <span class="info-label">已用内存</span>
          <span class="info-val font-mono">{{ sysData.memory.usedMB }} MB ({{ sysData.memory.usedPercent }}%)</span>
        </div>
        <div class="info-row">
          <span class="info-label">可用物理内存</span>
          <span class="info-val font-mono">{{ sysData.memory.availMB }} MB</span>
        </div>
      </div>
    </div>
  </div>
</template>
