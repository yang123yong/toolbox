<!-- Base64 转图片输入、解析与下载展示面板组件 -->
<script setup>
import { computed, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import ImagePreviewModal from './ImagePreviewModal.vue'

const props = defineProps({
  b64Input: {
    type: String,
    default: '',
  },
  runner: {
    type: Object,
    required: true,
  },
  decodeError: {
    type: String,
    default: '',
  },
  decodedPreview: {
    type: String,
    default: '',
  },
  decodedInfo: {
    type: Object,
    default: null,
  },
})

const emit = defineEmits(['update:b64Input', 'parse', 'fill-example', 'clear', 'download', 'copy'])

const showLightbox = ref(false)

const lightboxSubtitle = computed(() => {
  if (!props.decodedInfo) return ''
  return [props.decodedInfo.mimeType, props.decodedInfo.dimensions, props.decodedInfo.sizeText]
    .filter(Boolean)
    .join(' · ')
})
</script>

<template>
  <div class="tab-pane">
    <div class="card-box">
      <div class="card-head">
        <div class="card-title">
          <span class="card-icon">
            <IconBase name="code" :size="15" />
          </span>
          <span>输入 Base64 编码或 DataURL 字符串</span>
        </div>
        <div class="preset-btns">
          <button class="ghost small" type="button" @click="$emit('fill-example')">填入示例 Base64</button>
          <button class="ghost small" type="button" @click="$emit('clear')">清空</button>
        </div>
      </div>

      <div class="card-body">
        <textarea
          :value="b64Input"
          class="b64-textarea"
          placeholder="请输入 Base64 编码（支持 data:image/...;base64,...、纯 Base64、URL-safe Base64 或 CSS url(...) 包裹文本）..."
          rows="4"
          @input="$emit('update:b64Input', $event.target.value)"
          @keydown.ctrl.enter.prevent="$emit('parse')"
          @keydown.meta.enter.prevent="$emit('parse')"
        ></textarea>

        <div class="action-bar">
          <button class="btn-primary" type="button" :disabled="runner.running" @click="$emit('parse')">
            <IconBase name="search" :size="13" />
            <span>还原预览图片</span>
          </button>
        </div>

        <div v-if="decodeError" class="error-tip">
          <IconBase name="alert-circle" :size="14" />
          <span>{{ decodeError }}</span>
        </div>
      </div>
    </div>

    <!-- 解码后的图片预览与下载面板 -->
    <div v-if="decodedPreview && decodedInfo" class="card-box">
      <div class="card-head">
        <div class="card-title">
          <span class="card-icon">
            <IconBase name="image" :size="15" />
          </span>
          <span>图片还原成功</span>
        </div>
        <div class="info-actions">
          <button class="btn-download" type="button" @click="$emit('download')">
            <IconBase name="download" :size="13" />
            <span>下载保存图片</span>
          </button>
        </div>
      </div>

      <div class="card-body row-layout">
        <div class="preview-box preview-box-zoomable" @click="showLightbox = true">
          <img :src="decodedPreview" alt="Decoded Image" class="preview-img" />
          <button
            class="preview-zoom-btn"
            type="button"
            title="放大查看图片"
            @click.stop="showLightbox = true"
          >
            <IconBase name="search" :size="14" />
          </button>
        </div>

        <div class="decoded-meta">
          <div class="meta-row">
            <span class="meta-label">MIME 类型：</span>
            <span class="meta-val font-mono highlight">{{ decodedInfo.mimeType }}</span>
          </div>
          <div class="meta-row">
            <span class="meta-label">文件大小：</span>
            <span class="meta-val font-mono">{{ decodedInfo.sizeText }}</span>
          </div>
          <div v-if="decodedInfo.dimensions" class="meta-row">
            <span class="meta-label">图片尺寸：</span>
            <span class="meta-val font-mono">{{ decodedInfo.dimensions }}</span>
          </div>

          <div class="meta-actions">
            <button class="ghost small" type="button" @click="$emit('copy', decodedInfo.dataUrl, 'DataURL')">
              <IconBase name="copy" :size="12" />
              <span>复制 DataURL</span>
            </button>
            <button class="ghost small" type="button" @click="$emit('copy', decodedInfo.pureBase64, '纯 Base64')">
              <IconBase name="copy" :size="12" />
              <span>复制纯 Base64</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <ImagePreviewModal
      :visible="showLightbox"
      :src="decodedPreview"
      title="Base64 还原图片预览"
      :subtitle="lightboxSubtitle"
      :show-download="true"
      @close="showLightbox = false"
      @download="emit('download')"
    />
  </div>
</template>
