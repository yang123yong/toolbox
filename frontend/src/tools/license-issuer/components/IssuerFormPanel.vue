<!-- IssuerFormPanel.vue: 授权签发工具左侧表单配置面板组件，包含被授权人、机器码、有效期与签发动作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import IssuerKeyConfig from './IssuerKeyConfig.vue'

defineProps({
  form: {
    type: Object,
    required: true,
  },
  runner: {
    type: Object,
    required: true,
  },
  keygenResult: {
    type: Object,
    default: null,
  },
  computedExpireDate: {
    type: String,
    required: true,
  },
  fillLocalMachineId: {
    type: Function,
    required: true,
  },
  fillWildcard: {
    type: Function,
    required: true,
  },
  setDaysPreset: {
    type: Function,
    required: true,
  },
  handleIssue: {
    type: Function,
    required: true,
  },
  handleGenerateKeyPair: {
    type: Function,
    required: true,
  },
  copy: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <section class="panel-section form-panel">
    <div class="section-header">
      <div class="header-icon"><IconBase name="shield" :size="16" /></div>
      <div class="header-text">
        <h3>签发参数配置</h3>
        <span class="subtext">设定被授权客户、绑定设备及有效期限</span>
      </div>
    </div>

    <form class="issuer-form" @submit.prevent="handleIssue">
      <!-- 授权主体名称 -->
      <div class="form-group">
        <label class="form-label" for="customer-name">
          <span>被授权客户 / 机构名称</span>
          <span class="required-star">*</span>
        </label>
        <input
          id="customer-name"
          v-model="form.customer"
          type="text"
          class="form-input"
          placeholder="例如：华为技术有限公司、某某研发团队"
          required
        />
      </div>

      <!-- 绑定机器码 -->
      <div class="form-group">
        <div class="label-with-actions">
          <label class="form-label" for="machine-id">
            <span>绑定机器码 (Machine ID)</span>
            <span class="required-star">*</span>
          </label>
          <div class="quick-links">
            <button
              type="button"
              class="link-btn"
              title="填入当前电脑的机器码进行测试"
              @click="fillLocalMachineId"
            >
              填入本机机器码
            </button>
            <button
              type="button"
              class="link-btn"
              title="允许该许可证在任意电脑上通用激活"
              @click="fillWildcard"
            >
              通用授权 (*)
            </button>
          </div>
        </div>
        <input
          id="machine-id"
          v-model="form.machineId"
          type="text"
          class="form-input monospace"
          placeholder="例如：TBX-C9F8-4787-7F83-80A8 或填 *"
          required
        />
        <span class="input-hint">
          填入客户电脑上的机器码（从软件顶栏或设置中复制）；若填写 <code>*</code> 则不限机器，任何设备均可激活。
        </span>
      </div>

      <!-- 授权有效期限 -->
      <div class="form-group">
        <label class="form-label">授权有效期限</label>
        <div class="radio-tab-group">
          <label class="radio-tab" :class="{ active: form.isPermanent }">
            <input v-model="form.isPermanent" type="radio" :value="true" />
            <span>永久有效 (Permanent)</span>
          </label>
          <label class="radio-tab" :class="{ active: !form.isPermanent }">
            <input v-model="form.isPermanent" type="radio" :value="false" />
            <span>指定有限天数</span>
          </label>
        </div>

        <div v-if="!form.isPermanent" class="days-input-wrapper">
          <div class="days-input-row">
            <input
              v-model.number="form.days"
              type="number"
              min="1"
              max="3650"
              class="form-input days-input"
              placeholder="有效天数"
            />
            <span class="unit-text">天</span>
            <div class="expire-preview">
              预计到期至：<strong>{{ computedExpireDate }}</strong>
            </div>
          </div>

          <!-- 快捷预设按钮 -->
          <div class="preset-buttons">
            <button type="button" class="preset-btn" @click="setDaysPreset(30)">+30天 (月度)</button>
            <button type="button" class="preset-btn" @click="setDaysPreset(90)">+90天 (季度)</button>
            <button type="button" class="preset-btn" @click="setDaysPreset(180)">+180天 (半年)</button>
            <button type="button" class="preset-btn" @click="setDaysPreset(365)">+1年 (年度)</button>
            <button type="button" class="preset-btn" @click="setDaysPreset(1095)">+3年</button>
          </div>
        </div>
      </div>

      <!-- 授权等级与版本 -->
      <div class="form-row-2">
        <div class="form-group">
          <label class="form-label" for="license-tier">授权版本等级</label>
          <select id="license-tier" v-model="form.tier" class="form-select">
            <option value="enterprise">Enterprise 企业尊享版</option>
            <option value="standard">Standard 商业标准版</option>
            <option value="pro">Professional 专业版</option>
            <option value="trial">Trial 特别试用扩展版</option>
          </select>
        </div>

        <div class="form-group">
          <label class="form-label" for="max-version">软件版本限制</label>
          <input
            id="max-version"
            v-model="form.maxVersion"
            type="text"
            class="form-input"
            placeholder="* 表示不限制软件版本"
          />
        </div>
      </div>

      <!-- 根密钥配置与状态 -->
      <IssuerKeyConfig
        :form="form"
        :keygen-result="keygenResult"
        :handle-generate-key-pair="handleGenerateKeyPair"
        :copy="copy"
      />

      <!-- 提交签发按钮 -->
      <div class="form-actions">
        <button
          type="submit"
          class="submit-btn"
          :disabled="runner.running"
        >
          <IconBase name="shield" :size="16" />
          <span>{{ runner.running ? '正在使用 Ed25519 签名...' : '立即生成并签署许可证' }}</span>
        </button>
      </div>
    </form>
  </section>
</template>
