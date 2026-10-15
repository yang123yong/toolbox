<!-- 报文流水记录表格组件：倒序流水展示每次探测时间、目标IP、往返延时徽章、TTL 及状态描述 -->
<script setup>
defineProps({
  pingHistory: {
    type: Array,
    required: true,
  },
})
</script>

<template>
  <div class="history-table-card">
    <div class="history-table-wrap">
      <table class="ping-table">
        <thead>
          <tr>
            <th style="width: 65px; text-align: center;">#序号</th>
            <th style="width: 110px;">时间</th>
            <th style="width: 160px;">目标 IP / 域名</th>
            <th style="width: 120px;">响应延时</th>
            <th style="width: 95px; text-align: center;">状态</th>
            <th style="width: 80px; text-align: center;">TTL</th>
            <th style="width: 90px; text-align: center;">数据包</th>
            <th>诊断详细信息</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="pingHistory.length === 0">
            <td colspan="8" class="empty-table-cell">
              暂无探测流水，点击上方「开始探测」启动连续监控
            </td>
          </tr>
          <tr
            v-for="item in [...pingHistory].reverse()"
            :key="item.seq"
            :class="['ping-row', { 'row-lost': !item.success }]"
          >
            <td style="text-align: center;" class="font-mono text-dim">#{{ item.seq }}</td>
            <td class="font-mono text-dim">{{ item.time }}</td>
            <td class="font-mono text-highlight">{{ item.ip }}</td>
            <td>
              <span
                v-if="item.success"
                :class="['rtt-badge font-mono', {
                  fast: item.rttMs <= 50,
                  normal: item.rttMs > 50 && item.rttMs <= 150,
                  slow: item.rttMs > 150
                }]"
              >
                {{ item.rttMs }} ms
              </span>
              <span v-else class="rtt-badge timeout font-mono">-</span>
            </td>
            <td style="text-align: center;">
              <span :class="['status-chip', item.success ? 'ok' : 'lost']">
                {{ item.success ? '成功' : '超时' }}
              </span>
            </td>
            <td style="text-align: center;" class="font-mono text-dim">
              {{ item.success && item.ttl > 0 ? item.ttl : '-' }}
            </td>
            <td style="text-align: center;" class="font-mono text-dim">
              {{ item.bytes }} B
            </td>
            <td class="info-cell text-dim">
              {{ item.error || '正常往返响应' }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
