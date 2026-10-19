<!-- PortScanModal.vue: 端口扫描独立弹窗组件，支持单IP范围/列表、网段及CIDR多模式与实时日志终端 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  modal: {
    type: Object,
    required: true,
  },
})

defineEmits([
  'close',
  'start-scan',
  'stop-scan',
  'copy-results',
])
</script>

<template>
  <div v-if="visible" class="port-scan-modal-overlay" @click.self="$emit('close')">
    <div class="port-scan-win">
      <header class="port-scan-win-head">
        <div class="win-title">
          <IconBase name="network" :size="16" class="win-icon" />
          <span>端口扫描</span>
        </div>
        <button class="win-btn-close" type="button" title="关闭" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </header>

      <div class="port-scan-win-body">
        <!-- 区域 1：单个IP批量端口扫描 -->
        <div class="ps-section">
          <div class="ps-section-title">单个IP批量端口扫描</div>
          <div class="ps-row">
            <span class="ps-label">IP或域名</span>
            <input v-model="modal.targetIp" type="text" class="ps-input ip-domain-input" />
            
            <span class="ps-label">端口:</span>
            <input v-model.number="modal.singleStartPort" type="number" class="ps-input num-input" min="1" max="65535" />
            <span class="ps-sep">-</span>
            <input v-model.number="modal.singleEndPort" type="number" class="ps-input num-input" min="1" max="65535" />

            <button
              class="ps-btn btn-scan"
              type="button"
              :disabled="modal.isScanning"
              @click="$emit('start-scan', 'single-range')"
            >
              扫描
            </button>
            <button
              class="ps-btn btn-stop"
              type="button"
              :disabled="!modal.isScanning"
              @click="$emit('stop-scan')"
            >
              停止
            </button>

            <span class="ps-label tcp-timeout-label">TCP超时毫秒:</span>
            <input v-model.number="modal.tcpTimeoutMs" type="number" class="ps-input timeout-input" min="10" max="10000" />
          </div>

          <div class="ps-row">
            <span class="ps-label">多个端口范围</span>
            <input v-model="modal.singlePortsList" type="text" class="ps-input ports-list-input" placeholder="如 80, 443, 8080-8090" />
            <button
              class="ps-btn btn-scan"
              type="button"
              :disabled="modal.isScanning"
              @click="$emit('start-scan', 'single-list')"
            >
              扫描
            </button>
            <button
              class="ps-btn btn-stop"
              type="button"
              :disabled="!modal.isScanning"
              @click="$emit('stop-scan')"
            >
              停止
            </button>
          </div>
        </div>

        <!-- 区域 2：IP段多个端口扫描（结束值可为空） -->
        <div class="ps-section">
          <div class="ps-section-title">IP段多个端口扫描（结束值可为空）</div>
          <div class="ps-row">
            <span class="ps-label">IP网段:</span>
            <input v-model="modal.rangeSubnet" type="text" class="ps-input subnet-input" placeholder="127.0.0." />

            <span class="ps-label">开始:</span>
            <input v-model.number="modal.rangeStart" type="number" class="ps-input num-input-small" min="1" max="255" />

            <span class="ps-label">结束:</span>
            <input v-model.number="modal.rangeEnd" type="number" class="ps-input num-input-small" min="1" max="255" />

            <span class="ps-label">端口:</span>
            <input v-model="modal.rangePorts" type="text" class="ps-input ports-short-input" placeholder="25, 80, 443" />

            <button
              class="ps-btn btn-scan"
              type="button"
              :disabled="modal.isScanning"
              @click="$emit('start-scan', 'subnet-list')"
            >
              扫描
            </button>
            <button
              class="ps-btn btn-stop"
              type="button"
              :disabled="!modal.isScanning"
              @click="$emit('stop-scan')"
            >
              停止
            </button>
          </div>

          <div class="ps-row">
            <span class="ps-label">IP/掩码位</span>
            <div class="ip-cidr-group">
              <input v-model.number="modal.ip1" type="number" class="ps-input octet-input" min="0" max="255" />
              <input v-model.number="modal.ip2" type="number" class="ps-input octet-input" min="0" max="255" />
              <input v-model.number="modal.ip3" type="number" class="ps-input octet-input" min="0" max="255" />
              <input v-model.number="modal.ip4" type="number" class="ps-input octet-input" min="0" max="255" />
              <span class="ps-sep">/</span>
              <input v-model.number="modal.cidrPrefix" type="number" class="ps-input octet-input" min="1" max="32" />
            </div>

            <button
              class="ps-btn btn-scan"
              type="button"
              :disabled="modal.isScanning"
              @click="$emit('start-scan', 'cidr-list')"
            >
              扫描
            </button>
            <button
              class="ps-btn btn-stop"
              type="button"
              :disabled="!modal.isScanning"
              @click="$emit('stop-scan')"
            >
              停止
            </button>
          </div>
        </div>

        <!-- 区域 3：端口扫描结果展示区 -->
        <div class="ps-results-section">
          <div class="ps-results-header">
            <span>端口扫描结果</span>
            <button
              type="button"
              class="ps-copy-btn"
              @click="$emit('copy-results', modal.resultsText, 'portscan-logs', '端口扫描结果')"
            >
              复制结果
            </button>
          </div>
          <textarea
            id="port-scan-textarea"
            class="ps-results-textarea"
            readonly
            :value="modal.resultsText"
            placeholder="扫描结果将在此处实时打印..."
          ></textarea>
        </div>
      </div>
    </div>
  </div>
</template>
