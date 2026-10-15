<script setup>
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
          <td>{{ c.httpOnly ? '✓' : '-' }}</td>
          <td>{{ c.secure ? '✓' : '-' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
