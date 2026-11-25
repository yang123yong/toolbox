<!-- TabHexNumbers.vue: 16进制与大小端多类型数值双向解析与换算视图面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  bytesState: {
    type: Object,
    required: true,
  },
  hexValidation: {
    type: Object,
    default: () => ({ errorMessage: '', warningMessage: '' }),
  },
  numberView: {
    type: Object,
    default: null,
  },
  swapEndian: {
    type: Function,
    required: true,
  },
  setHexExample: {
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
  <div class="tab-content tab-hex-numbers">
    <div class="grid-layout">
      <!-- 左侧：Hex 输入与解析 -->
      <div class="panel-card flex-1">
        <div class="card-head">
          <div class="card-title">
            <IconBase name="search" :size="15" class="card-title-icon" />
            <span>16 进制字节序列输入</span>
          </div>
          <div class="card-actions">
            <div class="segmented-control">
              <button
                type="button"
                class="seg-btn"
                :class="{ active: bytesState.endian === 'big' }"
                @click="bytesState.endian = 'big'"
              >
                大端 (Big-Endian)
              </button>
              <button
                type="button"
                class="seg-btn"
                :class="{ active: bytesState.endian === 'little' }"
                @click="bytesState.endian = 'little'"
              >
                小端 (Little-Endian)
              </button>
            </div>
            <button type="button" class="btn-tool-action" title="反转当前输入字节序列（不改变大小端选择）" @click="swapEndian">
              <IconBase name="refresh" :size="12" />
              <span>字节翻转</span>
            </button>
          </div>
        </div>

        <div class="card-body">
          <div class="input-container">
            <textarea
              v-model="bytesState.hexInput"
              class="styled-textarea font-mono"
              rows="3"
              placeholder="输入 16 进制字符串，如 3F 80 00 00 或 00 00 80 3F、0x12345678、01 02..."
            ></textarea>
            <div v-if="hexValidation?.errorMessage" class="inline-notice error">
              {{ hexValidation.errorMessage }}
            </div>
            <div v-else-if="hexValidation?.warningMessage" class="inline-notice warning">
              {{ hexValidation.warningMessage }}
            </div>
            <div class="textarea-meta">
              <span>有效字节数：<strong>{{ numberView ? numberView.byteCount : 0 }}</strong> 字节</span>
              <div class="quick-chips">
                <span class="chip-label">快捷示例:</span>
                <button type="button" class="chip-btn" @click="setHexExample('float1')">Float 1.0</button>
                <button type="button" class="chip-btn" @click="setHexExample('int1000')">Int 1000</button>
                <button type="button" class="chip-btn" @click="setHexExample('lit4')">小端4字节</button>
                <button type="button" class="chip-btn" @click="setHexExample('neg100')">负数 -100</button>
                <button type="button" class="chip-btn clear" @click="setHexExample('clear')">清空</button>
              </div>
            </div>
          </div>

          <!-- 解析结果表格 -->
          <div v-if="numberView" class="table-container">
            <table class="data-table">
              <thead>
                <tr>
                  <th style="width: 100px">数据类型</th>
                  <th style="width: 70px">字节</th>
                  <th>数值结果（{{ bytesState.endian === 'big' ? '大端 MSB' : '小端 LSB' }}）</th>
                  <th style="width: 75px">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="numberView.has8">
                  <td><span class="badge type">Int8</span></td>
                  <td>1 字节</td>
                  <td class="font-mono text-val">{{ numberView.int8 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int8, '已复制 Int8')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has8">
                  <td><span class="badge type">UInt8</span></td>
                  <td>1 字节</td>
                  <td class="font-mono text-val">{{ numberView.uint8 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint8, '已复制 UInt8')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has16">
                  <td><span class="badge type">Int16</span></td>
                  <td>2 字节</td>
                  <td class="font-mono text-val">{{ numberView.int16 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int16, '已复制 Int16')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has16">
                  <td><span class="badge type">UInt16</span></td>
                  <td>2 字节</td>
                  <td class="font-mono text-val">{{ numberView.uint16 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint16, '已复制 UInt16')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has32">
                  <td><span class="badge type highlight">Float32</span></td>
                  <td>4 字节</td>
                  <td class="font-mono text-val highlight-val">{{ numberView.float32 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.float32, '已复制 Float32')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has32">
                  <td><span class="badge type">Int32</span></td>
                  <td>4 字节</td>
                  <td class="font-mono text-val">{{ numberView.int32 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int32, '已复制 Int32')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has32">
                  <td><span class="badge type">UInt32</span></td>
                  <td>4 字节</td>
                  <td class="font-mono text-val">{{ numberView.uint32 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint32, '已复制 UInt32')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has64">
                  <td><span class="badge type highlight">Float64</span></td>
                  <td>8 字节</td>
                  <td class="font-mono text-val highlight-val">{{ numberView.float64 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.float64, '已复制 Float64')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has64">
                  <td><span class="badge type">Int64</span></td>
                  <td>8 字节</td>
                  <td class="font-mono text-val">{{ numberView.int64 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int64, '已复制 Int64')">复制</button>
                  </td>
                </tr>
                <tr v-if="numberView.has64">
                  <td><span class="badge type">UInt64</span></td>
                  <td>8 字节</td>
                  <td class="font-mono text-val">{{ numberView.uint64 }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint64, '已复制 UInt64')">复制</button>
                  </td>
                </tr>
                <tr>
                  <td><span class="badge type">ASCII</span></td>
                  <td>-</td>
                  <td class="font-mono text-val">{{ numberView.textAscii }}</td>
                  <td>
                    <button type="button" class="btn-copy-small" @click="handleCopy(numberView.textAscii, '已复制 ASCII')">复制</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- 右侧：反向转换 数值 -> Hex -->
      <div class="panel-card side-panel">
        <div class="card-head">
          <div class="card-title">
            <IconBase name="refresh" :size="15" class="card-title-icon" />
            <span>数值反向转 Hex</span>
          </div>
        </div>

        <div class="card-body">
          <div class="form-row">
            <label>数据类型</label>
            <select v-model="bytesState.numType" class="styled-select">
              <option value="int8">Int8 (-128 ~ 127)</option>
              <option value="uint8">UInt8 (0 ~ 255)</option>
              <option value="int16">Int16 (-32768 ~ 32767)</option>
              <option value="uint16">UInt16 (0 ~ 65535)</option>
              <option value="int32">Int32 (32位整型)</option>
              <option value="uint32">UInt32 (32位无符号)</option>
              <option value="float32">Float32 (单精度浮点)</option>
              <option value="int64">Int64 (64位整型)</option>
              <option value="uint64">UInt64 (64位无符号)</option>
              <option value="float64">Float64 (双精度浮点)</option>
            </select>
          </div>

          <div class="form-row">
            <label>输入十进制数值</label>
            <input
              v-model="bytesState.numInput"
              type="text"
              class="styled-input font-mono"
              placeholder="如 1000 或 3.14159..."
            />
            <div v-if="bytesState.numError" class="inline-notice error">
              {{ bytesState.numError }}
            </div>
          </div>

          <div class="result-box">
            <div class="res-item">
              <div class="res-head">
                <span class="res-label">大端 16 进制 (Big-Endian)</span>
                <button
                  type="button"
                  class="btn-copy-small"
                  :disabled="!bytesState.reverseHexResult.hexBig"
                  @click="handleCopy(bytesState.reverseHexResult.hexBig)"
                >复制</button>
              </div>
              <div class="res-val font-mono">{{ bytesState.reverseHexResult.hexBig || '-' }}</div>
            </div>

            <div class="res-item">
              <div class="res-head">
                <span class="res-label">小端 16 进制 (Little-Endian)</span>
                <button
                  type="button"
                  class="btn-copy-small"
                  :disabled="!bytesState.reverseHexResult.hexLit"
                  @click="handleCopy(bytesState.reverseHexResult.hexLit)"
                >复制</button>
              </div>
              <div class="res-val font-mono">{{ bytesState.reverseHexResult.hexLit || '-' }}</div>
            </div>

            <div class="res-item">
              <div class="res-head">
                <span class="res-label">二进制比特 (Binary Bits)</span>
                <button
                  type="button"
                  class="btn-copy-small"
                  :disabled="!bytesState.reverseHexResult.binBig"
                  @click="handleCopy(bytesState.reverseHexResult.binBig)"
                >复制</button>
              </div>
              <div class="res-val font-mono wrap-bin">{{ bytesState.reverseHexResult.binBig || '-' }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
