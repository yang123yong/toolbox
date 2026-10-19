<!-- ServerConfigCard.vue: 静态文件根目录与端口/CORS/SPA/目录浏览服务选项配置卡片组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
defineProps({
  dir: {
    type: String,
    default: '',
  },
  port: {
    type: Number,
    default: 8080,
  },
  enableCors: {
    type: Boolean,
    default: true,
  },
  enableDirList: {
    type: Boolean,
    default: true,
  },
  enableSpa: {
    type: Boolean,
    default: false,
  },
  running: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'update:dir',
  'update:port',
  'update:enableCors',
  'update:enableDirList',
  'update:enableSpa',
  'selectDir',
  'openDir',
])
</script>

<template>
  <div class="config-cards">
    <!-- 1. 静态目录配置 -->
    <div class="card-box">
      <h3 class="card-title">
        <IconBase name="folder" :size="15" />
        <span>静态文件根目录设置</span>
      </h3>
      <div class="dir-input-group">
        <input
          :value="dir"
          class="dir-input"
          placeholder="请输入或选择包含静态文件的文件夹路径..."
          :disabled="running"
          spellcheck="false"
          @input="emit('update:dir', $event.target.value)"
        />
        <button
          class="ghost"
          type="button"
          :disabled="running"
          title="更换要开启服务的文件目录"
          @click="emit('selectDir')"
        >
          <IconBase name="folder" :size="12" />
          <span>选择目录</span>
        </button>
        <button
          class="ghost"
          type="button"
          title="在系统资源管理器中定位并打开此文件夹"
          @click="emit('openDir')"
        >
          <IconBase name="folder-open" :size="12" />
          <span>打开</span>
        </button>
      </div>
    </div>

    <!-- 2. 网络参数与高级配置 -->
    <div class="card-box">
      <h3 class="card-title">
        <IconBase name="settings" :size="15" />
        <span>服务选项配置</span>
      </h3>
      <div class="options-grid">
        <div class="option-item">
          <label class="option-label">监听端口号 (Port)</label>
          <input
            :value="port"
            type="number"
            class="port-input"
            min="1"
            max="65535"
            :disabled="running"
            @input="emit('update:port', Number($event.target.value))"
          />
        </div>

        <div class="option-item checkbox-item">
          <label class="toggle-label">
            <input
              :checked="enableCors"
              type="checkbox"
              :disabled="running"
              @change="emit('update:enableCors', $event.target.checked)"
            />
            <span class="toggle-text">
              <IconBase name="globe" :size="13" />
              <span>允许 CORS 跨域访问</span>
            </span>
          </label>
          <span class="toggle-hint">自动设置 Access-Control-Allow-Origin: *，方便前端调用与调试</span>
        </div>

        <div class="option-item checkbox-item">
          <label class="toggle-label">
            <input
              :checked="enableDirList"
              type="checkbox"
              :disabled="running"
              @change="emit('update:enableDirList', $event.target.checked)"
            />
            <span class="toggle-text">
              <IconBase name="folder-open" :size="13" />
              <span>允许目录列表 (Directory Listing)</span>
            </span>
          </label>
          <span class="toggle-hint">无 index.html 时自动显示文件目录树结构，方便文件浏览与下载</span>
        </div>

        <div class="option-item checkbox-item">
          <label class="toggle-label">
            <input
              :checked="enableSpa"
              type="checkbox"
              :disabled="running"
              @change="emit('update:enableSpa', $event.target.checked)"
            />
            <span class="toggle-text">
              <IconBase name="refresh" :size="13" />
              <span>SPA 单页应用模式</span>
            </span>
          </label>
          <span class="toggle-hint">Vue / React 路由支持：访问不存在的路径自动回退到 /index.html</span>
        </div>
      </div>
    </div>
  </div>
</template>
