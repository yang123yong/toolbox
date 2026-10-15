<script setup>
defineProps({
  currentReq: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="tab-content-panel settings-panel">
    <div class="setting-item-row">
      <span class="setting-title">请求超时时间 (Timeout ms):</span>
      <input v-model.number="currentReq.timeoutMs" type="number" class="setting-num-input font-mono" />
      <span class="setting-desc">默认 30000 毫秒</span>
    </div>
    <div class="setting-item-row">
      <span class="setting-title">跟随重定向 (Follow Redirects):</span>
      <input v-model="currentReq.followRedirects" type="checkbox" />
      <span class="setting-desc">自动处理 301 / 302 重定向</span>
    </div>
    <div class="setting-item-row">
      <span class="setting-title">跳过 SSL 证书校验 (InsecureSkipVerify):</span>
      <input v-model="currentReq.insecureSkipVerify" type="checkbox" />
      <span class="setting-desc">用于本地测试自签名证书接口</span>
    </div>
  </div>
</template>
