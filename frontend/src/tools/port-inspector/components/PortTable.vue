<!-- PortTable.vue: 端口与连接数据表格、排序列头、进程信息展示与行内快捷操作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { buildPortBrowserUrl } from '../utils/portInspectorPrefs.js'

defineProps({
  loading: {
    type: Boolean,
    default: false,
  },
  errorMsg: {
    type: String,
    default: '',
  },
  portItems: {
    type: Array,
    default: () => [],
  },
  totalRows: {
    type: Number,
    default: 0,
  },
  page: {
    type: Number,
    default: 1,
  },
  pageSize: {
    type: Number,
    default: 50,
  },
  totalPages: {
    type: Number,
    default: 1,
  },
  executionMs: {
    type: Number,
    default: 0,
  },
  sortField: {
    type: String,
    default: 'localPort',
  },
  sortOrder: {
    type: String,
    default: 'asc',
  },
})

defineEmits(['sort', 'page-change', 'page-size-change', 'open-web', 'open-location', 'copy-info', 'kill', 'retry'])

function isWebPort(port) {
  const common = [80, 443, 3000, 5000, 5173, 8000, 8080, 8081, 8888, 9000, 9527]
  return common.includes(port)
}
</script>

<template>
  <section class="table-card">
    <div class="table-responsive">
      <table class="port-table">
        <thead>
          <tr>
            <th
              style="width: 70px; text-align: center;"
              class="sortable-th"
              :class="{ active: sortField === 'protocol' }"
              title="按协议排序"
              @click="$emit('sort', 'protocol')"
            >
              <div class="th-content" style="justify-content: center;">
                <span>协议</span>
                <span class="sort-icon" :class="{ active: sortField === 'protocol' }">
                  {{ sortField === 'protocol' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                </span>
              </div>
            </th>

            <th
              style="width: 150px;"
              class="sortable-th"
              :class="{ active: sortField === 'localPort' }"
              title="按本地端口排序"
              @click="$emit('sort', 'localPort')"
            >
              <div class="th-content">
                <span>本地地址与端口</span>
                <span class="sort-icon" :class="{ active: sortField === 'localPort' }">
                  {{ sortField === 'localPort' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                </span>
              </div>
            </th>

            <th
              style="width: 135px;"
              class="sortable-th"
              :class="{ active: sortField === 'foreignAddr' }"
              title="按外部地址排序"
              @click="$emit('sort', 'foreignAddr')"
            >
              <div class="th-content">
                <span>外部地址</span>
                <span class="sort-icon" :class="{ active: sortField === 'foreignAddr' }">
                  {{ sortField === 'foreignAddr' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                </span>
              </div>
            </th>

            <th
              style="width: 105px; text-align: center;"
              class="sortable-th"
              :class="{ active: sortField === 'state' }"
              title="按状态排序"
              @click="$emit('sort', 'state')"
            >
              <div class="th-content" style="justify-content: center;">
                <span>状态</span>
                <span class="sort-icon" :class="{ active: sortField === 'state' }">
                  {{ sortField === 'state' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                </span>
              </div>
            </th>

            <th
              style="width: 75px; text-align: center;"
              class="sortable-th"
              :class="{ active: sortField === 'pid' }"
              title="按 PID 排序"
              @click="$emit('sort', 'pid')"
            >
              <div class="th-content" style="justify-content: center;">
                <span>PID</span>
                <span class="sort-icon" :class="{ active: sortField === 'pid' }">
                  {{ sortField === 'pid' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                </span>
              </div>
            </th>

            <th
              class="sortable-th"
              :class="{ active: sortField === 'processName' }"
              title="按进程名称排序"
              @click="$emit('sort', 'processName')"
            >
              <div class="th-content">
                <span>占用进程名称</span>
                <span class="sort-icon" :class="{ active: sortField === 'processName' }">
                  {{ sortField === 'processName' ? (sortOrder === 'asc' ? '▲' : '▼') : '↕' }}
                </span>
              </div>
            </th>

            <th style="width: 165px; text-align: center;">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="loading && portItems.length === 0">
            <td colspan="7" class="empty-cell">
              <div class="loading-box">
                <IconBase name="refresh" :size="18" class="spinning" />
                <span>正在扫描本机网络端口...</span>
              </div>
            </td>
          </tr>
          <tr v-else-if="errorMsg && portItems.length === 0">
            <td colspan="7" class="empty-cell">
              <div class="table-error-box">
                <IconBase name="alert-circle" :size="18" />
                <span>扫描端口失败：{{ errorMsg }}</span>
                <button type="button" class="retry-scan-btn" @click="$emit('retry')">
                  <IconBase name="refresh" :size="13" />
                  <span>重试</span>
                </button>
              </div>
            </td>
          </tr>
          <tr v-else-if="portItems.length === 0">
            <td colspan="7" class="empty-cell">
              未发现匹配的网络端口占用记录
            </td>
          </tr>
          <tr
            v-for="(item, idx) in portItems"
            :key="`${item.protocol}-${item.localAddr}-${item.foreignAddr}-${item.pid}-${item.state}-${idx}`"
            class="port-row"
          >
            <!-- 协议 -->
            <td style="text-align: center;">
              <span
                class="proto-badge"
                :class="item.protocol.toLowerCase()"
              >
                {{ item.protocol }}
              </span>
            </td>

            <!-- 本地端口与地址 -->
            <td>
              <div
                class="local-addr-cell"
                :title="item.localAddr ? ('本地完整地址: ' + item.localAddr + ' (端口: ' + item.localPort + ')') : ''"
              >
                <span class="port-num">:{{ item.localPort }}</span>
                <span class="addr-sub">{{ item.localAddr }}</span>
              </div>
            </td>

            <!-- 外部地址 -->
            <td
              class="foreign-addr-cell"
              :title="item.foreignAddr ? ('外部完整地址: ' + item.foreignAddr) : ''"
            >
              <span
                class="foreign-addr-text"
                :title="item.foreignAddr ? ('外部完整地址: ' + item.foreignAddr) : ''"
              >
                {{ item.foreignAddr }}
              </span>
            </td>

            <!-- 状态 -->
            <td style="text-align: center;">
              <span
                class="state-badge"
                :class="{
                  listening: item.state === 'LISTENING',
                  established: item.state === 'ESTABLISHED',
                  other: item.state !== 'LISTENING' && item.state !== 'ESTABLISHED',
                }"
              >
                {{ item.state }}
              </span>
            </td>

            <!-- PID -->
            <td style="text-align: center;">
              <code class="pid-badge">{{ item.pid }}</code>
            </td>

            <!-- 进程名与路径 -->
            <td>
              <div class="proc-cell">
                <div class="proc-name-row">
                  <span class="proc-name" :title="item.processPath || item.processName">{{ item.processName }}</span>
                  <span v-if="item.isSystem" class="sys-tag">系统内核</span>
                </div>
                <span
                  v-if="item.processPath"
                  class="proc-path font-mono"
                  :title="'文件完整路径: ' + item.processPath"
                >
                  {{ item.processPath }}
                </span>
              </div>
            </td>

            <!-- 操作按钮 -->
            <td style="text-align: center;">
              <div class="btn-group-row">
                <!-- Web 端口一键外部浏览器打开 -->
                <button
                  v-if="item.protocol === 'TCP' && (item.state === 'LISTENING' || isWebPort(item.localPort))"
                  type="button"
                  class="btn-icon btn-web"
                  :title="`在默认浏览器中打开 ${buildPortBrowserUrl(item)}`"
                  aria-label="在浏览器中打开"
                  @click="$emit('open-web', item)"
                >
                  <IconBase name="globe" :size="14" />
                </button>

                <!-- 在资源管理器中定位可执行文件 -->
                <button
                  v-if="item.processPath"
                  type="button"
                  class="btn-icon btn-folder"
                  title="在资源管理器中定位该进程文件所在目录"
                  aria-label="定位文件位置"
                  @click="$emit('open-location', item)"
                >
                  <IconBase name="folder" :size="14" />
                </button>

                <!-- 复制详细信息 -->
                <button
                  type="button"
                  class="btn-icon"
                  title="复制端口、进程与文件路径信息"
                  aria-label="复制详细信息"
                  @click="$emit('copy-info', item)"
                >
                  <IconBase name="copy" :size="14" />
                </button>

                <!-- 结束进程 -->
                <button
                  type="button"
                  class="btn-kill"
                  :disabled="item.isSystem || item.pid <= 4"
                  :title="item.isSystem ? '系统核心进程受保护' : '强制结束该进程'"
                  @click="$emit('kill', item)"
                >
                  结束进程
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 分页底栏：针对大批量端口连接（如 Windows Server）提供轻量级快速分页与耗时感知 -->
    <div v-if="totalRows > 0" class="pane-pagination">
      <div class="page-stats">
        总记录数: <b>{{ totalRows }}</b>
        <span v-if="executionMs > 0"> | 耗时: <b>{{ executionMs }} ms</b></span>
      </div>

      <div class="page-controls">
        <span class="page-label">每页:</span>
        <select
          :value="pageSize"
          class="page-select"
          @change="$emit('page-size-change', $event.target.value)"
        >
          <option :value="20">20 条</option>
          <option :value="50">50 条</option>
          <option :value="100">100 条</option>
          <option :value="200">200 条</option>
          <option :value="0">全部</option>
        </select>

        <button
          class="page-nav-btn"
          :disabled="page <= 1"
          type="button"
          @click="$emit('page-change', page - 1)"
        >
          ‹ 上一页
        </button>
        <span class="page-indicator">第 {{ page }} / {{ totalPages }} 页</span>
        <button
          class="page-nav-btn"
          :disabled="page >= totalPages"
          type="button"
          @click="$emit('page-change', page + 1)"
        >
          下一页 ›
        </button>
      </div>
    </div>
  </section>
</template>
