// useWatchBuilder.js: W200P 腕表各指令（电量、报警、定位、健康、文字）构建状态管理
import { reactive, ref } from 'vue'

export const MSG_OPTIONS = [
  { value: 'F9', label: '0xF9 电量与计步上传 (上行)' },
  { value: '02', label: '0x02 报警数据上传 (上行)' },
  { value: 'B5', label: '0xB5 SOS 紧急报警 (上行)' },
  { value: '03', label: '0x03 GPS 位置上传 (上行)' },
  { value: '32', label: '0x32 健康数据上传 (上行)' },
  { value: 'C3', label: '0xC3 充电状态上传 (上行)' },
  { value: 'FF', label: '0xFF 服务器时间同步回复 (下行)' },
  { value: '28', label: '0x28 文字消息下发 (下行)' },
  { value: 'CE', label: '0xCE 综合设置指令 (下行)' },
]

export function useWatchBuilder(callTool) {
  const build = reactive({
    msgType: 'F9',
    // F9 电量计步
    batType: 1,
    batVolt: 3,
    signalType: 0,
    signalStrength: 100,
    otherType: 0,
    stepNum: 1172,
    timestamp: 0,
    // 02 报警
    warnBitfield: 16384, // 跌落
    // 03 GPS
    lon: 113.914233,
    lat: 22.58461,
    northSouth: 'N',
    eastWest: 'E',
    gpsStatus: 'A',
    // 32 健康
    bpHigh: 116,
    bpLow: 81,
    hrs: 83,
    spo2: 98,
    wristTemp: 33.1,
    bodyTemp: 36.5,
    healthBat: 4,
    healthSig: 100,
    // C3 充电
    chargeStatus: 0,
    // FF 时间同步
    calibTime: '2026-09-15 17:20:00',
    // 28 文字
    seqId: 3,
    textContent: 'hello,world',
    // CE 综合
    ceType: 2,
    ceValid: 0,
    ceBody: '0300000500',
  })

  const builtResult = ref(null)

  async function doBuild() {
    builtResult.value = await callTool('build', { build: { ...build } })
  }

  return {
    build,
    builtResult,
    msgOptions: MSG_OPTIONS,
    doBuild,
  }
}
