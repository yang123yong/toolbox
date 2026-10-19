// useRadixChecksum.js: 进制转换与工业通信校验和计算状态管理组合式函数
import { reactive } from 'vue'
import { calcCrc32, parseHexBytes } from '../utils/hexUtils.js'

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
    crc32: '85B04856',
  })

  function calculateChecksums() {
    const bytes = parseHexBytes(radixState.hex)
    if (bytes.length === 0) {
      radixState.checksum8 = '00'
      radixState.checksum16 = '0000'
      radixState.lrc = '00'
      radixState.bcc = '00'
      radixState.crc16Modbus = '0000'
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
    radixState.crc16Modbus = `${crc.toString(16).padStart(4, '0').toUpperCase()} (低前高后: ${crcLow.toString(16).padStart(2, '0').toUpperCase()} ${crcHigh.toString(16).padStart(2, '0').toUpperCase()})`
    radixState.crc32 = calcCrc32(bytes)
  }

  function updateFromDec() {
    try {
      const val = BigInt(radixState.dec.trim() || '0')
      radixState.bin = val.toString(2)
      radixState.oct = val.toString(8)
      radixState.hex = val.toString(16).toUpperCase()
      calculateChecksums()
    } catch {}
  }

  function updateFromHexRadix() {
    try {
      const clean = radixState.hex.replace(/^0x/i, '').trim() || '0'
      const val = BigInt('0x' + clean)
      radixState.dec = val.toString(10)
      radixState.bin = val.toString(2)
      radixState.oct = val.toString(8)
      calculateChecksums()
    } catch {}
  }

  function updateFromBin() {
    try {
      const clean = radixState.bin.replace(/^0b/i, '').trim() || '0'
      const val = BigInt('0b' + clean)
      radixState.dec = val.toString(10)
      radixState.oct = val.toString(8)
      radixState.hex = val.toString(16).toUpperCase()
      calculateChecksums()
    } catch {}
  }

  function updateFromOct() {
    try {
      const clean = radixState.oct.replace(/^0o/i, '').trim() || '0'
      const val = BigInt('0o' + clean)
      radixState.dec = val.toString(10)
      radixState.bin = val.toString(2)
      radixState.hex = val.toString(16).toUpperCase()
      calculateChecksums()
    } catch {}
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
