<!-- 新建/编辑连接模态框：负责 MySQL 与 SQLite 连接配置表单录入、连通性测试与配置保存 -->
<template>
  <div v-if="visible" class="db-modal-mask" @click.self="visible = false">
    <div class="db-modal-card">
      <div class="modal-header">
        <h3>{{ isEditing ? '编辑连接' : (connForm.type === 'mysql' ? '新建 MySQL 连接' : '打开 SQLite 文件') }}</h3>
        <button class="modal-close" @click="visible = false">
          <IconBase name="close" :size="14" />
        </button>
      </div>

      <div class="modal-body">
        <div class="form-row">
          <label>连接类型</label>
          <div class="type-switch">
            <button
              type="button"
              class="type-btn"
              :class="{ active: connForm.type === 'mysql' }"
              @click="connForm.type = 'mysql'"
            >
              <IconBase name="database" :size="15" />
              <span>MySQL / MariaDB</span>
            </button>
            <button
              type="button"
              class="type-btn"
              :class="{ active: connForm.type === 'sqlite' }"
              @click="connForm.type = 'sqlite'"
            >
              <IconBase name="file" :size="15" />
              <span>SQLite 本地文件</span>
            </button>
          </div>
        </div>

        <div class="form-row">
          <label>连接显示名称</label>
          <input v-model="connForm.name" type="text" class="db-input" placeholder="例如: 本地开发库" />
        </div>

        <!-- MySQL 专属表单 -->
        <template v-if="connForm.type === 'mysql'">
          <div class="form-row-grid">
            <div class="form-col">
              <label>主机地址 (Host)</label>
              <input v-model="connForm.host" type="text" class="db-input" placeholder="127.0.0.1" />
            </div>
            <div class="form-col" style="max-width: 120px;">
              <label>端口 (Port)</label>
              <input v-model.number="connForm.port" type="number" class="db-input" placeholder="3306" />
            </div>
          </div>

          <div class="form-row-grid">
            <div class="form-col">
              <label>用户名 (Username)</label>
              <input v-model="connForm.username" type="text" class="db-input" placeholder="root" />
            </div>
            <div class="form-col">
              <label>密码 (Password)</label>
              <input v-model="connForm.password" type="password" class="db-input" placeholder="密码 (留空则无密码)" />
            </div>
          </div>

          <div class="form-row">
            <label>默认数据库 (Database，可选)</label>
            <input v-model="connForm.database" type="text" class="db-input" placeholder="留空则连接后浏览全部数据库" />
          </div>
        </template>

        <!-- SQLite 专属表单 -->
        <template v-else>
          <div class="form-row">
            <label>SQLite 本地文件绝对路径</label>
            <input
              v-model="connForm.filePath"
              type="text"
              class="db-input"
              placeholder="例如: D:/data/app.db 或 C:\sqlite\test.db"
            />
            <span class="form-tip">支持任意 .db / .sqlite / .sqlite3 数据库文件绝对路径</span>
          </div>
        </template>

        <div class="form-row">
          <label>连接超时 (毫秒)</label>
          <input v-model.number="connForm.timeout" type="number" class="db-input" placeholder="5000" />
        </div>
      </div>

      <div class="modal-footer">
        <button
          class="tb-btn secondary"
          style="margin-right: auto;"
          :disabled="isTesting"
          @click="handleTest"
        >
          <IconBase v-if="!isTesting" name="lightning" :size="13" />
          <span>{{ isTesting ? '测试中...' : '测试连接' }}</span>
        </button>
        <button class="tb-btn" @click="visible = false">取消</button>
        <button class="tb-btn primary" @click="handleSave">保存并连接</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  silentRun: {
    type: Function,
    required: true,
  },
  showToast: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['save'])

const visible = ref(false)
const isEditing = ref(false)
const isTesting = ref(false)

const connForm = reactive({
  id: '',
  name: '',
  type: 'mysql',
  host: '127.0.0.1',
  port: 3306,
  username: 'root',
  password: '',
  database: '',
  filePath: '',
  timeout: 5000,
})

function openAdd(type = 'mysql') {
  isEditing.value = false
  connForm.id = 'conn_' + Date.now()
  connForm.type = type
  connForm.name = type === 'mysql' ? 'MySQL 连接' : 'SQLite 本地库'
  connForm.host = '127.0.0.1'
  connForm.port = 3306
  connForm.username = 'root'
  connForm.password = ''
  connForm.database = ''
  connForm.filePath = ''
  connForm.timeout = 5000
  visible.value = true
}

function openEdit(conn) {
  isEditing.value = true
  connForm.id = conn.id
  connForm.type = conn.type || 'mysql'
  connForm.name = conn.name
  connForm.host = conn.host || '127.0.0.1'
  connForm.port = conn.port || 3306
  connForm.username = conn.username || ''
  connForm.password = conn.password || ''
  connForm.database = conn.database || ''
  connForm.filePath = conn.filePath || ''
  connForm.timeout = conn.timeout || 5000
  visible.value = true
}

async function handleTest() {
  if (connForm.type === 'sqlite' && !connForm.filePath.trim()) {
    props.showToast('请输入 SQLite 文件路径', 'warning')
    return
  }
  if (connForm.type === 'mysql' && (!connForm.host.trim() || !connForm.port)) {
    props.showToast('请输入完整的主机和端口', 'warning')
    return
  }
  isTesting.value = true
  try {
    const res = await props.silentRun({
      action: 'test-connect',
      options: {
        type: connForm.type,
        host: connForm.host.trim(),
        port: Number(connForm.port) || 3306,
        username: connForm.username.trim(),
        password: connForm.password,
        database: connForm.database.trim(),
        filePath: connForm.filePath.trim(),
        timeout: Number(connForm.timeout) || 5000,
      },
    })
    const isOk = res && (res.ok === true || res.connected === true)
    if (isOk) {
      props.showToast(`连接测试成功(${res.message || '凭证有效'})`, 'success')
    } else {
      const errMsg = res?.error || res?.message || '连接失败'
      props.showToast(`连接测试失败: ${errMsg}`, 'error')
    }
  } catch (err) {
    props.showToast(`连接测试发生异常: ${err?.message || err}`, 'error')
  } finally {
    isTesting.value = false
  }
}

function handleSave() {
  if (!connForm.name.trim()) {
    props.showToast('请输入连接名称', 'warning')
    return
  }
  if (connForm.type === 'sqlite' && !connForm.filePath.trim()) {
    props.showToast('请输入 SQLite 文件路径', 'warning')
    return
  }
  if (connForm.type === 'mysql' && (!connForm.host.trim() || !connForm.port)) {
    props.showToast('请输入完整的主机和端口', 'warning')
    return
  }

  const payload = {
    id: connForm.id,
    name: connForm.name.trim(),
    type: connForm.type,
    host: connForm.host.trim(),
    port: Number(connForm.port) || 3306,
    username: connForm.username.trim(),
    password: connForm.password,
    database: connForm.database.trim(),
    filePath: connForm.filePath.trim(),
    timeout: Number(connForm.timeout) || 5000,
  }

  emit('save', { payload, isEditing: isEditing.value })
  visible.value = false
}

defineExpose({
  openAdd,
  openEdit,
  close: () => { visible.value = false },
})
</script>
