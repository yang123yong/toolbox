<!-- ServerHeaderCard.vue: MQTT 服务端顶部状态看板与运行控制栏 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  state: {
    type: Object,
    required: true,
  },
  formatUptime: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['start', 'stop', 'open-publish', 'open-client'])
</script>

<template>
  <div class="ms-header-card">
    <!-- 第一行：状态指示灯 (左侧) + 操作按钮 (右侧，永不折行) -->
    <div class="ms-header-top-row">
      <div class="ms-header-left">
        <div class="ms-server-status-pill" :class="{ 'is-running': state.running }">
          <span class="ms-status-dot"></span>
          <span class="ms-status-text">{{ state.running ? 'Broker 运行中' : 'Broker 已停止' }}</span>
          <span v-if="state.running" class="ms-status-ports">
            (:{{ state.config.port }}<span v-if="state.config.enableWs">, WS:{{ state.config.wsPort }}</span>)
          </span>
        </div>

        <span class="ms-header-tagline">
          {{ state.running ? '标准 MQTT 3.1.1/5.0 消息中间件已就绪，等待客户端连接' : '内嵌式轻量级 MQTT Broker，本地开发调试一键启动' }}
        </span>
      </div>

      <!-- 右侧动作操作区 -->
      <div class="ms-header-actions">
        <button
          v-if="!state.running"
          class="ms-btn ms-btn-primary ms-btn-start"
          :disabled="state.loading"
          @click="emit('start')"
        >
          <IconBase name="play" :size="14" />
          <span>{{ state.loading ? '启动中...' : '启动服务' }}</span>
        </button>

        <button
          v-else
          class="ms-btn ms-btn-danger ms-btn-stop"
          :disabled="state.loading"
          @click="emit('stop')"
        >
          <IconBase name="square" :size="13" />
          <span>{{ state.loading ? '停止中...' : '停止服务' }}</span>
        </button>

        <button
          class="ms-btn ms-btn-outline"
          :disabled="!state.running"
          title="向当前 Broker 模拟下发/广播测试消息"
          @click="emit('open-publish')"
        >
          <IconBase name="send" :size="13" />
          <span>模拟发布</span>
        </button>

        <button
          class="ms-btn ms-btn-outline ms-btn-open-client"
          title="拉起「MQTT 客户端」独立小窗口，便于与服务端并排分屏测试"
          @click="emit('open-client')"
        >
          <IconBase name="external-link" :size="13" />
          <span>打开客户端</span>
        </button>
      </div>
    </div>

    <!-- 第二行：结构化参数配置栏 (整齐规整的条形面板) -->
    <div class="ms-config-bar" :class="{ 'is-disabled': state.running }">
      <!-- 1. TCP 监听地址与端口 -->
      <div class="ms-input-cluster">
        <span class="ms-cluster-label">TCP 监听:</span>
        <div class="ms-input-compound">
          <input
            v-model="state.config.host"
            type="text"
            class="ms-compound-input ms-compound-host"
            :disabled="state.running"
            placeholder="0.0.0.0"
            title="监听 IP 地址，0.0.0.0 监听所有网卡，127.0.0.1 仅本机"
          />
          <span class="ms-compound-sep">:</span>
          <input
            v-model.number="state.config.port"
            type="number"
            class="ms-compound-input ms-compound-port"
            :disabled="state.running"
            placeholder="1883"
            title="标准 MQTT TCP 端口"
          />
        </div>
      </div>

      <span class="ms-bar-divider"></span>

      <!-- 2. WebSocket 支持 -->
      <div class="ms-input-cluster">
        <label class="ms-checkbox-label" title="开启后可通过网页或 WebSocket 直连调试">
          <input
            v-model="state.config.enableWs"
            type="checkbox"
            :disabled="state.running"
          />
          <span>启用 WebSocket</span>
        </label>
        <div v-if="state.config.enableWs" class="ms-cluster-subfield">
          <span class="ms-cluster-sublabel">端口:</span>
          <input
            v-model.number="state.config.wsPort"
            type="number"
            class="ms-input ms-input-sm"
            :disabled="state.running"
            placeholder="8083"
          />
        </div>
      </div>

      <span class="ms-bar-divider"></span>

      <!-- 3. 访问鉴权 -->
      <div class="ms-input-cluster">
        <label class="ms-checkbox-label" title="允许任意客户端无需账号密码直接连接">
          <input
            v-model="state.config.allowAnonymous"
            type="checkbox"
            :disabled="state.running"
          />
          <span>匿名访问</span>
        </label>

        <!-- 当非匿名时，展示账号密码 -->
        <div v-if="!state.config.allowAnonymous" class="ms-auth-fields-wrap">
          <div class="ms-cluster-subfield">
            <span class="ms-cluster-sublabel">账号:</span>
            <input
              v-model="state.config.authUser"
              type="text"
              class="ms-input ms-input-auth"
              :disabled="state.running"
              placeholder="admin"
            />
          </div>
          <div class="ms-cluster-subfield">
            <span class="ms-cluster-sublabel">密码:</span>
            <input
              v-model="state.config.authPass"
              type="text"
              class="ms-input ms-input-auth"
              :disabled="state.running"
              placeholder="public"
            />
          </div>
        </div>
      </div>
    </div>

    <!-- 第三行：实时状态指标栏 -->
    <div class="ms-metrics-row">
      <div class="ms-metric-item">
        <IconBase name="network" :size="13" />
        <span>在线客户端:</span>
        <span class="ms-metric-val" :style="{ color: state.clientsCount > 0 ? 'var(--ms-accent)' : 'inherit' }">
          {{ state.clientsCount }}
        </span>
      </div>

      <span class="ms-metric-dot">·</span>

      <div class="ms-metric-item">
        <IconBase name="clock" :size="13" />
        <span>已运行时间:</span>
        <span class="ms-metric-val">{{ state.running ? formatUptime(state.uptime) : '--' }}</span>
      </div>

      <span class="ms-metric-dot">·</span>

      <div class="ms-metric-item">
        <IconBase name="arrow-down" :size="13" />
        <span>累计接收 (Rx):</span>
        <span class="ms-metric-val">{{ state.totalRx }} 条</span>
      </div>

      <span class="ms-metric-dot">·</span>

      <div class="ms-metric-item">
        <IconBase name="arrow-up" :size="13" />
        <span>累计分发 (Tx):</span>
        <span class="ms-metric-val">{{ state.totalTx }} 条</span>
      </div>
    </div>
  </div>
</template>
