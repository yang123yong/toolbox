<!-- MQTT 客户端高级连接设置抽屉组件 (认证鉴权、KeepAlive、重连与遗嘱消息) -->
<script setup>
defineProps({
  config: {
    type: Object,
    required: true,
  },
  isConnected: {
    type: Boolean,
    default: false,
  },
})
</script>

<template>
  <div class="advanced-drawer">
    <div class="advanced-grid">
      <div class="advanced-col">
        <div class="sub-section-title">安全鉴权认证</div>
        <div class="form-row">
          <label class="form-label">Username:</label>
          <input
            v-model="config.username"
            :disabled="isConnected"
            placeholder="留空即匿名访问"
            class="field-input"
          />
        </div>
        <div class="form-row">
          <label class="form-label">Password:</label>
          <input
            v-model="config.password"
            :disabled="isConnected"
            type="password"
            placeholder="访问密码"
            class="field-input"
          />
        </div>
        <div class="checkbox-row">
          <label class="checkbox-label">
            <input
              v-model="config.tlsInsecure"
              :disabled="isConnected"
              type="checkbox"
            />
            <span>忽略 TLS/SSL 证书校验 (InsecureSkipVerify)</span>
          </label>
        </div>
      </div>

      <div class="advanced-col">
        <div class="sub-section-title">连接保持与重连</div>
        <div class="form-row">
          <label class="form-label">Keep Alive:</label>
          <div class="input-with-unit">
            <input
              v-model.number="config.keepAlive"
              :disabled="isConnected"
              type="number"
              class="field-input"
            />
            <span class="unit-text">秒</span>
          </div>
        </div>
        <div class="checkbox-row">
          <label class="checkbox-label">
            <input
              v-model="config.cleanSession"
              :disabled="isConnected"
              type="checkbox"
            />
            <span>清理会话 (Clean Session)</span>
          </label>
          <label class="checkbox-label">
            <input
              v-model="config.autoReconnect"
              :disabled="isConnected"
              type="checkbox"
            />
            <span>断网自动重连 (Auto Reconnect)</span>
          </label>
        </div>
      </div>

      <div class="advanced-col will-col">
        <div class="sub-section-title">
          <label class="checkbox-label title-checkbox">
            <input
              v-model="config.willEnabled"
              :disabled="isConnected"
              type="checkbox"
            />
            <span>启用遗嘱消息 (Last Will & Testament)</span>
          </label>
        </div>
        <div :class="{ disabled: !config.willEnabled }">
          <div class="form-row">
            <label class="form-label">遗嘱主题:</label>
            <input
              v-model="config.willTopic"
              :disabled="isConnected || !config.willEnabled"
              placeholder="如 status/offline"
              class="field-input font-mono"
            />
          </div>
          <div class="form-row">
            <label class="form-label">遗嘱载荷:</label>
            <input
              v-model="config.willPayload"
              :disabled="isConnected || !config.willEnabled"
              placeholder="遗嘱消息内容"
              class="field-input"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
