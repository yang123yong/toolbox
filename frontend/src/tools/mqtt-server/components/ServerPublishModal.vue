<!-- ServerPublishModal.vue: 服务端主动模拟发布消息弹窗 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  show: {
    type: Boolean,
    required: true,
  },
  form: {
    type: Object,
    required: true,
  },
  presets: {
    type: Array,
    required: true,
  },
  isPublishing: {
    type: Boolean,
    required: true,
  },
})

const emit = defineEmits(['close', 'publish', 'apply-preset'])
</script>

<template>
  <div v-if="show" class="ms-modal-backdrop" @click.self="emit('close')">
    <div class="ms-modal-card">
      <div class="ms-modal-header">
        <div class="ms-card-title">
          <IconBase name="send" :size="15" />
          <span>服务端主动发布消息</span>
        </div>
        <button class="ms-icon-btn" title="关闭" @click="emit('close')">
          <IconBase name="close" :size="14" />
        </button>
      </div>

      <div class="ms-modal-body">
        <!-- 快捷模板 -->
        <div class="ms-form-item">
          <label class="ms-form-label">快捷预设模板:</label>
          <div style="display: flex; gap: 6px; flex-wrap: wrap">
            <button
              v-for="p in presets"
              :key="p.label"
              class="ms-btn ms-btn-outline"
              style="padding: 3px 8px; font-size: 11px"
              @click="emit('apply-preset', p)"
            >
              {{ p.label }}
            </button>
          </div>
        </div>

        <!-- 主题输入 -->
        <div class="ms-form-item">
          <label class="ms-form-label">发布主题 (Topic):</label>
          <input
            v-model="form.topic"
            type="text"
            class="ms-input"
            placeholder="例如: test/topic 或 device/control/cmd"
          />
        </div>

        <!-- QoS 与 Retain -->
        <div style="display: flex; gap: 16px; align-items: center">
          <div class="ms-form-item" style="flex: 1">
            <label class="ms-form-label">服务质量 (QoS):</label>
            <select v-model.number="form.qos" class="ms-select" style="width: 100%">
              <option :value="0">QoS 0 (最多一次)</option>
              <option :value="1">QoS 1 (至少一次)</option>
              <option :value="2">QoS 2 (恰好一次)</option>
            </select>
          </div>

          <div class="ms-form-item" style="flex: 1">
            <label class="ms-form-label">格式 (Format):</label>
            <select v-model="form.format" class="ms-select" style="width: 100%">
              <option value="text">UTF-8 文本</option>
              <option value="json">JSON 文本</option>
              <option value="hex">HEX 字节码</option>
            </select>
          </div>

          <label class="ms-checkbox-label" style="margin-top: 18px" title="Broker 将暂存此消息，任何客户端在订阅该主题时会立即自动收到">
            <input v-model="form.retained" type="checkbox" />
            <span>Retain (保留消息)</span>
          </label>
        </div>

        <div v-if="form.retained" class="ms-info-tip-bar" style="margin: 0">
          <IconBase name="info" :size="13" style="flex-shrink: 0" />
          <span>
            <strong>保留消息机制说明</strong>：Broker 将在内存中暂存此主题的最新消息。当任何客户端<strong>【订阅 (Subscribe)】</strong>此主题时，Broker 才会立即推送该保留消息；仅建立连接而未订阅对应主题时不会收到。
          </span>
        </div>

        <!-- 消息负载 -->
        <div class="ms-form-item">
          <label class="ms-form-label">消息负载 (Payload):</label>
          <textarea
            v-model="form.payload"
            class="ms-input ms-textarea"
            placeholder="输入要发送的消息内容..."
          ></textarea>
        </div>
      </div>

      <div class="ms-modal-footer">
        <button class="ms-btn ms-btn-outline" @click="emit('close')">
          取消
        </button>
        <button
          class="ms-btn ms-btn-primary"
          :disabled="isPublishing"
          @click="emit('publish')"
        >
          <IconBase name="send" :size="13" />
          <span>{{ isPublishing ? '正在发送...' : '立即发送' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

