// Redis 键详情与数据结构编辑 Composable：支持 6 大数据类型读写、TTL 倒计时控制、数据转换 (JSON/Hex/Base64) 与防丢失保护
import { computed, onUnmounted, reactive, ref } from 'vue'
import { createTtlCountdown } from '../utils/ttlCountdown.js'
import { useKeyDetailFormatters } from './useKeyDetailFormatters.js'

export function useKeyDetail({
  runner,
  run,
  silentRun,
  showToast,
  showConfirm,
  activeConnId,
  connForm,
  currentDB,
  openTabs,
  activeRightTabId,
  closeTab,
  refreshKeys,
  refreshDBs,
  keyList,
}) {
  // 当前选中的 Key 数据与编辑器状态
  const activeKeyName = ref('')
  const activeKeyDetail = ref(null)
  const isLoadingDetail = ref(false)
  const isSaving = ref(false)
  let detailReqSeq = 0

  // 编辑 Key 名称暂存与重命名
  const editingKeyName = ref('')
  const editTtlVal = ref(-1)
  const ttlCountdown = createTtlCountdown()

  // 按到期时间戳刷新当前 Key 的剩余 TTL，供 1s 倒计时调用（暂停/恢复后不会漂移）
  function tickTtl() {
    const detail = activeKeyDetail.value
    if (!detail || typeof detail.ttl !== 'number' || detail.ttl <= 0) return
    const remaining = ttlCountdown.remaining()
    if (remaining === null || detail.ttl === remaining) return
    detail.ttl = remaining
  }

  const {
    stringFormat,
    stringEditValue,
    jsonViewMode,
    jsonCollapsedPaths,
    stringHexView,
    stringBase64View,
    formatJsonValue,
    compactJsonValue,
    jsonValidateState,
    parsedJsonObject,
    toggleJsonPath,
    expandAllJson,
    collapseAllJson,
    formatTtl,
  } = useKeyDetailFormatters({ showToast })

  // 其它数据结构编辑状态
  const hashFilter = ref('')
  const hashFields = ref([]) // [{ field, value }]
  const newHashField = reactive({ field: '', value: '' })
  const listItems = ref([])
  const newListItem = ref('')
  const setMembers = ref([])
  const newSetMember = ref('')
  const zsetMembers = ref([])
  const newZSet = reactive({ member: '', score: 0 })
  const streamEntries = ref([])

  // 新建 Key 模态框
  const showNewKeyModal = ref(false)
  const newKeyForm = reactive({ key: '', type: 'string', ttl: -1, value: '' })

  // 清空库确认
  const showFlushModal = ref(false)
  const flushConfirmInput = ref('')

  const filteredHashFields = computed(() => {
    if (!hashFilter.value.trim()) return hashFields.value
    const kw = hashFilter.value.trim().toLowerCase()
    return hashFields.value.filter(item =>
      item.field.toLowerCase().includes(kw) || item.value.toLowerCase().includes(kw)
    )
  })

  // 将后端返回的 Key 详情写入各类型编辑器状态
  function applyKeyDetailToEditor(res) {
    if (res.type === 'string') {
      const raw = String(res.value ?? '')
      if (res.isBinary) {
        stringEditValue.value = raw
        stringFormat.value = 'Hex'
      } else {
        try {
          const parsed = JSON.parse(raw)
          stringFormat.value = 'JSON'
          stringEditValue.value = JSON.stringify(parsed, null, 2)
        } catch {
          stringFormat.value = 'Text'
          stringEditValue.value = raw
        }
      }
    } else if (res.type === 'hash') {
      const obj = res.value || {}
      hashFields.value = Object.keys(obj).map(f => ({ field: f, value: String(obj[f]) }))
    } else if (res.type === 'list') {
      listItems.value = [...(res.value || [])]
    } else if (res.type === 'set') {
      setMembers.value = [...(res.value || [])]
    } else if (res.type === 'zset') {
      zsetMembers.value = (res.value || []).map(item => ({
        member: item.member,
        score: item.score,
      }))
    } else if (res.type === 'stream') {
      streamEntries.value = res.value || []
    }
  }

  // 查看指定 Key 详情并打开 Tab (同一个连接下复用单个 Key 标签单例)
  async function selectKey(keyName) {
    if (!keyName) return
    const seq = ++detailReqSeq
    if (keyName !== activeKeyName.value) {
      // 切换 Key 时先清空旧详情，避免加载期间把旧 Key 的编辑内容误保存到新 Key
      activeKeyDetail.value = null
      ttlCountdown.reset()
    }
    activeKeyName.value = keyName
    editingKeyName.value = keyName
    isLoadingDetail.value = true

    const connLabel = connForm.name || `${connForm.host}:${connForm.port}`
    const tabId = `key_${activeConnId.value || 'default'}`
    const title = `${keyName} | ${connLabel} | DB${currentDB.value}`

    const existingTab = openTabs.value.find(t => t.type === 'key' && t.connId === activeConnId.value)
    if (existingTab) {
      existingTab.id = tabId
      existingTab.keyName = keyName
      existingTab.title = title
      activeRightTabId.value = tabId
    } else {
      openTabs.value.push({
        id: tabId,
        connId: activeConnId.value,
        type: 'key',
        title,
        keyName,
        closable: true,
      })
      activeRightTabId.value = tabId
    }

    try {
      const res = await silentRun({ action: 'get-key', key: keyName })
      if (seq !== detailReqSeq) return
      if (!res) {
        showToast(`读取 Key 详情失败: ${runner?.error || '未知错误'}`, 'error')
        return
      }
      if (res.exists) {
        activeKeyDetail.value = res
        editTtlVal.value = res.ttl
        ttlCountdown.sync(res.ttl)
        applyKeyDetailToEditor(res)
      } else {
        activeKeyDetail.value = null
        ttlCountdown.reset()
        showToast(`Key「${keyName}」已不存在或已过期`, 'warn')
        if (keyList && keyList.value) {
          keyList.value = keyList.value.filter(k => k.key !== keyName)
        }
        closeTab(tabId)
      }
    } catch (err) {
      if (seq === detailReqSeq) showToast(`读取 Key 详情失败: ${err?.message || err}`, 'error')
    } finally {
      if (seq === detailReqSeq) isLoadingDetail.value = false
    }
  }

  const isReloading = ref(false)
  let reloadTimer = null

  onUnmounted(() => {
    if (reloadTimer) {
      clearTimeout(reloadTimer)
      reloadTimer = null
    }
  })

  // 刷新当前正在查看的 Key 数据 (提供旋转动效与明确 Toast 反馈)
  async function refreshActiveKey(keyName) {
    const kName = keyName || activeKeyName.value
    if (!kName || isReloading.value || isLoadingDetail.value) return
    const seq = ++detailReqSeq
    isReloading.value = true

    try {
      const res = await silentRun({ action: 'get-key', key: kName })
      if (seq !== detailReqSeq) return
      if (!res) {
        showToast(`重新加载失败: ${runner?.error || '未知错误'}`, 'error')
        return
      }
      if (res.exists) {
        activeKeyDetail.value = res
        editTtlVal.value = res.ttl
        ttlCountdown.sync(res.ttl)
        editingKeyName.value = kName
        applyKeyDetailToEditor(res)

        const sizeStr = res.type === 'string' ? `${res.size}B` : `${res.size}项`
        const ttlStr = res.ttl === -1 ? '永久' : `${res.ttl}s`
        showToast(`已刷新「${kName}」数据 (大小: ${sizeStr}, TTL: ${ttlStr})`, 'success')
      } else {
        activeKeyDetail.value = null
        ttlCountdown.reset()
        showToast(`Key「${kName}」在服务器上已不存在或已过期`, 'warn')
        if (keyList && keyList.value) {
          keyList.value = keyList.value.filter(k => k.key !== kName)
        }
        const tabId = `key_${activeConnId.value || 'default'}`
        closeTab(tabId)
      }
    } catch (err) {
      if (seq === detailReqSeq) showToast(`重新加载失败: ${err?.message || err}`, 'error')
    } finally {
      if (reloadTimer) clearTimeout(reloadTimer)
      reloadTimer = setTimeout(() => {
        isReloading.value = false
        reloadTimer = null
      }, 400)
    }
  }

  // 保存当前 Key (带防截断保护)
  async function saveActiveKey(force = false) {
    const isForce = force === true
    if (!activeKeyDetail.value || isSaving.value) return
    if (isLoadingDetail.value) {
      showToast('Key 数据加载中，请稍候再保存', 'warn')
      return
    }

    if (activeKeyDetail.value.truncated && !isForce) {
      showConfirm({
        title: '数据截断风险警告',
        message: '该 Key 包含较多元素且未完全加载，全量覆盖保存将导致未展示的数据被永久丢失！确认强制保存吗？',
        confirmText: '强制保存',
        type: 'danger',
        onConfirm: () => saveActiveKey(true),
      })
      return
    }

    isSaving.value = true

    try {
      let payloadValue = null
      const kType = activeKeyDetail.value.type

      if (kType === 'string') {
        payloadValue = String(stringEditValue.value ?? '')
      } else if (kType === 'hash') {
        const obj = {}
        for (const item of hashFields.value) {
          if (item.field && item.field.trim()) {
            obj[item.field.trim()] = String(item.value ?? '')
          }
        }
        payloadValue = obj
      } else if (kType === 'list') {
        payloadValue = listItems.value.map(item => String(item ?? ''))
      } else if (kType === 'set') {
        payloadValue = setMembers.value.map(item => String(item ?? ''))
      } else if (kType === 'zset') {
        payloadValue = zsetMembers.value.map(item => ({
          member: String(item.member ?? ''),
          score: Number(item.score) || 0,
        }))
      }

      const res = await run({
        action: 'set-key',
        key: activeKeyName.value,
        type: kType,
        ttl: Number.isFinite(Number(editTtlVal.value)) ? Number(editTtlVal.value) : -1,
        value: payloadValue,
        force: isForce,
      }, 'Key 保存成功')

      if (res && res.success) {
        showToast('Key 数据已成功保存', 'success')
        await selectKey(activeKeyName.value)
      } else {
        const err = res?.error || runner?.error || '保存未生效，请检查网络或后端日志'
        showToast(`保存失败: ${err}`, 'error')
      }
    } catch (err) {
      showToast(`保存失败: ${err?.message || err}`, 'error')
    } finally {
      isSaving.value = false
    }
  }

  // 更新 TTL
  async function updateTtl(val) {
    if (!activeKeyName.value) return
    const nextTtl = Number(val)
    if (!Number.isFinite(nextTtl)) {
      showToast('请输入有效的 TTL 数值', 'warn')
      return
    }
    if (nextTtl === 0) {
      showToast('TTL 不能为 0（会导致 Key 立即过期），如需永久请设为 -1', 'warn')
      return
    }
    try {
      const res = await run({ action: 'set-ttl', key: activeKeyName.value, ttl: nextTtl }, 'TTL 设置成功')
      if (!res) {
        showToast(`设置 TTL 失败: ${runner?.error || '未知错误'}`, 'error')
        return
      }
      if (res.success === false) {
        showToast('设置 TTL 失败: Key 不存在或已过期', 'error')
        return
      }
      const appliedTtl = typeof res.ttl === 'number' ? res.ttl : nextTtl
      if (activeKeyDetail.value) activeKeyDetail.value.ttl = appliedTtl
      editTtlVal.value = appliedTtl
      ttlCountdown.sync(appliedTtl)
      showToast(`TTL 已更新为: ${appliedTtl < 0 ? '永久' : `${appliedTtl}s`}`, 'success')
    } catch (err) {
      showToast(`设置 TTL 失败: ${err?.message || err}`, 'error')
    }
  }

  // 重命名 Key
  async function executeRename() {
    const oldName = activeKeyName.value
    const newName = editingKeyName.value.trim()
    if (!newName || newName === oldName) return

    try {
      const res = await run({ action: 'rename-key', key: oldName, newKey: newName }, `已重命名为「${newName}」`)
      if (!res) {
        showToast(`重命名失败: ${runner?.error || '未知错误'}`, 'error')
        return
      }
      showToast(`Key 已重命名为: ${newName}`, 'success')
      if (refreshKeys) await refreshKeys(true)
      await selectKey(newName)
    } catch (err) {
      showToast(`重命名失败: ${err?.message || err}`, 'error')
    }
  }

  // 删除单个 Key
  function deleteKey(keyName) {
    if (!keyName) return
    showConfirm({
      title: '删除 Key',
      message: `确认删除 Key「${keyName}」吗？此操作不可逆。`,
      confirmText: '删除',
      type: 'danger',
      onConfirm: async () => {
        try {
          const res = await run({ action: 'del-keys', keys: [keyName] }, '删除成功')
          if (!res) {
            showToast(`删除 Key 失败: ${runner?.error || '未知错误'}`, 'error')
            return
          }
          showToast(`已成功删除 Key: ${keyName}`, 'success')
          const keyTab = openTabs.value.find(t => t.type === 'key' && t.connId === activeConnId.value)
          if (keyTab) closeTab(keyTab.id)
          if (keyList && keyList.value) {
            keyList.value = keyList.value.filter(k => k.key !== keyName)
          }
        } catch (err) {
          showToast(`删除 Key 失败: ${err?.message || err}`, 'error')
        }
      },
    })
  }

  // 新建 Key
  async function handleCreateNewKey() {
    const k = newKeyForm.key.trim()
    if (!k) {
      showToast('请输入有效的 Key 名称', 'warn')
      return
    }

    try {
      let val = newKeyForm.value
      if (newKeyForm.type === 'hash') val = {}
      else if (newKeyForm.type === 'list' || newKeyForm.type === 'set' || newKeyForm.type === 'zset') val = []

      const res = await run({
        action: 'set-key',
        key: k,
        type: newKeyForm.type,
        ttl: Number.isFinite(Number(newKeyForm.ttl)) ? Number(newKeyForm.ttl) : -1,
        value: val,
      }, '新建 Key 成功')

      if (res && res.success) {
        showToast(`Key「${k}」创建成功`, 'success')
        showNewKeyModal.value = false
        newKeyForm.key = ''
        newKeyForm.value = ''
        newKeyForm.ttl = -1
        if (refreshKeys) await refreshKeys(true)
        await selectKey(k)
      } else {
        const err = res?.error || runner?.error || '创建失败'
        showToast(`创建失败: ${err}`, 'error')
      }
    } catch (err) {
      showToast(`创建失败: ${err?.message || err}`, 'error')
    }
  }

  // 清空当前数据库 (Flush DB)
  async function executeFlushDB() {
    if (flushConfirmInput.value.trim() !== `db${currentDB.value}`) {
      showToast(`请输入 db${currentDB.value} 确认清空`, 'warn')
      return
    }

    try {
      const res = await run({ action: 'flush-db' }, `DB${currentDB.value} 已清空`)
      if (!res) {
        showToast(`清空失败: ${runner?.error || '未知错误'}`, 'error')
        return
      }
      showToast(`已清空 DB${currentDB.value} 全部数据`, 'success')
      showFlushModal.value = false
      flushConfirmInput.value = ''
      if (keyList && keyList.value) keyList.value = []
      activeKeyDetail.value = null
      activeKeyName.value = ''
      ttlCountdown.reset()
      if (refreshKeys) await refreshKeys(true)
      if (refreshDBs) await refreshDBs()
    } catch (err) {
      showToast(`清空失败: ${err?.message || err}`, 'error')
    }
  }

  return {
    activeKeyName,
    activeKeyDetail,
    isLoadingDetail,
    isSaving,
    editingKeyName,
    editTtlVal,
    stringFormat,
    stringEditValue,
    jsonViewMode,
    jsonCollapsedPaths,
    hashFilter,
    hashFields,
    newHashField,
    listItems,
    newListItem,
    setMembers,
    newSetMember,
    zsetMembers,
    newZSet,
    streamEntries,
    showNewKeyModal,
    newKeyForm,
    showFlushModal,
    flushConfirmInput,
    stringHexView,
    stringBase64View,
    formatJsonValue,
    compactJsonValue,
    jsonValidateState,
    parsedJsonObject,
    toggleJsonPath,
    expandAllJson,
    collapseAllJson,
    formatTtl,
    tickTtl,
    filteredHashFields,
    selectKey,
    refreshActiveKey,
    isReloading,
    saveActiveKey,
    updateTtl,
    executeRename,
    deleteKey,
    handleCreateNewKey,
    executeFlushDB,
  }
}
