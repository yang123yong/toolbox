<script setup>
defineProps({
  currentReq: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="tab-content-panel auth-panel">
    <div class="auth-type-row">
      <label class="radio-label">
        <input v-model="currentReq.authType" type="radio" value="none" /> No Auth
      </label>
      <label class="radio-label">
        <input v-model="currentReq.authType" type="radio" value="bearer" /> Bearer Token
      </label>
      <label class="radio-label">
        <input v-model="currentReq.authType" type="radio" value="basic" /> Basic Auth
      </label>
      <label class="radio-label">
        <input v-model="currentReq.authType" type="radio" value="apikey" /> API Key
      </label>
    </div>

    <div v-if="currentReq.authType === 'bearer'" class="auth-form-box">
      <div class="form-field">
        <span class="field-label">Token:</span>
        <input v-model="currentReq.bearerToken" type="text" class="auth-input font-mono" placeholder="输入 Bearer Token" />
      </div>
    </div>

    <div v-else-if="currentReq.authType === 'basic'" class="auth-form-box">
      <div class="form-field">
        <span class="field-label">Username:</span>
        <input v-model="currentReq.basicUsername" type="text" class="auth-input" placeholder="用户名" />
      </div>
      <div class="form-field">
        <span class="field-label">Password:</span>
        <input v-model="currentReq.basicPassword" type="password" class="auth-input" placeholder="密码" />
      </div>
    </div>

    <div v-else-if="currentReq.authType === 'apikey'" class="auth-form-box">
      <div class="form-field">
        <span class="field-label">Key:</span>
        <input v-model="currentReq.apiKeyName" type="text" class="auth-input font-mono" placeholder="参数名 (如 X-API-KEY)" />
      </div>
      <div class="form-field">
        <span class="field-label">Value:</span>
        <input v-model="currentReq.apiKeyValue" type="text" class="auth-input font-mono" placeholder="Key 值" />
      </div>
      <div class="form-field">
        <span class="field-label">添加到:</span>
        <select v-model="currentReq.apiKeyLocation" class="auth-select">
          <option value="header">Header (请求头)</option>
          <option value="query">Query (查询参数)</option>
        </select>
      </div>
    </div>
  </div>
</template>
