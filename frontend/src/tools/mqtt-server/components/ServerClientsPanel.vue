<!-- ServerClientsPanel.vue: 在线客户端监控面板与管理操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  clients: {
    type: Array,
    required: true,
  },
  searchQuery: {
    type: String,
    required: true,
  },
  isRunning: {
    type: Boolean,
    required: true,
  },
})

const emit = defineEmits(['update:searchQuery', 'kick'])
</script>

<template>
  <div class="ms-clients-card">
    <div class="ms-card-header">
      <div class="ms-card-title">
        <IconBase name="network" :size="15" />
        <span>在线客户端</span>
        <span class="ms-badge-pill">{{ clients.length }}</span>
      </div>

      <input
        :value="searchQuery"
        type="text"
        class="ms-input ms-search-input"
        placeholder="搜索 ID 或 IP..."
        @input="emit('update:searchQuery', $event.target.value)"
      />
    </div>

    <div class="ms-clients-list">
      <template v-if="clients.length > 0">
        <div v-for="client in clients" :key="client.id" class="ms-client-item">
          <!-- 客户端标题行 -->
          <div class="ms-client-top">
            <span class="ms-client-id" :title="client.id">{{ client.id }}</span>
            <div class="ms-client-tags">
              <span class="ms-mini-tag">{{ client.protocol }}</span>
              <span class="ms-mini-tag" style="text-transform: uppercase">{{ client.listener }}</span>
              <button
                class="ms-kick-btn"
                title="强制踢出并断开此客户端连接"
                @click="emit('kick', client.id)"
              >
                踢出
              </button>
            </div>
          </div>

          <!-- 客户端元数据 -->
          <div class="ms-client-meta">
            <span>地址: {{ client.remote }}</span>
            <span>心跳: {{ client.keepAlive }}s</span>
            <span>上线: {{ client.connectedAt }}</span>
          </div>

          <!-- 已订阅主题列表 -->
          <div v-if="client.subscriptions && client.subscriptions.length > 0" class="ms-client-subs">
            <span class="ms-client-subs-title">已订阅主题 ({{ client.subscriptions.length }}):</span>
            <div
              v-for="sub in client.subscriptions"
              :key="sub.topic"
              class="ms-client-sub-badge"
              :title="sub.topic"
            >
              <span>{{ sub.topic }}</span>
              <span style="font-size: 10px; opacity: 0.7">(QoS {{ sub.qos }})</span>
            </div>
          </div>
          <div v-else class="ms-client-subs">
            <span class="ms-client-subs-title" style="font-style: italic">暂无订阅主题</span>
          </div>
        </div>
      </template>

      <!-- 空状态 -->
      <div v-else class="ms-empty-state">
        <IconBase name="network" :size="32" style="opacity: 0.35" />
        <span v-if="!isRunning">服务未启动，启动后客户端连接将展示在此</span>
        <span v-else-if="searchQuery">未找到匹配的客户端</span>
        <span v-else>当前暂无活跃的 MQTT 客户端连接</span>
      </div>
    </div>
  </div>
</template>

