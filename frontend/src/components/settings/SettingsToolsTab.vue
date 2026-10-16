<!-- SettingsToolsTab.vue: 设置弹窗 - 工具展示管理选项卡视图切片 -->
<script setup>
import { computed, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  allCatalog: {
    type: Array,
    default: () => [],
  },
  categories: {
    type: Array,
    default: () => [],
  },
  isToolVisible: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'set-tool-visible',
  'set-all-tools-visible',
  'reset-visible-tools',
])

const searchQuery = ref('')

const categorizedTools = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const cats = props.categories.map(cat => {
    let list = props.allCatalog.filter(tool => tool.categoryKey === cat.key)
    if (q) {
      list = list.filter(tool => 
        (tool.name || '').toLowerCase().includes(q) ||
        (tool.description || '').toLowerCase().includes(q) ||
        (tool.keywords || []).some(k => String(k).toLowerCase().includes(q))
      )
    }
    const visibleCount = list.filter(t => props.isToolVisible(t.id)).length
    return {
      ...cat,
      tools: list,
      totalCount: list.length,
      visibleCount,
      allVisible: list.length > 0 && visibleCount === list.length,
      noneVisible: list.length > 0 && visibleCount === 0,
    }
  }).filter(c => c.tools.length > 0)

  const knownKeys = new Set(props.categories.map(c => c.key))
  let orphans = props.allCatalog.filter(tool => !knownKeys.has(tool.categoryKey))
  if (q) {
    orphans = orphans.filter(tool => 
      (tool.name || '').toLowerCase().includes(q) ||
      (tool.description || '').toLowerCase().includes(q) ||
      (tool.keywords || []).some(k => String(k).toLowerCase().includes(q))
    )
  }
  if (orphans.length > 0) {
    const visibleCount = orphans.filter(t => props.isToolVisible(t.id)).length
    cats.push({
      key: 'misc',
      name: '未分类',
      icon: 'box',
      tools: orphans,
      totalCount: orphans.length,
      visibleCount,
      allVisible: visibleCount === orphans.length,
      noneVisible: visibleCount === 0,
    })
  }

  return cats
})

const totalToolsCount = computed(() => props.allCatalog.length)
const totalVisibleCount = computed(() => props.allCatalog.filter(t => props.isToolVisible(t.id)).length)

function toggleCategory(cat) {
  const shouldEnable = !cat.allVisible
  cat.tools.forEach(tool => {
    emit('set-tool-visible', tool.id, shouldEnable)
  })
}

function enableAll() {
  emit('set-all-tools-visible', props.allCatalog.map(t => t.id), true)
}

function restoreDefault() {
  emit('reset-visible-tools')
}
</script>

<template>
  <div class="tab-content-panel tab-tools-panel">
    <!-- 搜索与快捷操作 -->
    <div class="modal-toolbar">
      <div class="search-box">
        <IconBase name="search" :size="14" class="search-icon" />
        <input
          v-model="searchQuery"
          type="text"
          class="search-input"
          placeholder="在设置中快速搜索工具..."
          spellcheck="false"
        />
        <button v-if="searchQuery" class="clear-btn" type="button" title="清空搜索" @click="searchQuery = ''">
          <span class="clear-cross"></span>
        </button>
      </div>

      <div class="toolbar-stats">
        <span class="stat-badge">
          已显示 <strong>{{ totalVisibleCount }}</strong> / {{ totalToolsCount }} 个工具
        </span>
        <div class="toolbar-actions">
          <button class="btn-subtle" type="button" @click="enableAll">
            全部显示
          </button>
          <button class="btn-subtle" type="button" title="恢复默认展示工具" @click="restoreDefault">
            恢复默认
          </button>
        </div>
      </div>
    </div>

    <!-- 分类工具列表容器 -->
    <div class="tools-list-body custom-scroll">
      <div v-if="categorizedTools.length === 0" class="empty-state">
        <p>没有找到匹配的工具</p>
      </div>

      <section
        v-for="cat in categorizedTools"
        :key="cat.key"
        class="category-group"
      >
        <div class="category-header">
          <div class="cat-left">
            <span class="cat-icon-wrap">
              <IconBase :name="cat.icon" :size="15" />
            </span>
            <strong class="cat-name">{{ cat.name }}</strong>
            <span class="cat-badge" :class="{ 'zero-badge': cat.visibleCount === 0 }">
              {{ cat.visibleCount }} / {{ cat.totalCount }}
            </span>
            <span v-if="cat.visibleCount === 0" class="cat-hidden-hint">
              (该分类在侧边栏已隐藏)
            </span>
          </div>

          <button
            class="btn-cat-toggle"
            type="button"
            :title="cat.allVisible ? '该分类全部隐藏' : '该分类全部显示'"
            @click="toggleCategory(cat)"
          >
            {{ cat.allVisible ? '全部隐藏' : '全部显示' }}
          </button>
        </div>

        <div class="tools-grid">
          <div
            v-for="tool in cat.tools"
            :key="tool.id"
            class="tool-item-card"
            :class="{ 'tool-hidden': !isToolVisible(tool.id) }"
            @click="emit('set-tool-visible', tool.id, !isToolVisible(tool.id))"
          >
            <div class="tool-item-left">
              <div class="tool-icon-wrap">
                <IconBase :name="tool.icon" :size="18" />
              </div>
              <div class="tool-info">
                <div class="tool-title-row">
                  <span class="tool-name">{{ tool.name }}</span>
                  <span v-if="tool.stage === 'beta'" class="badge-beta">Beta</span>
                </div>
                <p class="tool-desc" :title="tool.description">
                  {{ tool.description || '无详细描述' }}
                </p>
              </div>
            </div>

            <div class="tool-item-right" @click.stop>
              <label class="switch-control" :title="isToolVisible(tool.id) ? '点击隐藏' : '点击显示'">
                <input
                  type="checkbox"
                  :checked="isToolVisible(tool.id)"
                  @change="emit('set-tool-visible', tool.id, $event.target.checked)"
                />
                <span class="slider"></span>
              </label>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
