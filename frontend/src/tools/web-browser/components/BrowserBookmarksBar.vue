<!-- BrowserBookmarksBar.vue：横向书签列表栏与收藏网址管理 -->
<script setup>
defineProps({
  bookmarks: {
    type: Array,
    required: true,
  },
  currentUrl: {
    type: String,
    default: '',
  },
  show: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'navigate',
  'remove-bookmark',
  'open-add-modal',
  'reset-bookmarks',
])
</script>

<template>
  <div v-show="show" class="bookmarks-bar">
    <div class="bookmarks-scroll">
      <button
        v-for="(item, idx) in bookmarks"
        :key="idx"
        class="bookmark-chip"
        :class="{ active: currentUrl === item.url }"
        :title="item.url"
        @click="emit('navigate', item.url)"
      >
        <span class="b-icon">
          <svg class="ui-svg mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
          </svg>
        </span>
        <span class="b-name">{{ item.name }}</span>
        <span
          class="b-del"
          title="删除此书签"
          @click.stop="emit('remove-bookmark', idx)"
        >
          <svg class="ui-svg nano" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round">
            <line x1="18" y1="6" x2="6" y2="18" />
            <line x1="6" y1="6" x2="18" y2="18" />
          </svg>
        </span>
      </button>
    </div>

    <div class="bookmarks-ops">
      <button class="add-bookmark-btn" title="收藏当前网址" @click="emit('open-add-modal')">
        <svg class="ui-svg mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round">
          <line x1="12" y1="5" x2="12" y2="19" />
          <line x1="5" y1="12" x2="19" y2="12" />
        </svg>
        <span>收藏当前</span>
      </button>
      <button class="reset-bookmark-btn" title="恢复精简预设书签" @click="emit('reset-bookmarks')">
        <svg class="ui-svg mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="1 4 1 10 7 10" />
          <path d="M3.51 15a9 9 0 1 0 2.13-9.36L1 10" />
        </svg>
        <span>恢复预设</span>
      </button>
    </div>
  </div>
</template>
