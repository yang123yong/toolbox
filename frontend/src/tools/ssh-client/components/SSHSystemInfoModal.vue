<!-- SSHSystemInfoModal.vue: 远程服务器硬件规格与操作系统详细信息弹窗 (遵循系统模态框视觉规范) -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  monitorData: { type: Object, default: () => null },
})

const emit = defineEmits(['close'])

const copiedKey = ref('')

function copyValue(val, key) {
  if (!val) return
  navigator.clipboard?.writeText(val).then(() => {
    copiedKey.value = key
    setTimeout(() => {
      if (copiedKey.value === key) {
        copiedKey.value = ''
      }
    }, 1500)
  })
}
</script>

<template>
  <div v-if="visible" class="ssh-modal-backdrop" @click.self="emit('close')">
    <div class="ssh-modal-card sysinfo-modal-card" @click.stop>
      <!-- 模态框顶部标准标题栏 -->
      <div class="ssh-modal-header">
        <div class="header-title-wrap">
          <div class="modal-badge-icon">
            <IconBase name="server" :size="16" />
          </div>
          <span class="modal-title">服务器系统规格详情</span>
        </div>
        <button class="modal-close-btn" type="button" title="关闭" @click="emit('close')">
          <IconBase name="close" :size="12" />
        </button>
      </div>

      <!-- 模态框主体内容区 (分组双列响应式排版) -->
      <div class="ssh-modal-body sysinfo-modal-body">
        <div v-if="!monitorData" class="sysinfo-empty">暂无系统信息</div>
        <div v-else class="sysinfo-sections-wrap">
          <!-- 分组 1: 操作系统与硬件微架构 -->
          <div class="sysinfo-group">
            <div class="group-header">
              <IconBase name="monitor" :size="14" />
              <span>操作系统与计算架构</span>
            </div>

            <div class="spec-grid">
              <div class="spec-card">
                <span class="spec-label">操作系统</span>
                <span class="spec-val" :title="monitorData.sysInfo?.osName">
                  {{ monitorData.sysInfo?.osName || 'Linux' }}
                </span>
              </div>

              <div class="spec-card">
                <span class="spec-label">系统架构</span>
                <span class="spec-val">{{ monitorData.sysInfo?.arch || 'x86_64' }}</span>
              </div>

              <div class="spec-card full-row">
                <span class="spec-label">Linux 内核</span>
                <div class="spec-val-wrap">
                  <span class="spec-val mono" :title="monitorData.sysInfo?.kernel">
                    {{ monitorData.sysInfo?.kernel || '-' }}
                  </span>
                  <button
                    v-if="monitorData.sysInfo?.kernel"
                    class="spec-copy-btn"
                    type="button"
                    :title="copiedKey === 'kernel' ? '已复制' : '复制内核版本'"
                    @click="copyValue(monitorData.sysInfo?.kernel, 'kernel')"
                  >
                    <IconBase :name="copiedKey === 'kernel' ? 'check' : 'copy'" :size="11" />
                  </button>
                </div>
              </div>

              <div class="spec-card full-row">
                <span class="spec-label">处理器型号 (CPU)</span>
                <span class="spec-val" :title="monitorData.sysInfo?.cpuModel">
                  {{ monitorData.sysInfo?.cpuModel || '未知处理器' }}
                </span>
              </div>

              <div class="spec-card">
                <span class="spec-label">CPU 逻辑核心</span>
                <span class="spec-val highlight">{{ monitorData.sysInfo?.cpuCores || 1 }} 核心</span>
              </div>

              <div class="spec-card">
                <span class="spec-label">主机名称</span>
                <div class="spec-val-wrap">
                  <span class="spec-val mono" :title="monitorData.sysInfo?.hostname">
                    {{ monitorData.sysInfo?.hostname || '-' }}
                  </span>
                  <button
                    v-if="monitorData.sysInfo?.hostname"
                    class="spec-copy-btn"
                    type="button"
                    :title="copiedKey === 'hostname' ? '已复制' : '复制主机名'"
                    @click="copyValue(monitorData.sysInfo?.hostname, 'hostname')"
                  >
                    <IconBase :name="copiedKey === 'hostname' ? 'check' : 'copy'" :size="11" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- 分组 2: 运行负载、网络与内存存储 -->
          <div class="sysinfo-group">
            <div class="group-header">
              <IconBase name="activity" :size="14" />
              <span>运行负载与资源状态</span>
            </div>

            <div class="spec-grid">
              <div class="spec-card">
                <span class="spec-label">远程连接地址</span>
                <div class="spec-val-wrap">
                  <span class="spec-val mono">{{ monitorData.ip }}:{{ monitorData.port }}</span>
                  <button
                    class="spec-copy-btn"
                    type="button"
                    :title="copiedKey === 'addr' ? '已复制' : '复制连接地址'"
                    @click="copyValue(`${monitorData.ip}:${monitorData.port}`, 'addr')"
                  >
                    <IconBase :name="copiedKey === 'addr' ? 'check' : 'copy'" :size="11" />
                  </button>
                </div>
              </div>

              <div class="spec-card">
                <span class="spec-label">当前往返延时</span>
                <span class="latency-badge" :class="{ 'is-local': monitorData.isLocal }">
                  {{ monitorData.latencyLabel }}
                </span>
              </div>

              <div class="spec-card">
                <span class="spec-label">连续开机时间</span>
                <span class="spec-val highlight">{{ monitorData.uptimeText || '-' }}</span>
              </div>

              <div class="spec-card">
                <span class="spec-label">系统平均负载 (1/5/15m)</span>
                <span class="spec-val mono">
                  {{ monitorData.loadAvg?.load1 }}, {{ monitorData.loadAvg?.load5 }}, {{ monitorData.loadAvg?.load15 }}
                </span>
              </div>

              <div class="spec-card">
                <span class="spec-label">物理内存总量</span>
                <span class="spec-val highlight">{{ monitorData.memory?.totalFormatted || '-' }}</span>
              </div>

              <div class="spec-card">
                <span class="spec-label">虚拟交换分区 (Swap)</span>
                <span class="spec-val">
                  {{ monitorData.swap?.totalFormatted === '0' ? '未开启 / 0' : monitorData.swap?.totalFormatted }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 模态框底部操作栏 -->
      <div class="ssh-modal-footer">
        <div class="footer-tip">
          <span class="tip-dot"></span>
          <span>指标数据由底层 /proc 虚拟文件系统毫秒级实时采集</span>
        </div>
        <div class="footer-right-btns">
          <button class="ssh-btn cancel-btn" type="button" @click="emit('close')">
            关闭
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.sysinfo-modal-card {
  max-width: 620px;
  width: 92%;
}

.sysinfo-modal-body {
  padding: 16px 20px;
  max-height: 75vh;
  overflow-y: auto;
}

.sysinfo-empty {
  text-align: center;
  padding: 32px;
  color: var(--text-secondary, #64748b);
  font-size: 13px;
}

.sysinfo-sections-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sysinfo-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.group-header {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-secondary, #475569);
  padding-bottom: 2px;
}

.spec-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 8px;
}

.spec-card {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 3px;
  padding: 7px 11px;
  background: var(--bg-hover, #f8fafc);
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 6px;
  min-height: 48px;
  box-sizing: border-box;
}

.spec-card.full-row {
  grid-column: span 2;
}

.spec-label {
  font-size: 11px;
  font-weight: 500;
  color: var(--text-secondary, #64748b);
  letter-spacing: 0.2px;
}

.spec-val {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text, #1e293b);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.spec-val.mono {
  font-family: Consolas, monospace;
  font-size: 12px;
}

.spec-val.highlight {
  color: #2563eb;
}

.spec-val-wrap {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.spec-copy-btn {
  background: transparent;
  border: none;
  color: var(--text-secondary, #94a3b8);
  padding: 2px;
  border-radius: 3px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
  flex-shrink: 0;
}

.spec-copy-btn:hover {
  background: rgba(0, 0, 0, 0.08);
  color: #2563eb;
}

.latency-badge {
  display: inline-flex;
  align-items: center;
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 4px;
  background: rgba(37, 99, 235, 0.1);
  color: #2563eb;
  width: fit-content;
}

.latency-badge.is-local {
  background: rgba(16, 185, 129, 0.12);
  color: #059669;
}

.footer-tip {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--text-secondary, #64748b);
}

.tip-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #10b981;
}

/* ==================== 暗色模式高保真适配 ==================== */
html[data-theme='dark'] .spec-card,
:root[data-theme='dark'] .spec-card {
  background: #21262d;
  border-color: #30363d;
}

html[data-theme='dark'] .group-header,
:root[data-theme='dark'] .group-header {
  color: #8b949e;
}

html[data-theme='dark'] .spec-label,
:root[data-theme='dark'] .spec-label {
  color: #8b949e;
}

html[data-theme='dark'] .spec-val,
:root[data-theme='dark'] .spec-val {
  color: #f0f6fc;
}

html[data-theme='dark'] .spec-val.highlight,
:root[data-theme='dark'] .spec-val.highlight {
  color: #58a6ff;
}

html[data-theme='dark'] .spec-copy-btn:hover,
:root[data-theme='dark'] .spec-copy-btn:hover {
  background: #30363d;
  color: #58a6ff;
}

html[data-theme='dark'] .latency-badge,
:root[data-theme='dark'] .latency-badge {
  background: rgba(56, 139, 253, 0.18);
  color: #58a6ff;
}

html[data-theme='dark'] .latency-badge.is-local,
:root[data-theme='dark'] .latency-badge.is-local {
  background: rgba(46, 160, 67, 0.2);
  color: #3fb950;
}

html[data-theme='dark'] .footer-tip,
:root[data-theme='dark'] .footer-tip {
  color: #8b949e;
}
</style>
