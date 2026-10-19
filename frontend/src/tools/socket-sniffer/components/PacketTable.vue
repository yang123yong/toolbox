<!-- 抓包封包列表视口与实时关键字过滤表格组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  filteredPackets: {
    type: Array,
    required: true,
  },
  selectedIndex: {
    type: Number,
    default: -1,
  },
  searchKeyword: {
    type: String,
    default: '',
  },
  autoScroll: {
    type: Boolean,
    default: true,
  },
  isRunning: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'update:searchKeyword',
  'update:autoScroll',
  'select-packet',
])
</script>

<template>
  <div class="iptool-upper">
    <div class="table-tools">
      <div class="quick-search">
        <span class="search-icon">
          <IconBase name="search" :size="13" />
        </span>
        <input
          :value="searchKeyword"
          type="text"
          placeholder="搜索 IP、端口、协议或概要..."
          class="search-input"
          @input="emit('update:searchKeyword', $event.target.value)"
        />
      </div>
      <label class="autoscroll-toggle">
        <input
          :checked="autoScroll"
          type="checkbox"
          @change="emit('update:autoScroll', $event.target.checked)"
        />
        <span>自动滚屏</span>
      </label>
    </div>

    <div class="packet-table-wrapper">
      <table class="packet-table">
        <thead>
          <tr>
            <th class="col-idx">序号</th>
            <th class="col-time">时间</th>
            <th class="col-proto">类型</th>
            <th class="col-len">长度</th>
            <th class="col-ip">源IP</th>
            <th class="col-port">源端口</th>
            <th class="col-mac">源MAC</th>
            <th class="col-ip">目的IP</th>
            <th class="col-port">目的端口</th>
            <th class="col-mac">目的MAC</th>
            <th class="col-seq">SEQ</th>
            <th class="col-ack">ACK</th>
            <th class="col-flags">标志位</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="p in filteredPackets"
            :key="p.index"
            :class="['packet-row', { active: p.index === selectedIndex }]"
            @click="emit('select-packet', p.index)"
          >
            <td class="col-idx">{{ p.index }}</td>
            <td class="col-time">{{ p.time }}</td>
            <td class="col-proto">
              <span :class="['proto-tag', p.protoType?.toLowerCase()]">
                {{ p.protoType }}
              </span>
            </td>
            <td class="col-len">{{ p.length }}</td>
            <td class="col-ip font-mono">{{ p.srcIP }}</td>
            <td class="col-port font-mono">{{ p.srcPort || '-' }}</td>
            <td class="col-mac font-mono">{{ p.srcMAC || '-' }}</td>
            <td class="col-ip font-mono">{{ p.dstIP }}</td>
            <td class="col-port font-mono">{{ p.dstPort || '-' }}</td>
            <td class="col-mac font-mono">{{ p.dstMAC || '-' }}</td>
            <td class="col-seq font-mono">{{ p.seq || 0 }}</td>
            <td class="col-ack font-mono">{{ p.ack || 0 }}</td>
            <td class="col-flags font-mono">{{ p.flags || '-' }}</td>
          </tr>
          <tr v-if="filteredPackets.length === 0" class="empty-row">
            <td colspan="13">
              <div class="empty-tip">
                <span v-if="isRunning">正在监听网络流量中，暂未截获满足过滤条件的数据包...</span>
                <span v-else>未开始捕包。点击「开始捕包」或「+ 测试数据」启动抓包分析。</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
