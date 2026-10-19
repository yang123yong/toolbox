<!-- Redis 键数据格式切换与 JSON 格式化辅助工具栏组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeKeyDetail: {
    type: Object,
    required: true,
  },
  parsedJsonObject: {
    type: [Object, Array, null],
    default: null,
  },
  jsonValidateState: {
    type: [Object, null],
    default: null,
  },
})

const emit = defineEmits([
  'expand-all-json',
  'collapse-all-json',
  'format-json',
  'compact-json',
  'copy-content',
])

const stringFormat = defineModel('stringFormat', { type: String, default: 'Text' })
const jsonViewMode = defineModel('jsonViewMode', { type: String, default: 'tree' })
</script>

<template>
  <div class="key-sub-format-bar">
    <div class="format-dropdown-wrap">
      <span class="fmt-ico">
        <IconBase name="table" :size="14" />
      </span>
      <select v-model="stringFormat" class="format-select font-mono">
        <option value="Text">Text</option>
        <option value="JSON">JSON</option>
        <option value="Hex">Hex</option>
        <option value="Base64">Base64</option>
      </select>
    </div>

    <!-- JSON 专属格式化工具按钮组 -->
    <template v-if="activeKeyDetail.type === 'string' && stringFormat === 'JSON'">
      <!-- 视图模式切换: Tree 树状 vs Code 代码 -->
      <div class="view-mode-toggle">
        <button
          :class="['btn-toggle-item', { active: jsonViewMode === 'tree' }]"
          type="button"
          title="层级可折叠展开的 JSON 树状图"
          @click="jsonViewMode = 'tree'"
        >
          <IconBase name="text" :size="13" />
          <span>树状</span>
        </button>
        <button
          :class="['btn-toggle-item', { active: jsonViewMode === 'code' }]"
          type="button"
          title="文本源码编辑"
          @click="jsonViewMode = 'code'"
        >
          <IconBase name="code" :size="13" />
          <span>代码</span>
        </button>
      </div>

      <!-- Tree 模式下的展开全部与折叠全部 -->
      <template v-if="jsonViewMode === 'tree' && parsedJsonObject !== null">
        <button class="btn-fmt-action" type="button" title="展开全部层级" @click="emit('expand-all-json')">
          <IconBase name="chevron-down" :size="13" />
          <span>全部展开</span>
        </button>
        <button class="btn-fmt-action" type="button" title="折叠全部层级" @click="emit('collapse-all-json')">
          <IconBase name="chevron-up" :size="13" />
          <span>全部折叠</span>
        </button>
      </template>

      <!-- Code 模式下的格式化与压缩 -->
      <template v-else>
        <button class="btn-fmt-action" type="button" title="格式化为缩进美化 JSON (2 空格)" @click="emit('format-json', 2)">
          <IconBase name="text" :size="13" />
          <span>格式化</span>
        </button>
        <button class="btn-fmt-action" type="button" title="压缩为单行紧凑 JSON" @click="emit('compact-json')">
          <IconBase name="split" :size="13" />
          <span>压缩</span>
        </button>
      </template>

      <span
        v-if="jsonValidateState"
        :class="['json-status-pill', jsonValidateState.valid ? 'valid' : 'invalid']"
        :title="jsonValidateState.error"
      >
        <IconBase :name="jsonValidateState.valid ? 'check' : 'close'" :size="12" />
        <span>{{ jsonValidateState.valid ? 'JSON 合法' : 'JSON 语法错误' }}</span>
      </span>
    </template>

    <div class="size-pill font-mono">
      大小: {{ activeKeyDetail.type === 'string' ? `${activeKeyDetail.size}B` : `${activeKeyDetail.size}项` }}
    </div>

    <button
      class="btn-link-copy"
      type="button"
      @click="emit('copy-content')"
    >
      <IconBase name="copy" :size="12" />
      <span>复制</span>
    </button>

    <span v-if="activeKeyDetail.truncated" class="trunc-pill">
      <IconBase name="alert" :size="12" />
      <span>仅展示前部分项，保存将受截断保护</span>
    </span>
  </div>
</template>
