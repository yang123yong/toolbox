<script setup>
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { copy } = useClipboard()
const { showToast } = useToast()
const { theme } = usePreferences()
const { state: runner, run } = useToolRunner('http-client')

// ==================== 数据结构与常量定义 ====================

const HTTP_METHODS = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD', 'OPTIONS']

const METHOD_COLORS = {
  GET: '#10b981',
  POST: '#f59e0b',
  PUT: '#3b82f6',
  DELETE: '#ef4444',
  PATCH: '#8b5cf6',
  HEAD: '#64748b',
  OPTIONS: '#64748b',
}

const PROJECT_GRADIENTS = [
  'linear-gradient(135deg, #0284c7 0%, #0369a1 100%)',
  'linear-gradient(135deg, #059669 0%, #047857 100%)',
  'linear-gradient(135deg, #7c3aed 0%, #6d28d9 100%)',
  'linear-gradient(135deg, #ea580c 0%, #c2410c 100%)',
  'linear-gradient(135deg, #db2777 0%, #be185d 100%)',
]

// 默认项目生成器
function createDefaultProject() {
  const pId = 'proj_' + Date.now()
  const devEnvId = 'env_dev'
  return {
    id: pId,
    name: '示例项目',
    colorIdx: 0,
    desc: '包含常用 GET、POST、JSON 接口与环境调试示例',
    activeEnvId: devEnvId,
    environments: [
      {
        id: devEnvId,
        name: '开发环境',
        baseUrl: 'https://httpbin.org',
        headers: [
          { key: 'Accept', value: 'application/json', enabled: true, desc: '全局默认接受 JSON' },
          { key: '', value: '', enabled: true, desc: '' },
        ],
        params: [
          { key: 'platform', value: 'desktop', enabled: true, desc: '全局平台标识' },
          { key: '', value: '', enabled: true, desc: '' },
        ],
        variables: [
          { key: 'token', value: 'sample_dev_token_888', enabled: true, desc: '开发临时鉴权凭证' },
          { key: '', value: '', enabled: true, desc: '' },
        ],
      },
      {
        id: 'env_test',
        name: '测试环境',
        baseUrl: 'https://test-api.example.com',
        headers: [{ key: '', value: '', enabled: true, desc: '' }],
        params: [{ key: '', value: '', enabled: true, desc: '' }],
        variables: [{ key: '', value: '', enabled: true, desc: '' }],
      },
      {
        id: 'env_prod',
        name: '生产环境',
        baseUrl: 'https://api.example.com',
        headers: [{ key: '', value: '', enabled: true, desc: '' }],
        params: [{ key: '', value: '', enabled: true, desc: '' }],
        variables: [{ key: '', value: '', enabled: true, desc: '' }],
      },
    ],
    history: [],
    tree: [
      {
        id: 'folder_1',
        type: 'folder',
        name: '基础接口示例',
        expanded: true,
        children: [
          {
            id: 'api_1',
            type: 'api',
            name: 'GET 基础数据',
            method: 'GET',
            url: '/get',
            queryParams: [
              { key: 'page', value: '1', enabled: true, desc: '页码' },
              { key: 'limit', value: '20', enabled: true, desc: '每页条数' },
            ],
            headers: [
              { key: 'Accept', value: 'application/json', enabled: true, desc: '' },
            ],
            bodyType: 'none',
            rawBody: '',
            formData: [],
            urlEncodedData: [],
            authType: 'none',
            timeoutMs: 15000,
            followRedirects: true,
            insecureSkipVerify: false,
          },
          {
            id: 'api_2',
            type: 'api',
            name: 'POST 提交 JSON',
            method: 'POST',
            url: '/post',
            queryParams: [],
            headers: [
              { key: 'Content-Type', value: 'application/json', enabled: true, desc: '' },
            ],
            bodyType: 'json',
            rawBody: JSON.stringify({ name: 'Toolbox Apifox', version: '1.0.0', author: 'Go + Vue' }, null, 2),
            formData: [],
            urlEncodedData: [],
            authType: 'bearer',
            bearerToken: 'sample_token_xyz_888',
            timeoutMs: 15000,
            followRedirects: true,
            insecureSkipVerify: false,
          },
        ],
      },
      {
        id: 'folder_2',
        type: 'folder',
        name: '表单与延时测试',
        expanded: false,
        children: [
          {
            id: 'api_3',
            type: 'api',
            name: '表单提交 (Form-Data)',
            method: 'POST',
            url: '/post',
            queryParams: [],
            headers: [],
            bodyType: 'form-data',
            rawBody: '',
            formData: [
              { key: 'title', value: '新文章', enabled: true, desc: '标题' },
              { key: 'category', value: 'Tech', enabled: true, desc: '分类' },
            ],
            urlEncodedData: [],
            authType: 'none',
            timeoutMs: 15000,
            followRedirects: true,
            insecureSkipVerify: false,
          },
        ],
      },
    ],
  }
}

// 本地存储键名
const STORAGE_PROJECTS_KEY = 'tb_apifox_projects'
const STORAGE_ACTIVE_PROJ_KEY = 'tb_apifox_active_proj'
const STORAGE_ACTIVE_API_KEY = 'tb_apifox_active_api'
const STORAGE_HISTORY_KEY = 'tb_apifox_history'
const STORAGE_VIEW_KEY = 'tb_apifox_current_view'

// ==================== 视图与状态管理 ====================

// 页面视图：'hub' (项目图签工作台) | 'workspace' (当前项目的接口调试界面)
const currentView = ref('hub')

const projects = ref([])
const activeProjectId = ref('')
const activeApiId = ref('')
const sidebarTab = ref('tree') // 'tree' | 'history'
const treeSearchKey = ref('')
const projectSearchKey = ref('')

// 当前正在编辑与运行的 Request 状态
const currentReq = reactive({
  id: '',
  name: '未命名接口',
  method: 'GET',
  url: 'https://httpbin.org/get',
  queryParams: [{ key: '', value: '', enabled: true, desc: '' }],
  headers: [{ key: '', value: '', enabled: true, desc: '' }],
  bodyType: 'none', // none | json | x-www-form-urlencoded | form-data | raw
  rawBody: '',
  formData: [{ key: '', value: '', enabled: true, desc: '' }],
  urlEncodedData: [{ key: '', value: '', enabled: true, desc: '' }],
  authType: 'none', // none | bearer | basic | apikey
  bearerToken: '',
  basicUsername: '',
  basicPassword: '',
  apiKeyName: '',
  apiKeyValue: '',
  apiKeyLocation: 'header',
  timeoutMs: 30000,
  followRedirects: true,
  insecureSkipVerify: false,
})

// 请求选项卡
const activeReqTab = ref('params') // params | body | headers | auth | settings

// 响应面板状态
const responseResult = ref(null)
const responseTab = ref('body') // body | headers | cookies | timeline
const responseBodyView = ref('pretty') // pretty | raw | preview
const copySuccessMsg = ref('')

// 当前项目的请求历史记录 (按项目严格隔离)
const currentProjectHistory = computed(() => {
  if (!activeProject.value) return []
  if (!Array.isArray(activeProject.value.history)) {
    activeProject.value.history = []
  }
  return activeProject.value.history
})

// 弹窗状态
const showEnvModal = ref(false)
const selectedModalEnvId = ref('')
const envModalTab = ref('headers') // 'headers' | 'params' | 'variables'
const showNewProjectModal = ref(false)
const newProjectName = ref('')
const newProjectDesc = ref('')
const showCurlModal = ref(false)
const curlInputText = ref('')
const curlExportText = ref('')
const curlTab = ref('import') // import | export
const showSaveAsModal = ref(false)
const saveAsName = ref('')
const saveAsFolderId = ref('')

// 树节点操作模态框（重命名）
const showRenameModal = ref(false)
const renameTargetNode = ref(null)
const renameNewName = ref('')

// 新建分组模态框
const showNewFolderModal = ref(false)
const newFolderTargetParentId = ref('')
const newFolderName = ref('')

// 通用确认模态框
const confirmModal = reactive({
  visible: false,
  title: '确认操作',
  message: '',
  confirmText: '确定',
  type: 'danger',
  onConfirm: null,
})

function showConfirm({ title = '确认操作', message, confirmText = '确定', type = 'danger', onConfirm }) {
  confirmModal.title = title
  confirmModal.message = message
  confirmModal.confirmText = confirmText
  confirmModal.type = type
  confirmModal.onConfirm = onConfirm
  confirmModal.visible = true
}

function handleConfirmOk() {
  const cb = confirmModal.onConfirm
  confirmModal.visible = false
  if (cb) cb()
}

// 格式化错误信息提示
const formatErrorMsg = ref('')

// ==================== 计算属性 ====================

const activeProject = computed(() => {
  return projects.value.find(p => p.id === activeProjectId.value) || projects.value[0] || null
})

const activeEnv = computed(() => {
  if (!activeProject.value) return null
  return activeProject.value.environments.find(e => e.id === activeProject.value.activeEnvId) || activeProject.value.environments[0] || null
})

// 弹窗中正在编辑的环境配置
const selectedModalEnv = computed(() => {
  if (!activeProject.value?.environments?.length) return null
  return activeProject.value.environments.find(e => e.id === selectedModalEnvId.value) || activeProject.value.environments[0]
})

// 过滤图签项目列表
const filteredProjects = computed(() => {
  const q = projectSearchKey.value.trim().toLowerCase()
  if (!q) return projects.value
  return projects.value.filter(p => p.name.toLowerCase().includes(q) || (p.desc && p.desc.toLowerCase().includes(q)))
})

// 拼接实际发送目标的完整 URL (智能拼接 Base URL)
const resolvedFullURL = computed(() => {
  let u = (currentReq.url || '').trim()
  if (!u) return ''

  if (/^https?:\/\//i.test(u)) {
    return u
  }

  if (u.includes('{{baseUrl}}')) {
    const base = activeEnv.value?.baseUrl ? activeEnv.value.baseUrl.replace(/\/+$/, '') : ''
    return u.replace(/\{\{baseUrl\}\}/g, base)
  }

  const base = activeEnv.value?.baseUrl ? activeEnv.value.baseUrl.replace(/\/+$/, '') : ''
  if (!base) return u
  if (!u.startsWith('/')) {
    u = '/' + u
  }
  return base + u
})

// 是否为相对路径请求
const isRelativeUrl = computed(() => {
  const u = (currentReq.url || '').trim()
  return !/^https?:\/\//i.test(u)
})

// 响应高亮 / 格式化文本
const prettyFormattedBody = computed(() => {
  if (!responseResult.value?.bodyText) return ''
  const raw = responseResult.value.bodyText
  const ct = (responseResult.value.contentType || '').toLowerCase()

  if (ct.includes('json') || raw.trim().startsWith('{') || raw.trim().startsWith('[')) {
    try {
      const obj = JSON.parse(raw)
      return JSON.stringify(obj, null, 2)
    } catch {
      return raw
    }
  }
  return raw
})

// 响应是否是图片内容
const isImageResponse = computed(() => {
  if (!responseResult.value) return false
  const ct = (responseResult.value.contentType || '').toLowerCase()
  return ct.startsWith('image/')
})

// 扁平化文件夹列表（用于“另存为”下拉选择目标目录）
const projectFoldersList = computed(() => {
  if (!activeProject.value) return []
  const list = [{ id: '', name: '根目录 (Root)' }]
  function traverse(nodes, depth = 0) {
    for (const node of nodes) {
      if (node.type === 'folder') {
        const prefix = depth > 0 ? '　'.repeat(depth) + '└ ' : ''
        list.push({ id: node.id, name: prefix + node.name })
        if (node.children) traverse(node.children, depth + 1)
      }
    }
  }
  traverse(activeProject.value.tree)
  return list
})

// 树节点过滤搜索
const filteredTree = computed(() => {
  if (!activeProject.value) return []
  const key = treeSearchKey.value.trim().toLowerCase()
  if (!key) return activeProject.value.tree

  function filterNodes(nodes) {
    const result = []
    for (const node of nodes) {
      if (node.type === 'folder') {
        const sub = filterNodes(node.children || [])
        if (sub.length > 0 || node.name.toLowerCase().includes(key)) {
          result.push({ ...node, expanded: true, children: sub })
        }
      } else if (node.type === 'api') {
        if (
          node.name.toLowerCase().includes(key) ||
          node.url.toLowerCase().includes(key) ||
          node.method.toLowerCase().includes(key)
        ) {
          result.push(node)
        }
      }
    }
    return result
  }
  return filterNodes(activeProject.value.tree)
})

// ==================== 初始化与持久化 ====================

onMounted(() => {
  loadFromStorage()
  window.addEventListener('keydown', handleGlobalKeydown)
  window.addEventListener('beforeunload', syncCurrentReqToNode)
})

onUnmounted(() => {
  syncCurrentReqToNode()
  window.removeEventListener('keydown', handleGlobalKeydown)
  window.removeEventListener('beforeunload', syncCurrentReqToNode)
})

function loadFromStorage() {
  try {
    const rawProjs = localStorage.getItem(STORAGE_PROJECTS_KEY)
    if (rawProjs) {
      projects.value = JSON.parse(rawProjs)
    }
    if (!projects.value || projects.value.length === 0) {
      projects.value = [createDefaultProject()]
    }

    // 确保每个项目均具备独立的 history 数组与完善的环境全局参数结构
    projects.value.forEach(p => {
      if (!Array.isArray(p.history)) p.history = []
      if (Array.isArray(p.environments)) {
        p.environments.forEach(env => {
          if (!Array.isArray(env.headers)) env.headers = [{ key: '', value: '', enabled: true, desc: '' }]
          if (!Array.isArray(env.params)) env.params = [{ key: '', value: '', enabled: true, desc: '' }]
          if (!Array.isArray(env.variables)) env.variables = [{ key: '', value: '', enabled: true, desc: '' }]
        })
      }
    })

    const lastProjId = localStorage.getItem(STORAGE_ACTIVE_PROJ_KEY)
    if (lastProjId && projects.value.some(p => p.id === lastProjId)) {
      activeProjectId.value = lastProjId
    } else {
      activeProjectId.value = projects.value[0].id
    }

    const rawView = localStorage.getItem(STORAGE_VIEW_KEY)
    if (rawView === 'workspace' || rawView === 'hub') {
      currentView.value = rawView
    }

    // 兼容迁移旧版全局混合的 history 记录至对应项目
    const rawHistory = localStorage.getItem(STORAGE_HISTORY_KEY)
    if (rawHistory) {
      try {
        const legacyHistory = JSON.parse(rawHistory)
        if (Array.isArray(legacyHistory) && legacyHistory.length > 0) {
          legacyHistory.forEach(item => {
            const targetProj = projects.value.find(p => p.id === item.projectId) ||
                               projects.value.find(p => p.id === activeProjectId.value) ||
                               projects.value[0]
            if (targetProj && !targetProj.history.some(h => h.id === item.id)) {
              targetProj.history.push(item)
            }
          })
        }
        localStorage.removeItem(STORAGE_HISTORY_KEY) // 迁移后清理旧全局键
      } catch (e) {
        console.warn('迁移旧历史记录异常:', e)
      }
    }

    const lastApiId = localStorage.getItem(STORAGE_ACTIVE_API_KEY)
    let restoredApi = false
    if (lastApiId) {
      const node = findNodeById(activeProject.value?.tree || [], lastApiId)
      if (node && node.type === 'api') {
        selectApiNode(node)
        restoredApi = true
      }
    }
    if (!restoredApi) {
      loadFirstApiNode()
    }
  } catch (err) {
    console.error('加载本地 Apifox 数据失败:', err)
    projects.value = [createDefaultProject()]
    activeProjectId.value = projects.value[0].id
    loadFirstApiNode()
  }
}

let saveTimer = null

function debouncedSaveToStorage(delay = 300) {
  if (saveTimer) clearTimeout(saveTimer)
  saveTimer = setTimeout(() => {
    saveToStorage()
  }, delay)
}

function saveToStorage() {
  if (saveTimer) {
    clearTimeout(saveTimer)
    saveTimer = null
  }
  try {
    localStorage.setItem(STORAGE_PROJECTS_KEY, JSON.stringify(projects.value))
    localStorage.setItem(STORAGE_ACTIVE_PROJ_KEY, activeProjectId.value)
    localStorage.setItem(STORAGE_VIEW_KEY, currentView.value)
    if (activeApiId.value) {
      localStorage.setItem(STORAGE_ACTIVE_API_KEY, activeApiId.value)
    }
  } catch (err) {
    console.warn('保存 Apifox 数据到本地异常，尝试清理历史记录释放空间:', err)
    // 若命中 QuotaExceededError (容量超限)，自动压缩裁剪各项目历史记录兜底保护
    projects.value.forEach(p => {
      if (Array.isArray(p.history) && p.history.length > 10) {
        p.history = p.history.slice(0, 10)
      }
    })
    try {
      localStorage.setItem(STORAGE_PROJECTS_KEY, JSON.stringify(projects.value))
    } catch (e2) {
      console.error('释放后依然超限:', e2)
    }
  }
}

function loadFirstApiNode() {
  if (!activeProject.value) return
  let firstApi = null
  function find(nodes) {
    for (const n of nodes) {
      if (n.type === 'api' && !firstApi) {
        firstApi = n
        return
      }
      if (n.children) find(n.children)
    }
  }
  find(activeProject.value.tree)
  if (firstApi) {
    selectApiNode(firstApi)
  }
}

function handleGlobalKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    e.preventDefault()
    handleSave()
  } else if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    sendRequest()
  }
}

// 统计项目内的接口和目录数量
function getProjectStats(project) {
  let apiCount = 0
  let folderCount = 0
  function count(nodes) {
    for (const n of nodes) {
      if (n.type === 'api') apiCount++
      else if (n.type === 'folder') {
        folderCount++
        if (n.children) count(n.children)
      }
    }
  }
  count(project.tree || [])
  return { apiCount, folderCount }
}

// 获取项目激活环境的 Base URL 展示
function getProjectActiveBaseUrl(project) {
  const env = project.environments?.find(e => e.id === project.activeEnvId) || project.environments?.[0]
  return env?.baseUrl || '未设置 Base URL'
}

function getProjectActiveEnvName(project) {
  const env = project.environments?.find(e => e.id === project.activeEnvId) || project.environments?.[0]
  return env?.name || '无环境'
}

// ==================== 项目图签与工作台切换 ====================

function enterProject(project) {
  syncCurrentReqToNode()
  activeProjectId.value = project.id
  currentView.value = 'workspace'
  saveToStorage()
  loadFirstApiNode()
}

function returnToHub() {
  syncCurrentReqToNode()
  currentView.value = 'hub'
  saveToStorage()
}

function openNewProjectModal() {
  newProjectName.value = ''
  newProjectDesc.value = ''
  showNewProjectModal.value = true
}

function createNewProject() {
  const name = newProjectName.value.trim() || '新项目'
  const newP = {
    id: 'proj_' + Date.now(),
    name,
    colorIdx: projects.value.length % PROJECT_GRADIENTS.length,
    desc: newProjectDesc.value.trim() || 'HTTP 接口集合',
    activeEnvId: 'env_dev',
    environments: [
      { id: 'env_dev', name: '开发环境', baseUrl: 'http://localhost:8080' },
      { id: 'env_test', name: '测试环境', baseUrl: 'https://test-api.example.com' },
      { id: 'env_prod', name: '生产环境', baseUrl: 'https://api.example.com' },
    ],
    history: [],
    tree: [],
  }
  projects.value.push(newP)
  showNewProjectModal.value = false
  saveToStorage()
  enterProject(newP)
}

function deleteProject(pId, e) {
  if (e) e.stopPropagation()
  if (projects.value.length <= 1) {
    showToast('至少需要保留一个项目！', 'warning')
    return
  }
  const p = projects.value.find(item => item.id === pId)
  showConfirm({
    title: '删除项目确认',
    message: `确定要彻底删除项目「${p ? p.name : ''}」吗？此操作不可逆！`,
    confirmText: '确定删除',
    type: 'danger',
    onConfirm: () => {
      projects.value = projects.value.filter(item => item.id !== pId)
      if (activeProjectId.value === pId) {
        activeProjectId.value = projects.value[0].id
      }
      saveToStorage()
      showToast('项目已删除', 'info')
    },
  })
}

function exportProjectJson(project, e) {
  if (e) e.stopPropagation()
  const target = project || activeProject.value
  if (!target) return
  const dataStr = JSON.stringify(target, null, 2)
  const blob = new Blob([dataStr], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${target.name}_apifox_${Date.now()}.json`
  a.click()
  URL.revokeObjectURL(url)
}

function importProjectJson(e) {
  const file = e.target.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    try {
      const parsed = JSON.parse(reader.result)
      if (!parsed.name || !Array.isArray(parsed.tree)) {
        showToast('导入失败：文件格式不符合项目结构！', 'error')
        return
      }
      parsed.id = 'proj_' + Date.now()
      parsed.name = parsed.name + ' (已导入)'
      parsed.colorIdx = projects.value.length % PROJECT_GRADIENTS.length
      if (!Array.isArray(parsed.history)) parsed.history = []
      projects.value.push(parsed)
      saveToStorage()
      enterProject(parsed)
      showToast('项目导入成功！', 'success')
    } catch (err) {
      showToast('解析 JSON 文件失败: ' + String(err), 'error')
    }
  }
  reader.readAsText(file)
  e.target.value = ''
}

// 环境管理
function addEnvironment() {
  if (!activeProject.value) return
  const id = 'env_' + Date.now()
  const newEnv = {
    id,
    name: '新环境',
    baseUrl: 'https://api.example.com',
    headers: [{ key: '', value: '', enabled: true, desc: '' }],
    params: [{ key: '', value: '', enabled: true, desc: '' }],
    variables: [{ key: '', value: '', enabled: true, desc: '' }],
  }
  activeProject.value.environments.push(newEnv)
  selectedModalEnvId.value = id
  saveToStorage()
}

function removeEnvironment(envId) {
  if (!activeProject.value) return
  if (activeProject.value.environments.length <= 1) {
    showToast('项目至少需要保留一个环境配置！', 'warning')
    return
  }
  activeProject.value.environments = activeProject.value.environments.filter(e => e.id !== envId)
  if (activeProject.value.activeEnvId === envId) {
    activeProject.value.activeEnvId = activeProject.value.environments[0].id
  }
  if (selectedModalEnvId.value === envId) {
    selectedModalEnvId.value = activeProject.value.environments[0]?.id || ''
  }
  saveToStorage()
}

function openEnvModal(envId = '') {
  selectedModalEnvId.value = envId || activeProject.value?.activeEnvId || activeProject.value?.environments?.[0]?.id || ''
  const env = selectedModalEnv.value
  if (env) {
    ensureEnvTrailingRows(env)
  }
  showEnvModal.value = true
}

function ensureEnvTrailingRows(env) {
  if (!env) return
  if (!Array.isArray(env.headers)) env.headers = []
  if (!Array.isArray(env.params)) env.params = []
  if (!Array.isArray(env.variables)) env.variables = []

  const lists = [env.headers, env.params, env.variables]
  lists.forEach(l => {
    if (l.length === 0) {
      l.push({ key: '', value: '', enabled: true, desc: '' })
    } else {
      const last = l[l.length - 1]
      if (last && (last.key || last.value)) {
        l.push({ key: '', value: '', enabled: true, desc: '' })
      }
    }
  })
}

function removeEnvRow(list, index) {
  if (list.length > 1) {
    list.splice(index, 1)
  } else {
    list[0] = { key: '', value: '', enabled: true, desc: '' }
  }
  saveToStorage()
}

// 全局变量替换：将字符串中的 {{key}} 替换为环境变量值
function applyVariables(text, vars) {
  if (!text || typeof text !== 'string' || !Array.isArray(vars)) return text
  let result = text
  for (const v of vars) {
    if (v && v.enabled !== false && v.key && v.key.trim() !== '') {
      const escapedKey = v.key.trim().replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
      const reg = new RegExp(`\\{\\{\\s*${escapedKey}\\s*\\}\\}`, 'g')
      result = result.replace(reg, v.value ?? '')
    }
  }
  return result
}

// ==================== 树节点操作 (Tree Node Ops) ====================

function toggleFolder(folder) {
  folder.expanded = !folder.expanded
}

function syncCurrentReqToNode() {
  if (!activeProject.value || !currentReq.id) return
  const target = findNodeById(activeProject.value.tree, currentReq.id)
  if (target) {
    target.name = currentReq.name
    target.method = currentReq.method
    target.url = currentReq.url
    target.queryParams = cleanTrailingRows(currentReq.queryParams)
    target.headers = cleanTrailingRows(currentReq.headers)
    target.bodyType = currentReq.bodyType
    target.rawBody = currentReq.rawBody
    target.formData = cleanTrailingRows(currentReq.formData)
    target.urlEncodedData = cleanTrailingRows(currentReq.urlEncodedData)
    target.authType = currentReq.authType
    target.bearerToken = currentReq.bearerToken
    target.basicUsername = currentReq.basicUsername
    target.basicPassword = currentReq.basicPassword
    target.apiKeyName = currentReq.apiKeyName
    target.apiKeyValue = currentReq.apiKeyValue
    target.apiKeyLocation = currentReq.apiKeyLocation
    target.timeoutMs = currentReq.timeoutMs
    target.followRedirects = currentReq.followRedirects
    target.insecureSkipVerify = currentReq.insecureSkipVerify
    saveToStorage()
  }
}

function selectApiNode(node) {
  // 切换前自动同步保存前一个接口的更改
  if (currentReq.id && currentReq.id !== node.id) {
    syncCurrentReqToNode()
  }

  activeApiId.value = node.id
  currentReq.id = node.id
  currentReq.name = node.name || '未命名接口'
  currentReq.method = node.method || 'GET'
  currentReq.url = node.url || ''
  currentReq.queryParams = JSON.parse(JSON.stringify(node.queryParams || [{ key: '', value: '', enabled: true }]))
  currentReq.headers = JSON.parse(JSON.stringify(node.headers || [{ key: '', value: '', enabled: true }]))
  currentReq.bodyType = node.bodyType || 'none'
  currentReq.rawBody = node.rawBody || ''
  currentReq.formData = JSON.parse(JSON.stringify(node.formData || [{ key: '', value: '', enabled: true }]))
  currentReq.urlEncodedData = JSON.parse(JSON.stringify(node.urlEncodedData || [{ key: '', value: '', enabled: true }]))
  currentReq.authType = node.authType || 'none'
  currentReq.bearerToken = node.bearerToken || ''
  currentReq.basicUsername = node.basicUsername || ''
  currentReq.basicPassword = node.basicPassword || ''
  currentReq.apiKeyName = node.apiKeyName || ''
  currentReq.apiKeyValue = node.apiKeyValue || ''
  currentReq.apiKeyLocation = node.apiKeyLocation || 'header'
  currentReq.timeoutMs = node.timeoutMs || 30000
  currentReq.followRedirects = node.followRedirects ?? true
  currentReq.insecureSkipVerify = node.insecureSkipVerify ?? false

  ensureTrailingEmptyRows()
}

function addNewApi(targetFolderId = '') {
  if (!activeProject.value) return
  const newApi = {
    id: 'api_' + Date.now(),
    type: 'api',
    name: '新建接口',
    method: 'GET',
    url: '/api',
    queryParams: [{ key: '', value: '', enabled: true, desc: '' }],
    headers: [{ key: '', value: '', enabled: true, desc: '' }],
    bodyType: 'none',
    rawBody: '',
    formData: [{ key: '', value: '', enabled: true, desc: '' }],
    urlEncodedData: [{ key: '', value: '', enabled: true, desc: '' }],
    authType: 'none',
    timeoutMs: 30000,
    followRedirects: true,
    insecureSkipVerify: false,
  }

  if (targetFolderId) {
    const f = findNodeById(activeProject.value.tree, targetFolderId)
    if (f) {
      if (!f.children) f.children = []
      f.children.push(newApi)
      f.expanded = true
    }
  } else {
    activeProject.value.tree.push(newApi)
  }

  saveToStorage()
  selectApiNode(newApi)
}

function addNewFolder(targetFolderId = '') {
  if (!activeProject.value) return
  newFolderTargetParentId.value = targetFolderId
  newFolderName.value = '新建分组'
  showNewFolderModal.value = true
}

function confirmAddNewFolder() {
  const name = newFolderName.value.trim()
  if (!name) {
    showToast('分组名称不能为空', 'warning')
    return
  }

  const newFolder = {
    id: 'folder_' + Date.now(),
    type: 'folder',
    name: name,
    expanded: true,
    children: [],
  }

  if (newFolderTargetParentId.value) {
    const parentF = findNodeById(activeProject.value.tree, newFolderTargetParentId.value)
    if (parentF) {
      if (!parentF.children) parentF.children = []
      parentF.children.push(newFolder)
      parentF.expanded = true
    }
  } else {
    activeProject.value.tree.push(newFolder)
  }

  saveToStorage()
  showNewFolderModal.value = false
  showToast('分组已创建', 'success')
}

function openRenameModal(node) {
  renameTargetNode.value = node
  renameNewName.value = node.name
  showRenameModal.value = true
}

function confirmRename() {
  if (!renameTargetNode.value) return
  const val = renameNewName.value.trim()
  if (val) {
    renameTargetNode.value.name = val
    if (renameTargetNode.value.id === currentReq.id) {
      currentReq.name = val
    }
    saveToStorage()
  }
  showRenameModal.value = false
}

function duplicateApi(node) {
  if (!activeProject.value) return
  const cloned = JSON.parse(JSON.stringify(node))
  cloned.id = 'api_' + Date.now()
  cloned.name = cloned.name + ' (副本)'

  function insertClone(nodes) {
    for (let i = 0; i < nodes.length; i++) {
      if (nodes[i].id === node.id) {
        nodes.splice(i + 1, 0, cloned)
        return true
      }
      if (nodes[i].children && insertClone(nodes[i].children)) {
        return true
      }
    }
    return false
  }

  insertClone(activeProject.value.tree)
  saveToStorage()
  selectApiNode(cloned)
}

function deleteNode(node) {
  showConfirm({
    title: node.type === 'folder' ? '删除分组确认' : '删除接口确认',
    message: `确定要删除「${node.name}」吗？${node.type === 'folder' ? '目录内的所有接口将一同被删除。' : ''}`,
    confirmText: '确定删除',
    type: 'danger',
    onConfirm: () => {
      function remove(nodes) {
        for (let i = 0; i < nodes.length; i++) {
          if (nodes[i].id === node.id) {
            nodes.splice(i, 1)
            return true
          }
          if (nodes[i].children && remove(nodes[i].children)) {
            return true
          }
        }
        return false
      }

      remove(activeProject.value.tree)
      saveToStorage()

      if (activeApiId.value === node.id) {
        loadFirstApiNode()
      }
      showToast('已删除', 'info')
    },
  })
}

function findNodeById(nodes, id) {
  for (const n of nodes) {
    if (n.id === id) return n
    if (n.children) {
      const found = findNodeById(n.children, id)
      if (found) return found
    }
  }
  return null
}

function handleSave() {
  if (!activeProject.value) return
  if (currentReq.id && findNodeById(activeProject.value.tree, currentReq.id)) {
    syncCurrentReqToNode()
    triggerTip('已保存修改')
  } else {
    openSaveAsModal()
  }
}

function openSaveAsModal() {
  saveAsName.value = currentReq.name || '新接口'
  saveAsFolderId.value = ''
  showSaveAsModal.value = true
}

function confirmSaveAs() {
  if (!activeProject.value) return
  const newApi = {
    id: 'api_' + Date.now(),
    type: 'api',
    name: saveAsName.value.trim() || '新接口',
    method: currentReq.method,
    url: currentReq.url,
    queryParams: cleanTrailingRows(currentReq.queryParams),
    headers: cleanTrailingRows(currentReq.headers),
    bodyType: currentReq.bodyType,
    rawBody: currentReq.rawBody,
    formData: cleanTrailingRows(currentReq.formData),
    urlEncodedData: cleanTrailingRows(currentReq.urlEncodedData),
    authType: currentReq.authType,
    bearerToken: currentReq.bearerToken,
    basicUsername: currentReq.basicUsername,
    basicPassword: currentReq.basicPassword,
    apiKeyName: currentReq.apiKeyName,
    apiKeyValue: currentReq.apiKeyValue,
    apiKeyLocation: currentReq.apiKeyLocation,
    timeoutMs: currentReq.timeoutMs,
    followRedirects: currentReq.followRedirects,
    insecureSkipVerify: currentReq.insecureSkipVerify,
  }

  if (saveAsFolderId.value) {
    const f = findNodeById(activeProject.value.tree, saveAsFolderId.value)
    if (f) {
      if (!f.children) f.children = []
      f.children.push(newApi)
      f.expanded = true
    }
  } else {
    activeProject.value.tree.push(newApi)
  }

  showSaveAsModal.value = false
  saveToStorage()
  selectApiNode(newApi)
  triggerTip('已另存为新接口')
}

// ==================== 表格动态加行与空行处理 ====================

function onParamInput(list, index) {
  if (index === list.length - 1 && (list[index].key || list[index].value)) {
    list.push({ key: '', value: '', enabled: true, desc: '' })
  }
}

function removeTableRow(list, index) {
  list.splice(index, 1)
  if (list.length === 0) {
    list.push({ key: '', value: '', enabled: true, desc: '' })
  }
}

function ensureTrailingEmptyRows() {
  if (currentReq.queryParams.length === 0 || currentReq.queryParams[currentReq.queryParams.length - 1].key) {
    currentReq.queryParams.push({ key: '', value: '', enabled: true, desc: '' })
  }
  if (currentReq.headers.length === 0 || currentReq.headers[currentReq.headers.length - 1].key) {
    currentReq.headers.push({ key: '', value: '', enabled: true, desc: '' })
  }
  if (currentReq.formData.length === 0 || currentReq.formData[currentReq.formData.length - 1].key) {
    currentReq.formData.push({ key: '', value: '', enabled: true, desc: '' })
  }
  if (currentReq.urlEncodedData.length === 0 || currentReq.urlEncodedData[currentReq.urlEncodedData.length - 1].key) {
    currentReq.urlEncodedData.push({ key: '', value: '', enabled: true, desc: '' })
  }
}

function cleanTrailingRows(list) {
  return list.filter(item => item.key.trim() !== '' || item.value.trim() !== '')
}

function prettifyJsonBody() {
  formatErrorMsg.value = ''
  if (!currentReq.rawBody.trim()) return
  try {
    const parsed = JSON.parse(currentReq.rawBody)
    currentReq.rawBody = JSON.stringify(parsed, null, 2)
  } catch (err) {
    formatErrorMsg.value = 'JSON 格式不合法: ' + err.message
    setTimeout(() => { formatErrorMsg.value = '' }, 3000)
  }
}

// ==================== cURL 导入与导出 ====================

function openCurlModal(tab = 'import') {
  curlTab.value = tab
  if (tab === 'export') {
    curlExportText.value = generateCurlCommand()
  } else {
    curlInputText.value = ''
  }
  showCurlModal.value = true
}

// 构建当前生效的完整请求数据（合并环境全局参数、全局Header与环境变量替换）
function buildEffectiveRequestData() {
  const env = activeEnv.value
  const envVars = env?.variables ? cleanTrailingRows(env.variables).filter(v => v.enabled) : []

  // 1. 目标 URL
  let targetUrl = resolvedFullURL.value || currentReq.url || ''
  targetUrl = applyVariables(targetUrl, envVars)

  // 2. Query 参数合并 (接口参数优先于全局参数)
  const globalParams = env?.params ? cleanTrailingRows(env.params).filter(p => p.enabled) : []
  const reqQueryParams = cleanTrailingRows(currentReq.queryParams).filter(q => q.enabled)

  const mergedQueryParams = []
  const seenParamKeys = new Set()

  for (const q of reqQueryParams) {
    mergedQueryParams.push({
      key: applyVariables(q.key, envVars),
      value: applyVariables(q.value, envVars),
      enabled: true,
      desc: q.desc || '',
    })
    seenParamKeys.add(q.key.trim())
  }
  for (const gq of globalParams) {
    if (!seenParamKeys.has(gq.key.trim())) {
      mergedQueryParams.push({
        key: applyVariables(gq.key, envVars),
        value: applyVariables(gq.value, envVars),
        enabled: true,
        desc: gq.desc || '全局参数',
      })
    }
  }

  // 3. Headers 合并 (接口 Header 优先于全局 Header)
  const globalHeaders = env?.headers ? cleanTrailingRows(env.headers).filter(h => h.enabled) : []
  const reqHeaders = cleanTrailingRows(currentReq.headers).filter(h => h.enabled)

  const mergedHeaders = []
  const seenHeaderKeys = new Set()

  for (const h of reqHeaders) {
    mergedHeaders.push({
      key: applyVariables(h.key, envVars),
      value: applyVariables(h.value, envVars),
      enabled: true,
      desc: h.desc || '',
    })
    seenHeaderKeys.add(h.key.trim().toLowerCase())
  }
  for (const gh of globalHeaders) {
    if (!seenHeaderKeys.has(gh.key.trim().toLowerCase())) {
      mergedHeaders.push({
        key: applyVariables(gh.key, envVars),
        value: applyVariables(gh.value, envVars),
        enabled: true,
        desc: gh.desc || '全局Header',
      })
    }
  }

  // 4. Body 变量解析
  let finalRawBody = currentReq.rawBody
  if (finalRawBody && typeof finalRawBody === 'string') {
    finalRawBody = applyVariables(finalRawBody, envVars)
  }

  const finalFormData = cleanTrailingRows(currentReq.formData).map(item => ({
    ...item,
    key: applyVariables(item.key, envVars),
    value: applyVariables(item.value, envVars),
  }))

  const finalUrlEncoded = cleanTrailingRows(currentReq.urlEncodedData).map(item => ({
    ...item,
    key: applyVariables(item.key, envVars),
    value: applyVariables(item.value, envVars),
  }))

  // 5. Auth 变量解析
  const finalBearer = applyVariables(currentReq.bearerToken, envVars)
  const finalBasicUser = applyVariables(currentReq.basicUsername, envVars)
  const finalBasicPass = applyVariables(currentReq.basicPassword, envVars)
  const finalApiKeyName = applyVariables(currentReq.apiKeyName, envVars)
  const finalApiKeyValue = applyVariables(currentReq.apiKeyValue, envVars)

  return {
    targetUrl,
    queryParams: mergedQueryParams,
    headers: mergedHeaders,
    rawBody: finalRawBody,
    formData: finalFormData,
    urlEncodedData: finalUrlEncoded,
    bearerToken: finalBearer,
    basicUsername: finalBasicUser,
    basicPassword: finalBasicPass,
    apiKeyName: finalApiKeyName,
    apiKeyValue: finalApiKeyValue,
  }
}

function generateCurlCommand() {
  const eff = buildEffectiveRequestData()
  const method = currentReq.method.toUpperCase()
  let url = eff.targetUrl

  if (eff.queryParams.length > 0 && !url.includes('?')) {
    const qStr = eff.queryParams.map(q => `${encodeURIComponent(q.key)}=${encodeURIComponent(q.value)}`).join('&')
    url += (url.includes('?') ? '&' : '?') + qStr
  }

  const parts = ['curl', '-X', method, `"${url}"`]

  for (const h of eff.headers) {
    parts.push('-H', `"${h.key}: ${h.value}"`)
  }

  if (currentReq.authType === 'bearer' && eff.bearerToken) {
    parts.push('-H', `"Authorization: Bearer ${eff.bearerToken}"`)
  } else if (currentReq.authType === 'basic') {
    parts.push('-u', `"${eff.basicUsername}:${eff.basicPassword}"`)
  }

  if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
    if (currentReq.bodyType === 'json' && eff.rawBody) {
      parts.push('-H', '"Content-Type: application/json"')
      parts.push('-d', `'${eff.rawBody.replace(/'/g, "'\\''")}'`)
    } else if (currentReq.bodyType === 'x-www-form-urlencoded') {
      for (const item of eff.urlEncodedData) {
        parts.push('--data-urlencode', `"${item.key}=${item.value}"`)
      }
    }
  }

  return parts.join(' ')
}

function parseAndImportCurl() {
  const text = curlInputText.value.trim()
  if (!text) return

  try {
    let method = 'GET'
    let url = ''
    const headers = []
    let body = ''
    let bType = 'none'

    const urlMatch = text.match(/(?:curl|\s)\s+['"]?(https?:\/\/[^\s'"]+)['"]?/i)
    if (urlMatch) {
      url = urlMatch[1]
    }

    const methodMatch = text.match(/-X\s+([A-Za-z]+)/i)
    if (methodMatch) {
      method = methodMatch[1].toUpperCase()
    }

    const headerRegex = /-H\s+['"]([^'"]+)['"]/gi
    let hMatch
    while ((hMatch = headerRegex.exec(text)) !== null) {
      const colonIdx = hMatch[1].indexOf(':')
      if (colonIdx > 0) {
        const k = hMatch[1].substring(0, colonIdx).trim()
        const v = hMatch[1].substring(colonIdx + 1).trim()
        headers.push({ key: k, value: v, enabled: true })
        if (k.toLowerCase() === 'content-type' && v.includes('json')) {
          bType = 'json'
        }
      }
    }

    const dataMatch = text.match(/(?:-d|--data|--data-raw)\s+['"]([\s\S]*?)['"](?:\s|$)/)
    if (dataMatch) {
      body = dataMatch[1]
      if (bType === 'none') bType = 'raw'
    }

    if (url) currentReq.url = url
    currentReq.method = method
    if (headers.length > 0) currentReq.headers = headers
    if (body) {
      currentReq.rawBody = body
      currentReq.bodyType = bType
    }

    ensureTrailingEmptyRows()
    showCurlModal.value = false
    triggerTip('cURL 已导入')
  } catch (err) {
    showToast('解析 cURL 失败: ' + String(err), 'error')
  }
}

// ==================== 发起请求与执行 ====================

async function sendRequest() {
  if (runner.running) return
  responseResult.value = null

  const eff = buildEffectiveRequestData()
  const targetUrl = eff.targetUrl
  if (!targetUrl) {
    showToast('请输入请求地址 (URL)', 'warning')
    return
  }

  const payload = {
    method: currentReq.method,
    url: targetUrl,
    queryParams: eff.queryParams,
    headers: eff.headers,
    bodyType: currentReq.bodyType,
    rawBody: eff.rawBody,
    formData: eff.formData,
    urlEncodedData: eff.urlEncodedData,
    authType: currentReq.authType,
    bearerToken: eff.bearerToken,
    basicUsername: eff.basicUsername,
    basicPassword: eff.basicPassword,
    apiKeyName: eff.apiKeyName,
    apiKeyValue: eff.apiKeyValue,
    apiKeyLocation: currentReq.apiKeyLocation,
    timeoutMs: Number(currentReq.timeoutMs) || 30000,
    followRedirects: currentReq.followRedirects,
    insecureSkipVerify: currentReq.insecureSkipVerify,
  }

  const res = await run(payload)
  if (res) {
    responseResult.value = res

    const snap = JSON.parse(JSON.stringify(currentReq))
    if (snap.rawBody && snap.rawBody.length > 32768) {
      snap.rawBody = snap.rawBody.slice(0, 32768) + '\n...[超过32KB历史快照自动截断]'
    }

    if (activeProject.value) {
      if (!Array.isArray(activeProject.value.history)) {
        activeProject.value.history = []
      }
      activeProject.value.history.unshift({
        id: 'hist_' + Date.now(),
        projectId: activeProject.value.id,
        method: currentReq.method,
        url: targetUrl,
        name: currentReq.name,
        statusCode: res.statusCode,
        success: res.success,
        durationMs: res.timing?.totalDurationMs || 0,
        timestamp: new Date().toLocaleTimeString(),
        snapshot: snap,
      })
      if (activeProject.value.history.length > 50) {
        activeProject.value.history = activeProject.value.history.slice(0, 50)
      }
      saveToStorage()
    }
  }
}

function loadHistoryItem(item) {
  if (!item.snapshot) return
  Object.assign(currentReq, JSON.parse(JSON.stringify(item.snapshot)))
  ensureTrailingEmptyRows()
  triggerTip('已恢复历史请求')
}

function clearHistory() {
  if (activeProject.value) {
    activeProject.value.history = []
    saveToStorage()
    triggerTip('已清空当前项目的历史记录')
  }
}

// ==================== 实用辅助 ====================

function copyText(txt) {
  if (!txt) return
  copy(txt)
  triggerTip('已复制到剪贴板')
}

function downloadResponseBody() {
  if (!responseResult.value?.bodyText) return
  const blob = new Blob([responseResult.value.bodyText], { type: responseResult.value.contentType || 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `response_${Date.now()}.txt`
  a.click()
  URL.revokeObjectURL(url)
}

function triggerTip(msg, type = 'success') {
  copySuccessMsg.value = msg
  showToast(msg, type)
  setTimeout(() => { copySuccessMsg.value = '' }, 2000)
}

function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
}

function getStatusBadgeClass(code) {
  if (!code) return 'code-error'
  if (code >= 200 && code < 300) return 'code-2xx'
  if (code >= 300 && code < 400) return 'code-3xx'
  if (code >= 400 && code < 500) return 'code-4xx'
  return 'code-5xx'
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.running ? '请求发送中...' : '就绪'"
    :status-level="runner.running ? 'running' : 'idle'"
  >
    <div :class="['apifox-container', `theme-${theme}`]">
      <!-- ==================== 视图 1：项目图签工作台 (Project Hub) ==================== -->
      <section v-if="currentView === 'hub'" class="project-hub-view">
        <header class="hub-header">
          <div class="hub-title-box">
            <h2 class="hub-main-title">项目中心</h2>
            <p class="hub-sub-title">以图签形式管理不同模块与系统接口，点击进入当前项目调试</p>
          </div>
          <div class="hub-tools-box">
            <div class="hub-search-wrapper">
              <span class="search-ico">🔍</span>
              <input
                v-model="projectSearchKey"
                type="text"
                placeholder="搜索项目名称或说明..."
                class="hub-search-input"
              />
            </div>
            <button class="hub-primary-btn" @click="openNewProjectModal">
              + 新建项目
            </button>
            <label class="hub-ghost-btn file-label" title="导入项目 JSON 文件">
              ⬆ 导入项目
              <input type="file" accept=".json" style="display: none" @change="importProjectJson" />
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
              @click="enterProject(p)"
            >
              <div class="card-top-header">
                <div
                  class="card-avatar"
                  :style="{ background: PROJECT_GRADIENTS[p.colorIdx || 0] }"
                >
                  📁
                </div>
                <div class="card-header-titles">
                  <h3 class="card-title">{{ p.name }}</h3>
                  <span class="card-desc">{{ p.desc || 'HTTP 接口集合' }}</span>
                </div>
                <div class="card-more-actions" @click.stop>
                  <button class="card-action-btn" title="导出项目 (JSON)" @click="exportProjectJson(p, $event)">⬇</button>
                  <button class="card-action-btn danger" title="删除项目" @click="deleteProject(p.id, $event)">🗑</button>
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
                <span class="card-enter-link">进入项目 →</span>
              </div>
            </div>

            <!-- "+ 新建项目" 虚线图签 -->
            <div class="project-card new-card" @click="openNewProjectModal">
              <span class="new-card-icon">+</span>
              <span class="new-card-text">创建新项目</span>
            </div>
          </div>
        </div>
      </section>

      <!-- ==================== 视图 2：项目内接口调试界面 (Workspace) ==================== -->
      <section v-else class="project-workspace-view">
        <!-- 项目顶栏：左侧返回项目中心，右侧全局 Base URL 设置 -->
        <header class="workspace-header">
          <div class="ws-header-left">
            <button class="back-hub-btn" title="返回项目图签中心" @click="returnToHub">
              ← 项目列表
            </button>
            <span class="ws-divider">/</span>
            <div class="ws-project-title">
              <span class="ws-icon">📁</span>
              <span class="ws-name">{{ activeProject ? activeProject.name : '项目' }}</span>
            </div>
          </div>

          <!-- 右上角：全局 Base URL 设置与多环境切换 -->
          <div class="ws-header-right">
            <div class="top-env-widget">
              <!-- 环境状态徽标 -->
              <div
                class="env-status-badge"
                title="点击配置项目环境与全局参数 (Base URL / Headers / Params / 变量)"
                @click="openEnvModal(activeProject?.activeEnvId)"
              >
                <span class="env-bulb">●</span>
                <span class="env-title">{{ activeEnv ? activeEnv.name : '无环境' }}</span>
                <span class="env-url-tag font-mono" :title="activeEnv?.baseUrl">
                  {{ activeEnv?.baseUrl || '未设置 Base URL' }}
                </span>
                <span
                  v-if="activeEnv && (cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length || cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length)"
                  class="env-params-count-pill"
                  title="当前环境已配置生效的全局 Header 与 Params"
                >
                  {{ cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length + cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length }} 个全局参数
                </span>
              </div>

              <!-- 环境快速切换下拉 -->
              <select
                :value="activeProject?.activeEnvId"
                class="env-quick-dropdown"
                title="快速切换前置环境"
                @change="activeProject.activeEnvId = $event.target.value; saveToStorage()"
              >
                <option v-for="env in activeProject?.environments" :key="env.id" :value="env.id">
                  {{ env.name }} ({{ env.baseUrl }})
                </option>
              </select>

              <!-- 齿轮设置按钮 -->
              <button class="env-settings-btn" title="全局 Base URL 与环境全局参数设置" @click="openEnvModal(activeProject?.activeEnvId)">
                ⚙ 全局参数 / Base URL
              </button>
            </div>
          </div>
        </header>

        <!-- 下方双栏：左侧目录树，右侧请求与响应面板 -->
        <div class="workspace-body-flex">
          <!-- 1. 左侧树状目录与历史边栏 (Sidebar) -->
          <aside class="apifox-sidebar">
            <!-- 选项卡切换 (目录 vs 历史) -->
            <div class="sidebar-nav-tabs">
              <button
                :class="['s-nav-btn', { active: sidebarTab === 'tree' }]"
                @click="sidebarTab = 'tree'"
              >
                接口目录
              </button>
              <button
                :class="['s-nav-btn', { active: sidebarTab === 'history' }]"
                @click="sidebarTab = 'history'"
              >
                历史 ({{ currentProjectHistory.length }})
              </button>
            </div>

            <!-- Tab 1: 树状目录结构 (Tree) -->
            <div v-if="sidebarTab === 'tree'" class="sidebar-tree-view">
              <!-- 搜索与快捷新建栏 -->
              <div class="tree-search-bar">
                <input
                  v-model="treeSearchKey"
                  type="text"
                  placeholder="搜索接口或 URL..."
                  class="tree-search-input"
                />
                <div class="tree-add-btns">
                  <button class="add-mini-btn" title="在当前项目新建接口" @click="addNewApi()">+ 接口</button>
                  <button class="add-mini-btn" title="新建分组目录" @click="addNewFolder()">+ 目录</button>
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
                    <div class="tree-folder-row" @click="toggleFolder(node)">
                      <span :class="['folder-arrow', { open: node.expanded }]">▶</span>
                      <span class="folder-icon">📁</span>
                      <span class="folder-name">{{ node.name }}</span>
                      <span class="folder-count">({{ node.children ? node.children.length : 0 }})</span>
                      <div class="node-hover-actions" @click.stop>
                        <button class="tree-act-btn" title="在目录下新建接口" @click="addNewApi(node.id)">+</button>
                        <button class="tree-act-btn" title="重命名" @click="openRenameModal(node)">✏</button>
                        <button class="tree-act-btn del" title="删除目录" @click="deleteNode(node)">✕</button>
                      </div>
                    </div>

                    <!-- 文件夹子节点 -->
                    <div v-show="node.expanded" class="tree-children-box">
                      <div
                        v-for="child in node.children"
                        :key="child.id"
                        :class="['tree-api-row', { active: child.id === activeApiId }]"
                        @click="selectApiNode(child)"
                      >
                        <span
                          class="method-badge small"
                          :style="{ color: METHOD_COLORS[child.method] || '#64748b' }"
                        >
                          {{ child.method }}
                        </span>
                        <span class="api-name-text" :title="child.name">{{ child.name }}</span>
                        <div class="node-hover-actions" @click.stop>
                          <button class="tree-act-btn" title="克隆副本" @click="duplicateApi(child)">📄</button>
                          <button class="tree-act-btn" title="重命名" @click="openRenameModal(child)">✏</button>
                          <button class="tree-act-btn del" title="删除接口" @click="deleteNode(child)">✕</button>
                        </div>
                      </div>
                    </div>
                  </template>

                  <!-- 根级别接口节点 -->
                  <template v-else>
                    <div
                      :class="['tree-api-row', { active: node.id === activeApiId }]"
                      @click="selectApiNode(node)"
                    >
                      <span
                        class="method-badge small"
                        :style="{ color: METHOD_COLORS[node.method] || '#64748b' }"
                      >
                        {{ node.method }}
                      </span>
                      <span class="api-name-text" :title="node.name">{{ node.name }}</span>
                      <div class="node-hover-actions" @click.stop>
                        <button class="tree-act-btn" title="克隆副本" @click="duplicateApi(node)">📄</button>
                        <button class="tree-act-btn" title="重命名" @click="openRenameModal(node)">✏</button>
                        <button class="tree-act-btn del" title="删除接口" @click="deleteNode(node)">✕</button>
                      </div>
                    </div>
                  </template>
                </div>
              </div>
            </div>

            <!-- Tab 2: 历史记录 (History) -->
            <div v-else class="sidebar-history-view">
              <div class="history-top-bar">
                <span>最近请求</span>
                <button v-if="currentProjectHistory.length > 0" class="ghost-link danger" @click="clearHistory">清空历史</button>
              </div>
              <div class="history-scroll-wrapper">
                <div v-if="currentProjectHistory.length === 0" class="tree-empty-tip">
                  暂无历史记录。发送请求后将自动记录
                </div>
                <div
                  v-for="item in currentProjectHistory"
                  :key="item.id"
                  class="history-item-row"
                  @click="loadHistoryItem(item)"
                >
                  <div class="history-left">
                    <span
                      class="method-badge small"
                      :style="{ color: METHOD_COLORS[item.method] || '#64748b' }"
                    >
                      {{ item.method }}
                    </span>
                    <span class="hist-url" :title="item.url">{{ item.url }}</span>
                  </div>
                  <div class="history-right">
                    <span :class="['hist-code', getStatusBadgeClass(item.statusCode)]">
                      {{ item.statusCode || 'ERR' }}
                    </span>
                    <span class="hist-time">{{ item.durationMs }}ms</span>
                  </div>
                </div>
              </div>
            </div>
          </aside>

          <!-- 2. 右侧主工作区 (Main Work Area) -->
          <main class="apifox-main">
            <!-- 顶栏：接口标题与保存操作 -->
            <div class="main-top-toolbar">
              <div class="api-title-input-wrapper">
                <input
                  v-model="currentReq.name"
                  type="text"
                  class="api-title-input"
                  placeholder="接口名称 (如: 获取用户详情)"
                />
              </div>
              <div class="top-action-buttons">
                <button class="primary-act-btn save-btn" title="保存当前修改 (Ctrl+S)" @click="handleSave">
                  <span>💾 保存</span>
                </button>
                <button class="normal-act-btn" title="另存为新接口" @click="openSaveAsModal">
                  另存为...
                </button>
                <button class="normal-act-btn" title="导入或导出 cURL 命令行" @click="openCurlModal('import')">
                  cURL 导入/导出
                </button>
              </div>
            </div>

            <!-- 请求栏 (Request Bar: Method + Base URL Badge + URL + Send) -->
            <div class="request-bar-container">
              <!-- Method 下拉选择 -->
              <div class="method-select-box">
                <select
                  v-model="currentReq.method"
                  class="method-select"
                  :style="{ color: METHOD_COLORS[currentReq.method] || '#64748b' }"
                >
                  <option v-for="m in HTTP_METHODS" :key="m" :value="m">
                    {{ m }}
                  </option>
                </select>
              </div>

              <!-- URL 输入组合框 -->
              <div class="url-input-group">
                <span
                  v-if="isRelativeUrl && activeEnv?.baseUrl"
                  class="base-url-pill"
                  :title="`当前项目 Base URL: ${activeEnv.baseUrl} (右上角可随时切换配置)`"
                  @click="showEnvModal = true"
                >
                  {{ activeEnv.baseUrl }}
                </span>
                <input
                  v-model="currentReq.url"
                  type="text"
                  class="url-input font-mono"
                  placeholder="输入完整 URL (如 https://...) 或相对路径 (如 /users)"
                  @keydown.enter="sendRequest"
                />
              </div>

              <!-- 发送按钮 (Send Button) -->
              <button
                class="send-btn"
                :disabled="runner.running"
                title="发送请求 (Enter / Ctrl+Enter)"
                @click="sendRequest"
              >
                <span v-if="runner.running" class="send-spinner">⌛</span>
                <span v-else>▶ 发送</span>
              </button>
            </div>

            <!-- 提示栏 (提示拼接后的完整 URL) -->
            <div v-if="isRelativeUrl && activeEnv?.baseUrl" class="resolved-url-hint">
              <span>实际目标地址：</span>
              <span class="resolved-text font-mono">{{ resolvedFullURL }}</span>
            </div>

            <!-- 请求参数配置 Tabs (Params / Body / Headers / Auth / Settings) -->
            <div class="request-tabs-box">
              <div class="req-tabs-header">
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'params' }]"
                  @click="activeReqTab = 'params'"
                >
                  Params (Query)
                  <span v-if="cleanTrailingRows(currentReq.queryParams).length > 0" class="tab-count-badge">
                    {{ cleanTrailingRows(currentReq.queryParams).length }}
                  </span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'body' }]"
                  @click="activeReqTab = 'body'"
                >
                  Body
                  <span v-if="currentReq.bodyType !== 'none'" class="tab-dot-badge">●</span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'headers' }]"
                  @click="activeReqTab = 'headers'"
                >
                  Headers
                  <span v-if="cleanTrailingRows(currentReq.headers).length > 0" class="tab-count-badge">
                    {{ cleanTrailingRows(currentReq.headers).length }}
                  </span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'auth' }]"
                  @click="activeReqTab = 'auth'"
                >
                  Auth
                  <span v-if="currentReq.authType !== 'none'" class="tab-dot-badge">●</span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'settings' }]"
                  @click="activeReqTab = 'settings'"
                >
                  Settings
                </button>
              </div>

              <!-- 请求选项卡内容区 -->
              <div class="req-tab-body">
                <!-- 1. Params 表格 -->
                <div v-if="activeReqTab === 'params'" class="tab-content-panel">
                  <!-- 继承环境全局参数横幅 -->
                  <div
                    v-if="activeEnv && cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length > 0"
                    class="inherited-global-banner"
                    title="点击打开全局参数配置窗口"
                    @click="openEnvModal(activeProject?.activeEnvId); envModalTab = 'params'"
                  >
                    <span class="banner-icon">🌐</span>
                    <span class="banner-text">
                      已继承当前环境「<b>{{ activeEnv.name }}</b>」的 <b>{{ cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length }}</b> 个全局 Query 参数
                    </span>
                    <span class="banner-action-link">查看与配置 →</span>
                  </div>

                  <table class="kv-table font-mono">
                    <thead>
                      <tr>
                        <th class="col-enable"></th>
                        <th class="col-key">参数名 (Key)</th>
                        <th class="col-val">参数值 (Value)</th>
                        <th class="col-desc">说明 (Description)</th>
                        <th class="col-act"></th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(item, idx) in currentReq.queryParams" :key="idx">
                        <td class="col-enable">
                          <input v-model="item.enabled" type="checkbox" />
                        </td>
                        <td>
                          <input
                            v-model="item.key"
                            type="text"
                            placeholder="Key"
                            @input="onParamInput(currentReq.queryParams, idx)"
                          />
                        </td>
                        <td>
                          <input
                            v-model="item.value"
                            type="text"
                            placeholder="Value"
                            @input="onParamInput(currentReq.queryParams, idx)"
                          />
                        </td>
                        <td>
                          <input v-model="item.desc" type="text" placeholder="说明" />
                        </td>
                        <td class="col-act">
                          <button class="row-del-btn" @click="removeTableRow(currentReq.queryParams, idx)">✕</button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 2. Body 配置 -->
                <div v-else-if="activeReqTab === 'body'" class="tab-content-panel">
                  <div class="body-type-selector">
                    <label class="radio-label">
                      <input v-model="currentReq.bodyType" type="radio" value="none" /> none
                    </label>
                    <label class="radio-label">
                      <input v-model="currentReq.bodyType" type="radio" value="json" /> json (raw)
                    </label>
                    <label class="radio-label">
                      <input v-model="currentReq.bodyType" type="radio" value="x-www-form-urlencoded" /> x-www-form-urlencoded
                    </label>
                    <label class="radio-label">
                      <input v-model="currentReq.bodyType" type="radio" value="form-data" /> form-data
                    </label>
                    <label class="radio-label">
                      <input v-model="currentReq.bodyType" type="radio" value="raw" /> raw (Text)
                    </label>
                  </div>

                  <!-- JSON 编辑器 -->
                  <div v-if="currentReq.bodyType === 'json' || currentReq.bodyType === 'raw'" class="json-editor-wrapper">
                    <div class="editor-sub-bar">
                      <span>{{ currentReq.bodyType === 'json' ? 'JSON 文本内容' : 'Raw 纯文本' }}</span>
                      <div class="editor-sub-actions">
                        <button v-if="currentReq.bodyType === 'json'" class="mini-btn" @click="prettifyJsonBody">
                          美化 JSON (Prettify)
                        </button>
                        <span v-if="formatErrorMsg" class="format-err">{{ formatErrorMsg }}</span>
                      </div>
                    </div>
                    <textarea
                      v-model="currentReq.rawBody"
                      class="body-textarea font-mono"
                      placeholder="在此输入请求体内容..."
                      spellcheck="false"
                    />
                  </div>

                  <!-- urlencoded 表格 -->
                  <div v-else-if="currentReq.bodyType === 'x-www-form-urlencoded'" class="kv-editor-wrapper">
                    <table class="kv-table font-mono">
                      <thead>
                        <tr>
                          <th class="col-enable"></th>
                          <th class="col-key">键名 (Key)</th>
                          <th class="col-val">键值 (Value)</th>
                          <th class="col-desc">说明</th>
                          <th class="col-act"></th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(item, idx) in currentReq.urlEncodedData" :key="idx">
                          <td class="col-enable"><input v-model="item.enabled" type="checkbox" /></td>
                          <td><input v-model="item.key" type="text" placeholder="Key" @input="onParamInput(currentReq.urlEncodedData, idx)" /></td>
                          <td><input v-model="item.value" type="text" placeholder="Value" @input="onParamInput(currentReq.urlEncodedData, idx)" /></td>
                          <td><input v-model="item.desc" type="text" placeholder="说明" /></td>
                          <td class="col-act"><button class="row-del-btn" @click="removeTableRow(currentReq.urlEncodedData, idx)">✕</button></td>
                        </tr>
                      </tbody>
                    </table>
                  </div>

                  <!-- form-data 表格 -->
                  <div v-else-if="currentReq.bodyType === 'form-data'" class="kv-editor-wrapper">
                    <table class="kv-table font-mono">
                      <thead>
                        <tr>
                          <th class="col-enable"></th>
                          <th class="col-key">参数名 (Key)</th>
                          <th class="col-val">文本值 (Value)</th>
                          <th class="col-desc">说明</th>
                          <th class="col-act"></th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(item, idx) in currentReq.formData" :key="idx">
                          <td class="col-enable"><input v-model="item.enabled" type="checkbox" /></td>
                          <td><input v-model="item.key" type="text" placeholder="Key" @input="onParamInput(currentReq.formData, idx)" /></td>
                          <td><input v-model="item.value" type="text" placeholder="Value" @input="onParamInput(currentReq.formData, idx)" /></td>
                          <td><input v-model="item.desc" type="text" placeholder="说明" /></td>
                          <td class="col-act"><button class="row-del-btn" @click="removeTableRow(currentReq.formData, idx)">✕</button></td>
                        </tr>
                      </tbody>
                    </table>
                  </div>

                  <!-- none -->
                  <div v-else class="empty-body-tip">
                    当前请求未设置 Body 负载
                  </div>
                </div>

                <!-- 3. Headers 表格 -->
                <div v-else-if="activeReqTab === 'headers'" class="tab-content-panel">
                  <!-- 继承环境全局 Header 横幅 -->
                  <div
                    v-if="activeEnv && cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length > 0"
                    class="inherited-global-banner"
                    title="点击打开全局参数配置窗口"
                    @click="openEnvModal(activeProject?.activeEnvId); envModalTab = 'headers'"
                  >
                    <span class="banner-icon">🌐</span>
                    <span class="banner-text">
                      已继承当前环境「<b>{{ activeEnv.name }}</b>」的 <b>{{ cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length }}</b> 个全局 Header
                    </span>
                    <span class="banner-action-link">查看与配置 →</span>
                  </div>

                  <table class="kv-table font-mono">
                    <thead>
                      <tr>
                        <th class="col-enable"></th>
                        <th class="col-key">请求头 (Header)</th>
                        <th class="col-val">Header 值 (Value)</th>
                        <th class="col-desc">说明</th>
                        <th class="col-act"></th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(item, idx) in currentReq.headers" :key="idx">
                        <td class="col-enable"><input v-model="item.enabled" type="checkbox" /></td>
                        <td><input v-model="item.key" type="text" placeholder="如 Content-Type, User-Agent" @input="onParamInput(currentReq.headers, idx)" /></td>
                        <td><input v-model="item.value" type="text" placeholder="Value" @input="onParamInput(currentReq.headers, idx)" /></td>
                        <td><input v-model="item.desc" type="text" placeholder="说明" /></td>
                        <td class="col-act"><button class="row-del-btn" @click="removeTableRow(currentReq.headers, idx)">✕</button></td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 4. Auth 鉴权 -->
                <div v-else-if="activeReqTab === 'auth'" class="tab-content-panel auth-panel">
                  <div class="auth-type-row">
                    <label class="radio-label">
                      <input v-model="currentReq.authType" type="radio" value="none" /> No Auth
                    </label>
                    <label class="radio-label">
                      <input v-model="currentReq.authType" type="radio" value="bearer" /> Bearer Token
                    </label>
                    <label class="radio-label">
                      <input v-model="currentReq.authType" type="radio" value="basic" /> Basic Auth
                    </label>
                    <label class="radio-label">
                      <input v-model="currentReq.authType" type="radio" value="apikey" /> API Key
                    </label>
                  </div>

                  <div v-if="currentReq.authType === 'bearer'" class="auth-form-box">
                    <div class="form-field">
                      <span class="field-label">Token:</span>
                      <input v-model="currentReq.bearerToken" type="text" class="auth-input font-mono" placeholder="输入 Bearer Token" />
                    </div>
                  </div>

                  <div v-else-if="currentReq.authType === 'basic'" class="auth-form-box">
                    <div class="form-field">
                      <span class="field-label">Username:</span>
                      <input v-model="currentReq.basicUsername" type="text" class="auth-input" placeholder="用户名" />
                    </div>
                    <div class="form-field">
                      <span class="field-label">Password:</span>
                      <input v-model="currentReq.basicPassword" type="password" class="auth-input" placeholder="密码" />
                    </div>
                  </div>

                  <div v-else-if="currentReq.authType === 'apikey'" class="auth-form-box">
                    <div class="form-field">
                      <span class="field-label">Key:</span>
                      <input v-model="currentReq.apiKeyName" type="text" class="auth-input font-mono" placeholder="参数名 (如 X-API-KEY)" />
                    </div>
                    <div class="form-field">
                      <span class="field-label">Value:</span>
                      <input v-model="currentReq.apiKeyValue" type="text" class="auth-input font-mono" placeholder="Key 值" />
                    </div>
                    <div class="form-field">
                      <span class="field-label">添加到:</span>
                      <select v-model="currentReq.apiKeyLocation" class="auth-select">
                        <option value="header">Header (请求头)</option>
                        <option value="query">Query (查询参数)</option>
                      </select>
                    </div>
                  </div>
                </div>

                <!-- 5. Settings 高级设置 -->
                <div v-else-if="activeReqTab === 'settings'" class="tab-content-panel settings-panel">
                  <div class="setting-item-row">
                    <span class="setting-title">请求超时时间 (Timeout ms):</span>
                    <input v-model.number="currentReq.timeoutMs" type="number" class="setting-num-input font-mono" />
                    <span class="setting-desc">默认 30000 毫秒</span>
                  </div>
                  <div class="setting-item-row">
                    <span class="setting-title">跟随重定向 (Follow Redirects):</span>
                    <input v-model="currentReq.followRedirects" type="checkbox" />
                    <span class="setting-desc">自动处理 301 / 302 重定向</span>
                  </div>
                  <div class="setting-item-row">
                    <span class="setting-title">跳过 SSL 证书校验 (InsecureSkipVerify):</span>
                    <input v-model="currentReq.insecureSkipVerify" type="checkbox" />
                    <span class="setting-desc">用于本地测试自签名证书接口</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- 3. 下半部分：响应区域 (Response Panel) -->
            <section class="response-container">
              <div class="response-header-bar">
                <div class="resp-status-group">
                  <span class="resp-label">Response:</span>
                  <template v-if="responseResult">
                    <span :class="['status-code-badge', getStatusBadgeClass(responseResult.statusCode)]">
                      {{ responseResult.statusCode }} {{ responseResult.statusText }}
                    </span>
                    <span class="metric-pill">
                      ⏱ {{ responseResult.timing?.totalDurationMs || 0 }} ms
                    </span>
                    <span class="metric-pill">
                      📦 {{ formatBytes(responseResult.bodyBytes) }}
                    </span>
                  </template>
                  <span v-else class="resp-idle-text">未发送请求</span>
                </div>

                <div v-if="responseResult" class="resp-action-group">
                  <button class="resp-act-btn" @click="copyText(responseResult.bodyText)">
                    复制响应
                  </button>
                  <button class="resp-act-btn" @click="downloadResponseBody">
                    另存文件
                  </button>
                  <span v-if="copySuccessMsg" class="copy-tip-msg">{{ copySuccessMsg }}</span>
                </div>
              </div>

              <!-- 响应选项卡 (Body / Headers / Cookies / Timeline) -->
              <div v-if="responseResult" class="response-tabs-header">
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'body' }]"
                  @click="responseTab = 'body'"
                >
                  Body
                </button>
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'headers' }]"
                  @click="responseTab = 'headers'"
                >
                  Headers ({{ Object.keys(responseResult.headers || {}).length }})
                </button>
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'cookies' }]"
                  @click="responseTab = 'cookies'"
                >
                  Cookies ({{ responseResult.cookies?.length || 0 }})
                </button>
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'timeline' }]"
                  @click="responseTab = 'timeline'"
                >
                  耗时时序 (Timeline)
                </button>
              </div>

              <!-- 响应内容主体 -->
              <div class="response-body-wrapper">
                <div v-if="!responseResult" class="response-empty-placeholder">
                  <span class="empty-icon">🚀</span>
                  <p>在上方输入 URL 并点击「发送」开始调试接口</p>
                  <span class="shortcut-tip">快捷键: 回车 Enter 或 Ctrl + Enter 快速发送</span>
                </div>

                <div v-else-if="!responseResult.success" class="response-error-card">
                  <span class="err-icon">⚠️</span>
                  <div class="err-text">
                    <h4>请求失败</h4>
                    <p>{{ responseResult.errorMessage }}</p>
                  </div>
                </div>

                <!-- 1. Body 视图 -->
                <div v-else-if="responseTab === 'body'" class="resp-tab-content">
                  <div class="resp-sub-tools">
                    <div class="view-mode-tabs">
                      <button
                        :class="['mode-btn', { active: responseBodyView === 'pretty' }]"
                        @click="responseBodyView = 'pretty'"
                      >
                        Pretty
                      </button>
                      <button
                        :class="['mode-btn', { active: responseBodyView === 'raw' }]"
                        @click="responseBodyView = 'raw'"
                      >
                        Raw
                      </button>
                      <button
                        v-if="isImageResponse || responseResult.contentType?.includes('html')"
                        :class="['mode-btn', { active: responseBodyView === 'preview' }]"
                        @click="responseBodyView = 'preview'"
                      >
                        Preview
                      </button>
                    </div>
                    <span class="content-type-badge font-mono">{{ responseResult.contentType || 'text/plain' }}</span>
                  </div>

                  <div v-if="responseBodyView === 'pretty'" class="code-view-box">
                    <pre class="code-pre font-mono"><code>{{ prettyFormattedBody }}</code></pre>
                  </div>

                  <div v-else-if="responseBodyView === 'raw'" class="code-view-box">
                    <pre class="code-pre font-mono"><code>{{ responseResult.bodyText }}</code></pre>
                  </div>

                  <div v-else-if="responseBodyView === 'preview'" class="preview-box">
                    <img
                      v-if="isImageResponse"
                      :src="`data:${responseResult.contentType};base64,${responseResult.bodyBase64}`"
                      class="preview-image"
                      alt="Response Image Preview"
                    />
                    <iframe
                      v-else
                      :srcdoc="responseResult.bodyText"
                      class="preview-iframe"
                      sandbox="allow-same-origin"
                    />
                  </div>
                </div>

                <!-- 2. Headers 视图 -->
                <div v-else-if="responseTab === 'headers'" class="resp-tab-content">
                  <table class="resp-headers-table font-mono">
                    <thead>
                      <tr>
                        <th>响应头 (Header Name)</th>
                        <th>Header Value</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(vals, key) in responseResult.headers" :key="key">
                        <td class="header-name-cell">{{ key }}</td>
                        <td class="header-val-cell">{{ vals.join('; ') }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 3. Cookies 视图 -->
                <div v-else-if="responseTab === 'cookies'" class="resp-tab-content">
                  <div v-if="!responseResult.cookies || responseResult.cookies.length === 0" class="empty-cookies-tip">
                    服务端未返回任何 Set-Cookie
                  </div>
                  <table v-else class="resp-cookies-table font-mono">
                    <thead>
                      <tr>
                        <th>Name</th>
                        <th>Value</th>
                        <th>Domain</th>
                        <th>Path</th>
                        <th>Expires</th>
                        <th>HttpOnly</th>
                        <th>Secure</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(c, idx) in responseResult.cookies" :key="idx">
                        <td class="cookie-name-cell">{{ c.name }}</td>
                        <td class="cookie-val-cell">{{ c.value }}</td>
                        <td>{{ c.domain || '-' }}</td>
                        <td>{{ c.path || '-' }}</td>
                        <td>{{ c.expires || '-' }}</td>
                        <td>{{ c.httpOnly ? '✓' : '-' }}</td>
                        <td>{{ c.secure ? '✓' : '-' }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 4. Timeline 耗时时序图 -->
                <div v-else-if="responseTab === 'timeline'" class="resp-tab-content timeline-panel">
                  <div class="timeline-summary">
                    <span>总耗时: <b>{{ responseResult.timing?.totalDurationMs }} ms</b></span>
                  </div>
                  <div class="timeline-bars">
                    <div class="timeline-row">
                      <span class="phase-name">DNS 查询 (DNS Lookup)</span>
                      <div class="bar-track">
                        <div class="bar-fill dns" :style="{ width: `${Math.min(100, (responseResult.timing?.dnsLookupMs / (responseResult.timing?.totalDurationMs || 1)) * 100)}%` }"></div>
                      </div>
                      <span class="phase-val font-mono">{{ responseResult.timing?.dnsLookupMs }} ms</span>
                    </div>
                    <div class="timeline-row">
                      <span class="phase-name">TCP 连接 (Connect)</span>
                      <div class="bar-track">
                        <div class="bar-fill tcp" :style="{ width: `${Math.min(100, (responseResult.timing?.tcpConnectMs / (responseResult.timing?.totalDurationMs || 1)) * 100)}%` }"></div>
                      </div>
                      <span class="phase-val font-mono">{{ responseResult.timing?.tcpConnectMs }} ms</span>
                    </div>
                    <div class="timeline-row">
                      <span class="phase-name">TLS 握手 (SSL)</span>
                      <div class="bar-track">
                        <div class="bar-fill tls" :style="{ width: `${Math.min(100, (responseResult.timing?.tlsHandshakeMs / (responseResult.timing?.totalDurationMs || 1)) * 100)}%` }"></div>
                      </div>
                      <span class="phase-val font-mono">{{ responseResult.timing?.tlsHandshakeMs }} ms</span>
                    </div>
                    <div class="timeline-row">
                      <span class="phase-name">首字节等待 (TTFB)</span>
                      <div class="bar-track">
                        <div class="bar-fill ttfb" :style="{ width: `${Math.min(100, (responseResult.timing?.ttfbMs / (responseResult.timing?.totalDurationMs || 1)) * 100)}%` }"></div>
                      </div>
                      <span class="phase-val font-mono">{{ responseResult.timing?.ttfbMs }} ms</span>
                    </div>
                    <div class="timeline-row">
                      <span class="phase-name">内容读取传输 (Download)</span>
                      <div class="bar-track">
                        <div class="bar-fill download" :style="{ width: `${Math.min(100, (responseResult.timing?.contentReadMs / (responseResult.timing?.totalDurationMs || 1)) * 100)}%` }"></div>
                      </div>
                      <span class="phase-val font-mono">{{ responseResult.timing?.contentReadMs }} ms</span>
                    </div>
                  </div>
                </div>
              </div>
            </section>
          </main>
        </div>
      </section>

      <!-- ==================== 模态弹窗区 ==================== -->

      <!-- 1. 环境与全局参数设置弹窗 -->
      <div v-if="showEnvModal" class="modal-backdrop" @click="showEnvModal = false">
        <div class="modal-dialog env-dialog-advanced" @click.stop>
          <div class="modal-header">
            <div class="modal-title-box">
              <h3>环境与全局参数设置 (Base URL / Headers / Params / 变量)</h3>
              <span class="modal-desc-sub">统一配置前置服务地址与全局参数，该环境下的所有接口在发送时将自动继承与合并</span>
            </div>
            <button class="modal-close-btn" @click="showEnvModal = false">✕</button>
          </div>
          <div class="modal-body env-advanced-body">
            <!-- 左侧：环境列表 -->
            <aside class="env-modal-sidebar">
              <div class="env-side-header">
                <span>环境列表</span>
                <button class="env-add-mini-btn" title="新增环境" @click="addEnvironment">+ 新增</button>
              </div>
              <div class="env-side-list">
                <div
                  v-for="env in activeProject?.environments"
                  :key="env.id"
                  :class="['env-side-item', { active: selectedModalEnvId === env.id }]"
                  @click="selectedModalEnvId = env.id; ensureEnvTrailingRows(env)"
                >
                  <div class="env-side-item-left">
                    <span :class="['env-dot', { active: activeProject.activeEnvId === env.id }]">●</span>
                    <span class="env-item-name" :title="env.name">{{ env.name }}</span>
                    <span v-if="activeProject.activeEnvId === env.id" class="env-active-tag">生效中</span>
                  </div>
                  <button
                    v-if="activeProject.environments.length > 1"
                    class="env-del-btn"
                    title="删除环境"
                    @click.stop="removeEnvironment(env.id)"
                  >
                    ✕
                  </button>
                </div>
              </div>
            </aside>

            <!-- 右侧：环境详情配置 -->
            <main v-if="selectedModalEnv" class="env-modal-main">
              <!-- 基本设置行：名称、Base URL、设为生效 -->
              <div class="env-base-card">
                <div class="env-field-row">
                  <div class="field-col" style="flex: 1.2">
                    <label class="field-label">环境名称</label>
                    <input
                      v-model="selectedModalEnv.name"
                      type="text"
                      class="env-text-input"
                      placeholder="如: 开发环境 / 测试环境"
                      @change="saveToStorage"
                    />
                  </div>
                  <div class="field-col" style="flex: 2.2">
                    <label class="field-label">
                      前置请求地址 (Base URL)
                    </label>
                    <input
                      v-model="selectedModalEnv.baseUrl"
                      type="text"
                      class="env-text-input font-mono"
                      placeholder="https://api.example.com"
                      @change="saveToStorage"
                    />
                  </div>
                  <div class="field-col-act">
                    <button
                      :class="['env-apply-btn', { active: activeProject.activeEnvId === selectedModalEnv.id }]"
                      @click="activeProject.activeEnvId = selectedModalEnv.id; saveToStorage()"
                    >
                      {{ activeProject.activeEnvId === selectedModalEnv.id ? '✓ 当前生效中' : '设为当前环境' }}
                    </button>
                  </div>
                </div>
              </div>

              <!-- 全局参数 Tab 切换 -->
              <div class="env-tabs-header">
                <button
                  :class="['env-tab-btn', { active: envModalTab === 'headers' }]"
                  @click="envModalTab = 'headers'"
                >
                  全局 Headers
                  <span class="tab-badge">{{ cleanTrailingRows(selectedModalEnv.headers || []).length }}</span>
                </button>
                <button
                  :class="['env-tab-btn', { active: envModalTab === 'params' }]"
                  @click="envModalTab = 'params'"
                >
                  全局 Params (Query)
                  <span class="tab-badge">{{ cleanTrailingRows(selectedModalEnv.params || []).length }}</span>
                </button>
                <button
                  :class="['env-tab-btn', { active: envModalTab === 'variables' }]"
                  @click="envModalTab = 'variables'"
                >
                  环境变量 (Variables)
                  <span class="tab-badge">{{ cleanTrailingRows(selectedModalEnv.variables || []).length }}</span>
                </button>
              </div>

              <!-- Tab 1: 全局 Headers -->
              <div v-if="envModalTab === 'headers'" class="env-tab-content">
                <div class="env-content-tip">
                  💡 此环境下的所有接口发送时，均会自动附带下列全局 Header（接口中定义的同名 Header 将覆盖全局设置）。
                </div>
                <div class="env-table-wrapper">
                  <table class="env-params-table font-mono">
                    <thead>
                      <tr>
                        <th style="width: 44px">启用</th>
                        <th style="width: 32%">参数名 (Header Name)</th>
                        <th style="width: 38%">参数值 (Header Value)</th>
                        <th>说明</th>
                        <th style="width: 44px"></th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(item, idx) in selectedModalEnv.headers" :key="idx">
                        <td style="text-align: center">
                          <input v-model="item.enabled" type="checkbox" @change="saveToStorage" />
                        </td>
                        <td>
                          <input
                            v-model="item.key"
                            type="text"
                            placeholder="如: Authorization / Token"
                            @input="onParamInput(selectedModalEnv.headers, idx)"
                            @change="saveToStorage"
                          />
                        </td>
                        <td>
                          <input
                            v-model="item.value"
                            type="text"
                            placeholder="如: Bearer {{token}}"
                            @input="onParamInput(selectedModalEnv.headers, idx)"
                            @change="saveToStorage"
                          />
                        </td>
                        <td>
                          <input
                            v-model="item.desc"
                            type="text"
                            placeholder="说明"
                            @change="saveToStorage"
                          />
                        </td>
                        <td style="text-align: center">
                          <button class="row-del-btn" title="删除" @click="removeEnvRow(selectedModalEnv.headers, idx)">✕</button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- Tab 2: 全局 Params (Query) -->
              <div v-if="envModalTab === 'params'" class="env-tab-content">
                <div class="env-content-tip">
                  💡 此环境下的所有接口发送时，均会自动将下列 Query 参数拼接到 URL 尾部（接口定义的同名参数优先）。
                </div>
                <div class="env-table-wrapper">
                  <table class="env-params-table font-mono">
                    <thead>
                      <tr>
                        <th style="width: 44px">启用</th>
                        <th style="width: 32%">参数名 (Key)</th>
                        <th style="width: 38%">参数值 (Value)</th>
                        <th>说明</th>
                        <th style="width: 44px"></th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(item, idx) in selectedModalEnv.params" :key="idx">
                        <td style="text-align: center">
                          <input v-model="item.enabled" type="checkbox" @change="saveToStorage" />
                        </td>
                        <td>
                          <input
                            v-model="item.key"
                            type="text"
                            placeholder="如: appId / tenantId"
                            @input="onParamInput(selectedModalEnv.params, idx)"
                            @change="saveToStorage"
                          />
                        </td>
                        <td>
                          <input
                            v-model="item.value"
                            type="text"
                            placeholder="参数值 (支持 {{变量}})"
                            @input="onParamInput(selectedModalEnv.params, idx)"
                            @change="saveToStorage"
                          />
                        </td>
                        <td>
                          <input
                            v-model="item.desc"
                            type="text"
                            placeholder="说明"
                            @change="saveToStorage"
                          />
                        </td>
                        <td style="text-align: center">
                          <button class="row-del-btn" title="删除" @click="removeEnvRow(selectedModalEnv.params, idx)">✕</button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- Tab 3: 环境变量 (Variables) -->
              <div v-if="envModalTab === 'variables'" class="env-tab-content">
                <div class="env-content-tip">
                  💡 可以在接口的 URL、Header、Query 参数或 Request Body 中使用 <code>&#123;&#123;变量名&#125;&#125;</code> 动态引用下列变量值。
                </div>
                <div class="env-table-wrapper">
                  <table class="env-params-table font-mono">
                    <thead>
                      <tr>
                        <th style="width: 44px">启用</th>
                        <th style="width: 32%">变量名 (无需加&#123;&#123;&#125;&#125;)</th>
                        <th style="width: 38%">变量值 (Value)</th>
                        <th>说明</th>
                        <th style="width: 44px"></th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(item, idx) in selectedModalEnv.variables" :key="idx">
                        <td style="text-align: center">
                          <input v-model="item.enabled" type="checkbox" @change="saveToStorage" />
                        </td>
                        <td>
                          <input
                            v-model="item.key"
                            type="text"
                            placeholder="如: token / userId"
                            @input="onParamInput(selectedModalEnv.variables, idx)"
                            @change="saveToStorage"
                          />
                        </td>
                        <td>
                          <input
                            v-model="item.value"
                            type="text"
                            placeholder="变量值"
                            @input="onParamInput(selectedModalEnv.variables, idx)"
                            @change="saveToStorage"
                          />
                        </td>
                        <td>
                          <input
                            v-model="item.desc"
                            type="text"
                            placeholder="说明"
                            @change="saveToStorage"
                          />
                        </td>
                        <td style="text-align: center">
                          <button class="row-del-btn" title="删除" @click="removeEnvRow(selectedModalEnv.variables, idx)">✕</button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>
            </main>
          </div>
          <div class="modal-footer">
            <span class="footer-tip">已自动保存环境与全局参数</span>
            <button class="primary-act-btn" @click="showEnvModal = false">完成</button>
          </div>
        </div>
      </div>

      <!-- 2. 新建项目弹窗 -->
      <div v-if="showNewProjectModal" class="modal-backdrop" @click="showNewProjectModal = false">
        <div class="modal-dialog small" @click.stop>
          <div class="modal-header">
            <h3>新建项目</h3>
            <button class="modal-close-btn" @click="showNewProjectModal = false">✕</button>
          </div>
          <div class="modal-body">
            <label class="modal-form-label">
              项目名称:
              <input v-model="newProjectName" type="text" class="modal-input" placeholder="输入项目名称 (如: 用户中心、支付服务)" @keydown.enter="createNewProject" />
            </label>
            <label class="modal-form-label">
              说明描述:
              <input v-model="newProjectDesc" type="text" class="modal-input" placeholder="简短描述项目用途..." @keydown.enter="createNewProject" />
            </label>
          </div>
          <div class="modal-footer">
            <button class="ghost-btn" @click="showNewProjectModal = false">取消</button>
            <button class="primary-act-btn" @click="createNewProject">创建</button>
          </div>
        </div>
      </div>

      <!-- 3. cURL 导入与导出弹窗 -->
      <div v-if="showCurlModal" class="modal-backdrop" @click="showCurlModal = false">
        <div class="modal-dialog curl-dialog" @click.stop>
          <div class="modal-header">
            <div class="modal-tabs">
              <button :class="['m-tab', { active: curlTab === 'import' }]" @click="curlTab = 'import'">导入 cURL</button>
              <button :class="['m-tab', { active: curlTab === 'export' }]" @click="curlTab = 'export'">导出 cURL</button>
            </div>
            <button class="modal-close-btn" @click="showCurlModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div v-if="curlTab === 'import'">
              <p class="modal-desc">粘贴任意终端 cURL 命令，将自动解析填入当前接口：</p>
              <textarea v-model="curlInputText" class="curl-textarea font-mono" placeholder="curl -X POST https://... -H '...' -d '...'"></textarea>
            </div>
            <div v-else>
              <p class="modal-desc">可直接复制到终端中执行的 cURL 命令行：</p>
              <textarea :value="curlExportText" readonly class="curl-textarea font-mono"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="ghost-btn" @click="showCurlModal = false">关闭</button>
            <button v-if="curlTab === 'import'" class="primary-act-btn" @click="parseAndImportCurl">解析导入</button>
            <button v-else class="primary-act-btn" @click="copyText(curlExportText)">复制 cURL 命令</button>
          </div>
        </div>
      </div>

      <!-- 4. 另存为弹窗 -->
      <div v-if="showSaveAsModal" class="modal-backdrop" @click="showSaveAsModal = false">
        <div class="modal-dialog small" @click.stop>
          <div class="modal-header">
            <h3>另存为新接口</h3>
            <button class="modal-close-btn" @click="showSaveAsModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="modal-form-item">
              <span class="modal-form-label">接口名称:</span>
              <input v-model="saveAsName" type="text" class="modal-input" placeholder="输入接口名称" />
            </div>
            <div class="modal-form-item">
              <span class="modal-form-label">所属分组目录:</span>
              <select v-model="saveAsFolderId" class="modal-select">
                <option v-for="f in projectFoldersList" :key="f.id" :value="f.id">
                  {{ f.name }}
                </option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="ghost-btn" @click="showSaveAsModal = false">取消</button>
            <button class="primary-act-btn" @click="confirmSaveAs">确定另存</button>
          </div>
        </div>
      </div>

      <!-- 5. 节点重命名弹窗 -->
      <div v-if="showRenameModal" class="modal-backdrop" @click="showRenameModal = false">
        <div class="modal-dialog small" @click.stop>
          <div class="modal-header">
            <h3>重命名</h3>
            <button class="modal-close-btn" @click="showRenameModal = false">✕</button>
          </div>
          <div class="modal-body">
            <input v-model="renameNewName" type="text" class="modal-input" placeholder="输入新名称" @keydown.enter="confirmRename" />
          </div>
          <div class="modal-footer">
            <button class="ghost-btn" @click="showRenameModal = false">取消</button>
            <button class="primary-act-btn" @click="confirmRename">确定</button>
          </div>
        </div>
      </div>

      <!-- 6. 新建分组目录弹窗 -->
      <div v-if="showNewFolderModal" class="modal-backdrop" @click="showNewFolderModal = false">
        <div class="modal-dialog small" @click.stop>
          <div class="modal-header">
            <h3>新建分组目录</h3>
            <button class="modal-close-btn" @click="showNewFolderModal = false">✕</button>
          </div>
          <div class="modal-body">
            <input
              v-model="newFolderName"
              type="text"
              class="modal-input"
              placeholder="请输入分组名称"
              @keydown.enter="confirmAddNewFolder"
              autofocus
            />
          </div>
          <div class="modal-footer">
            <button class="ghost-btn" @click="showNewFolderModal = false">取消</button>
            <button class="primary-act-btn" @click="confirmAddNewFolder">确定创建</button>
          </div>
        </div>
      </div>

      <!-- 7. 通用确认弹窗 (替代浏览器原生 confirm) -->
      <div v-if="confirmModal.visible" class="modal-backdrop" @click="confirmModal.visible = false">
        <div class="modal-dialog small" @click.stop style="max-width: 400px;">
          <div class="modal-header">
            <h3 :style="{ color: confirmModal.type === 'danger' ? '#f87171' : 'inherit' }">{{ confirmModal.title }}</h3>
            <button class="modal-close-btn" @click="confirmModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin: 0; font-size: 13px; line-height: 1.6; color: #94a3b8;">{{ confirmModal.message }}</p>
          </div>
          <div class="modal-footer">
            <button class="ghost-btn" @click="confirmModal.visible = false">取消</button>
            <button
              :class="confirmModal.type === 'danger' ? 'danger-act-btn' : 'primary-act-btn'"
              @click="handleConfirmOk"
            >
              {{ confirmModal.confirmText }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* 全局主容器弹性双栏布局 */
.apifox-container {
  display: flex;
  flex-direction: column;
  flex: 1;
  height: 100%;
  min-height: 0;
  background: #1e2430;
  color: #e2e8f0;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  overflow: hidden;
  user-select: none;
}

.font-mono {
  font-family: "JetBrains Mono", "Consolas", "Courier New", monospace;
}

/* ==================== 视图 1：项目图签工作台 (Project Hub) ==================== */
.project-hub-view {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
  background: #161b24;
}

.hub-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  background: #1b2230;
  border-bottom: 1px solid #283244;
}

.hub-main-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: #f8fafc;
}

.hub-sub-title {
  margin: 4px 0 0;
  font-size: 12px;
  color: #94a3b8;
}

.hub-tools-box {
  display: flex;
  align-items: center;
  gap: 12px;
}

.hub-search-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 6px;
  padding: 4px 10px;
  width: 240px;
}

.search-ico {
  font-size: 12px;
}

.hub-search-input {
  background: transparent;
  border: none;
  color: #f1f5f9;
  font-size: 12px;
  outline: none;
  width: 100%;
}

.hub-primary-btn {
  background: linear-gradient(135deg, #0284c7 0%, #0369a1 100%);
  border: 1px solid #0284c7;
  color: #ffffff;
  padding: 6px 16px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: opacity 0.15s;
}

.hub-primary-btn:hover {
  opacity: 0.9;
}

.hub-ghost-btn {
  background: #252e40;
  border: 1px solid #3b485e;
  color: #cbd5e1;
  padding: 6px 14px;
  border-radius: 6px;
  font-size: 12px;
  cursor: pointer;
}

.hub-ghost-btn:hover {
  background: #334155;
  color: #ffffff;
}

.hub-grid-wrapper {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 24px;
}

.hub-cards-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 18px;
}

/* 图签卡片 */
.project-card {
  background: #1f2736;
  border: 1px solid #2d3748;
  border-radius: 10px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  cursor: pointer;
  transition: all 0.2s ease;
  position: relative;
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.2);
}

.project-card:hover {
  transform: translateY(-2px);
  border-color: #0284c7;
  box-shadow: 0 8px 20px rgba(2, 132, 199, 0.18);
}

.card-top-header {
  display: flex;
  align-items: center;
  gap: 12px;
}

.card-avatar {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  color: #ffffff;
  flex-shrink: 0;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.2);
}

.card-header-titles {
  flex: 1;
  min-width: 0;
}

.card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: #f8fafc;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-desc {
  font-size: 11px;
  color: #94a3b8;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: block;
  margin-top: 2px;
}

.card-more-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.card-action-btn {
  background: #141a24;
  border: 1px solid #334155;
  color: #94a3b8;
  width: 24px;
  height: 24px;
  border-radius: 4px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  cursor: pointer;
}

.card-action-btn:hover {
  background: #252e40;
  color: #ffffff;
}

.card-action-btn.danger:hover {
  background: #ef4444;
  color: #fff;
  border-color: #ef4444;
}

.card-env-box {
  background: #141a24;
  border: 1px solid #283344;
  border-radius: 6px;
  padding: 6px 10px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.card-env-tag {
  background: #0369a1;
  color: #e0f2fe;
  font-size: 10px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 3px;
  white-space: nowrap;
}

.card-env-url {
  font-size: 11px;
  color: #94a3b8;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}

.card-stats-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid #283344;
  padding-top: 10px;
  font-size: 11px;
  color: #94a3b8;
}

.stat-pill b {
  color: #f1f5f9;
}

.card-enter-link {
  color: #38bdf8;
  font-weight: 600;
  font-size: 12px;
}

/* 新建卡片 */
.new-card {
  border: 2px dashed #334155;
  background: transparent;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 140px;
  box-shadow: none;
}

.new-card:hover {
  border-color: #0284c7;
  background: rgba(2, 132, 199, 0.05);
}

.new-card-icon {
  font-size: 28px;
  color: #64748b;
  margin-bottom: 4px;
}

.new-card-text {
  font-size: 13px;
  font-weight: 600;
  color: #94a3b8;
}

/* ==================== 视图 2：项目工作区 (Workspace) ==================== */
.project-workspace-view {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

/* 顶部导航条 (带返回与右上角 Base URL 设置) */
.workspace-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  background: #1b2332;
  border-bottom: 1px solid #2d3748;
  flex-shrink: 0;
}

.ws-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.back-hub-btn {
  background: #252e40;
  border: 1px solid #3b485e;
  color: #cbd5e1;
  border-radius: 4px;
  padding: 4px 10px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s;
}

.back-hub-btn:hover {
  background: #0284c7;
  border-color: #0284c7;
  color: #ffffff;
}

.ws-divider {
  color: #475569;
}

.ws-project-title {
  display: flex;
  align-items: center;
  gap: 6px;
}

.ws-icon {
  font-size: 14px;
}

.ws-name {
  font-size: 14px;
  font-weight: 700;
  color: #f8fafc;
}

/* 右上角：全局 Base URL 设置组件 */
.ws-header-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.top-env-widget {
  display: flex;
  align-items: center;
  gap: 6px;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 6px;
  padding: 2px 6px;
}

.env-status-badge {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 4px;
  transition: background 0.15s;
}

.env-status-badge:hover {
  background: #1e2636;
}

.env-bulb {
  color: #10b981;
  font-size: 10px;
}

.env-title {
  font-size: 11px;
  font-weight: bold;
  color: #38bdf8;
  white-space: nowrap;
}

.env-url-tag {
  font-size: 11px;
  color: #94a3b8;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.env-quick-dropdown {
  background: #1b2332;
  border: 1px solid #3b485e;
  border-radius: 3px;
  color: #cbd5e1;
  font-size: 11px;
  padding: 2px 6px;
  outline: none;
  cursor: pointer;
}

.env-settings-btn {
  background: #20293a;
  border: 1px solid #3b485e;
  color: #cbd5e1;
  border-radius: 4px;
  padding: 2px 8px;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
}

.env-settings-btn:hover {
  background: #0284c7;
  color: #ffffff;
  border-color: #0284c7;
}

/* 双栏排版 */
.workspace-body-flex {
  display: flex;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

/* ==================== 接口树侧边栏 (Sidebar) ==================== */
.apifox-sidebar {
  width: 280px;
  min-width: 240px;
  max-width: 340px;
  background: #181f2a;
  border-right: 1px solid #2d3748;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  overflow: hidden;
}

.sidebar-nav-tabs {
  display: flex;
  border-bottom: 1px solid #2d3748;
}

.s-nav-btn {
  flex: 1;
  background: #1a202c;
  border: none;
  padding: 7px 0;
  font-size: 12px;
  color: #94a3b8;
  cursor: pointer;
  font-weight: 500;
  border-bottom: 2px solid transparent;
  transition: all 0.15s;
}

.s-nav-btn.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
  background: #1e2636;
  font-weight: 600;
}

.sidebar-tree-view {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.tree-search-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border-bottom: 1px solid #283344;
}

.tree-search-input {
  flex: 1;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 4px;
  color: #e2e8f0;
  font-size: 11px;
  padding: 3px 6px;
  outline: none;
  min-width: 0;
}

.tree-add-btns {
  display: flex;
  gap: 4px;
}

.add-mini-btn {
  background: #252e40;
  border: 1px solid #3b485e;
  color: #cbd5e1;
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 3px;
  cursor: pointer;
  white-space: nowrap;
}

.add-mini-btn:hover {
  background: #0284c7;
  color: #ffffff;
  border-color: #0284c7;
}

.tree-scroll-wrapper {
  flex: 1;
  overflow-y: auto;
  padding: 4px 0;
}

.tree-empty-tip {
  padding: 24px 16px;
  color: #64748b;
  font-size: 11px;
  text-align: center;
  line-height: 1.6;
}

/* 树节点样式 */
.tree-folder-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  cursor: pointer;
  font-size: 12px;
  color: #cbd5e1;
  position: relative;
}

.tree-folder-row:hover {
  background: #20293a;
}

.folder-arrow {
  font-size: 9px;
  color: #64748b;
  width: 10px;
  transition: transform 0.15s;
}

.folder-arrow.open {
  transform: rotate(90deg);
}

.folder-icon {
  font-size: 12px;
}

.folder-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}

.folder-count {
  font-size: 10px;
  color: #64748b;
}

.tree-children-box {
  padding-left: 14px;
}

.tree-api-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px 4px 10px;
  cursor: pointer;
  font-size: 12px;
  color: #cbd5e1;
  border-left: 2px solid transparent;
}

.tree-api-row:hover {
  background: #20293a;
}

.tree-api-row.active {
  background: #1e3a5f;
  border-left-color: #0284c7;
  color: #ffffff;
}

.method-badge {
  font-size: 10px;
  font-weight: bold;
  font-family: "JetBrains Mono", monospace;
  padding: 0 4px;
  border-radius: 2px;
}

.method-badge.small {
  width: 32px;
  text-align: left;
  flex-shrink: 0;
}

.api-name-text {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-hover-actions {
  display: none;
  align-items: center;
  gap: 2px;
}

.tree-folder-row:hover .node-hover-actions,
.tree-api-row:hover .node-hover-actions {
  display: flex;
}

.tree-act-btn {
  background: #252d3d;
  border: 1px solid #3b485e;
  color: #94a3b8;
  font-size: 10px;
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 2px;
  cursor: pointer;
}

.tree-act-btn:hover {
  background: #38bdf8;
  color: #000;
}

.tree-act-btn.del:hover {
  background: #ef4444;
  color: #fff;
}

/* 历史记录视图 */
.sidebar-history-view {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.history-top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px;
  font-size: 11px;
  color: #94a3b8;
  border-bottom: 1px solid #283344;
}

.ghost-link.danger {
  background: none;
  border: none;
  color: #f87171;
  font-size: 11px;
  cursor: pointer;
}

.history-scroll-wrapper {
  flex: 1;
  overflow-y: auto;
}

.history-item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px;
  border-bottom: 1px solid #1f2736;
  cursor: pointer;
  font-size: 11px;
}

.history-item-row:hover {
  background: #20293a;
}

.history-left {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
  min-width: 0;
}

.hist-url {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #cbd5e1;
}

.history-right {
  display: flex;
  align-items: center;
  gap: 6px;
}

.hist-code {
  font-weight: bold;
  font-size: 10px;
  padding: 1px 4px;
  border-radius: 2px;
}

.code-2xx {
  background: rgba(16, 185, 129, 0.2);
  color: #34d399;
}

.code-3xx {
  background: rgba(59, 130, 246, 0.2);
  color: #60a5fa;
}

.code-4xx, .code-5xx, .code-error {
  background: rgba(239, 68, 68, 0.2);
  color: #f87171;
}

.hist-time {
  color: #64748b;
  font-size: 10px;
}

/* ==================== 右侧主工作区 (Main) ==================== */
.apifox-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  background: #1a202c;
}

.main-top-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  background: #1f2735;
  border-bottom: 1px solid #2d3748;
  gap: 12px;
}

.api-title-input-wrapper {
  flex: 1;
}

.api-title-input {
  width: 100%;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 4px;
  color: #f8fafc;
  font-size: 14px;
  font-weight: 600;
  padding: 3px 6px;
  outline: none;
  transition: all 0.15s;
}

.api-title-input:hover,
.api-title-input:focus {
  background: #141a24;
  border-color: #3b485e;
}

.top-action-buttons {
  display: flex;
  align-items: center;
  gap: 8px;
}

.primary-act-btn {
  background: #0284c7;
  border: 1px solid #0369a1;
  color: #ffffff;
  border-radius: 4px;
  padding: 4px 12px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s;
}

.primary-act-btn:hover {
  background: #0369a1;
}

.danger-act-btn {
  background: #dc2626;
  border: 1px solid #b91c1c;
  color: #ffffff;
  border-radius: 4px;
  padding: 4px 12px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s;
}

.danger-act-btn:hover {
  background: #b91c1c;
}

.normal-act-btn {
  background: #252e40;
  border: 1px solid #3b485e;
  color: #cbd5e1;
  border-radius: 4px;
  padding: 4px 10px;
  font-size: 12px;
  cursor: pointer;
}

.normal-act-btn:hover {
  background: #2d3748;
  color: #ffffff;
}

/* 请求栏 (Request Bar) */
.request-bar-container {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #202838;
  border-bottom: 1px solid #2d3748;
}

.method-select-box {
  width: 95px;
  flex-shrink: 0;
}

.method-select {
  width: 100%;
  padding: 6px 8px;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 4px;
  font-size: 13px;
  font-weight: bold;
  font-family: "JetBrains Mono", monospace;
  outline: none;
  cursor: pointer;
}

.url-input-group {
  display: flex;
  align-items: center;
  flex: 1;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 4px;
  padding: 0 8px;
  min-width: 0;
}

.base-url-pill {
  background: #0369a1;
  color: #e0f2fe;
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 3px;
  font-weight: 500;
  margin-right: 6px;
  cursor: pointer;
  white-space: nowrap;
}

.url-input {
  flex: 1;
  background: transparent;
  border: none;
  color: #f1f5f9;
  font-size: 13px;
  padding: 6px 0;
  outline: none;
  min-width: 0;
}

.send-btn {
  background: linear-gradient(135deg, #0284c7 0%, #0369a1 100%);
  border: 1px solid #0284c7;
  color: #ffffff;
  padding: 6px 18px;
  border-radius: 4px;
  font-size: 13px;
  font-weight: bold;
  cursor: pointer;
  flex-shrink: 0;
  transition: opacity 0.15s;
}

.send-btn:hover:not(:disabled) {
  opacity: 0.9;
}

.send-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.resolved-url-hint {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 2px 12px;
  background: #19202c;
  border-bottom: 1px solid #252e40;
  font-size: 11px;
  color: #64748b;
}

.resolved-text {
  color: #38bdf8;
}

/* 请求选项卡 */
.request-tabs-box {
  display: flex;
  flex-direction: column;
  height: 220px;
  min-height: 180px;
  max-height: 280px;
  border-bottom: 1px solid #2d3748;
  background: #1a202c;
}

.req-tabs-header {
  display: flex;
  align-items: center;
  border-bottom: 1px solid #2d3748;
  background: #1d2535;
}

.req-tab-btn {
  padding: 6px 16px;
  background: none;
  border: none;
  font-size: 12px;
  color: #94a3b8;
  cursor: pointer;
  font-weight: 500;
  border-bottom: 2px solid transparent;
  display: flex;
  align-items: center;
  gap: 6px;
}

.req-tab-btn.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
  font-weight: 600;
  background: #18202e;
}

.tab-count-badge {
  background: #0284c7;
  color: #fff;
  font-size: 10px;
  padding: 0 5px;
  border-radius: 10px;
}

.tab-dot-badge {
  color: #38bdf8;
  font-size: 8px;
}

.req-tab-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 6px 12px;
}

/* 表格样式 (Key-Value) */
.kv-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

.kv-table th {
  text-align: left;
  padding: 4px 6px;
  background: #19212e;
  border-bottom: 1px solid #2d3748;
  color: #64748b;
  font-weight: 600;
  font-size: 11px;
}

.kv-table td {
  padding: 3px 6px;
  border-bottom: 1px solid #232c3d;
}

.kv-table input[type="text"] {
  width: 100%;
  background: #141a24;
  border: 1px solid #2d3748;
  border-radius: 3px;
  padding: 4px 6px;
  color: #e2e8f0;
  font-size: 11px;
  outline: none;
}

.col-enable {
  width: 30px;
  text-align: center;
}

.col-key {
  width: 30%;
}

.col-val {
  width: 40%;
}

.col-desc {
  width: 25%;
}

.col-act {
  width: 30px;
  text-align: center;
}

.row-del-btn {
  background: none;
  border: none;
  color: #64748b;
  cursor: pointer;
  font-size: 11px;
}

.row-del-btn:hover {
  color: #ef4444;
}

/* Body 类型选项 */
.body-type-selector {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 8px;
  padding-bottom: 6px;
  border-bottom: 1px solid #283344;
}

.radio-label {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #cbd5e1;
  cursor: pointer;
}

.json-editor-wrapper {
  display: flex;
  flex-direction: column;
  height: 120px;
}

.editor-sub-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 4px;
  font-size: 11px;
  color: #94a3b8;
}

.mini-btn {
  background: #252d3d;
  border: 1px solid #3b485e;
  color: #38bdf8;
  border-radius: 3px;
  padding: 2px 8px;
  font-size: 11px;
  cursor: pointer;
}

.mini-btn:hover {
  background: #334155;
}

.format-err {
  color: #f87171;
  font-size: 11px;
  margin-left: 8px;
}

.body-textarea {
  flex: 1;
  width: 100%;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 4px;
  color: #e2e8f0;
  padding: 6px;
  font-size: 12px;
  outline: none;
  resize: none;
}

.empty-body-tip {
  padding: 20px;
  text-align: center;
  color: #64748b;
  font-size: 12px;
}

/* Auth 表单 */
.auth-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.auth-type-row {
  display: flex;
  gap: 16px;
  margin-bottom: 6px;
}

.auth-form-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-width: 480px;
}

.form-field {
  display: flex;
  align-items: center;
  gap: 8px;
}

.field-label {
  width: 80px;
  font-size: 12px;
  color: #94a3b8;
}

.auth-input, .auth-select {
  flex: 1;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 3px;
  padding: 4px 8px;
  color: #e2e8f0;
  font-size: 12px;
  outline: none;
}

/* Settings 面板 */
.settings-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  font-size: 12px;
}

.setting-item-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.setting-title {
  width: 240px;
  color: #cbd5e1;
}

.setting-num-input {
  width: 90px;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 3px;
  padding: 3px 6px;
  color: #e2e8f0;
  outline: none;
}

.setting-desc {
  color: #64748b;
  font-size: 11px;
}

/* ==================== 响应面板 (Response Panel) ==================== */
.response-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: #161b22;
  overflow: hidden;
}

.response-header-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  background: #1f2735;
  border-bottom: 1px solid #2d3748;
}

.resp-status-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.resp-label {
  font-size: 12px;
  font-weight: bold;
  color: #94a3b8;
}

.status-code-badge {
  font-size: 11px;
  font-weight: bold;
  padding: 2px 8px;
  border-radius: 3px;
}

.metric-pill {
  background: #141a24;
  border: 1px solid #2d3748;
  color: #cbd5e1;
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 3px;
  font-family: "JetBrains Mono", monospace;
}

.resp-idle-text {
  font-size: 11px;
  color: #64748b;
}

.resp-action-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.resp-act-btn {
  background: #252e40;
  border: 1px solid #3b485e;
  color: #cbd5e1;
  border-radius: 3px;
  padding: 2px 8px;
  font-size: 11px;
  cursor: pointer;
}

.resp-act-btn:hover {
  background: #334155;
  color: #fff;
}

.copy-tip-msg {
  color: #4ade80;
  font-size: 11px;
  font-weight: 500;
}

.response-tabs-header {
  display: flex;
  align-items: center;
  border-bottom: 1px solid #2d3748;
  background: #1a2230;
}

.resp-tab-btn {
  padding: 5px 14px;
  background: none;
  border: none;
  font-size: 12px;
  color: #94a3b8;
  cursor: pointer;
  border-bottom: 2px solid transparent;
}

.resp-tab-btn.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
  font-weight: 600;
  background: #161b22;
}

.response-body-wrapper {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.response-empty-placeholder {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #64748b;
  gap: 8px;
  padding: 40px;
}

.empty-icon {
  font-size: 32px;
}

.shortcut-tip {
  font-size: 11px;
  color: #475569;
}

.response-error-card {
  margin: 16px;
  padding: 12px 16px;
  background: #451a1a;
  border: 1px solid #7f1d1d;
  border-radius: 6px;
  display: flex;
  align-items: flex-start;
  gap: 12px;
  color: #fecaca;
}

.err-icon {
  font-size: 20px;
}

.err-text h4 {
  margin: 0 0 4px;
  font-size: 13px;
  color: #fca5a5;
}

.err-text p {
  margin: 0;
  font-size: 12px;
  font-family: "JetBrains Mono", monospace;
  word-break: break-all;
}

.resp-tab-content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  padding: 8px 12px;
}

.resp-sub-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}

.view-mode-tabs {
  display: flex;
  border: 1px solid #334155;
  border-radius: 4px;
  overflow: hidden;
}

.mode-btn {
  background: #1e293b;
  border: none;
  color: #94a3b8;
  font-size: 11px;
  padding: 2px 8px;
  cursor: pointer;
}

.mode-btn.active {
  background: #0284c7;
  color: #ffffff;
  font-weight: 600;
}

.content-type-badge {
  font-size: 11px;
  color: #64748b;
}

.code-view-box {
  flex: 1;
  min-height: 0;
  background: #12171f;
  border: 1px solid #283344;
  border-radius: 4px;
  overflow: auto;
  padding: 8px;
}

.code-pre {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: #e2e8f0;
  white-space: pre-wrap;
  word-break: break-all;
}

.preview-box {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #ffffff;
  border-radius: 4px;
  overflow: hidden;
}

.preview-image {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
}

.preview-iframe {
  width: 100%;
  height: 100%;
  border: none;
}

/* Headers 表格 */
.resp-headers-table, .resp-cookies-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

.resp-headers-table th, .resp-cookies-table th {
  text-align: left;
  background: #19212e;
  border-bottom: 1px solid #2d3748;
  padding: 6px 8px;
  color: #64748b;
  font-size: 11px;
}

.resp-headers-table td, .resp-cookies-table td {
  padding: 4px 8px;
  border-bottom: 1px solid #202a3a;
  word-break: break-all;
}

.header-name-cell {
  width: 260px;
  color: #38bdf8;
  font-weight: 500;
}

.header-val-cell {
  color: #cbd5e1;
}

.cookie-name-cell {
  color: #38bdf8;
  font-weight: bold;
}

.empty-cookies-tip {
  padding: 30px;
  text-align: center;
  color: #64748b;
  font-size: 12px;
}

/* Timeline 视图 */
.timeline-panel {
  gap: 12px;
}

.timeline-summary {
  font-size: 12px;
  color: #e2e8f0;
}

.timeline-bars {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.timeline-row {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 12px;
}

.phase-name {
  width: 180px;
  color: #94a3b8;
}

.bar-track {
  flex: 1;
  height: 12px;
  background: #141a24;
  border-radius: 6px;
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  border-radius: 6px;
}

.bar-fill.dns { background: #38bdf8; }
.bar-fill.tcp { background: #10b981; }
.bar-fill.tls { background: #8b5cf6; }
.bar-fill.ttfb { background: #f59e0b; }
.bar-fill.download { background: #ec4899; }

.phase-val {
  width: 60px;
  text-align: right;
  color: #cbd5e1;
  font-size: 11px;
}

/* ==================== 模态弹窗样式 (Modals) ==================== */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.65);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
}

.modal-dialog {
  background: #1e2533;
  border: 1px solid #3b485e;
  border-radius: 8px;
  box-shadow: 0 20px 30px rgba(0, 0, 0, 0.5);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.modal-dialog.small {
  width: 420px;
}

.modal-dialog.env-dialog {
  width: 650px;
}

.modal-dialog.env-dialog-advanced {
  width: 940px;
  max-width: 95vw;
  height: 640px;
  max-height: 90vh;
}

.modal-title-box {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.modal-desc-sub {
  font-size: 11px;
  color: #94a3b8;
}

.env-advanced-body {
  flex: 1;
  padding: 0 !important;
  display: flex !important;
  flex-direction: row !important;
  gap: 0 !important;
  overflow: hidden;
}

/* 左侧环境侧边栏 */
.env-modal-sidebar {
  width: 220px;
  background: #18202e;
  border-right: 1px solid #2d3748;
  display: flex;
  flex-direction: column;
}

.env-side-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid #243042;
  font-size: 12px;
  font-weight: 600;
  color: #94a3b8;
}

.env-add-mini-btn {
  background: rgba(14, 165, 233, 0.15);
  border: 1px solid #0284c7;
  color: #38bdf8;
  border-radius: 4px;
  padding: 2px 8px;
  font-size: 11px;
  cursor: pointer;
  transition: all 0.2s;
}

.env-add-mini-btn:hover {
  background: #0284c7;
  color: #fff;
}

.env-side-list {
  flex: 1;
  overflow-y: auto;
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.env-side-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  border: 1px solid transparent;
  transition: all 0.15s;
}

.env-side-item:hover {
  background: #1f293d;
}

.env-side-item.active {
  background: #233149;
  border-color: #38bdf8;
}

.env-side-item-left {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.env-dot {
  font-size: 9px;
  color: #64748b;
}

.env-dot.active {
  color: #10b981;
}

.env-item-name {
  font-size: 12px;
  color: #f1f5f9;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.env-active-tag {
  font-size: 10px;
  background: rgba(16, 185, 129, 0.2);
  color: #34d399;
  padding: 1px 5px;
  border-radius: 3px;
}

.env-del-btn {
  background: none;
  border: none;
  color: #64748b;
  font-size: 12px;
  cursor: pointer;
  padding: 2px 4px;
  border-radius: 3px;
  opacity: 0;
  transition: opacity 0.15s;
}

.env-side-item:hover .env-del-btn {
  opacity: 1;
}

.env-del-btn:hover {
  background: #451a1a;
  color: #f87171;
}

/* 右侧内容主区 */
.env-modal-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: #1e2638;
  overflow: hidden;
}

.env-base-card {
  padding: 14px 18px;
  background: #192131;
  border-bottom: 1px solid #283548;
}

.env-field-row {
  display: flex;
  align-items: flex-end;
  gap: 12px;
}

.field-col {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-label {
  font-size: 12px;
  font-weight: 500;
  color: #94a3b8;
  display: flex;
  align-items: center;
  gap: 6px;
}

.label-desc {
  font-size: 11px;
  color: #64748b;
  font-weight: normal;
}

.env-text-input {
  background: #131924;
  border: 1px solid #2e3d55;
  color: #f1f5f9;
  border-radius: 5px;
  padding: 6px 10px;
  font-size: 12px;
  outline: none;
  transition: border-color 0.2s;
}

.env-text-input:focus {
  border-color: #0284c7;
}

.env-apply-btn {
  background: #25334a;
  border: 1px solid #3b4c68;
  color: #94a3b8;
  border-radius: 5px;
  padding: 6px 12px;
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.2s;
}

.env-apply-btn.active {
  background: rgba(16, 185, 129, 0.2);
  border-color: #059669;
  color: #34d399;
}

.env-apply-btn:not(.active):hover {
  background: #0284c7;
  border-color: #0284c7;
  color: #fff;
}

/* Tabs */
.env-tabs-header {
  display: flex;
  align-items: center;
  gap: 2px;
  background: #141b27;
  border-bottom: 1px solid #283548;
  padding: 0 14px;
}

.env-tab-btn {
  background: none;
  border: none;
  border-bottom: 2px solid transparent;
  color: #94a3b8;
  padding: 9px 14px;
  font-size: 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 6px;
  transition: all 0.2s;
}

.env-tab-btn:hover {
  color: #e2e8f0;
}

.env-tab-btn.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
  font-weight: 500;
}

.tab-badge {
  font-size: 10px;
  background: #27354a;
  color: #cbd5e1;
  padding: 1px 6px;
  border-radius: 10px;
}

.env-tab-btn.active .tab-badge {
  background: rgba(14, 165, 233, 0.25);
  color: #38bdf8;
}

.env-tab-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 12px 16px;
  gap: 10px;
}

.env-content-tip {
  font-size: 12px;
  color: #94a3b8;
  background: rgba(2, 132, 199, 0.08);
  border: 1px solid rgba(2, 132, 199, 0.2);
  border-radius: 5px;
  padding: 6px 12px;
  line-height: 1.5;
}

.env-table-wrapper {
  flex: 1;
  overflow-y: auto;
  border: 1px solid #2c394e;
  border-radius: 6px;
}

.env-params-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

.env-params-table th {
  background: #161e2b;
  color: #94a3b8;
  padding: 8px 10px;
  text-align: left;
  font-weight: 500;
  border-bottom: 1px solid #2c394e;
}

.env-params-table td {
  padding: 4px 6px;
  border-bottom: 1px solid #253144;
}

.env-params-table tr:hover td {
  background: #1b2332;
}

.env-params-table input[type="text"] {
  width: 100%;
  background: transparent;
  border: 1px solid transparent;
  color: #f1f5f9;
  padding: 4px 6px;
  font-size: 12px;
  border-radius: 4px;
}

.env-params-table input[type="text"]:focus {
  background: #111722;
  border-color: #0284c7;
  outline: none;
}

.footer-tip {
  font-size: 12px;
  color: #64748b;
  margin-right: auto;
}

/* 顶部环境胶囊中的全局参数角标 */
.env-params-count-pill {
  font-size: 10px;
  background: rgba(14, 165, 233, 0.25);
  color: #38bdf8;
  padding: 2px 6px;
  border-radius: 10px;
  font-weight: 500;
}

/* 接口编辑器中继承的全局参数提示条 */
.inherited-global-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(14, 165, 233, 0.1);
  border: 1px dashed rgba(14, 165, 233, 0.4);
  color: #7dd3fc;
  font-size: 12px;
  padding: 6px 12px;
  border-radius: 6px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.inherited-global-banner:hover {
  background: rgba(14, 165, 233, 0.18);
  border-color: #0284c7;
}

.banner-action-link {
  margin-left: auto;
  font-size: 11px;
  color: #38bdf8;
  text-decoration: underline;
}

.modal-dialog.curl-dialog {
  width: 600px;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px;
  background: #252e40;
  border-bottom: 1px solid #334155;
}

.modal-header h3 {
  margin: 0;
  font-size: 14px;
  color: #f1f5f9;
}

.modal-close-btn {
  background: none;
  border: none;
  color: #94a3b8;
  font-size: 16px;
  cursor: pointer;
}

.modal-close-btn:hover {
  color: #f87171;
}

.modal-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.modal-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  padding: 10px 16px;
  background: #1a2230;
  border-top: 1px solid #2d3748;
}

.ghost-btn {
  background: #252d3d;
  border: 1px solid #3b485e;
  color: #cbd5e1;
  border-radius: 4px;
  padding: 4px 12px;
  font-size: 12px;
  cursor: pointer;
}

.modal-input, .modal-select {
  width: 100%;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 4px;
  padding: 6px 8px;
  color: #f8fafc;
  font-size: 12px;
  outline: none;
}

.modal-form-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.modal-form-label {
  font-size: 12px;
  color: #94a3b8;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.env-tips {
  font-size: 11px;
  color: #94a3b8;
  background: #141a24;
  padding: 6px 10px;
  border-radius: 4px;
  border-left: 3px solid #0284c7;
}

.env-table {
  width: 100%;
  border-collapse: collapse;
}

.env-table th {
  text-align: left;
  font-size: 11px;
  color: #64748b;
  padding: 4px 6px;
  border-bottom: 1px solid #2d3748;
}

.env-table td {
  padding: 4px;
}

.add-env-btn {
  align-self: flex-start;
  background: #202a3a;
  border: 1px dashed #3b485e;
  color: #38bdf8;
  font-size: 11px;
  padding: 4px 10px;
  border-radius: 4px;
  cursor: pointer;
}

.add-env-btn:hover {
  border-color: #38bdf8;
}

.modal-tabs {
  display: flex;
  gap: 8px;
}

.m-tab {
  background: none;
  border: none;
  color: #94a3b8;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  padding: 2px 6px;
}

.m-tab.active {
  color: #38bdf8;
  border-bottom: 2px solid #38bdf8;
}

.curl-textarea {
  width: 100%;
  height: 180px;
  background: #141a24;
  border: 1px solid #334155;
  border-radius: 4px;
  color: #e2e8f0;
  padding: 8px;
  font-size: 12px;
  outline: none;
  resize: none;
}

/* ==================== 浅色模式适配 (Light Theme) ==================== */
.apifox-container.theme-light {
  background: #f8fafc;
  color: #0f172a;
}

.apifox-container.theme-light .project-hub-view {
  background: #f8fafc;
}

.apifox-container.theme-light .hub-header {
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
}

.apifox-container.theme-light .hub-main-title {
  color: #0f172a;
}

.apifox-container.theme-light .hub-search-wrapper {
  background: #ffffff;
  border-color: #cbd5e1;
}

.apifox-container.theme-light .hub-search-input {
  color: #0f172a;
}

.apifox-container.theme-light .hub-ghost-btn {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #334155;
}

.apifox-container.theme-light .project-card {
  background: #ffffff;
  border-color: #e2e8f0;
  box-shadow: 0 4px 12px rgba(15, 23, 42, 0.05);
}

.apifox-container.theme-light .project-card:hover {
  border-color: #0284c7;
  box-shadow: 0 8px 24px rgba(2, 132, 199, 0.12);
}

.apifox-container.theme-light .card-title {
  color: #0f172a;
}

.apifox-container.theme-light .card-action-btn {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #475569;
}

.apifox-container.theme-light .card-env-box {
  background: #f8fafc;
  border-color: #e2e8f0;
}

.apifox-container.theme-light .card-stats-row {
  border-top-color: #f1f5f9;
}

.apifox-container.theme-light .stat-pill b {
  color: #0f172a;
}

.apifox-container.theme-light .new-card {
  border-color: #cbd5e1;
}

.apifox-container.theme-light .new-card:hover {
  border-color: #0284c7;
  background: #f0f9ff;
}

.apifox-container.theme-light .workspace-header {
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
}

.apifox-container.theme-light .back-hub-btn {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #334155;
}

.apifox-container.theme-light .back-hub-btn:hover {
  background: #0284c7;
  color: #ffffff;
  border-color: #0284c7;
}

.apifox-container.theme-light .ws-name {
  color: #0f172a;
}

.apifox-container.theme-light .top-env-widget {
  background: #f8fafc;
  border-color: #cbd5e1;
}

.apifox-container.theme-light .env-status-badge:hover {
  background: #f1f5f9;
}

.apifox-container.theme-light .env-title {
  color: #0369a1;
}

.apifox-container.theme-light .env-quick-dropdown {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

.apifox-container.theme-light .env-settings-btn {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #334155;
}

.apifox-container.theme-light .env-settings-btn:hover {
  background: #0284c7;
  color: #ffffff;
  border-color: #0284c7;
}

.apifox-container.theme-light .apifox-sidebar {
  background: #f1f5f9;
  border-right: 1px solid #e2e8f0;
}

.apifox-container.theme-light .s-nav-btn {
  background: #f1f5f9;
  color: #475569;
}

.apifox-container.theme-light .s-nav-btn.active {
  background: #ffffff;
  color: #0284c7;
  border-bottom-color: #0284c7;
}

.apifox-container.theme-light .tree-search-bar {
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .tree-search-input {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

.apifox-container.theme-light .tree-folder-row:hover,
.apifox-container.theme-light .tree-api-row:hover {
  background: #e2e8f0;
}

.apifox-container.theme-light .tree-api-row.active {
  background: #e0f2fe;
  border-left-color: #0284c7;
  color: #0369a1;
}

.apifox-container.theme-light .apifox-main {
  background: #ffffff;
}

.apifox-container.theme-light .main-top-toolbar {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .api-title-input {
  color: #0f172a;
}

.apifox-container.theme-light .api-title-input:hover,
.apifox-container.theme-light .api-title-input:focus {
  background: #ffffff;
  border-color: #cbd5e1;
}

.apifox-container.theme-light .normal-act-btn {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #334155;
}

.apifox-container.theme-light .request-bar-container {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .method-select,
.apifox-container.theme-light .url-input-group {
  background: #ffffff;
  border-color: #cbd5e1;
}

.apifox-container.theme-light .url-input {
  color: #0f172a;
}

.apifox-container.theme-light .request-tabs-box {
  background: #ffffff;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .req-tabs-header {
  background: #f1f5f9;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .req-tab-btn {
  color: #475569;
}

.apifox-container.theme-light .req-tab-btn.active {
  background: #ffffff;
  color: #0284c7;
  border-bottom-color: #0284c7;
}

.apifox-container.theme-light .kv-table th {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
  color: #64748b;
}

.apifox-container.theme-light .kv-table td {
  border-bottom-color: #f1f5f9;
}

.apifox-container.theme-light .kv-table input[type="text"] {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

.apifox-container.theme-light .body-textarea {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

.apifox-container.theme-light .response-container {
  background: #ffffff;
}

.apifox-container.theme-light .response-header-bar {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .response-tabs-header {
  background: #f1f5f9;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .resp-tab-btn {
  color: #475569;
}

.apifox-container.theme-light .resp-tab-btn.active {
  background: #ffffff;
  color: #0284c7;
  border-bottom-color: #0284c7;
}

.apifox-container.theme-light .code-view-box {
  background: #f8fafc;
  border-color: #e2e8f0;
}

.apifox-container.theme-light .code-pre {
  color: #0f172a;
}

.apifox-container.theme-light .modal-dialog {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

.apifox-container.theme-light .modal-header {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .modal-header h3 {
  color: #0f172a;
}

.apifox-container.theme-light .modal-footer {
  background: #f8fafc;
  border-top-color: #e2e8f0;
}

.apifox-container.theme-light .modal-input,
.apifox-container.theme-light .modal-select,
.apifox-container.theme-light .curl-textarea {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

/* 浅色主题：实际目标地址提示条 */
.apifox-container.theme-light .resolved-url-hint {
  background: #f0f9ff;
  border-bottom-color: #bae6fd;
  color: #0369a1;
}

.apifox-container.theme-light .resolved-text {
  color: #0284c7;
  font-weight: 600;
}

/* 浅色主题：请求失败错误提示卡片 */
.apifox-container.theme-light .response-error-card {
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: #991b1b;
}

.apifox-container.theme-light .response-error-card .err-text h4 {
  color: #dc2626;
  font-weight: 600;
}

.apifox-container.theme-light .response-error-card .err-text p {
  color: #b91c1c;
}

/* 浅色主题：响应面板状态胶囊与操作按钮 */
.apifox-container.theme-light .metric-pill {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #334155;
}

.apifox-container.theme-light .resp-act-btn {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #334155;
}

.apifox-container.theme-light .resp-act-btn:hover {
  background: #f1f5f9;
  color: #0f172a;
  border-color: #94a3b8;
}

.apifox-container.theme-light .res-label {
  color: #64748b;
}

.apifox-container.theme-light .resp-idle-text {
  color: #64748b;
}

/* 浅色主题：左侧接口树文字与图标对比度增强 */
.apifox-container.theme-light .folder-name {
  color: #1e293b;
  font-weight: 500;
}

.apifox-container.theme-light .folder-arrow {
  color: #64748b;
}

.apifox-container.theme-light .folder-count {
  color: #94a3b8;
}

.apifox-container.theme-light .api-name-text {
  color: #334155;
}

.apifox-container.theme-light .tree-api-row.active .api-name-text {
  color: #0284c7;
  font-weight: 600;
}

.apifox-container.theme-light .tree-act-btn {
  color: #64748b;
}

.apifox-container.theme-light .tree-act-btn:hover {
  background: #e2e8f0;
  color: #0f172a;
}

.apifox-container.theme-light .tree-act-btn.del:hover {
  background: #fee2e2;
  color: #ef4444;
}

.apifox-container.theme-light .add-mini-btn {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #334155;
}

.apifox-container.theme-light .add-mini-btn:hover {
  background: #0284c7;
  color: #ffffff;
  border-color: #0284c7;
}

.apifox-container.theme-light .history-top-bar {
  background: #f1f5f9;
  border-bottom-color: #e2e8f0;
  color: #475569;
}

.apifox-container.theme-light .history-item-row:hover {
  background: #e2e8f0;
}

.apifox-container.theme-light .hist-url {
  color: #1e293b;
}

.apifox-container.theme-light .hist-time {
  color: #64748b;
}

.apifox-container.theme-light .tree-empty-tip {
  color: #94a3b8;
}

/* 浅色主题：继承的全局参数横幅 */
.apifox-container.theme-light .inherited-global-banner {
  background: #f0fdf4;
  border-color: #86efac;
  color: #166534;
}

.apifox-container.theme-light .inherited-global-banner:hover {
  background: #dcfce7;
  border-color: #4ade80;
}

.apifox-container.theme-light .banner-action-link {
  color: #15803d;
}

/* 浅色主题：顶栏环境徽标中的参数数量胶囊 */
.apifox-container.theme-light .env-params-count-pill {
  background: #e0f2fe;
  color: #0284c7;
  border: 1px solid #bae6fd;
}

.apifox-container.theme-light .env-url-tag {
  background: #e2e8f0;
  color: #475569;
}

/* 浅色主题：全局环境配置弹窗 (Advanced Env Modal) */
.apifox-container.theme-light .env-modal-sidebar {
  background: #f8fafc;
  border-right-color: #e2e8f0;
}

.apifox-container.theme-light .env-side-header {
  border-bottom-color: #e2e8f0;
  color: #475569;
}

.apifox-container.theme-light .env-add-mini-btn {
  background: #e0f2fe;
  border-color: #bae6fd;
  color: #0284c7;
}

.apifox-container.theme-light .env-add-mini-btn:hover {
  background: #0284c7;
  color: #ffffff;
}

.apifox-container.theme-light .env-side-item:hover {
  background: #f1f5f9;
}

.apifox-container.theme-light .env-side-item.active {
  background: #e0f2fe;
  border-color: #38bdf8;
}

.apifox-container.theme-light .env-item-name {
  color: #0f172a;
}

.apifox-container.theme-light .env-modal-main {
  background: #ffffff;
}

.apifox-container.theme-light .env-base-card {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .field-label {
  color: #475569;
}

.apifox-container.theme-light .label-desc {
  color: #64748b;
}

.apifox-container.theme-light .env-text-input {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

.apifox-container.theme-light .env-apply-btn {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #475569;
}

.apifox-container.theme-light .env-apply-btn.active {
  background: #dcfce7;
  border-color: #86efac;
  color: #15803d;
}

.apifox-container.theme-light .env-tabs-header {
  background: #f1f5f9;
  border-bottom-color: #e2e8f0;
}

.apifox-container.theme-light .env-tab-btn {
  color: #64748b;
}

.apifox-container.theme-light .env-tab-btn.active {
  color: #0284c7;
  border-bottom-color: #0284c7;
}

.apifox-container.theme-light .env-tab-btn .tab-badge {
  background: #e2e8f0;
  color: #475569;
}

.apifox-container.theme-light .env-content-tip {
  background: #f0f9ff;
  border-color: #bae6fd;
  color: #0369a1;
}

.apifox-container.theme-light .env-table-wrapper {
  border-color: #e2e8f0;
  background: #ffffff;
}

.apifox-container.theme-light .env-params-table th {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
  color: #475569;
}

.apifox-container.theme-light .env-params-table td {
  border-bottom-color: #f1f5f9;
}

.apifox-container.theme-light .env-params-table tr:hover td {
  background: #f8fafc;
}

.apifox-container.theme-light .env-params-table input[type="text"] {
  color: #0f172a;
}

.apifox-container.theme-light .env-params-table input[type="text"]:focus {
  background: #f8fafc;
  border-color: #0284c7;
}

.apifox-container.theme-light .footer-tip {
  color: #64748b;
}

/* 浅色主题：表单与表格微调 */
.apifox-container.theme-light .tab-count-badge {
  background: #e2e8f0;
  color: #475569;
}

.apifox-container.theme-light .row-del-btn {
  color: #94a3b8;
}

.apifox-container.theme-light .row-del-btn:hover {
  color: #ef4444;
}

.apifox-container.theme-light .auth-panel,
.apifox-container.theme-light .settings-panel {
  background: #ffffff;
}

.apifox-container.theme-light .setting-item {
  border-bottom-color: #f1f5f9;
}

.apifox-container.theme-light .setting-label {
  color: #1e293b;
}

.apifox-container.theme-light .setting-desc {
  color: #64748b;
}

.apifox-container.theme-light .setting-input {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

.apifox-container.theme-light .auth-type-row {
  border-bottom-color: #e2e8f0;
  background: #f8fafc;
}

.apifox-container.theme-light .radio-label {
  color: #334155;
}

.apifox-container.theme-light .timeline-phase-row {
  border-bottom-color: #f1f5f9;
}

.apifox-container.theme-light .phase-name {
  color: #475569;
}

.apifox-container.theme-light .phase-val {
  color: #1e293b;
}

.apifox-container.theme-light .bar-track {
  background: #e2e8f0;
}

/* 浅色主题：Base URL 胶囊标签 */
.apifox-container.theme-light .base-url-pill {
  background: #e0f2fe;
  color: #0284c7;
  border: 1px solid #bae6fd;
}

.apifox-container.theme-light .base-url-pill:hover {
  background: #bae6fd;
  color: #0369a1;
}

.apifox-container.theme-light .method-select option {
  background: #ffffff;
  color: #0f172a;
}

/* 浅色主题：响应体视图切换按钮 (Pretty / Raw / Preview) */
.apifox-container.theme-light .view-mode-tabs {
  border-color: #cbd5e1;
}

.apifox-container.theme-light .mode-btn {
  background: #f1f5f9;
  color: #475569;
}

.apifox-container.theme-light .mode-btn.active {
  background: #0284c7;
  color: #ffffff;
}

/* 浅色主题：响应 Headers 与 Cookies 表格 */
.apifox-container.theme-light .resp-headers-table th,
.apifox-container.theme-light .resp-cookies-table th {
  background: #f8fafc;
  border-bottom-color: #e2e8f0;
  color: #475569;
}

.apifox-container.theme-light .resp-headers-table td,
.apifox-container.theme-light .resp-cookies-table td {
  border-bottom-color: #f1f5f9;
}

.apifox-container.theme-light .header-name-cell,
.apifox-container.theme-light .cookie-name-cell {
  color: #0284c7;
}

.apifox-container.theme-light .header-val-cell {
  color: #334155;
}

.apifox-container.theme-light .timeline-summary {
  color: #334155;
}

.apifox-container.theme-light .env-active-tag {
  background: #dcfce7;
  color: #15803d;
}

.apifox-container.theme-light .env-del-btn:hover {
  background: #fee2e2;
  color: #ef4444;
}
</style>
