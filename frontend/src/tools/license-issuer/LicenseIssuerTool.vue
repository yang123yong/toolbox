<!-- LicenseIssuerTool.vue: 授权签发工具主视图外壳组件，协调左右面板装配与全屏工具栏通信 -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
import { useLicenseIssuer } from './composables/useLicenseIssuer.js'
import IssuerFormPanel from './components/IssuerFormPanel.vue'
import IssuerResultPanel from './components/IssuerResultPanel.vue'
import './styles/license-issuer.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const {
  form,
  runner,
  issueResult,
  keygenResult,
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
} = useLicenseIssuer()
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="issuer-workspace">
      <!-- 左栏：签发参数配置表单 -->
      <IssuerFormPanel
        :form="form"
        :runner="runner"
        :keygen-result="keygenResult"
        :computed-expire-date="computedExpireDate"
        :fill-local-machine-id="fillLocalMachineId"
        :fill-wildcard="fillWildcard"
        :set-days-preset="setDaysPreset"
        :handle-issue="handleIssue"
        :handle-generate-key-pair="handleGenerateKeyPair"
        :copy="copy"
      />

      <!-- 右栏：签发成果预览与一键导出 -->
      <IssuerResultPanel
        :issue-result="issueResult"
        :highlighted-json="highlightedJson"
        :copied="copied"
        :handle-download-lic="handleDownloadLic"
        :handle-copy-lic="handleCopyLic"
        :handle-apply-to-self="handleApplyToSelf"
      />
    </div>
  </ToolLayout>
</template>
