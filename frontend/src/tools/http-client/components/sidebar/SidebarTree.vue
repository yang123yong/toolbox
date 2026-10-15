<script setup>
import { METHOD_COLORS } from '../../constants.js'

defineProps({
  filteredTree: {
    type: Array,
    required: true,
  },
  treeSearchKey: {
    type: String,
    default: '',
  },
  activeApiId: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'update:treeSearchKey',
  'add-new-api',
  'add-new-folder',
  'toggle-folder',
  'select-api-node',
  'duplicate-api',
  'open-rename-modal',
  'delete-node',
])
</script>

<template>
  <div class="sidebar-tree-view">
    <!-- 搜索与快捷新建栏 -->
    <div class="tree-search-bar">
      <div class="tree-search-box">
        <svg class="search-mini-svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="11" cy="11" r="8" />
          <line x1="21" y1="21" x2="16.65" y2="16.65" />
        </svg>
        <input
          :value="treeSearchKey"
          type="text"
          placeholder="搜索接口或 URL..."
          class="tree-search-input"
          @input="emit('update:treeSearchKey', $event.target.value)"
        />
      </div>
      <div class="tree-add-btns">
        <button class="add-mini-btn" title="在当前项目新建接口" @click="emit('add-new-api')">
          <svg class="mini-btn-svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
            <polyline points="14 2 14 8 20 8" />
            <line x1="12" y1="18" x2="12" y2="12" />
            <line x1="9" y1="15" x2="15" y2="15" />
          </svg>
          接口
        </button>
        <button class="add-mini-btn" title="新建分组目录" @click="emit('add-new-folder')">
          <svg class="mini-btn-svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />
            <line x1="12" y1="11" x2="12" y2="17" />
            <line x1="9" y1="14" x2="15" y2="14" />
          </svg>
          目录
        </button>
      </div>
    </div>

    <!-- 树形节点列表 -->
    <div class="tree-scroll-wrapper">
      <div v-if="filteredTree.length === 0" class="tree-empty-tip">
        暂无接口。点击上方「+ 接口」开始创建
      </div>

      <!-- 树节点渲染 -->
      <div
        v-for="node in filteredTree"
        :key="node.id"
        class="tree-node-item"
      >
        <!-- 文件夹节点 -->
        <template v-if="node.type === 'folder'">
          <div class="tree-folder-row" @click="emit('toggle-folder', node)">
            <svg :class="['folder-arrow-svg', { open: node.expanded }]" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
              <polyline points="9 18 15 12 9 6" />
            </svg>
            <svg class="folder-svg-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />
            </svg>
            <span class="folder-name">{{ node.name }}</span>
            <span class="folder-count">({{ node.children ? node.children.length : 0 }})</span>
            <div class="node-hover-actions" @click.stop>
              <button class="tree-act-btn" title="在目录下新建接口" @click="emit('add-new-api', node.id)">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                  <line x1="12" y1="5" x2="12" y2="19" />
                  <line x1="5" y1="12" x2="19" y2="12" />
                </svg>
              </button>
              <button class="tree-act-btn" title="重命名" @click="emit('open-rename-modal', node)">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M12 20h9" />
                  <path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z" />
                </svg>
              </button>
              <button class="tree-act-btn del" title="删除目录" @click="emit('delete-node', node)">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
                  <line x1="18" y1="6" x2="6" y2="18" />
                  <line x1="6" y1="6" x2="18" y2="18" />
                </svg>
              </button>
            </div>
          </div>

          <!-- 文件夹子节点 -->
          <div v-show="node.expanded" class="tree-children-box">
            <div
              v-for="child in node.children"
              :key="child.id"
              :class="['tree-api-row', { active: child.id === activeApiId }]"
              @click="emit('select-api-node', child)"
            >
              <span
                class="method-badge small"
                :style="{ color: METHOD_COLORS[child.method] || '#64748b' }"
              >
                {{ child.method }}
              </span>
              <span class="api-name-text" :title="child.name">{{ child.name }}</span>
              <div class="node-hover-actions" @click.stop>
                <button class="tree-act-btn" title="克隆副本" @click="emit('duplicate-api', child)">
                  <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
                  </svg>
                </button>
                <button class="tree-act-btn" title="重命名" @click="emit('open-rename-modal', child)">
                  <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M12 20h9" />
                    <path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z" />
                  </svg>
                </button>
                <button class="tree-act-btn del" title="删除接口" @click="emit('delete-node', child)">
                  <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
                    <line x1="18" y1="6" x2="6" y2="18" />
                    <line x1="6" y1="6" x2="18" y2="18" />
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </template>

        <!-- 根级别接口节点 -->
        <template v-else>
          <div
            :class="['tree-api-row', { active: node.id === activeApiId }]"
            @click="emit('select-api-node', node)"
          >
            <span
              class="method-badge small"
              :style="{ color: METHOD_COLORS[node.method] || '#64748b' }"
            >
              {{ node.method }}
            </span>
            <span class="api-name-text" :title="node.name">{{ node.name }}</span>
            <div class="node-hover-actions" @click.stop>
              <button class="tree-act-btn" title="克隆副本" @click="emit('duplicate-api', node)">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
                  <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
                </svg>
              </button>
              <button class="tree-act-btn" title="重命名" @click="emit('open-rename-modal', node)">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M12 20h9" />
                  <path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z" />
                </svg>
              </button>
              <button class="tree-act-btn del" title="删除接口" @click="emit('delete-node', node)">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
                  <line x1="18" y1="6" x2="6" y2="18" />
                  <line x1="6" y1="6" x2="18" y2="18" />
                </svg>
              </button>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>
