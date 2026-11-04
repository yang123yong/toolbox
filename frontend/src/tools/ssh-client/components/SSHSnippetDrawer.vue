<!-- SSHSnippetDrawer.vue: SSH 常用指令簿右侧抽屉面板 -->
<script setup>
import { computed, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useClipboard } from '@/composables/useClipboard.js'

const { copy } = useClipboard()

const props = defineProps({
  snippets: { type: Array, default: () => [] },
  groups: { type: Array, default: () => ['全部'] },
})

const emit = defineEmits([
  'close',
  'paste-command',
  'run-command',
  'open-param-modal',
  'add-snippet',
  'edit-snippet',
  'delete-snippet',
  'reset-snippets',
  'export-snippets',
  'import-snippets',
])

const searchQuery = ref('')
const selectedGroup = ref('全部')
const groupsBarRef = ref(null)

// 鼠标滚轮横向滚动分组栏
function handleGroupsWheel(e) {
  if (!groupsBarRef.value) return
  const delta = Math.abs(e.deltaY) > Math.abs(e.deltaX) ? e.deltaY : e.deltaX
  groupsBarRef.value.scrollLeft += delta
}

// 过滤后的指令列表
const filteredList = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const g = selectedGroup.value

  return props.snippets.filter((s) => {
    const matchGroup = g === '全部' || s.group === g
    if (!matchGroup) return false
    if (!q) return true
    return (
      (s.title && s.title.toLowerCase().includes(q)) ||
      (s.command && s.command.toLowerCase().includes(q)) ||
      (s.description && s.description.toLowerCase().includes(q))
    )
  })
})

// 提取参数辅助函数
function extractParams(cmd) {
  if (!cmd) return []
  const regex = /\{\{\s*([^}]+?)\s*\}\}/g
  const list = []
  let m
  while ((m = regex.exec(cmd)) !== null) {
    const key = m[1].trim()
    if (key && !list.includes(key)) list.push(key)
  }
  return list
}

// 解析指令文本为片段 (用于高亮变量)
function parseCommandParts(cmd) {
  if (!cmd) return []
  const regex = /(\{\{\s*[^}]+?\s*\}\})/g
  const parts = cmd.split(regex)
  return parts.map((part) => {
    const isParam = part.startsWith('{{') && part.endsWith('}}')
    return {
      text: part,
      isParam,
    }
  })
}

// 点击卡片：若有参数触发参数录入弹窗；若无参数默认「仅粘贴到命令行供人工确认」
function handleCardClick(s) {
  const params = extractParams(s.command)
  if (params.length > 0) {
    emit('open-param-modal', s)
  } else {
    emit('paste-command', s.command)
  }
}

// 点击 ⚡ 立即执行：若无参数则发送并回车；若有参数则进入参数弹窗
function handleRunClick(s, e) {
  e.stopPropagation()
  const params = extractParams(s.command)
  if (params.length > 0) {
    emit('open-param-modal', s)
  } else {
    emit('run-command', s.command)
  }
}

// 快速复制指令到剪贴板
async function handleCopy(s, e) {
  e.stopPropagation()
  await copy(s.command, `已复制指令「${s.title}」`)
}

// 编辑/新增模态框状态
const isEditModalOpen = ref(false)
const isEditing = ref(false)
const formId = ref('')
const formTitle = ref('')
const formGroup = ref('常用')
const formCommand = ref('')
const formDesc = ref('')

function openAddModal() {
  isEditing.value = false
  formId.value = ''
  formTitle.value = ''
  formGroup.value = selectedGroup.value !== '全部' ? selectedGroup.value : '常用'
  formCommand.value = ''
  formDesc.value = ''
  isEditModalOpen.value = true
}

function openEditModal(s, e) {
  e?.stopPropagation()
  isEditing.value = true
  formId.value = s.id
  formTitle.value = s.title
  formGroup.value = s.group || '常用'
  formCommand.value = s.command
  formDesc.value = s.description || ''
  isEditModalOpen.value = true
}

function handleSaveForm() {
  if (!formTitle.value.trim() || !formCommand.value.trim()) return

  if (isEditing.value) {
    emit('edit-snippet', formId.value, {
      title: formTitle.value.trim(),
      group: formGroup.value.trim(),
      command: formCommand.value.trim(),
      description: formDesc.value.trim(),
    })
  } else {
    emit('add-snippet', {
      title: formTitle.value.trim(),
      group: formGroup.value.trim(),
      command: formCommand.value.trim(),
      description: formDesc.value.trim(),
    })
  }
  isEditModalOpen.value = false
}

// 导入文件触发
const fileInputRef = ref(null)

function triggerImportFile() {
  fileInputRef.value?.click()
}

function handleFileChosen(e) {
  const file = e.target.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = (ev) => {
    emit('import-snippets', ev.target.result)
  }
  reader.readAsText(file)
  e.target.value = ''
}
</script>

<template>
  <div class="ssh-snippet-drawer">
    <!-- 头部工具栏 -->
    <div class="snippet-header">
      <div class="snippet-header-title">
        <IconBase name="code" :size="14" />
        <span>常用指令簿</span>
      </div>

      <div class="snippet-header-tools">
        <!-- 新增指令 -->
        <button
          class="snippet-tool-btn primary"
          type="button"
          title="添加自定义新指令"
          @click="openAddModal"
        >
          <IconBase name="plus" :size="12" />
          <span>添加</span>
        </button>

        <!-- 导出 -->
        <button
          class="snippet-tool-btn icon-only"
          type="button"
          title="导出指令库 (JSON)"
          @click="emit('export-snippets')"
        >
          <IconBase name="download" :size="12" />
        </button>

        <!-- 导入 -->
        <button
          class="snippet-tool-btn icon-only"
          type="button"
          title="导入指令库 (JSON)"
          @click="triggerImportFile"
        >
          <IconBase name="upload" :size="12" />
        </button>
        <input
          ref="fileInputRef"
          type="file"
          accept=".json"
          style="display: none"
          @change="handleFileChosen"
        />

        <!-- 重置默认预设 -->
        <button
          class="snippet-tool-btn icon-only"
          type="button"
          title="恢复系统初始预设指令"
          @click="emit('reset-snippets')"
        >
          <IconBase name="refresh" :size="12" />
        </button>

        <!-- 关闭抽屉 -->
        <button
          class="snippet-tool-btn icon-only"
          type="button"
          title="关闭常用指令簿"
          @click="emit('close')"
        >
          <IconBase name="close" :size="12" />
        </button>
      </div>
    </div>

    <!-- 搜索栏 -->
    <div class="snippet-search-box">
      <div class="snippet-search-input-wrap">
        <IconBase name="search" :size="12" class="snippet-search-icon" />
        <input
          v-model="searchQuery"
          type="text"
          class="snippet-search-input"
          placeholder="搜索指令标题、说明或命令..."
        />
        <button
          v-if="searchQuery"
          class="snippet-search-clear-btn"
          type="button"
          @click="searchQuery = ''"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>
    </div>

    <!-- 分组标签栏 (支持鼠标滚轮横向滚动) -->
    <div
      ref="groupsBarRef"
      class="snippet-groups-bar"
      @wheel.prevent="handleGroupsWheel"
    >
      <button
        v-for="g in groups"
        :key="g"
        class="snippet-group-pill"
        :class="{ 'is-active': selectedGroup === g }"
        type="button"
        @click="selectedGroup = g"
      >
        {{ g }}
      </button>
    </div>

    <!-- 指令卡片列表 -->
    <div class="snippet-card-list">
      <div
        v-for="s in filteredList"
        :key="s.id"
        class="snippet-card"
        :title="extractParams(s.command).length > 0 ? '点击填写参数并发送' : '点击将指令填入终端命令行'"
        @click="handleCardClick(s)"
      >
        <!-- 标题行与分组徽标 -->
        <div class="snippet-card-top">
          <div class="snippet-card-title">
            <span>{{ s.title }}</span>
          </div>
          <span
            v-if="extractParams(s.command).length > 0"
            class="snippet-card-badge param-badge"
            title="此指令需要填写参数"
          >
            带参数
          </span>
          <span v-else class="snippet-card-badge">{{ s.group }}</span>
        </div>

        <!-- 命令高亮代码块 -->
        <div class="snippet-command-code">
          <template v-for="(p, idx) in parseCommandParts(s.command)" :key="idx">
            <span v-if="p.isParam" class="snippet-param-tag">{{ p.text }}</span>
            <span v-else>{{ p.text }}</span>
          </template>
        </div>

        <!-- 说明文字 -->
        <div v-if="s.description" class="snippet-card-desc">
          {{ s.description }}
        </div>

        <!-- 悬浮快捷操作栏 (左右对齐布局，永不折行) -->
        <div class="snippet-card-actions">
          <span class="snippet-card-hint">
            {{ extractParams(s.command).length > 0 ? '点击填写参数' : '点击填入终端' }}
          </span>

          <div class="snippet-card-action-group">
            <!-- 立即执行 -->
            <button
              class="snippet-action-btn run-btn"
              type="button"
              title="直接向当前终端发送并回车执行"
              @click="handleRunClick(s, $event)"
            >
              <IconBase name="lightning" :size="10" />
              <span>执行</span>
            </button>

            <!-- 复制 -->
            <button
              class="snippet-action-btn"
              type="button"
              title="复制指令到剪贴板"
              @click="handleCopy(s, $event)"
            >
              <IconBase name="copy" :size="10" />
            </button>

            <!-- 编辑 -->
            <button
              class="snippet-action-btn"
              type="button"
              title="编辑该条指令"
              @click="openEditModal(s, $event)"
            >
              <IconBase name="edit" :size="10" />
            </button>

            <!-- 删除 -->
            <button
              class="snippet-action-btn danger"
              type="button"
              title="删除指令"
              @click.stop="emit('delete-snippet', s.id)"
            >
              <IconBase name="trash" :size="10" />
            </button>
          </div>
        </div>
      </div>

      <!-- 空结果提示 -->
      <div v-if="filteredList.length === 0" class="snippet-empty-state">
        <IconBase name="search" :size="24" />
        <span class="snippet-empty-text">未检索到符合条件的指令</span>
      </div>
    </div>

    <!-- 底部状态提示条 -->
    <div class="snippet-footer">
      <span>共 {{ filteredList.length }} 条指令</span>
      <span>点击卡片填入命令行 · ⚡ 立即执行</span>
    </div>

    <!-- 新增 / 编辑自定义指令全局居中模态框 -->
    <div v-if="isEditModalOpen" class="ssh-modal-backdrop" @click.self="isEditModalOpen = false">
      <div class="ssh-modal-card" style="max-width: 480px">
        <div class="ssh-modal-header">
          <div class="header-title-wrap">
            <div class="modal-badge-icon">
              <IconBase name="code" :size="15" />
            </div>
            <span class="modal-title">{{ isEditing ? '编辑常用指令' : '新建常用指令' }}</span>
          </div>
          <button class="modal-close-btn" type="button" @click="isEditModalOpen = false">
            <IconBase name="close" :size="12" />
          </button>
        </div>

        <div class="ssh-modal-body">
          <div class="form-item">
            <label class="form-label required">指令标题</label>
            <input
              v-model="formTitle"
              type="text"
              class="ssh-input"
              placeholder="如：查看 Docker 容器日志"
            />
          </div>

          <div class="form-item">
            <label class="form-label">分组分类</label>
            <input
              v-model="formGroup"
              type="text"
              class="ssh-input"
              placeholder="如：Docker、网络排查、服务运维"
              list="snippet-groups-datalist"
            />
            <datalist id="snippet-groups-datalist">
              <option v-for="g in groups" :key="g" :value="g" />
            </datalist>
          </div>

          <div class="form-item">
            <label class="form-label required">Shell 命令内容 (支持 &#123;&#123;变量名&#125;&#125; 动态占位符)</label>
            <textarea
              v-model="formCommand"
              rows="3"
              class="ssh-textarea key-area"
              placeholder="如：docker logs -f --tail 100 {{container_name}}"
            ></textarea>
          </div>

          <div class="form-item">
            <label class="form-label">使用说明 (可选)</label>
            <input
              v-model="formDesc"
              type="text"
              class="ssh-input"
              placeholder="简要描述指令用途或执行注意点"
            />
          </div>
        </div>

        <div class="ssh-modal-footer">
          <button class="ssh-btn cancel-btn" type="button" @click="isEditModalOpen = false">取消</button>
          <div class="footer-right-btns">
            <button class="ssh-btn primary-btn" type="button" @click="handleSaveForm">
              保存
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
