import { computed, ref } from 'vue'

export function useEnvironment({ activeProject, saveToStorage, showToast }) {
  const showEnvModal = ref(false)
  const selectedModalEnvId = ref('')
  const envModalTab = ref('headers') // 'headers' | 'params' | 'variables'

  const activeEnv = computed(() => {
    if (!activeProject.value) return null
    return (
      activeProject.value.environments?.find(e => e.id === activeProject.value.activeEnvId) ||
      activeProject.value.environments?.[0] ||
      null
    )
  })

  const selectedModalEnv = computed(() => {
    if (!activeProject.value?.environments?.length) return null
    return (
      activeProject.value.environments.find(e => e.id === selectedModalEnvId.value) ||
      activeProject.value.environments[0]
    )
  })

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
    selectedModalEnvId.value =
      envId ||
      activeProject.value?.activeEnvId ||
      activeProject.value?.environments?.[0]?.id ||
      ''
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

  return {
    showEnvModal,
    selectedModalEnvId,
    envModalTab,
    activeEnv,
    selectedModalEnv,
    addEnvironment,
    removeEnvironment,
    openEnvModal,
    ensureEnvTrailingRows,
    removeEnvRow,
    applyVariables,
  }
}
