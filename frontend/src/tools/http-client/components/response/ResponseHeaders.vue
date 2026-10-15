<script setup>
defineProps({
  headers: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="resp-tab-content">
    <table class="resp-headers-table font-mono">
      <thead>
        <tr>
          <th>响应头 (Header Name)</th>
          <th>Header Value</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(vals, key) in headers" :key="key">
          <td class="header-name-cell">{{ key }}</td>
          <td class="header-val-cell">{{ Array.isArray(vals) ? vals.join('; ') : vals }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
