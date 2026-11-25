<!-- 网络与 IP 地址检测、互转与诊断工具主入口 -->
<script setup>
import ToolLayout from '@/components/ToolLayout.vue'
import {useNetIpState} from './composables/useNetIpState.js'
import NetIpToolbar from './components/NetIpToolbar.vue'
import UnifiedOutputPanel from './components/UnifiedOutputPanel.vue'
import Ipv4ConvertCard from './components/Ipv4ConvertCard.vue'
import PingTestCard from './components/PingTestCard.vue'
import DnsResolveCard from './components/DnsResolveCard.vue'
import WhoisQueryCard from './components/WhoisQueryCard.vue'
import './styles/net-ip.css'

// 页面骨架与快捷键（Ctrl+Enter 重新执行）统一由 ToolLayout 与 useNetIpState 提供
defineProps({
    tool: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits(['back', 'open-doc'])

const {
    state,
    runner,
    copied,
    copiedField,
    hasOutput,
    outputLevelClass,
    toolStatusLevel,
    toolStatusText,
    convertText,
    rerun,
    clearOutput,
    copyFieldValue,
    refreshIPConfig,
    queryMyIP,
    ipv4ToLong,
    longToIPv4,
    doPing,
    flushDNS,
    refreshLocalIPv4,
    refreshLocalIPv6,
    resolveDomain,
    lookupWhois,
    setPingPreset,
    setDomainPreset,
    setWhoisPreset,
    setIpv4Preset,
    copyOutput,
} = useNetIpState()
</script>

<template>
  <ToolLayout
      :elapsed="runner.elapsed"
      :status="toolStatusText"
      :status-level="toolStatusLevel"
      :tool="tool"
      @back="emit('back')"
      @open-doc="emit('open-doc', $event)"
      @run="rerun"
  >
    <!-- 顶部快捷操作栏：整合 ipconfig、IPv4/IPv6 列表、DNS 缓存、公网 IP 查询 -->
    <template #toolbar>
      <NetIpToolbar
        :state="state"
        @refresh-ipconfig="refreshIPConfig"
        @refresh-local-ipv4="refreshLocalIPv4"
        @refresh-local-ipv6="refreshLocalIPv6"
        @flush-dns="flushDNS"
        @query-my-ip="queryMyIP"
      />
    </template>

    <p v-if="state.error" class="tip tip-error">{{ state.error }}</p>

    <div class="netip-body">
      <!-- 左列：统一诊断输出面板 -->
      <UnifiedOutputPanel
        :output="state.output"
        :has-output="hasOutput"
        :output-level-class="outputLevelClass"
        :copied="copied"
        :copied-field="copiedField"
        @clear="clearOutput"
        @copy="copyOutput"
        @copy-field="copyFieldValue"
        @ping-value="setPingPreset"
      />

      <!-- 右列：核心交互工具区块 -->
      <section class="netip-col">
        <!-- 1. IPv4 与 Long 互转 -->
        <Ipv4ConvertCard
          :state="state"
          :convert-text="convertText"
          @convert-to-long="ipv4ToLong"
          @convert-to-ipv4="longToIPv4"
          @set-preset="setIpv4Preset"
        />

        <!-- 2. PING 网络连通性测试 -->
        <PingTestCard
          :state="state"
          @ping="doPing"
          @set-preset="setPingPreset"
        />

        <!-- 3. 通过域名获取 IP (DNS 解析) -->
        <DnsResolveCard
          :state="state"
          :copied-field="copiedField"
          @resolve="resolveDomain"
          @set-preset="setDomainPreset"
          @ping-ip="setPingPreset"
          @copy-ip="(ip) => copyFieldValue('resolved-ip', ip)"
        />

        <!-- 4. WHOIS 查询 -->
        <WhoisQueryCard
          :state="state"
          @whois="lookupWhois"
          @set-preset="setWhoisPreset"
        />
      </section>
    </div>
  </ToolLayout>
</template>
