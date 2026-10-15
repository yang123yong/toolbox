<script setup>
import { PROJECT_GRADIENTS } from '../../constants.js'

defineProps({
  filteredProjects: {
    type: Array,
    required: true,
  },
  projectSearchKey: {
    type: String,
    default: '',
  },
  getProjectActiveEnvName: {
    type: Function,
    required: true,
  },
  getProjectActiveBaseUrl: {
    type: Function,
    required: true,
  },
  getProjectStats: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'update:projectSearchKey',
  'open-new-project-modal',
  'import-project-json',
  'enter-project',
  'export-project-json',
  'delete-project',
])
</script>

<template>
  <section class="project-hub-view">
    <header class="hub-header">
      <div class="hub-title-box">
        <h2 class="hub-main-title">项目中心</h2>
        <p class="hub-sub-title">以图签形式管理不同模块与系统接口，点击进入当前项目调试</p>
      </div>
      <div class="hub-tools-box">
        <div class="hub-search-wrapper">
          <svg class="search-svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="11" cy="11" r="8" />
            <line x1="21" y1="21" x2="16.65" y2="16.65" />
          </svg>
          <input
            :value="projectSearchKey"
            type="text"
            placeholder="搜索项目名称或说明..."
            class="hub-search-input"
            @input="emit('update:projectSearchKey', $event.target.value)"
          />
        </div>
        <button class="hub-primary-btn" @click="emit('open-new-project-modal')">
          <svg class="btn-svg-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
            <line x1="12" y1="5" x2="12" y2="19" />
            <line x1="5" y1="12" x2="19" y2="12" />
          </svg>
          新建项目
        </button>
        <label class="hub-ghost-btn file-label" title="导入项目 JSON 文件">
          <svg class="btn-svg-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
            <polyline points="17 8 12 3 7 8" />
            <line x1="12" y1="3" x2="12" y2="15" />
          </svg>
          导入项目
          <input type="file" accept=".json" style="display: none" @change="emit('import-project-json', $event)" />
        </label>
      </div>
    </header>

    <!-- 图签卡片网格 -->
    <div class="hub-grid-wrapper">
      <div class="hub-cards-grid">
        <!-- 项目图签卡片 -->
        <div
          v-for="p in filteredProjects"
          :key="p.id"
          class="project-card"
          @click="emit('enter-project', p)"
        >
          <div class="card-top-header">
            <div
              class="card-avatar"
              :style="{ background: PROJECT_GRADIENTS[p.colorIdx || 0] }"
            >
              <svg class="avatar-svg" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />
              </svg>
            </div>
            <div class="card-header-titles">
              <h3 class="card-title">{{ p.name }}</h3>
              <span class="card-desc">{{ p.desc || 'HTTP 接口集合' }}</span>
            </div>
            <div class="card-more-actions" @click.stop>
              <button class="card-action-btn" title="导出项目 (JSON)" @click="emit('export-project-json', p, $event)">
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
                  <polyline points="7 10 12 15 17 10" />
                  <line x1="12" y1="15" x2="12" y2="3" />
                </svg>
              </button>
              <button class="card-action-btn danger" title="删除项目" @click="emit('delete-project', p.id, $event)">
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="3 6 5 6 21 6" />
                  <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
                </svg>
              </button>
            </div>
          </div>

          <!-- 全局 Base URL 状态标签 -->
          <div class="card-env-box">
            <span class="card-env-tag">{{ getProjectActiveEnvName(p) }}</span>
            <span class="card-env-url font-mono" :title="getProjectActiveBaseUrl(p)">
              {{ getProjectActiveBaseUrl(p) }}
            </span>
          </div>

          <!-- 项目统计指标 -->
          <div class="card-stats-row">
            <span class="stat-pill">
              <b>{{ getProjectStats(p).apiCount }}</b> 个接口
            </span>
            <span class="stat-pill">
              <b>{{ getProjectStats(p).folderCount }}</b> 个分组
            </span>
            <span class="card-enter-link">
              进入项目
              <svg class="enter-arrow-svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="5" y1="12" x2="19" y2="12" />
                <polyline points="12 5 19 12 12 19" />
              </svg>
            </span>
          </div>
        </div>

        <!-- "+ 新建项目" 虚线图签 -->
        <div class="project-card new-card" @click="emit('open-new-project-modal')">
          <span class="new-card-icon">
            <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="10" />
              <line x1="12" y1="8" x2="12" y2="16" />
              <line x1="8" y1="12" x2="16" y2="12" />
            </svg>
          </span>
          <span class="new-card-text">创建新项目</span>
        </div>
      </div>
    </div>
  </section>
</template>
