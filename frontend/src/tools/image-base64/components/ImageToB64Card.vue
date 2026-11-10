<!-- 图片转 Base64 视图与转换结果面板组件 -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

defineProps({
  imgFileName: {
    type: String,
    default: '',
  },
  imgFileSizeText: {
    type: String,
    default: '',
  },
  imgDimensions: {
    type: String,
    default: '',
  },
  imgMimeType: {
    type: String,
    default: '',
  },
  imgPreview: {
    type: String,
    default: '',
  },
  dataUrl: {
    type: String,
    default: '',
  },
  pureBase64: {
    type: String,
    default: '',
  },
  htmlCode: {
    type: String,
    default: '',
  },
  cssCode: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['file-drop', 'file-select', 'copy'])

const fileInput = ref(null)

function triggerFileInput() {
  if (fileInput.value) {
    fileInput.value.click()
  }
}
</script>

<template>
  <div class="tab-pane">
    <!-- 文件拖拽/上传区域 -->
    <div
      class="drop-zone"
      @dragover.prevent
      @drop.prevent="emit('file-drop', $event)"
      @click="triggerFileInput"
    >
      <input
        ref="fileInput"
        type="file"
        accept="image/*"
        class="file-input-hidden"
        @change="emit('file-select', $event)"
      />
      <div class="drop-icon">
        <IconBase name="folder-open" :size="36" />
      </div>
      <div class="drop-text">点击选择本地图片 或 将图片拖拽至此处</div>
      <div class="drop-sub">支持 PNG, JPG, JPEG, GIF, WEBP, SVG, ICO 等常见图片格式</div>
    </div>

    <!-- 图片转换结果面板 -->
    <div v-if="dataUrl" class="card-box">
      <div class="card-head">
        <div class="card-title">
          <span class="card-icon">
            <IconBase name="image" :size="15" />
          </span>
          <span>图片文件信息与预览</span>
        </div>
        <div class="file-tags">
          <span class="tag-badge">{{ imgFileName }}</span>
          <span class="tag-badge">{{ imgFileSizeText }}</span>
          <span v-if="imgDimensions" class="tag-badge">{{ imgDimensions }}</span>
          <span class="tag-badge mime">{{ imgMimeType }}</span>
        </div>
      </div>

      <div class="card-body row-layout">
        <!-- 预览视窗 -->
        <div class="preview-box">
          <img :src="imgPreview" alt="Preview" class="preview-img" />
        </div>

        <!-- 代码及 Base64 文本框 -->
        <div class="code-outputs">
          <div class="output-item">
            <div class="output-head">
              <span>Data URL (标准语法: data:image/...;base64,...)</span>
              <div class="output-btn-group">
                <button class="copy-btn" type="button" @click="emit('copy', dataUrl, 'Data URL')">
                  <IconBase name="copy" :size="12" />
                  <span>复制 DataURL</span>
                </button>
                <button class="copy-btn copy-btn-pure" type="button" title="仅复制 Base64 编码本体 (不含 data:image/... 前缀)" @click="emit('copy', pureBase64, '纯 Base64')">
                  <IconBase name="copy" :size="12" />
                  <span>复制纯 Base64</span>
                </button>
              </div>
            </div>
            <textarea class="code-textarea" readonly :value="dataUrl" rows="3"></textarea>
          </div>

          <div class="output-item">
            <div class="output-head">
              <span>HTML &lt;img&gt; 标签代码</span>
              <button class="copy-btn" type="button" @click="emit('copy', htmlCode, 'HTML 代码')">
                <IconBase name="copy" :size="12" />
                <span>复制 HTML</span>
              </button>
            </div>
            <input type="text" class="code-input font-mono" readonly :value="htmlCode" />
          </div>

          <div class="output-item">
            <div class="output-head">
              <span>CSS background-image 属性代码</span>
              <button class="copy-btn" type="button" @click="emit('copy', cssCode, 'CSS 代码')">
                <IconBase name="copy" :size="12" />
                <span>复制 CSS</span>
              </button>
            </div>
            <input type="text" class="code-input font-mono" readonly :value="cssCode" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
