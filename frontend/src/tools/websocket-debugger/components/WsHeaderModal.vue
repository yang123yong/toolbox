<!-- WsHeaderModal.vue: WebSocket 握手请求头、子协议与高级心跳设置弹窗 -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  config: { type: Object, required: true },
})

const emit = defineEmits(['close'])

function addHeader() {
  props.config.headers.push({ key: '', value: '' })
}

function removeHeader(index) {
  props.config.headers.splice(index, 1)
}

function handleClose() {
  emit('close')
}
</script>

<template>
  <div v-if="visible" class="ws-modal-overlay" @click.self="handleClose">
    <div class="ws-modal-card">
      <div class="ws-modal-header">
        <div class="ws-modal-title">
          <IconBase name="settings" :size="18" />
          <span>WebSocket 高级连接与握手配置</span>
        </div>
        <button class="ws-btn-icon-square" type="button" title="关闭" @click="handleClose">
          <IconBase name="close" :size="16" />
        </button>
      </div>

      <div class="ws-modal-body">
        <!-- 1. 自定义握手 Headers -->
        <div class="ws-form-section">
          <div class="section-title-row">
            <span class="section-title">自定义握手请求头 (Handshake Headers)</span>
            <button class="ws-btn-subtle" type="button" @click="addHeader">
              <IconBase name="plus" :size="14" />
              <span>添加 Header</span>
            </button>
          </div>
          <p class="section-desc">支持在握手阶段传递 Authorization Token、Cookie 或平台租户标识</p>

          <div v-if="config.headers.length === 0" class="empty-headers-hint">
            暂无自定义请求头，点击右上角「添加 Header」进行配置
          </div>

          <div v-else class="headers-list">
            <div v-for="(h, idx) in config.headers" :key="idx" class="header-row">
              <input
                v-model="h.key"
                class="ws-input key-input"
                placeholder="Header 名称 (如 Authorization)"
              />
              <input
                v-model="h.value"
                class="ws-input val-input"
                placeholder="Header 值 (如 Bearer token_xxx)"
              />
              <button
                class="ws-btn-icon-square danger-btn"
                type="button"
                title="删除"
                @click="removeHeader(idx)"
              >
                <IconBase name="trash" :size="14" />
              </button>
            </div>
          </div>
        </div>

        <!-- 2. 子协议 Sec-WebSocket-Protocol -->
        <div class="ws-form-section">
          <label class="section-title">子协议 (Sec-WebSocket-Protocol)</label>
          <p class="section-desc">多个子协议请用英文逗号分隔，如：chat, v1.proto</p>
          <input
            v-model="config.protocols"
            class="ws-input"
            placeholder="可选，留空则不传递子协议"
          />
        </div>

        <!-- 3. 心跳保活 (Keep-Alive) -->
        <div class="ws-form-section">
          <label class="section-title">定时心跳保活 (Heartbeat)</label>
          <div class="heartbeat-grid">
            <div class="field-item">
              <span class="field-label">心跳机制</span>
              <select v-model="config.heartbeatType" class="ws-select">
                <option value="none">不启用心跳</option>
                <option value="ping">底层标准 Ping 帧 (Ping Frame)</option>
                <option value="text">自定义文本心跳 (Text Ping)</option>
              </select>
            </div>

            <div v-if="config.heartbeatType !== 'none'" class="field-item">
              <span class="field-label">发送间隔 (秒)</span>
              <input
                v-model.number="config.heartbeatInterval"
                type="number"
                min="1"
                max="300"
                class="ws-input"
              />
            </div>
          </div>

          <div v-if="config.heartbeatType === 'text'" class="field-item text-heartbeat-wrap">
            <span class="field-label">心跳报文内容</span>
            <input
              v-model="config.heartbeatText"
              class="ws-input"
              placeholder="如: ping 或 {'type':'ping'}"
            />
          </div>
        </div>

        <!-- 4. 容错与重连 -->
        <div class="ws-form-section">
          <label class="section-title">容错与重连策略</label>
          <div class="checkbox-row">
            <label class="ws-checkbox-label">
              <input v-model="config.skipTLS" type="checkbox" />
              <span>跳过 TLS 证书合法性校验 (支持自签名 wss:// 证书)</span>
            </label>
          </div>
          <div class="checkbox-row">
            <label class="ws-checkbox-label">
              <input v-model="config.autoReconnect" type="checkbox" />
              <span>异常断开时自动重连 (最多尝试 5 次)</span>
            </label>
          </div>
        </div>
      </div>

      <div class="ws-modal-footer">
        <button class="ws-btn-primary" type="button" @click="handleClose">
          <span>完成设置</span>
        </button>
      </div>
    </div>
  </div>
</template>
