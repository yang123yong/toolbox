// useHexNumbers.js: 16进制与大小端数值类型双向解析与转换组合式函数
import { computed, reactive, watch } from 'vue'
import { bytesToHex, encodeNumberToHexBytes, inspectHexInput } from '../utils/hexUtils.js'
import { loadHexPrefs, saveHexPrefs } from '../utils/hexPrefs.js'

export function useHexNumbers() {
  const prefs = loadHexPrefs()
  const bytesState = reactive({
    hexInput: '3F 80 00 00',
    endian: prefs.endian === 'little' ? 'little' : 'big', // 'big' | 'little'
    numInput: '1000',
    numType: prefs.numType || 'int32',
    numError: '',
    reverseHexResult: {
      hexBig: '00 00 03 E8',
      hexLit: 'E8 03 00 00',
      binBig: '00000000 00000000 00000011 11101000',
    },
  })

  // 校验并解析输入十六进制
  const hexValidation = computed(() => inspectHexInput(bytesState.hexInput))
  const parsedBytes = computed(() => hexValidation.value.bytes)

  // 翻转大小端
  function swapEndian() {
    const b = [...parsedBytes.value]
    b.reverse()
    bytesState.hexInput = bytesToHex(b, ' ', true)
  }

  // 快速填入 Hex 示例
  function setHexExample(type) {
    if (type === 'float1') {
      bytesState.hexInput = '3F 80 00 00'
      bytesState.endian = 'big'
    } else if (type === 'int1000') {
      bytesState.hexInput = '00 00 03 E8'
      bytesState.endian = 'big'
    } else if (type === 'lit4') {
      bytesState.hexInput = 'E8 03 00 00'
      bytesState.endian = 'little'
    } else if (type === 'neg100') {
      bytesState.hexInput = 'FF FF FF 9C'
      bytesState.endian = 'big'
    } else if (type === 'clear') {
      bytesState.hexInput = ''
    }
  }

  // 计算各类型数值解析结果
  const numberView = computed(() => {
    const raw = parsedBytes.value
    const n = raw.length
    if (n === 0) return null

    // 构造 Buffer 与 DataView
    const buf = new Uint8Array(raw)
    const isLittle = bytesState.endian === 'little'
    const view = new DataView(buf.buffer)

    const res = {
      byteCount: n,
      spacedHex: bytesToHex(raw, ' ', true),
      endian: bytesState.endian,
      // 8 位
      has8: n >= 1,
      int8: n >= 1 ? view.getInt8(0) : 0,
      uint8: n >= 1 ? view.getUint8(0) : 0,
      bin8: n >= 1 ? raw[0].toString(2).padStart(8, '0') : '',

      // 16 位
      has16: n >= 2,
      int16: n >= 2 ? view.getInt16(0, isLittle) : 0,
      uint16: n >= 2 ? view.getUint16(0, isLittle) : 0,
      bin16: n >= 2 ? (view.getUint16(0, false) >>> 0).toString(2).padStart(16, '0') : '',

      // 32 位
      has32: n >= 4,
      int32: n >= 4 ? view.getInt32(0, isLittle) : 0,
      uint32: n >= 4 ? view.getUint32(0, isLittle) : 0,
      float32: n >= 4 ? view.getFloat32(0, isLittle) : 0,
      bin32: n >= 4 ? (view.getUint32(0, false) >>> 0).toString(2).padStart(32, '0') : '',

      // 64 位
      has64: n >= 8,
      int64: 0n,
      uint64: 0n,
      float64: 0,
      bin64: '',

      // 文本预览
      textAscii: '',
    }

    if (n >= 8) {
      try {
        res.int64 = view.getBigInt64(0, isLittle)
        res.uint64 = view.getBigUint64(0, isLittle)
        res.float64 = view.getFloat64(0, isLittle)
        res.bin64 = view.getBigUint64(0, false).toString(2).padStart(64, '0')
      } catch (e) {
        // 忽略 BigInt 异常
      }
    }

    // 简单 ASCII 预览
    res.textAscii = raw
      .map(b => (b >= 32 && b <= 126 ? String.fromCharCode(b) : '·'))
      .join('')

    return res
  })

  // 反向换算：数值 -> Hex
  function convertNumToHex() {
    const valStr = String(bytesState.numInput ?? '').trim()
    if (!valStr) {
      bytesState.numError = ''
      bytesState.reverseHexResult = { hexBig: '', hexLit: '', binBig: '' }
      return
    }

    const res = encodeNumberToHexBytes(valStr, bytesState.numType, false)
    if (!res.ok) {
      bytesState.numError = res.error
      bytesState.reverseHexResult = { hexBig: '', hexLit: '', binBig: '' }
      return
    }

    bytesState.numError = ''
    const bigBytes = res.bytes
    const litBytes = [...bigBytes].reverse()
    bytesState.reverseHexResult = {
      hexBig: bytesToHex(bigBytes, ' ', true),
      hexLit: bytesToHex(litBytes, ' ', true),
      binBig: bigBytes.map(b => b.toString(2).padStart(8, '0')).join(' '),
    }
  }

  watch([() => bytesState.numInput, () => bytesState.numType], () => {
    convertNumToHex()
  }, { immediate: true })

  watch([() => bytesState.endian, () => bytesState.numType], ([endian, numType]) => {
    saveHexPrefs({ endian, numType })
  })

  return {
    bytesState,
    parsedBytes,
    hexValidation,
    swapEndian,
    setHexExample,
    numberView,
    convertNumToHex,
  }
}
