<!-- ResponseCookies.vue: HTTP 客户端响应 Set-Cookie 表格展示组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  cookies: {
    type: Array,
    default: () => [],
  },
})
</script>

<template>
  <div class="resp-tab-content">
    <div v-if="!cookies || cookies.length === 0" class="empty-cookies-tip">
      服务端未返回任何 Set-Cookie
    </div>
    <table v-else class="resp-cookies-table font-mono">
      <thead>
        <tr>
          <th>Name</th>
          <th>Value</th>
          <th>Domain</th>
          <th>Path</th>
          <th>Expires</th>
          <th>HttpOnly</th>
          <th>Secure</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(c, idx) in cookies" :key="idx">
          <td class="cookie-name-cell">{{ c.name }}</td>
          <td class="cookie-val-cell">{{ c.value }}</td>
          <td>{{ c.domain || '-' }}</td>
          <td>{{ c.path || '-' }}</td>
          <td>{{ c.expires || '-' }}</td>
          <td><IconBase v-if="c.httpOnly" name="check" :size="12" style="color: #10b981" /><span v-else>-</span></td>
          <td><IconBase v-if="c.secure" name="check" :size="12" style="color: #10b981" /><span v-else>-</span></td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
