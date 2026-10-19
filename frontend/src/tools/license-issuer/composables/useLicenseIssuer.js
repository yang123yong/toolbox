// useLicenseIssuer.js: 授权许可签发工具状态管理、密钥配对、Ed25519签名与文件导出组合式函数
import { computed, onMounted, reactive, ref } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { useLicense } from '@/composables/useLicense.js'

export function useLicenseIssuer() {
  const { state: runner, run, silentRun } = useToolRunner('license-issuer')
  const { copied, copy } = useClipboard()
  const { showToast } = useToast()
  const { loadLicenseStatus } = useLicense()

  // 表单状态
  const form = reactive({
    customer: '某某企业客户',
    machineId: '*',
    isPermanent: true,
    days: 365,
    tier: 'enterprise',
    maxVersion: '*',
    showAdvanced: false,
    keyMode: 'builtin', // 'builtin' | 'custom'
    builtinPublicKey: 'bRvVZb/9v8QhG2Yac8sm+Vu8VoqDSiwKvvi1iXYwf7M=',
    builtinPrivateKey: '8nULY6vtmxxgRtBIVS7mPZzTbc+xf1JRLyp8Zmfj+uVtG9Vlv/2/xCEbZhpzyyb5W7xWioNKLAq++LWJdjB/sw==',
    customPrivateKey: '',
  })

  // 生成结果
  const issueResult = ref(null)
  const keygenResult = ref(null)
  const localMachineId = ref('')

  // 计算预计到期日期
  const computedExpireDate = computed(() => {
    if (form.isPermanent) return '永久有效 (Permanent)'
    const d = new Date()
    d.setDate(d.getDate() + Number(form.days || 365))
    return d.toISOString().split('T')[0]
  })

  // 许可证代码高亮渲染
  const highlightedJson = computed(() => {
    if (!issueResult.value?.rawJson) return ''
    const json = issueResult.value.rawJson
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
    return json.replace(/("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)/g, (match) => {
      let cls = 'json-number'
      if (/^"/.test(match)) {
        if (/:$/.test(match)) {
          cls = 'json-key'
        } else {
          cls = 'json-string'
        }
      } else if (/true|false/.test(match)) {
        cls = 'json-boolean'
      } else if (/null/.test(match)) {
        cls = 'json-null'
      }
      return `<span class="${cls}">${match}</span>`
    })
  })

  // 挂载时获取内置公私钥与本机机器码
  onMounted(async () => {
    try {
      const res = await silentRun({ action: 'get-builtin-key' })
      if (res) {
        if (res.machineId) localMachineId.value = res.machineId
        if (res.publicKey) form.builtinPublicKey = res.publicKey
        if (res.privateKey) form.builtinPrivateKey = res.privateKey
      }
    } catch (e) {
      try {
        const res = await silentRun({ action: 'get-current-machine' })
        if (res?.machineId) localMachineId.value = res.machineId
      } catch (_) {}
    }
  })

  function fillLocalMachineId() {
    if (localMachineId.value) {
      form.machineId = localMachineId.value
      showToast('已填入本机机器码', 'info')
    } else {
      showToast('未能读取到本机机器码', 'warn')
    }
  }

  function fillWildcard() {
    form.machineId = '*'
    showToast('已设为通用授权 (*)', 'info')
  }

  function setDaysPreset(days) {
    form.isPermanent = false
    form.days = days
  }

  // 签发许可证
  async function handleIssue() {
    const signingKey = form.keyMode === 'builtin'
      ? '' // 留空则后端自动使用内置配对官方主私钥
      : form.customPrivateKey.trim()

    const payload = {
      action: 'issue',
      customer: form.customer.trim() || '商业授权用户',
      machineId: form.machineId.trim() || '*',
      isPermanent: form.isPermanent,
      days: Number(form.days) || 365,
      tier: form.tier,
      maxVersion: form.maxVersion.trim() || '*',
      privateKey: signingKey,
    }

    const res = await run(payload)
    if (res) {
      issueResult.value = res
      showToast('许可证签发成功！', 'success')
    }
  }

  // 生成密钥对
  async function handleGenerateKeyPair() {
    const res = await silentRun({ action: 'keygen' })
    if (res) {
      keygenResult.value = res
      form.customPrivateKey = res.privateKey
      form.keyMode = 'custom'
      showToast('全新 Ed25519 密钥对已生成', 'success')
    }
  }

  // 复制授权代码
  function handleCopyLic() {
    if (!issueResult.value?.rawJson) return
    copy(issueResult.value.rawJson)
    showToast('授权文件代码已复制到剪贴板', 'success')
  }

  // 下载保存 .lic 文件
  async function handleDownloadLic() {
    if (!issueResult.value?.rawJson) return

    const defaultName = `${(form.customer || 'license').replace(/[\s\\/:*?"<>|]+/g, '_')}.lic`

    try {
      // 优先尝试调用后端原生系统保存文件对话框
      const res = await silentRun({
        action: 'save-file',
        licContent: issueResult.value.rawJson,
        fileName: defaultName,
      })

      if (res?.cancelled) {
        return
      }

      if (res?.path) {
        showToast(`已成功保存至: ${res.fileName}`, 'success')
        return
      }
    } catch (e) {
      // 降级为浏览器 Blob 下载
    }

    // 浏览器原生下载兜底
    try {
      const blob = new Blob([issueResult.value.rawJson], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = defaultName
      a.click()
      URL.revokeObjectURL(url)
      showToast(`已下载 ${defaultName}`, 'success')
    } catch (err) {
      showToast('下载文件失败，请尝试复制授权代码', 'error')
    }
  }

  // 一键应用并激活当前本机
  async function handleApplyToSelf() {
    if (!issueResult.value?.rawJson) return
    try {
      await silentRun({
        action: 'apply-to-self',
        licContent: issueResult.value.rawJson,
      })
      await loadLicenseStatus()
      showToast('已成功将生成的许可证应用并激活当前本机！', 'success')
    } catch (e) {
      showToast(`激活失败: ${e?.message || e}`, 'error')
    }
  }

  return {
    form,
    runner,
    issueResult,
    keygenResult,
    localMachineId,
    computedExpireDate,
    highlightedJson,
    copied,
    copy,
    fillLocalMachineId,
    fillWildcard,
    setDaysPreset,
    handleIssue,
    handleGenerateKeyPair,
    handleCopyLic,
    handleDownloadLic,
    handleApplyToSelf,
  }
}
