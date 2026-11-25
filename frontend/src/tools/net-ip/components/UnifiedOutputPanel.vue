<!-- 统一网络诊断输出面板组件（支持结构化适配器与命令行输出） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
    output: {
        type: Object,
        required: true,
    },
    hasOutput: {
        type: Boolean,
        default: false,
    },
    outputLevelClass: {
        type: String,
        default: 'tip-ok',
    },
    copied: {
        type: Boolean,
        default: false,
    },
    copiedField: {
        type: String,
        default: '',
    },
})

const emit = defineEmits(['clear', 'copy', 'copy-field', 'ping-value'])

function fieldKey(i, j) {
    return `field-${i}-${j}`
}
</script>

<template>
  <section class="netip-panel">
    <div class="block-head">
      <div class="panel-title-group">
        <IconBase name="terminal" :size="15" class="panel-title-icon" />
        <span class="netip-title">{{ output.title || '统一诊断输出面板' }}</span>
        <span v-if="output.command" class="chip chip-mono">{{ output.command }}</span>
      </div>
      <span class="section-actions">
        <button
          v-if="hasOutput"
          class="ghost small"
          type="button"
          title="清空面板输出"
          @click="emit('clear')"
        >
          <IconBase name="trash" :size="12" />
          <span>清空</span>
        </button>
        <button
          class="ghost small"
          :disabled="!hasOutput"
          type="button"
          @click="emit('copy')"
        >
          <IconBase :name="copied ? 'check' : 'copy'" :size="12" />
          <span>{{ copied ? '已复制' : '复制内容' }}</span>
        </button>
      </span>
    </div>

    <p v-if="output.message" class="tip" :class="outputLevelClass">{{ output.message }}</p>

    <!-- ipconfig 结构化分块适配器展示 -->
    <div v-if="output.blocks && output.blocks.length" class="adapter-list">
      <div v-for="(block, i) in output.blocks" :key="'ad' + i" class="adapter">
        <div class="adapter-name">
          <IconBase name="network" :size="13" class="adapter-title-icon" />
          <span>{{ block.name || '—' }}</span>
        </div>
        <div v-for="(field, j) in block.fields" :key="'fd' + j" class="adapter-row">
          <span class="adapter-label">{{ field.label }}</span>
          <div class="adapter-value-wrap">
            <span class="adapter-value font-mono">{{ field.value || '—' }}</span>
            <span v-if="field.value && field.value !== '—'" class="adapter-row-actions">
              <button
                v-if="field.pingTarget"
                class="row-action-btn"
                type="button"
                title="Ping 此地址"
                @click="emit('ping-value', field.pingTarget)"
              >
                <IconBase name="activity" :size="11" />
                <span>Ping</span>
              </button>
              <button
                :class="['row-action-btn', { copied: copiedField === fieldKey(i, j) }]"
                type="button"
                title="复制此项"
                @click="emit('copy-field', fieldKey(i, j), field.copyValue || field.value)"
              >
                <IconBase :name="copiedField === fieldKey(i, j) ? 'check' : 'copy'" :size="11" />
                <span>{{ copiedField === fieldKey(i, j) ? '已复制' : '复制' }}</span>
              </button>
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- 纯文本/命令行等宽输出 -->
    <pre v-else-if="output.text" class="mono-box netip-out tall font-mono">{{ output.text }}</pre>

    <!-- 空闲引导卡片 -->
    <div v-else class="idle-panel">
      <div class="idle-icon">
        <IconBase name="globe" :size="42" class="idle-svg-icon" />
      </div>
      <div class="idle-title">暂无诊断输出</div>
      <p class="idle-desc">
        点击顶部操作栏按钮（如 <code>刷新 ipconfig</code>、<code>本机 IPv4/IPv6</code>、<code>刷新 DNS</code>、<code>公网 IP</code>）或右侧工具发起测试，结果将实时汇聚在此处。
      </p>
    </div>
  </section>
</template>
