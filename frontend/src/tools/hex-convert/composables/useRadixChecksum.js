// useRadixChecksum.js: 进制转换与工业通信校验和计算状态管理组合式函数
import { reactive } from 'vue'
import { calcCrc32, inspectHexInput } from '../utils/hexUtils.js'

export function useRadixChecksum() {
  const radixState = reactive({
    bin: '1100100',
    oct: '144',
    dec: '100',
    hex: '64',
    checksum8: '64',
    checksum16: '0064',
    lrc: '9C',
    bcc: '64',
    crc16Modbus: '6942',
    crc16ModbusBytes: '42 69',
    crc32: '85B04856',
    radixError: '',
    hexWarning: '',
  })

  function calculateChecksums() {
    const info = inspectHexInput(radixState.hex)
    radixState.hexWarning = info.errorMessage || info.warningMessage
    const bytes = info.bytes
    if (bytes.length === 0) {
      radixState.checksum8 = '00'
      radixState.checksum16 = '0000'
      radixState.lrc = '00'
      radixState.bcc = '00'
      radixState.crc16Modbus = '0000'
      radixState.crc16ModbusBytes = '00 00'
      radixState.crc32 = '00000000'
      return
    }

    let sum8 = 0
    let sum16 = 0
    let bcc = 0
    for (let i = 0; i < bytes.length; i++) {
      const b = bytes[i]
      sum8 = (sum8 + b) & 0xff
      sum16 = (sum16 + b) & 0xffff
      bcc ^= b
    }
    const lrc = (((~sum8) + 1) & 0xff)

    // CRC16-Modbus (A001)
    let crc = 0xffff
    for (let i = 0; i < bytes.length; i++) {
      crc ^= bytes[i]
      for (let j = 0; j < 8; j++) {
        if ((crc & 1) !== 0) {
          crc = (crc >>> 1) ^ 0xa001
        } else {
          crc >>>= 1
        }
      }
    }
    const crcLow = crc & 0xff
    const crcHigh = (crc >>> 8) & 0xff

    radixState.checksum8 = sum8.toString(16).padStart(2, '0').toUpperCase()
    radixState.checksum16 = sum16.toString(16).padStart(4, '0').toUpperCase()
    radixState.lrc = lrc.toString(16).padStart(2, '0').toUpperCase()
    radixState.bcc = bcc.toString(16).padStart(2, '0').toUpperCase()
    radixState.crc16Modbus = crc.toString(16).padStart(4, '0').toUpperCase()
    radixState.crc16ModbusBytes = `${crcLow.toString(16).padStart(2, '0').toUpperCase()} ${crcHigh.toString(16).padStart(2, '0').toUpperCase()}`
    radixState.crc32 = calcCrc32(bytes)
  }

  function updateFromDec() {
    const raw = radixState.dec.trim()
    if (!raw) {
      radixState.radixError = ''
      radixState.bin = '0'
      radixState.oct = '0'
      radixState.hex = '0'
      calculateChecksums()
      return
    }
    if (!/^\d+$/.test(raw)) {
      radixState.radixError = '十进制仅支持非负数字 0~9'
      return
    }
    const val = BigInt(raw)
    radixState.radixError = ''
    radixState.bin = val.toString(2)
    radixState.oct = val.toString(8)
    radixState.hex = val.toString(16).toUpperCase()
    calculateChecksums()
  }

  function updateFromHexRadix() {
    const clean = radixState.hex.replace(/^0x/i, '').replace(/[\s_]/g, '').trim()
    if (!clean) {
      radixState.radixError = ''
      radixState.dec = '0'
      radixState.bin = '0'
      radixState.oct = '0'
      calculateChecksums()
      return
    }
    if (!/^[0-9a-fA-F]+$/.test(clean)) {
      radixState.radixError = '十六进制仅支持 0~9 与 A~F'
      calculateChecksums()
      return
    }
    const val = BigInt('0x' + clean)
    radixState.radixError = ''
    radixState.dec = val.toString(10)
    radixState.bin = val.toString(2)
    radixState.oct = val.toString(8)
    calculateChecksums()
  }

  function updateFromBin() {
    const clean = radixState.bin.replace(/^0b/i, '').replace(/[\s_]/g, '').trim()
    if (!clean) {
      radixState.radixError = ''
      radixState.dec = '0'
      radixState.oct = '0'
      radixState.hex = '0'
      calculateChecksums()
      return
    }
    if (!/^[01]+$/.test(clean)) {
      radixState.radixError = '二进制仅支持数字 0 与 1'
      return
    }
    const val = BigInt('0b' + clean)
    radixState.radixError = ''
    radixState.dec = val.toString(10)
    radixState.oct = val.toString(8)
    radixState.hex = val.toString(16).toUpperCase()
    calculateChecksums()
  }

  function updateFromOct() {
    const clean = radixState.oct.replace(/^0o/i, '').replace(/[\s_]/g, '').trim()
    if (!clean) {
      radixState.radixError = ''
      radixState.dec = '0'
      radixState.bin = '0'
      radixState.hex = '0'
      calculateChecksums()
      return
    }
    if (!/^[0-7]+$/.test(clean)) {
      radixState.radixError = '八进制仅支持数字 0~7'
      return
    }
    const val = BigInt('0o' + clean)
    radixState.radixError = ''
    radixState.dec = val.toString(10)
    radixState.bin = val.toString(2)
    radixState.hex = val.toString(16).toUpperCase()
    calculateChecksums()
  }

  return {
    radixState,
    calculateChecksums,
    updateFromDec,
    updateFromHexRadix,
    updateFromBin,
    updateFromOct,
  }
}
