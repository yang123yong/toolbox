<!-- WatchBuilderPanel.vue: 腕表指令构建工作区（指令参数表单、生成 Hex/Base64 结果与复制） -->
<script setup>
defineProps({
  loading: {
    type: Boolean,
    default: false,
  },
  build: {
    type: Object,
    required: true,
  },
  msgOptions: {
    type: Array,
    default: () => [],
  },
  builtResult: {
    type: Object,
    default: null,
  },
  copiedKey: {
    type: String,
    default: '',
  },
})

defineEmits(['build', 'copy'])
</script>

<template>
  <div class="panel">
    <div class="tool-toolbar">
      <button :disabled="loading" type="button" @click="$emit('build')">构建 Hex 报文</button>
    </div>

    <div class="form-grid">
      <label class="full">
        <span>选择指令类型 (MsgID)</span>
        <select v-model="build.msgType">
          <option v-for="opt in msgOptions" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </option>
        </select>
      </label>

      <!-- F9 电量计步 -->
      <template v-if="build.msgType === 'F9'">
        <label>
          <span>电量类型 (batType)</span>
          <select v-model.number="build.batType">
            <option :value="0">0: 4级制</option>
            <option :value="1">1: 5级制</option>
            <option :value="2">2: 百分比</option>
            <option :value="3">3: 电压值</option>
          </select>
        </label>
        <label>
          <span>电量数值 (batVolt)</span>
          <input v-model.number="build.batVolt" type="number" />
        </label>
        <label>
          <span>信号类型 (signalType)</span>
          <select v-model.number="build.signalType">
            <option :value="0">0: 百分比</option>
            <option :value="1">1: 5级制</option>
            <option :value="2">2: CSQ值</option>
          </select>
        </label>
        <label>
          <span>信号强度 (signalStrength)</span>
          <input v-model.number="build.signalStrength" type="number" />
        </label>
        <label>
          <span>扩展/计步类型 (otherType)</span>
          <select v-model.number="build.otherType">
            <option :value="0">0: 全量记步</option>
            <option :value="1">1: 增量记步</option>
            <option :value="2">2: 震动</option>
          </select>
        </label>
        <label>
          <span>计步步数 (stepNum)</span>
          <input v-model.number="build.stepNum" type="number" />
        </label>
      </template>

      <!-- 02 报警 -->
      <template v-if="build.msgType === '02'">
        <label class="full">
          <span>报警掩码值 (Warn Bitfield)</span>
          <select v-model.number="build.warnBitfield">
            <option :value="16384">16384 (0x4000) - 跌落报警</option>
            <option :value="256">256 (0x0100) - 设备佩戴</option>
            <option :value="128">128 (0x0080) - SOS 取消</option>
            <option :value="16">16 (0x0010) - 摘掉设备 (脱落)</option>
            <option :value="4">4 (0x0004) - 关机</option>
            <option :value="2">2 (0x0002) - SOS 报警</option>
            <option :value="1">1 (0x0001) - 低电量</option>
          </select>
        </label>
      </template>

      <!-- 03 GPS -->
      <template v-if="build.msgType === '03'">
        <label>
          <span>经度 (Longitude double)</span>
          <input v-model.number="build.lon" type="number" step="0.000001" />
        </label>
        <label>
          <span>纬度 (Latitude double)</span>
          <input v-model.number="build.lat" type="number" step="0.000001" />
        </label>
        <label>
          <span>南北纬</span>
          <select v-model="build.northSouth">
            <option value="N">N (北纬)</option>
            <option value="S">S (南纬)</option>
          </select>
        </label>
        <label>
          <span>东西经</span>
          <select v-model="build.eastWest">
            <option value="E">E (东经)</option>
            <option value="W">W (西经)</option>
          </select>
        </label>
        <label>
          <span>定位状态</span>
          <select v-model="build.gpsStatus">
            <option value="A">A (有效定位)</option>
            <option value="V">V (无效定位)</option>
          </select>
        </label>
      </template>

      <!-- 32 健康数据 -->
      <template v-if="build.msgType === '32'">
        <label>
          <span>收缩压 (高压)</span>
          <input v-model.number="build.bpHigh" type="number" />
        </label>
        <label>
          <span>舒张压 (低压)</span>
          <input v-model.number="build.bpLow" type="number" />
        </label>
        <label>
          <span>心率 (bpm)</span>
          <input v-model.number="build.hrs" type="number" />
        </label>
        <label>
          <span>血氧 (SpO2 %)</span>
          <input v-model.number="build.spo2" type="number" />
        </label>
        <label>
          <span>腕温 (℃)</span>
          <input v-model.number="build.wristTemp" type="number" step="0.1" />
        </label>
        <label>
          <span>体温 (℃)</span>
          <input v-model.number="build.bodyTemp" type="number" step="0.1" />
        </label>
        <label>
          <span>计步步数</span>
          <input v-model.number="build.stepNum" type="number" />
        </label>
        <label>
          <span>电量级别</span>
          <input v-model.number="build.healthBat" type="number" />
        </label>
        <label>
          <span>信号强度 (%)</span>
          <input v-model.number="build.healthSig" type="number" />
        </label>
      </template>

      <!-- C3 充电状态 -->
      <template v-if="build.msgType === 'C3'">
        <label class="full">
          <span>充电状态 (chargeStatus)</span>
          <select v-model.number="build.chargeStatus">
            <option :value="0">0: 开始充电</option>
            <option :value="1">1: 结束充电</option>
            <option :value="2">2: 已充满</option>
          </select>
        </label>
      </template>

      <!-- FF 时间同步下发 -->
      <template v-if="build.msgType === 'FF'">
        <label class="full">
          <span>下发校准时间 (YYYY-MM-DD HH:mm:ss)</span>
          <input v-model="build.calibTime" placeholder="例如: 2026-09-15 17:20:00" />
        </label>
      </template>

      <!-- 28 文字消息下发 -->
      <template v-if="build.msgType === '28'">
        <label>
          <span>序列号 SeqID (u32)</span>
          <input v-model.number="build.seqId" type="number" />
        </label>
        <label class="full">
          <span>文本内容 (自动转 GB2312 编码下发)</span>
          <input v-model="build.textContent" placeholder="输入要下发给手环的文本消息" />
        </label>
      </template>

      <!-- CE 综合设置 -->
      <template v-if="build.msgType === 'CE'">
        <label>
          <span>设置功能类型 (ceType)</span>
          <select v-model.number="build.ceType">
            <option :value="1">1: 定位功能</option>
            <option :value="2">2: 健康采样</option>
            <option :value="7">7: 跌落报警开关</option>
          </select>
        </label>
        <label>
          <span>有效性 (ceValid)</span>
          <select v-model.number="build.ceValid">
            <option :value="0">0: 一直有效</option>
            <option :value="1">1: 此次生效</option>
            <option :value="2">2: 关闭</option>
          </select>
        </label>
        <label class="full">
          <span>扩展 Hex 正文 (ceBody)</span>
          <input v-model="build.ceBody" placeholder="例如: 0300000500" />
        </label>
      </template>

      <label v-if="build.msgType !== 'FF'" class="full">
        <span>自定义 UTC 时间戳 (填 0 表示取当前时间)</span>
        <input v-model.number="build.timestamp" type="number" />
      </label>
    </div>

    <!-- 构建结果展示 -->
    <template v-if="builtResult">
      <div class="kv-grid" style="margin-top: 16px">
        <div class="kv-item">
          <span class="kv-label">指令名称</span>
          <span class="kv-value">{{ builtResult.msgName }}</span>
        </div>
        <div class="kv-item">
          <span class="kv-label">MsgID</span>
          <span class="kv-value mono">0x{{ builtResult.msgId }}</span>
        </div>
        <div class="kv-item">
          <span class="kv-label">校验和 (Checksum)</span>
          <span class="kv-value mono">0x{{ builtResult.checksumHex }}</span>
        </div>
      </div>

      <div class="sub-title block-head">
        <span>生成的连贯 Hex 报文</span>
        <button class="ghost small" type="button" @click="$emit('copy', builtResult.hexRaw, 'builtRaw')">
          {{ copiedKey === 'builtRaw' ? '已复制' : '复制' }}
        </button>
      </div>
      <pre class="mono-box">{{ builtResult.hexRaw }}</pre>

      <div class="sub-title block-head">
        <span>带空格格式化 Hex 报文</span>
        <button
          class="ghost small"
          type="button"
          @click="$emit('copy', builtResult.hexFormatted, 'builtFmt')"
        >
          {{ copiedKey === 'builtFmt' ? '已复制' : '复制' }}
        </button>
      </div>
      <pre class="mono-box">{{ builtResult.hexFormatted }}</pre>

      <div class="sub-title block-head">
        <span>生成的 Base64 编码报文</span>
        <button
          class="ghost small"
          type="button"
          @click="$emit('copy', builtResult.base64, 'builtB64')"
        >
          {{ copiedKey === 'builtB64' ? '已复制' : '复制 Base64' }}
        </button>
      </div>
      <pre class="mono-box">{{ builtResult.base64 }}</pre>
    </template>
  </div>
</template>
