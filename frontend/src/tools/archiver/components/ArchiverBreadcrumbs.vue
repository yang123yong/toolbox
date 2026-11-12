<!-- ArchiverBreadcrumbs.vue: 压缩包内路径层级面包屑导航条 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  archivePath: { type: String, default: '' },
  breadcrumbs: { type: Array, default: () => [] },
})

const emit = defineEmits(['navigate'])

function getArchiveFileName(pathStr) {
  if (!pathStr) return ''
  const lastSlash = Math.max(pathStr.lastIndexOf('/'), pathStr.lastIndexOf('\\'))
  return lastSlash !== -1 ? pathStr.slice(lastSlash + 1) : pathStr
}
</script>

<template>
  <div class="archiver-breadcrumbs-bar">
    <div class="archive-source-tag" :title="archivePath">
      <IconBase name="archive" :size="13" />
      <span class="archive-name-text">{{ getArchiveFileName(archivePath) || '未打开归档' }}</span>
    </div>

    <div class="crumb-separator">:</div>

    <div class="crumb-list">
      <template v-for="(crumb, idx) in breadcrumbs" :key="crumb.path">
        <button
          class="crumb-btn"
          :class="{ 'is-current': idx === breadcrumbs.length - 1 }"
          type="button"
          @click="emit('navigate', crumb.path)"
        >
          <span>{{ crumb.name }}</span>
        </button>
        <span v-if="idx < breadcrumbs.length - 1" class="crumb-slash">/</span>
      </template>
    </div>
  </div>
</template>

