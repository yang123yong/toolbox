<script setup>
defineProps({
  timing: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="resp-tab-content timeline-panel">
    <div class="timeline-summary">
      <span>总耗时: <b>{{ timing?.totalDurationMs }} ms</b></span>
    </div>
    <div class="timeline-bars">
      <div class="timeline-row">
        <span class="phase-name">DNS 查询 (DNS Lookup)</span>
        <div class="bar-track">
          <div
            class="bar-fill dns"
            :style="{ width: `${Math.min(100, (timing?.dnsLookupMs / (timing?.totalDurationMs || 1)) * 100)}%` }"
          ></div>
        </div>
        <span class="phase-val font-mono">{{ timing?.dnsLookupMs }} ms</span>
      </div>
      <div class="timeline-row">
        <span class="phase-name">TCP 连接 (Connect)</span>
        <div class="bar-track">
          <div
            class="bar-fill tcp"
            :style="{ width: `${Math.min(100, (timing?.tcpConnectMs / (timing?.totalDurationMs || 1)) * 100)}%` }"
          ></div>
        </div>
        <span class="phase-val font-mono">{{ timing?.tcpConnectMs }} ms</span>
      </div>
      <div class="timeline-row">
        <span class="phase-name">TLS 握手 (SSL)</span>
        <div class="bar-track">
          <div
            class="bar-fill tls"
            :style="{ width: `${Math.min(100, (timing?.tlsHandshakeMs / (timing?.totalDurationMs || 1)) * 100)}%` }"
          ></div>
        </div>
        <span class="phase-val font-mono">{{ timing?.tlsHandshakeMs }} ms</span>
      </div>
      <div class="timeline-row">
        <span class="phase-name">首字节等待 (TTFB)</span>
        <div class="bar-track">
          <div
            class="bar-fill ttfb"
            :style="{ width: `${Math.min(100, (timing?.ttfbMs / (timing?.totalDurationMs || 1)) * 100)}%` }"
          ></div>
        </div>
        <span class="phase-val font-mono">{{ timing?.ttfbMs }} ms</span>
      </div>
      <div class="timeline-row">
        <span class="phase-name">内容读取传输 (Download)</span>
        <div class="bar-track">
          <div
            class="bar-fill download"
            :style="{ width: `${Math.min(100, (timing?.contentReadMs / (timing?.totalDurationMs || 1)) * 100)}%` }"
          ></div>
        </div>
        <span class="phase-val font-mono">{{ timing?.contentReadMs }} ms</span>
      </div>
    </div>
  </div>
</template>
