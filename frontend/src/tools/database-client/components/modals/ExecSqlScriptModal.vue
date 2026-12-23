<!-- 运行 SQL 脚本文件弹窗：负责选取本地 .sql 文件、流式批处理执行、进度条展示及错误语句列表排查 -->
<script setup>
import { reactive } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  silentRun: {
    type: Function,
    required: true,
  },
  loadTables: {
    type: Function,
    required: true,
  },
  formatBytes: {
    type: Function,
    default: (bytes) => {
      if (!bytes) return '0 B'
      const k = 1024
      const sizes = ['B', 'KB', 'MB', 'GB']
      const i = Math.floor(Math.log(bytes) / Math.log(k))
      return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
    },
  },
})

const emit = defineEmits(['success'])

const { showToast } = useToast()

const modal = reactive({
  visible: false,
  conn: null,
  database: '',
  fileName: '',
  fileSize: 0,
  fileContent: '',
  stopOnError: true,
  running: false,
  report: null,
})

function open(conn, dbName = '') {
  modal.conn = conn
  modal.database = dbName || conn?.database || ''
  modal.fileName = ''
  modal.fileSize = 0
  modal.fileContent = ''
  modal.stopOnError = true
  modal.running = false
  modal.report = null
  modal.visible = true
}

function handleSelectSqlScriptFile(e) {
  const file = e.target?.files?.[0]
  if (!file) return
  modal.fileName = file.name
  modal.fileSize = file.size
  modal.report = null

  const reader = new FileReader()
  reader.onload = (event) => {
    modal.fileContent = event.target?.result || ''
  }
  reader.readAsText(file)
}

async function submitExecSqlScript() {
  if (!modal.fileContent) {
    showToast('请先选择有效的 .sql 脚本文件', 'warning')
    return
  }
  modal.running = true
  modal.report = null
  try {
    const res = await props.silentRun({
      action: 'exec-sql-script',
      connId: modal.conn.id,
      database: modal.database,
      sql: modal.fileContent,
      stopOnError: modal.stopOnError,
    }, { throwOnError: true })
    if (res?.error) {
      showToast(`执行脚本失败: ${res.error}`, 'error')
      return
    }
    if (!res) {
      showToast('执行脚本未返回结果，请检查连接状态', 'error')
      return
    }
    modal.report = res
    if (res?.failed === 0) {
      showToast(`SQL 脚本执行完成：成功执行 ${res.success} 条语句 (${res.executionMs} ms)`, 'success')
      if (modal.conn && modal.database) {
        props.loadTables(modal.conn.id, modal.database)
      }
      emit('success', modal.database)
    } else {
      const skippedText = res?.skipped > 0 ? `，剩余 ${res.skipped} 条未执行` : ''
      showToast(`脚本执行有报错：成功 ${res?.success || 0} 条，失败 ${res?.failed || 0} 条${skippedText}`, 'warning')
    }
  } catch (err) {
    showToast(`运行 SQL 脚本失败: ${err?.message || err}`, 'error')
  } finally {
    modal.running = false
  }
}

defineExpose({
  open,
  close: () => { modal.visible = false },
})
</script>

<template>
  <div
    v-if="modal.visible"
    class="db-modal-mask"
    @click.self="modal.visible = false"
  >
    <div class="db-modal-card" style="max-width: 620px;">
      <div class="modal-header">
        <h4 style="display: inline-flex; align-items: center; gap: 6px;">
          <IconBase name="file" :size="16" />
          <span>运行本地 .sql 脚本文件</span>
        </h4>
        <button class="modal-close" @click="modal.visible = false">
          <IconBase name="close" :size="14" />
        </button>
      </div>
      <div class="modal-body">
        <div class="form-row-grid">
          <div class="form-col">
            <label>目标连接</label>
            <input type="text" class="db-input" :value="modal.conn?.name" disabled />
          </div>
          <div class="form-col">
            <label>目标数据库</label>
            <input type="text" class="db-input" :value="modal.database || '(未指定)'" disabled />
          </div>
        </div>
        <div class="form-row">
          <label>选择 .sql 脚本文件 *</label>
          <input
            type="file"
            accept=".sql"
            class="db-file-input"
            @change="handleSelectSqlScriptFile"
          />
          <span v-if="modal.fileName" class="form-tip">
            已选中: <b>{{ modal.fileName }}</b> ({{ formatBytes(modal.fileSize) }})
          </span>
        </div>
        <div class="form-row checkbox-row">
          <label class="checkbox-label">
            <input v-model="modal.stopOnError" type="checkbox" />
            <span>遇错立即中断 (推荐：避免后续依赖语句异常报错)</span>
          </label>
        </div>

        <!-- 执行完成后的报告卡片 -->
        <div v-if="modal.report" class="script-report-card">
          <div class="report-header" :class="modal.report.failed === 0 ? 'success' : 'has-errors'">
            <span style="display: inline-flex; align-items: center; gap: 6px;">
              <IconBase :name="modal.report.failed === 0 ? 'check' : 'alert'" :size="14" />
              <span>{{ modal.report.failed === 0 ? '脚本全部执行成功！' : '脚本执行完成（存在报错）' }}</span>
            </span>
            <span class="report-ms">耗时: {{ modal.report.executionMs }} ms</span>
          </div>
          <div class="report-stats">
            <div class="stat-pill total">总语句: {{ modal.report.total }}</div>
            <div class="stat-pill success">成功: {{ modal.report.success }}</div>
            <div class="stat-pill error" v-if="modal.report.failed > 0">失败: {{ modal.report.failed }}</div>
            <div class="stat-pill total" v-if="modal.report.skipped > 0">未执行: {{ modal.report.skipped }}</div>
          </div>
          <div v-if="modal.report.errors && modal.report.errors.length" class="report-error-list">
            <div v-for="(err, eIdx) in modal.report.errors" :key="eIdx" class="report-err-item">
              <div class="err-title">第 {{ err.index }} 条语句执行失败: {{ err.error }}</div>
              <pre class="err-sql"><code>{{ err.sql }}</code></pre>
            </div>
          </div>
        </div>
      </div>
      <div class="modal-footer">
        <button class="tb-btn" @click="modal.visible = false">关闭</button>
        <button
          class="tb-btn primary"
          :disabled="modal.running || !modal.fileContent"
          @click="submitExecSqlScript"
        >
          {{ modal.running ? '正在执行脚本...' : '开始执行' }}
        </button>
      </div>
    </div>
  </div>
</template>
