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
  hasSelection: { type: Boolean, default: false },
  hasAnnotations: { type: Boolean, default: false },
  hasCapture: { type: Boolean, default: false },
  ocrLoading: { type: Boolean, default: false },
})

defineEmits([
  'update:activeTool',
  'update:strokeColor',
  'update:strokeWidth',
  'update:exportFormat',
  'undo',
  'redo',
  'delete-selected',
  'clear-annotations',
  'copy-image',
  'save-image',
  'pin-image',
  'send-base64',
  'recognize-ocr',
])

const TOOLS = [
  { id: 'select', label: '查看', icon: 'mouse-pointer' },
  { id: 'rect', label: '矩形', icon: 'rect' },
  { id: 'ellipse', label: '椭圆', icon: 'circle' },
  { id: 'arrow', label: '箭头', icon: 'arrow-up-right' },
  { id: 'pen', label: '画笔', icon: 'edit' },
  { id: 'mosaic', label: '马赛克', icon: 'grid' },
  { id: 'text', label: '文字', icon: 'type' },
  { id: 'step', label: '序号', icon: 'step' },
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
        <IconBase :name="t.icon" :size="13" />
        <span>{{ t.label }}</span>
      </button>
    </div>

    <div class="anno-divider"></div>

    <!-- 颜色与粗细（mousedown.prevent 保持文字输入焦点不断开） -->
    <div class="anno-group colors">
      <button
        v-for="c in ANNOTATION_COLORS"
        :key="c"
        type="button"
        class="color-swatch"
        :class="{ active: strokeColor === c, 'is-light': c.toLowerCase() === '#ffffff' }"
        :style="{ backgroundColor: c }"
        :title="`颜色 ${c}`"
        @mousedown.prevent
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
        :title="`线宽 / 字号档位 ${w}`"
        @mousedown.prevent
        @click="$emit('update:strokeWidth', w)"
      >
        <i :style="{ width: `${w + 3}px`, height: `${w + 3}px` }"></i>
      </button>
    </div>

    <div class="anno-divider"></div>

    <!-- 单删选中 / 撤销 / 重做 / 清空标注 -->
    <div class="anno-group actions">
      <button
        type="button"
        class="anno-icon-btn danger-hover"
        :disabled="!hasSelection"
        title="删除选中标注 (Delete)"
        @mousedown.prevent
        @click="$emit('delete-selected')"
      >
        <IconBase name="delete-item" :size="13" />
      </button>
      <button type="button" class="anno-icon-btn" :disabled="!canUndo" title="撤销 (Ctrl+Z)" @click="$emit('undo')">
        <IconBase name="undo" :size="13" />
      </button>
      <button type="button" class="anno-icon-btn" :disabled="!canRedo" title="重做 (Ctrl+Y)" @click="$emit('redo')">
        <IconBase name="redo" :size="13" />
      </button>
      <button type="button" class="anno-icon-btn" :disabled="!hasAnnotations" title="清空所有标注" @click="$emit('clear-annotations')">
        <IconBase name="trash" :size="13" />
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
        <IconBase name="copy" :size="13" />
        <span>复制</span>
      </button>

      <button type="button" class="shot-btn" title="另存为本地图片文件" @click="$emit('save-image')">
        <IconBase name="download" :size="13" />
        <span>保存</span>
      </button>

      <button type="button" class="shot-btn" title="将当前标注图独立置顶贴在桌面上（支持滚轮缩放/拖拽/右键调节）" @click="$emit('pin-image')">
        <IconBase name="pin" :size="13" />
        <span>贴图</span>
      </button>

      <button
        type="button"
        class="shot-btn"
        :disabled="ocrLoading"
        title="离线识别当前截图中的中英文文字 (Windows 原生 OCR)"
        @click="$emit('recognize-ocr')"
      >
        <IconBase name="type" :size="13" />
        <span>{{ ocrLoading ? '识别中...' : 'OCR识字' }}</span>
      </button>

      <button type="button" class="shot-btn subtle" title="发送到「图片 Base64 编码」工具" @click="$emit('send-base64')">
        <IconBase name="image" :size="13" />
        <span>Base64</span>
      </button>
    </div>
  </div>
</template>
