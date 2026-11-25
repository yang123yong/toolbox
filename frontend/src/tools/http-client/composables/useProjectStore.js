import { writeStorage } from '../../../utils/storage.js'
import { buildHistoryRows, deleteKVFromSQLite, parseHistoryPage, readKVFromSQLite } from '../../../utils/sqliteStore.js'
import { computed, ref } from 'vue'
import {
  createDefaultProject,
  PROJECT_GRADIENTS,
  STORAGE_ACTIVE_API_KEY,
  STORAGE_ACTIVE_PROJ_KEY,
  STORAGE_HISTORY_KEY,
  STORAGE_PROJECTS_KEY,
  STORAGE_VIEW_KEY,
} from '../constants.js'

export function useProjectStore({ showToast, showConfirm, onSelectApi }) {
  const currentView = ref('hub') // 'hub' | 'workspace'
  const projects = ref([])
  const activeProjectId = ref('')
  const projectSearchKey = ref('')

  let saveTimer = null

  function httpHistoryApi() {
    const api = globalThis.window?.go?.main?.App
    return api?.GetToolHistory && api?.ReplaceToolHistory ? api : null
  }

  function toHistoryRows(projectId, list) {
    return buildHistoryRows('http_history:' + projectId, list, {
      limit: 200,
      timestampField: 'createdAtMs',
    })
  }

  async function hydrateProjectsHistoryFromSQLite(projList) {
    const api = httpHistoryApi()
    if (!api || !Array.isArray(projList) || projList.length === 0) return
    let migratedInline = false
    await Promise.all(
      projList.map(async (p) => {
        if (!p?.id) return
        try {
          const mod = 'http_history:' + p.id
          const page = await api.GetToolHistory(mod, '', 200, 0)
          const parsedRows = parseHistoryPage(page)
          if (parsedRows.length > 0) {
            p.history = parsedRows
          } else if (Array.isArray(p.history) && p.history.length > 0) {
            await api.ReplaceToolHistory(mod, toHistoryRows(p.id, p.history))
            migratedInline = true
          }
        } catch {}
      }),
    )
    if (migratedInline) {
      saveToStorage()
    }
  }

  const activeProject = computed(() => {
    return projects.value.find(p => p.id === activeProjectId.value) || projects.value[0] || null
  })

  const filteredProjects = computed(() => {
    const q = projectSearchKey.value.trim().toLowerCase()
    if (!q) return projects.value
    return projects.value.filter(p => p.name.toLowerCase().includes(q) || (p.desc && p.desc.toLowerCase().includes(q)))
  })

  function loadFromStorage(findNodeById, selectApiNode, loadFirstApiNode) {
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
          localStorage.removeItem(STORAGE_HISTORY_KEY)
          deleteKVFromSQLite(STORAGE_HISTORY_KEY)
        } catch (e) {
          console.warn('迁移旧历史记录异常:', e)
        }
      }

      const lastApiId = localStorage.getItem(STORAGE_ACTIVE_API_KEY)
      let restoredApi = false
      if (lastApiId && findNodeById && selectApiNode) {
        const node = findNodeById(activeProject.value?.tree || [], lastApiId)
        if (node && node.type === 'api') {
          selectApiNode(node)
          restoredApi = true
        }
      }
      if (!rawProjs) {
        readKVFromSQLite(STORAGE_PROJECTS_KEY).then((dbRaw) => {
          if (!dbRaw) return
          try {
            const dbProjs = JSON.parse(dbRaw)
            if (Array.isArray(dbProjs) && dbProjs.length > 0) {
              projects.value = dbProjs
              projects.value.forEach((p) => {
                if (!Array.isArray(p.history)) p.history = []
              })
              hydrateProjectsHistoryFromSQLite(projects.value)
              if (!projects.value.some(p => p.id === activeProjectId.value)) {
                activeProjectId.value = projects.value[0].id
              }
              const savedApiId = localStorage.getItem(STORAGE_ACTIVE_API_KEY)
              if (savedApiId && findNodeById && selectApiNode) {
                const n = findNodeById(activeProject.value?.tree || [], savedApiId)
                if (n && n.type === 'api') {
                  selectApiNode(n)
                  return
                }
              }
              if (loadFirstApiNode) loadFirstApiNode()
            }
          } catch {}
        })
      } else {
        hydrateProjectsHistoryFromSQLite(projects.value)
      }
      if (!restoredApi && loadFirstApiNode) {
        loadFirstApiNode()
      }
    } catch (err) {
      console.error('加载本地 HTTP 调试数据失败:', err)
      projects.value = [createDefaultProject()]
      activeProjectId.value = projects.value[0].id
      if (loadFirstApiNode) loadFirstApiNode()
    }
  }

  function saveToStorage(activeApiId) {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
    }
    try {
      const serializeProjects = httpHistoryApi()
        ? projects.value.map(p => ({ ...p, history: [] }))
        : projects.value
      writeStorage('http-client', STORAGE_PROJECTS_KEY, JSON.stringify(serializeProjects), { allowSQLiteOnlyOnQuota: true })
      writeStorage('http-client', STORAGE_ACTIVE_PROJ_KEY, activeProjectId.value)
      writeStorage('http-client', STORAGE_VIEW_KEY, currentView.value)
      if (activeApiId) {
        writeStorage('http-client', STORAGE_ACTIVE_API_KEY, activeApiId)
      }
    } catch (err) {
      console.warn('保存 HTTP 调试数据到本地异常，尝试清理历史记录释放空间:', err)
      projects.value.forEach(p => {
        if (Array.isArray(p.history) && p.history.length > 10) {
          p.history = p.history.slice(0, 10)
        }
      })
      try {
        writeStorage('http-client', STORAGE_PROJECTS_KEY, JSON.stringify(projects.value))
      } catch (e2) {
        console.error('释放后依然超限:', e2)
      }
    }
  }

  if (typeof window !== 'undefined') {
    window.addEventListener('toolbox:data-restored', async () => {
      try {
        const raw = localStorage.getItem(STORAGE_PROJECTS_KEY) || (await readKVFromSQLite(STORAGE_PROJECTS_KEY))
        if (raw) {
          projects.value = JSON.parse(raw)
          projects.value.forEach((p) => {
            if (!Array.isArray(p.history)) p.history = []
          })
          await hydrateProjectsHistoryFromSQLite(projects.value)
        }
      } catch (e) {}
    })
  }

  function debouncedSaveToStorage(activeApiId, delay = 300) {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      saveToStorage(activeApiId)
    }, delay)
  }

  function enterProject(project, syncCurrentReqToNode, loadFirstApiNode) {
    if (syncCurrentReqToNode) syncCurrentReqToNode()
    activeProjectId.value = project.id
    currentView.value = 'workspace'
    saveToStorage()
    if (loadFirstApiNode) loadFirstApiNode()
  }

  function returnToHub(syncCurrentReqToNode) {
    if (syncCurrentReqToNode) syncCurrentReqToNode()
    currentView.value = 'hub'
    saveToStorage()
  }

  function createNewProject(name, desc, syncCurrentReqToNode, loadFirstApiNode) {
    const pName = name?.trim() || '新项目'
    const newP = {
      id: 'proj_' + Date.now(),
      name: pName,
      colorIdx: projects.value.length % PROJECT_GRADIENTS.length,
      desc: desc?.trim() || 'HTTP 接口集合',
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
    saveToStorage()
    enterProject(newP, syncCurrentReqToNode, loadFirstApiNode)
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
        const api = httpHistoryApi()
        if (api?.ClearToolHistory) {
          Promise.resolve(api.ClearToolHistory('http_history:' + pId)).catch(() => {})
        }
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
    a.download = `${target.name}_http_${Date.now()}.json`
    a.click()
    URL.revokeObjectURL(url)
  }

  function importProjectJson(e, syncCurrentReqToNode, loadFirstApiNode) {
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
        const api = httpHistoryApi()
        if (api && parsed.history.length > 0) {
          Promise.resolve(api.ReplaceToolHistory('http_history:' + parsed.id, toHistoryRows(parsed.id, parsed.history))).catch(() => {})
        }
        saveToStorage()
        enterProject(parsed, syncCurrentReqToNode, loadFirstApiNode)
        showToast('项目导入成功！', 'success')
      } catch (err) {
        showToast('解析 JSON 文件失败: ' + String(err), 'error')
      }
    }
    reader.readAsText(file)
    e.target.value = ''
  }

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

  function getProjectActiveBaseUrl(project) {
    const env = project.environments?.find(e => e.id === project.activeEnvId) || project.environments?.[0]
    return env?.baseUrl || '未设置 Base URL'
  }

  function getProjectActiveEnvName(project) {
    const env = project.environments?.find(e => e.id === project.activeEnvId) || project.environments?.[0]
    return env?.name || '无环境'
  }

  return {
    currentView,
    projects,
    activeProjectId,
    projectSearchKey,
    activeProject,
    filteredProjects,
    loadFromStorage,
    saveToStorage,
    debouncedSaveToStorage,
    enterProject,
    returnToHub,
    createNewProject,
    deleteProject,
    exportProjectJson,
    importProjectJson,
    getProjectStats,
    getProjectActiveBaseUrl,
    getProjectActiveEnvName,
  }
}
