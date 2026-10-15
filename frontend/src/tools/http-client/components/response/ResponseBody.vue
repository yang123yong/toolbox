<script setup>
defineProps({
  responseResult: {
    type: Object,
    required: true,
  },
  responseBodyView: {
    type: String,
    default: 'pretty',
  },
  isImageResponse: {
    type: Boolean,
    default: false,
  },
  prettyFormattedBody: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['update:responseBodyView'])
</script>

<template>
  <div class="resp-tab-content">
    <div class="resp-sub-tools">
      <div class="view-mode-tabs">
        <button
          :class="['mode-btn', { active: responseBodyView === 'pretty' }]"
          @click="emit('update:responseBodyView', 'pretty')"
        >
          Pretty
        </button>
        <button
          :class="['mode-btn', { active: responseBodyView === 'raw' }]"
          @click="emit('update:responseBodyView', 'raw')"
        >
          Raw
        </button>
        <button
          v-if="isImageResponse || responseResult.contentType?.includes('html')"
          :class="['mode-btn', { active: responseBodyView === 'preview' }]"
          @click="emit('update:responseBodyView', 'preview')"
        >
          Preview
        </button>
      </div>
      <span class="content-type-badge font-mono">{{ responseResult.contentType || 'text/plain' }}</span>
    </div>

    <div v-if="responseBodyView === 'pretty'" class="code-view-box">
      <pre class="code-pre font-mono"><code>{{ prettyFormattedBody }}</code></pre>
    </div>

    <div v-else-if="responseBodyView === 'raw'" class="code-view-box">
      <pre class="code-pre font-mono"><code>{{ responseResult.bodyText }}</code></pre>
    </div>

    <div v-else-if="responseBodyView === 'preview'" class="preview-box">
      <img
        v-if="isImageResponse"
        :src="`data:${responseResult.contentType};base64,${responseResult.bodyBase64}`"
        class="preview-image"
        alt="Response Image Preview"
      />
      <iframe
        v-else
        :srcdoc="responseResult.bodyText"
        class="preview-iframe"
        sandbox="allow-same-origin"
      />
    </div>
  </div>
</template>
