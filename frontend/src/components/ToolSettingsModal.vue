<script setup>
import { computed, ref, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useCatalog } from '@/composables/useCatalog.js'
import { usePreferences } from '@/composables/usePreferences.js'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['close'])

const { allCatalog, categories } = useCatalog()
const { visibleTools, isToolVisible, setToolVisible, setAllToolsVisible, resetVisibleTools } = usePreferences()

const searchQuery = ref('')

// 按分类组织所有工具（包含被隐藏的）
const categorizedTools = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const cats = categories.value.map(cat => {
    let list = allCatalog.value.filter(tool => tool.categoryKey === cat.key)
    if (q) {
      list = list.filter(tool => 
        (tool.name || '').toLowerCase().includes(q) ||
        (tool.description || '').toLowerCase().includes(q) ||
        (tool.keywords || []).some(k => String(k).toLowerCase().includes(q))
      )
    }
    const visibleCount = list.filter(t => isToolVisible(t.id)).length
    return {
      ...cat,
      tools: list,
      totalCount: list.length,
      visibleCount,
      allVisible: list.length > 0 && visibleCount === list.length,
      noneVisible: list.length > 0 && visibleCount === 0,
    }
  }).filter(c => c.tools.length > 0)

  // 处理未分类孤儿工具
  const knownKeys = new Set(categories.value.map(c => c.key))
  let orphans = allCatalog.value.filter(tool => !knownKeys.has(tool.categoryKey))
  if (q) {
    orphans = orphans.filter(tool => 
      (tool.name || '').toLowerCase().includes(q) ||
      (tool.description || '').toLowerCase().includes(q) ||
      (tool.keywords || []).some(k => String(k).toLowerCase().includes(q))
    )
  }
  if (orphans.length > 0) {
    const visibleCount = orphans.filter(t => isToolVisible(t.id)).length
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

const totalToolsCount = computed(() => allCatalog.value.length)
const totalVisibleCount = computed(() => allCatalog.value.filter(t => isToolVisible(t.id)).length)

// 分类一键全选 / 全不选
function toggleCategory(cat) {
  const shouldEnable = !cat.allVisible
  cat.tools.forEach(tool => {
    setToolVisible(tool.id, shouldEnable)
  })
}

// 全部启用
function enableAll() {
  setAllToolsVisible(allCatalog.value.map(t => t.id), true)
}

// 恢复默认（随手记、HJ212 报文工具、TCP 调试工具、系统信息）
function restoreDefault() {
  resetVisibleTools()
}

function handleKeydown(e) {
  if (props.open && e.key === 'Escape') {
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', handleKeydown))
onUnmounted(() => window.removeEventListener('keydown', handleKeydown))
</script>

<template>
  <div v-if="open" class="settings-modal-backdrop" @click.self="emit('close')">
    <div class="settings-modal-card">
      <!-- 头部 -->
      <header class="modal-header">
        <div class="modal-title-wrap">
          <div class="modal-icon-badge">
            <IconBase name="settings" :size="18" />
          </div>
          <div>
            <h3 class="modal-title">工具箱展示设置</h3>
            <p class="modal-desc">
              勾选或取消勾选以自定义展示的工具。当分类下的所有工具都被隐藏时，该分类会自动从侧边栏中移除。
            </p>
          </div>
        </div>
        <button class="modal-close-btn" type="button" title="关闭设置 (Esc)" aria-label="关闭" @click="emit('close')">
          <span class="close-cross"></span>
        </button>
      </header>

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
            <button class="btn-subtle" type="button" title="恢复默认展示工具（随手记、HJ212报文工具、TCP调试工具、系统信息）" @click="restoreDefault">
              恢复默认
            </button>
          </div>
        </div>
      </div>

      <!-- 分类工具列表容器 -->
      <div class="modal-body custom-scroll">
        <div v-if="categorizedTools.length === 0" class="empty-state">
          <p>没有找到匹配的工具</p>
        </div>

        <section
          v-for="cat in categorizedTools"
          :key="cat.key"
          class="category-group"
        >
          <!-- 分类标头 -->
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
              class="cat-toggle-btn"
              type="button"
              @click="toggleCategory(cat)"
            >
              {{ cat.allVisible ? '全部隐藏' : '本类全选' }}
            </button>
          </div>

          <!-- 工具项卡片列表 -->
          <div class="tools-grid">
            <div
              v-for="tool in cat.tools"
              :key="tool.id"
              class="tool-item-card"
              :class="{ 'tool-hidden': !isToolVisible(tool.id) }"
              @click="setToolVisible(tool.id, !isToolVisible(tool.id))"
            >
              <div class="tool-item-left">
                <div class="tool-icon-box">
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

              <!-- 开关 Switch -->
              <div class="tool-item-right" @click.stop>
                <label class="switch-control" :title="isToolVisible(tool.id) ? '点击隐藏' : '点击显示'">
                  <input
                    type="checkbox"
                    :checked="isToolVisible(tool.id)"
                    @change="setToolVisible(tool.id, $event.target.checked)"
                  />
                  <span class="slider"></span>
                </label>
              </div>
            </div>
          </div>
        </section>
      </div>

      <!-- 底部操作栏 -->
      <footer class="modal-footer">
        <span class="save-hint">✓ 勾选后即刻自动保存生效</span>
        <button class="btn-primary" type="button" @click="emit('close')">
          完成
        </button>
      </footer>
    </div>
  </div>
</template>

<style scoped>
.settings-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: rgba(0, 0, 0, 0.6);
  backdrop-filter: blur(4px);
  animation: fadeIn 0.18s ease-out;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

.settings-modal-card {
  position: relative;
  width: 90%;
  max-width: 780px;
  max-height: 85vh;
  display: flex;
  flex-direction: column;
  background: var(--bg-surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.45);
  overflow: hidden;
  animation: scaleIn 0.18s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes scaleIn {
  from {
    opacity: 0;
    transform: scale(0.96) translateY(8px);
  }
  to {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  border-bottom: 1px solid var(--border);
}

.modal-title-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
}

.modal-icon-badge {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 8px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  color: var(--accent);
  flex-shrink: 0;
}

.modal-title {
  margin: 0 0 4px;
  font-size: 17px;
  font-weight: 600;
  color: var(--text);
}

.modal-desc {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--text-dim);
}

.modal-close-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  margin: 0;
  box-sizing: border-box;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg-elevated);
  color: var(--text);
  cursor: pointer;
  transition: all 0.15s ease;
  flex-shrink: 0;
}

.modal-close-btn:hover {
  background: rgba(239, 68, 68, 0.12);
  border-color: rgba(239, 68, 68, 0.35);
  color: #ef4444;
}

.modal-close-btn .close-cross {
  position: relative;
  width: 14px;
  height: 14px;
  display: block;
}

.modal-close-btn .close-cross::before,
.modal-close-btn .close-cross::after {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 14px;
  height: 2px;
  background-color: currentColor;
  border-radius: 1px;
}

.modal-close-btn .close-cross::before {
  transform: translate(-50%, -50%) rotate(45deg);
}

.modal-close-btn .close-cross::after {
  transform: translate(-50%, -50%) rotate(-45deg);
}

.clear-btn {
  position: absolute;
  right: 8px;
  background: transparent;
  border: none;
  color: var(--text-dim);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4px;
}

.clear-btn:hover {
  color: var(--text);
}

.clear-btn .clear-cross {
  position: relative;
  width: 10px;
  height: 10px;
  display: block;
}

.clear-btn .clear-cross::before,
.clear-btn .clear-cross::after {
  content: '';
  position: absolute;
  top: 4px;
  left: 0;
  width: 10px;
  height: 1.5px;
  background-color: currentColor;
  border-radius: 1px;
}

.clear-btn .clear-cross::before {
  transform: rotate(45deg);
}

.clear-btn .clear-cross::after {
  transform: rotate(-45deg);
}

.modal-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 24px;
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
}

.search-box {
  position: relative;
  flex: 1;
  max-width: 320px;
  display: flex;
  align-items: center;
}

.search-box .search-icon {
  position: absolute;
  left: 10px;
  color: var(--text-dim);
  pointer-events: none;
}

.search-box .search-input {
  width: 100%;
  padding: 6px 28px 6px 30px;
  font-size: 13px;
  color: var(--text);
  background: var(--bg-surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  outline: none;
  transition: border-color 0.15s ease;
}

.search-box .search-input:focus {
  border-color: var(--accent);
}

.toolbar-stats {
  display: flex;
  align-items: center;
  gap: 12px;
}

.stat-badge {
  font-size: 12.5px;
  color: var(--text-dim);
}

.stat-badge strong {
  color: var(--accent);
}

.toolbar-actions {
  display: flex;
  gap: 8px;
}

.btn-subtle {
  padding: 4px 10px;
  font-size: 12px;
  border: 1px solid var(--border);
  border-radius: 5px;
  background: var(--bg-surface);
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn-subtle:hover {
  background: var(--code-bg);
  color: var(--text);
  border-color: var(--accent);
}

.modal-body {
  flex: 1;
  overflow-y: auto;
  padding: 16px 24px;
}

.category-group {
  margin-bottom: 22px;
}

.category-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
  padding-bottom: 6px;
  border-bottom: 1px dashed var(--border);
}

.cat-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cat-icon-wrap {
  color: var(--accent);
  display: flex;
  align-items: center;
}

.cat-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
}

.cat-badge {
  padding: 1px 7px;
  font-size: 11px;
  font-weight: 500;
  border-radius: 10px;
  background: var(--code-bg);
  color: var(--text-dim);
  border: 1px solid var(--border);
}

.cat-badge.zero-badge {
  background: rgba(224, 108, 117, 0.12);
  color: #e06c75;
  border-color: rgba(224, 108, 117, 0.3);
}

.cat-hidden-hint {
  font-size: 11.5px;
  color: #e06c75;
  font-weight: normal;
}

.cat-toggle-btn {
  padding: 2px 8px;
  font-size: 11.5px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 4px;
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
}

.cat-toggle-btn:hover {
  background: var(--code-bg);
  border-color: var(--border);
  color: var(--text);
}

.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 10px;
}

.tool-item-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  cursor: pointer;
  user-select: none;
  transition: all 0.15s ease;
}

.tool-item-card:hover {
  border-color: var(--accent);
  background: var(--code-bg);
}

.tool-item-card.tool-hidden {
  opacity: 0.55;
  background: var(--bg-surface);
  border-style: dashed;
}

.tool-item-card.tool-hidden:hover {
  opacity: 0.85;
}

.tool-item-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  flex: 1;
}

.tool-icon-box {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 6px;
  background: var(--bg-surface);
  border: 1px solid var(--border);
  color: var(--text);
  flex-shrink: 0;
}

.tool-info {
  min-width: 0;
  flex: 1;
}

.tool-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.tool-name {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.badge-beta {
  padding: 0 4px;
  font-size: 10px;
  border-radius: 3px;
  background: rgba(229, 192, 123, 0.18);
  color: #e5c07b;
  font-weight: 600;
}

.tool-desc {
  margin: 2px 0 0;
  font-size: 11.5px;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.tool-item-right {
  margin-left: 10px;
  flex-shrink: 0;
}

/* Switch 开关组件 */
.switch-control {
  position: relative;
  display: inline-block;
  width: 36px;
  height: 20px;
  cursor: pointer;
}

.switch-control input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  cursor: pointer;
  inset: 0;
  background-color: var(--border);
  transition: 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  border-radius: 20px;
}

.slider:before {
  position: absolute;
  content: "";
  height: 14px;
  width: 14px;
  left: 3px;
  bottom: 3px;
  background-color: #fff;
  transition: 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  border-radius: 50%;
}

input:checked + .slider {
  background-color: var(--accent);
}

input:checked + .slider:before {
  transform: translateX(16px);
}

.modal-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  border-top: 1px solid var(--border);
  background: var(--bg-surface);
}

.save-hint {
  font-size: 12px;
  color: #98c379;
}

.btn-primary {
  padding: 7px 22px;
  font-size: 13px;
  font-weight: 500;
  border: none;
  border-radius: 6px;
  background: var(--accent);
  color: #fff;
  cursor: pointer;
  transition: opacity 0.15s ease;
}

.btn-primary:hover {
  opacity: 0.9;
}

.empty-state {
  text-align: center;
  padding: 40px 0;
  color: var(--text-dim);
  font-size: 13.5px;
}

.custom-scroll::-webkit-scrollbar {
  width: 6px;
}
.custom-scroll::-webkit-scrollbar-thumb {
  background: var(--border);
  border-radius: 3px;
}
.custom-scroll::-webkit-scrollbar-thumb:hover {
  background: var(--text-dim);
}
</style>
