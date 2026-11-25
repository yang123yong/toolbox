<!-- TabRadixChecksum.vue: 2/8/10/16 进制联动转换与工业通信校验和计算视图组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  radixState: {
    type: Object,
    required: true,
  },
  updateFromBin: {
    type: Function,
    required: true,
  },
  updateFromOct: {
    type: Function,
    required: true,
  },
  updateFromDec: {
    type: Function,
    required: true,
  },
  updateFromHexRadix: {
    type: Function,
    required: true,
  },
  handleCopy: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="tab-content tab-radix-checksum">
    <div class="grid-layout">
      <!-- 多进制联动转换卡片 -->
      <div class="panel-card flex-1">
        <div class="card-head">
          <div class="card-title">
            <IconBase name="grid" :size="15" class="card-title-icon" />
            <span>2 / 8 / 10 / 16 进制联动转换</span>
          </div>
        </div>

        <div class="card-body">
          <div class="radix-field-row">
            <div class="radix-label"><span class="badge base">2 进制</span> BIN</div>
            <div class="radix-input-wrapper">
              <input
                v-model="radixState.bin"
                type="text"
                class="styled-input font-mono"
                placeholder="如 1100100"
                @input="updateFromBin"
              />
              <button type="button" class="btn-copy-small" @click="handleCopy(radixState.bin)">复制</button>
            </div>
          </div>

          <div class="radix-field-row">
            <div class="radix-label"><span class="badge base">8 进制</span> OCT</div>
            <div class="radix-input-wrapper">
              <input
                v-model="radixState.oct"
                type="text"
                class="styled-input font-mono"
                placeholder="如 144"
                @input="updateFromOct"
              />
              <button type="button" class="btn-copy-small" @click="handleCopy(radixState.oct)">复制</button>
            </div>
          </div>

          <div class="radix-field-row">
            <div class="radix-label"><span class="badge base highlight">10 进制</span> DEC</div>
            <div class="radix-input-wrapper">
              <input
                v-model="radixState.dec"
                type="text"
                class="styled-input font-mono highlight-border"
                placeholder="如 100"
                @input="updateFromDec"
              />
              <button type="button" class="btn-copy-small" @click="handleCopy(radixState.dec)">复制</button>
            </div>
          </div>

          <div class="radix-field-row">
            <div class="radix-label"><span class="badge base highlight">16 进制</span> HEX</div>
            <div class="radix-input-wrapper">
              <input
                v-model="radixState.hex"
                type="text"
                class="styled-input font-mono highlight-border"
                placeholder="如 64"
                @input="updateFromHexRadix"
              />
              <button type="button" class="btn-copy-small" @click="handleCopy(radixState.hex)">复制</button>
            </div>
          </div>
          <div v-if="radixState.radixError" class="inline-notice error">
            {{ radixState.radixError }}
          </div>
          <div v-else-if="radixState.hexWarning" class="inline-notice warning">
            {{ radixState.hexWarning }}
          </div>
        </div>
      </div>

      <!-- 通信协议校验和计算卡片 -->
      <div class="panel-card side-panel">
        <div class="card-head">
          <div class="card-title">
            <IconBase name="shield" :size="15" class="card-title-icon" />
            <span>协议校验和计算 (基于当前 Hex)</span>
          </div>
        </div>

        <div class="card-body">
          <div class="checksum-grid">
            <div class="ck-item">
              <div class="ck-name">8位累加和 (Checksum 8)</div>
              <div class="ck-val-row">
                <span class="ck-val font-mono">{{ radixState.checksum8 }}</span>
                <button type="button" class="btn-copy-small" @click="handleCopy(radixState.checksum8)">复制</button>
              </div>
            </div>

            <div class="ck-item">
              <div class="ck-name">16位累加和 (Checksum 16)</div>
              <div class="ck-val-row">
                <span class="ck-val font-mono">{{ radixState.checksum16 }}</span>
                <button type="button" class="btn-copy-small" @click="handleCopy(radixState.checksum16)">复制</button>
              </div>
            </div>

            <div class="ck-item">
              <div class="ck-name">LRC 校验 (Modbus ASCII)</div>
              <div class="ck-val-row">
                <span class="ck-val font-mono">{{ radixState.lrc }}</span>
                <button type="button" class="btn-copy-small" @click="handleCopy(radixState.lrc)">复制</button>
              </div>
            </div>

            <div class="ck-item">
              <div class="ck-name">BCC 异或校验 (XOR Sum)</div>
              <div class="ck-val-row">
                <span class="ck-val font-mono">{{ radixState.bcc }}</span>
                <button type="button" class="btn-copy-small" @click="handleCopy(radixState.bcc)">复制</button>
              </div>
            </div>

            <div class="ck-item span-2">
              <div class="ck-name">CRC16-Modbus (标准值 / 帧尾低前高后)</div>
              <div class="ck-val-row">
                <span class="ck-val font-mono highlight-text">{{ radixState.crc16Modbus }}</span>
                <button type="button" class="btn-copy-small" @click="handleCopy(radixState.crc16Modbus, '已复制 CRC16')">复制</button>
              </div>
              <div class="crc-sub-row">
                <span class="crc-sub-label">低字节在前: <code class="font-mono">{{ radixState.crc16ModbusBytes }}</code></span>
                <button type="button" class="btn-copy-small" @click="handleCopy(radixState.crc16ModbusBytes, '已复制低前高后字节')">复制字节</button>
              </div>
            </div>

            <div class="ck-item span-2">
              <div class="ck-name">CRC32 (IEEE 802.3)</div>
              <div class="ck-val-row">
                <span class="ck-val font-mono">{{ radixState.crc32 }}</span>
                <button type="button" class="btn-copy-small" @click="handleCopy(radixState.crc32)">复制</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
