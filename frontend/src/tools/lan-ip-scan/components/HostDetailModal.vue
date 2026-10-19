<!-- HostDetailModal.vue: 单个主机详细信息查看模态弹窗组件，支持复制 IP 与完整 JSON 结果 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  host: {
    type: Object,
    default: null,
  },
  copyKey: {
    type: String,
    default: '',
  },
})

defineEmits([
  'close',
  'copy',
])
</script>

<template>
  <div v-if="host" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-card">
      <header class="modal-head">
        <h4>主机详情：{{ host.ip }}</h4>
        <button class="icon-btn" type="button" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </header>
      <div class="modal-body">
        <div class="detail-row">
          <span class="label">主机号：</span>
          <span class="val">{{ host.host }}</span>
        </div>
        <div class="detail-row">
          <span class="label">IP 地址：</span>
          <span class="val font-mono">{{ host.ip }}</span>
        </div>
        <div class="detail-row">
          <span class="label">监测状态：</span>
          <span :class="['val', host.status === 'online' ? 'txt-green' : 'txt-red']">
            {{ host.status === 'online' ? '上线' : host.status === 'offline' ? '下线' : '未监测' }}
          </span>
        </div>
        <div class="detail-row">
          <span class="label">响应延迟：</span>
          <span class="val font-mono">{{ host.rttMs >= 0 ? host.rttMs + ' ms' : '无响应 / 超时' }}</span>
        </div>
        <div class="detail-row">
          <span class="label">MAC 地址：</span>
          <span class="val font-mono">{{ host.mac || '未查到 / 无缓存' }}</span>
        </div>
      </div>
      <footer class="modal-foot">
        <button
          :class="['ghost', { 'btn-copied': copyKey === 'ip' }]"
          type="button"
          @click="$emit('copy', host.ip, 'ip', 'IP 地址')"
        >
          <span v-if="copyKey === 'ip'" class="copied-wrap"><IconBase name="check" :size="12" /> 已复制 IP</span>
          <span v-else>复制 IP</span>
        </button>
        <button
          :class="['ghost', { 'btn-copied': copyKey === 'json' }]"
          type="button"
          @click="$emit('copy', JSON.stringify(host, null, 2), 'json', 'JSON 详情')"
        >
          <span v-if="copyKey === 'json'" class="copied-wrap"><IconBase name="check" :size="12" /> 已复制 JSON</span>
          <span v-else>复制 JSON</span>
        </button>
        <button type="button" @click="$emit('close')">关闭</button>
      </footer>
    </div>
  </div>
</template>
