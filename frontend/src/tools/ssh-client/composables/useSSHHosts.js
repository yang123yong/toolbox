// useSSHHosts.js: 本地保存与管理 SSH 远程主机凭据
import { computed, ref, watch } from 'vue'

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

function loadHosts() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed)) {
        return parsed
      }
    }
  } catch (e) {
    console.error('加载 SSH 主机配置失败:', e)
  }
  return DEFAULT_HOSTS
}

export function useSSHHosts() {
  const hosts = ref(loadHosts())
  const selectedHostId = ref(hosts.value[0]?.id || '')
  const searchQuery = ref('')
  const selectedGroup = ref('all') // 'all' | 具体分组名

  watch(
    hosts,
    (val) => {
      try {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(val))
      } catch (e) {
        console.error('保存 SSH 主机配置失败:', e)
      }
    },
    { deep: true }
  )

  if (typeof window !== 'undefined') {
    window.addEventListener('toolbox:data-restored', () => {
      hosts.value = loadHosts()
    })
  }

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

  function saveHost(form) {
    const now = Date.now()
    if (form.id) {
      const idx = hosts.value.findIndex((h) => h.id === form.id)
      if (idx !== -1) {
        hosts.value[idx] = {
          ...hosts.value[idx],
          ...form,
          port: Number(form.port) || 22,
          group: form.group ? form.group.trim() : '未分组',
        }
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
    hosts.value.unshift(newHost)
    selectedHostId.value = newHost.id
    return newHost
  }

  function deleteHost(id) {
    hosts.value = hosts.value.filter((h) => h.id !== id)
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
  }

  function updateLastConnected(id) {
    const target = hosts.value.find((h) => h.id === id)
    if (target) {
      target.lastConnectedAt = Date.now()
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
