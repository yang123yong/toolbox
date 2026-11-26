<!-- AnnotationBar.vue: 截图图形/马赛克/文字标注与剪贴板/导出/联动工具条 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { ANNOTATION_COLORS } from '../utils/screenshotPrefs.js'

defineProps({
  activeTool: { type: String, default: 'rect' },
  strokeColor: { type: String, default: '#ef4444' },
  strokeWidth: { type: Number, default: 4 },
  exportFormat: { type: String, default: 'png' },
  canUndo: { type: Boolean, default: false },
  canRedo: { type: Boolean, default: false },
  hasAnnotations: { type: Boolean, default: false },
  hasCapture: { type: Boolean, default: false },
})

defineEmits([
  'update:activeTool',
  'update:strokeColor',
  'update:strokeWidth',
  'update:exportFormat',
  'undo',
  'redo',
  'clear-annotations',
  'copy-image',
  'save-image',
  'send-base64',
])

const TOOLS = [
  { id: 'select', label: '查看', icon: 'mouse-pointer' },
  { id: 'rect', label: '矩形', icon: 'square' },
  { id: 'ellipse', label: '椭圆', icon: 'circle' },
  { id: 'arrow', label: '箭头', icon: 'arrow-up-right' },
  { id: 'pen', label: '画笔', icon: 'edit' },
  { id: 'mosaic', label: '马赛克', icon: 'grid' },
  { id: 'text', label: '文字', icon: 'text' },
]

const WIDTHS = [2, 4, 6]
</script>

<template>
  <div v-if="hasCapture" class="shot-annotation-bar">
    <!-- 绘图工具组 -->
    <div class="anno-group">
      <button
        v-for="t in TOOLS"
        :key="t.id"
        type="button"
        class="anno-tool-btn"
        :class="{ active: activeTool === t.id }"
        :title="t.label"
        @click="$emit('update:activeTool', t.id)"
      >
        <IconBase :name="t.icon" :size="14" />
        <span>{{ t.label }}</span>
      </button>
    </div>

    <div class="anno-divider"></div>

    <!-- 颜色与粗细 -->
    <div class="anno-group">
      <button
        v-for="c in ANNOTATION_COLORS"
        :key="c"
        type="button"
        class="color-swatch"
        :class="{ active: strokeColor === c }"
        :style="{ backgroundColor: c }"
        :title="`颜色 ${c}`"
        @click="$emit('update:strokeColor', c)"
      />
    </div>

    <div class="anno-group widths">
      <button
        v-for="w in WIDTHS"
        :key="w"
        type="button"
        class="width-dot-btn"
        :class="{ active: strokeWidth === w }"
        :title="`线宽 ${w}px`"
        @click="$emit('update:strokeWidth', w)"
      >
        <i :style="{ width: `${w + 4}px`, height: `${w + 4}px` }"></i>
      </button>
    </div>

    <div class="anno-divider"></div>

    <!-- 撤销 / 重做 / 清空标注 -->
    <div class="anno-group">
      <button type="button" class="anno-icon-btn" :disabled="!canUndo" title="撤销 (Ctrl+Z)" @click="$emit('undo')">
        <IconBase name="undo" :size="14" />
      </button>
      <button type="button" class="anno-icon-btn" :disabled="!canRedo" title="重做 (Ctrl+Y)" @click="$emit('redo')">
        <IconBase name="redo" :size="14" />
      </button>
      <button type="button" class="anno-icon-btn" :disabled="!hasAnnotations" title="清空所有标注" @click="$emit('clear-annotations')">
        <IconBase name="trash" :size="14" />
      </button>
    </div>

    <!-- 右侧导出动作 -->
    <div class="anno-export-group">
      <select
        :value="exportFormat"
        class="shot-select compact"
        title="保存图片格式"
        @change="$emit('update:exportFormat', $event.target.value)"
      >
        <option value="png">PNG</option>
        <option value="jpeg">JPG</option>
      </select>

      <button type="button" class="shot-btn primary" title="将带标注的当前画面写入系统剪贴板" @click="$emit('copy-image')">
        <IconBase name="copy" :size="14" />
        <span>复制图片</span>
      </button>

      <button type="button" class="shot-btn" title="另存为本地图片文件" @click="$emit('save-image')">
        <IconBase name="download" :size="14" />
        <span>保存</span>
      </button>

      <button type="button" class="shot-btn subtle" title="发送到「图片 Base64 编码」工具" @click="$emit('send-base64')">
        <IconBase name="image" :size="14" />
        <span>转 Base64</span>
      </button>
    </div>
  </div>
</template>
