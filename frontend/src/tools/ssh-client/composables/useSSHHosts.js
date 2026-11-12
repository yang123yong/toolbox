import { readProfiles, saveProfiles } from '../../../utils/secureProfiles.js'
import { useToast } from '../../../composables/useToast.js'
// useSSHHosts.js: 本地保存与管理 SSH 远程主机凭据
import { computed, ref, onScopeDispose, getCurrentScope } from 'vue'

const STORAGE_KEY = 'toolbox.ssh.hosts_v1'

const DEFAULT_HOSTS = [
  {
    id: 'local_demo',
    name: '本地 Linux (示例)',
    group: '本地环境',
    host: '127.0.0.1',
    port: 22,
    username: 'root',
    authType: 'password',
    password: '',
    privateKey: '',
    passphrase: '',
    createdAt: Date.now(),
    lastConnectedAt: null,
  },
]

export function useSSHHosts() {
  const hosts = ref([])
  const selectedHostId = ref('')
  const searchQuery = ref('')
  const selectedGroup = ref('all')
  let loaded = false
  async function loadHosts() {
    try {
      hosts.value = await readProfiles(STORAGE_KEY, structuredClone(DEFAULT_HOSTS))
      selectedHostId.value = hosts.value[0]?.id || ''
      loaded = true
    } catch (error) { useToast().showToast('读取 SSH 配置失败：' + error.message, 'error') }
  }
  async function persist(profiles = hosts.value) {
    if (!loaded) throw new Error('连接配置尚未读取完成，请稍后保存')
    await saveProfiles('ssh-client', STORAGE_KEY, profiles)
  }
  loadHosts()
  const restored = () => loadHosts()
  window.addEventListener('toolbox:data-restored', restored)
  if (getCurrentScope()) onScopeDispose(() => window.removeEventListener('toolbox:data-restored', restored))

  // 提取所有唯一分组
  const groups = computed(() => {
    const set = new Set()
    hosts.value.forEach((h) => {
      if (h.group && h.group.trim()) {
        set.add(h.group.trim())
      } else {
        set.add('未分组')
      }
    })
    return Array.from(set)
  })

  // 过滤后的主机列表
  const filteredHosts = computed(() => {
    const q = searchQuery.value.trim().toLowerCase()
    const groupFilter = selectedGroup.value

    return hosts.value.filter((h) => {
      const matchGroup =
        groupFilter === 'all' ||
        (groupFilter === '未分组' ? (!h.group || !h.group.trim()) : h.group === groupFilter)

      if (!matchGroup) return false
      if (!q) return true

      return (
        (h.name && h.name.toLowerCase().includes(q)) ||
        (h.host && h.host.toLowerCase().includes(q)) ||
        (h.username && h.username.toLowerCase().includes(q))
      )
    })
  })

  async function saveHost(form) {
    const now = Date.now()
    if (form.id) {
      const idx = hosts.value.findIndex((h) => h.id === form.id)
      if (idx !== -1) {
        const candidate = [...hosts.value]
        candidate[idx] = {
          ...hosts.value[idx],
          ...form,
          port: Number(form.port) || 22,
          group: form.group ? form.group.trim() : '未分组',
        }
        await persist(candidate)
        hosts.value = candidate
        return hosts.value[idx]
      }
    }

    const newHost = {
      ...form,
      id: `host_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      port: Number(form.port) || 22,
      group: form.group ? form.group.trim() : '未分组',
      createdAt: now,
      lastConnectedAt: null,
    }
    const candidate = [newHost, ...hosts.value]
    await persist(candidate)
    hosts.value = candidate
    selectedHostId.value = newHost.id
    return newHost
  }

  async function deleteHost(id) {
    const candidate = hosts.value.filter((h) => h.id !== id)
    await persist(candidate)
    hosts.value = candidate
    if (selectedHostId.value === id) {
      selectedHostId.value = hosts.value[0]?.id || ''
    }
  }

  function duplicateHost(id) {
    const target = hosts.value.find((h) => h.id === id)
    if (!target) return
    const duplicated = {
      ...target,
      id: `host_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      name: `${target.name} (副本)`,
      createdAt: Date.now(),
      lastConnectedAt: null,
    }
    hosts.value.unshift(duplicated)
    selectedHostId.value = duplicated.id
    persist().catch(() => {})
  }

  function updateLastConnected(id) {
    const target = hosts.value.find((h) => h.id === id)
    if (target) {
      target.lastConnectedAt = Date.now()
      persist().catch(() => {})
    }
  }

  return {
    hosts,
    selectedHostId,
    searchQuery,
    selectedGroup,
    groups,
    filteredHosts,
    saveHost,
    deleteHost,
    duplicateHost,
    updateLastConnected,
  }
}
