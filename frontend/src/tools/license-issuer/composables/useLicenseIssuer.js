// useLicenseIssuer.js: 授权许可签发工具状态管理、密钥配对、Ed25519签名与文件导出组合式函数
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { useLicense } from '@/composables/useLicense.js'
import {
  formatLocalExpireDate,
  loadLicenseIssuerPrefs,
  saveLicenseIssuerPrefs,
} from '../utils/licenseIssuerPrefs.js'

export function useLicenseIssuer() {
  const { state: runner, run, silentRun } = useToolRunner('license-issuer')
  const { copied, copy } = useClipboard()
  const { showToast } = useToast()
  const { loadLicenseStatus } = useLicense()

  const prefs = loadLicenseIssuerPrefs()

  // 表单状态（内置密钥由桌面后端实时下发，非敏感表单配置持久化至 toolbox.db）
  const form = reactive({
    customer: '某某企业客户',
    machineId: '*',
    isPermanent: prefs.isPermanent,
    days: prefs.days,
    tier: prefs.tier,
    maxVersion: prefs.maxVersion,
    showAdvanced: false,
    keyMode: prefs.keyMode, // 'builtin' | 'custom'
    builtinPublicKey: '',
    builtinPrivateKey: '',
    customPrivateKey: '',
  })

  watch(
    () => [form.tier, form.isPermanent, form.days, form.maxVersion, form.keyMode],
    ([tier, isPermanent, days, maxVersion, keyMode]) => {
      saveLicenseIssuerPrefs({ tier, isPermanent, days, maxVersion, keyMode })
    }
  )

  // 生成结果
  const issueResult = ref(null)
  const keygenResult = ref(null)
  const localMachineId = ref('')

  // 计算预计到期日期（严格按本地时区日历）
  const computedExpireDate = computed(() => {
    if (form.isPermanent) return '永久有效 (Permanent)'
    return formatLocalExpireDate(form.days)
  })

  // 许可证代码高亮渲染
  const highlightedJson = computed(() => {
    if (!issueResult.value?.rawJson) return ''
    const json = issueResult.value.rawJson
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
    return json.replace(
      /("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)/g,
      (match) => {
        let cls = 'json-number'
        if (/^"/.test(match)) {
          cls = /:$/.test(match) ? 'json-key' : 'json-string'
        } else if (/true|false/.test(match)) {
          cls = 'json-boolean'
        } else if (/null/.test(match)) {
          cls = 'json-null'
        }
        return `<span class="${cls}">${match}</span>`
      }
    )
  })

  // 挂载时获取内置公私钥与本机机器码
  onMounted(async () => {
    const res = await silentRun({ action: 'get-builtin-key' })
    if (res) {
      if (res.machineId) localMachineId.value = res.machineId
      if (res.publicKey) form.builtinPublicKey = res.publicKey
      if (res.privateKey) form.builtinPrivateKey = res.privateKey
      return
    }
    const machineRes = await silentRun({ action: 'get-current-machine' })
    if (machineRes?.machineId) {
      localMachineId.value = machineRes.machineId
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
    const customPriv = form.customPrivateKey.trim()
    if (form.keyMode === 'custom' && !customPriv) {
      form.showAdvanced = true
      const msg = '自定义私钥模式下，请先输入或生成 Ed25519 私钥'
      runner.status = 'error'
      runner.statusText = msg
      showToast(msg, 'warn')
      return
    }

    if (!form.isPermanent && (!Number.isFinite(Number(form.days)) || Number(form.days) <= 0)) {
      const msg = '有效天数必须为大于 0 的整数'
      runner.status = 'error'
      runner.statusText = msg
      showToast(msg, 'warn')
      return
    }

    const payload = {
      action: 'issue',
      customer: form.customer.trim() || '商业授权用户',
      machineId: form.machineId.trim() || '*',
      isPermanent: form.isPermanent,
      days: Number(form.days) || 365,
      tier: form.tier,
      maxVersion: form.maxVersion.trim() || '*',
      keyMode: form.keyMode,
      privateKey: form.keyMode === 'builtin' ? '' : customPriv,
    }

    const res = await run(payload, '许可证签发成功')
    if (res) {
      issueResult.value = res
      showToast('许可证签发成功！', 'success')
    } else {
      showToast(runner.error || '许可证签发失败', 'error')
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
    } else {
      showToast(runner.error || '生成密钥对失败', 'error')
    }
  }

  // 复制授权代码
  function handleCopyLic() {
    if (!issueResult.value?.rawJson) return
    copy(issueResult.value.rawJson, '授权文件代码已复制到剪贴板')
  }

  // 下载保存 .lic 文件（优先原生系统对话框，失败或无桌面后端时降级为浏览器下载）
  async function handleDownloadLic() {
    if (!issueResult.value?.rawJson) return

    const defaultName = `${(form.customer || 'license').replace(/[\s\\/:*?"<>|]+/g, '_')}.lic`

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
    } catch {
      showToast('下载文件失败，请尝试复制授权代码', 'error')
    }
  }

  // 一键应用并激活当前本机
  async function handleApplyToSelf() {
    if (!issueResult.value?.rawJson) return
    if (issueResult.value.signedByCustom) {
      showToast('自定义私钥签发的许可证无法直接激活内置客户端，请切换为官方主私钥重新签发', 'warn')
      return
    }

    const res = await silentRun({
      action: 'apply-to-self',
      licContent: issueResult.value.rawJson,
    })
    if (!res) {
      showToast(runner.error || '本机激活失败，请检查签名与机器码是否匹配', 'error')
      return
    }
    await loadLicenseStatus()
    showToast('已成功将生成的许可证应用并激活当前本机！', 'success')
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
