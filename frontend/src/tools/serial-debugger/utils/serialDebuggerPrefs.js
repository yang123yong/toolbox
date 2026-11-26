// serialDebuggerPrefs.js: serial-debugger 串口配置、收发面板偏好及发送草稿持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const SERIAL_DEBUGGER_PREFS_STORAGE_KEY = 'toolbox.serial_debugger.prefs_v1'
export const MAX_SAVED_SEND_DATA_LEN = 128 * 1024

export const VALID_DATA_BITS = new Set([5, 6, 7, 8])
export const VALID_STOP_BITS = new Set([1, 1.5, 2])
export const VALID_PARITIES = new Set(['none', 'odd', 'even', 'mark', 'space'])
export const VALID_CHECKSUMS = new Set(['none', 'modbus-crc16', 'sum8', 'xor8'])

export const DEFAULT_SERIAL_DEBUGGER_PREFS = {
  port: '',
  baudRate: 115200,
  dataBits: 8,
  stopBits: 1,
  parity: 'none',
  hexDisplay: false,
  showTimestamp: true,
  autoScroll: true,
  hexSend: false,
  appendCrlf: false,
  intervalMs: 1000,
  checksum: 'none',
  sendData: '01 03 00 00 00 02',
}

export function normalizeSerialDebuggerPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { ...DEFAULT_SERIAL_DEBUGGER_PREFS }
  }

  const rawBaud = Number(parsed.baudRate)
  const rawDataBits = Number(parsed.dataBits)
  const rawStopBits = Number(parsed.stopBits)
  const rawParity = typeof parsed.parity === 'string' ? parsed.parity.toLowerCase().trim() : ''
  const rawChecksum = typeof parsed.checksum === 'string' ? parsed.checksum.trim() : ''
  const rawInterval = Number(parsed.intervalMs)

  return {
    port: typeof parsed.port === 'string' ? parsed.port.trim() : DEFAULT_SERIAL_DEBUGGER_PREFS.port,
    baudRate: Number.isFinite(rawBaud) && rawBaud > 0 ? Math.round(rawBaud) : DEFAULT_SERIAL_DEBUGGER_PREFS.baudRate,
    dataBits: VALID_DATA_BITS.has(rawDataBits) ? rawDataBits : DEFAULT_SERIAL_DEBUGGER_PREFS.dataBits,
    stopBits: VALID_STOP_BITS.has(rawStopBits) ? rawStopBits : DEFAULT_SERIAL_DEBUGGER_PREFS.stopBits,
    parity: VALID_PARITIES.has(rawParity) ? rawParity : DEFAULT_SERIAL_DEBUGGER_PREFS.parity,
    hexDisplay: typeof parsed.hexDisplay === 'boolean' ? parsed.hexDisplay : DEFAULT_SERIAL_DEBUGGER_PREFS.hexDisplay,
    showTimestamp: typeof parsed.showTimestamp === 'boolean' ? parsed.showTimestamp : DEFAULT_SERIAL_DEBUGGER_PREFS.showTimestamp,
    autoScroll: typeof parsed.autoScroll === 'boolean' ? parsed.autoScroll : DEFAULT_SERIAL_DEBUGGER_PREFS.autoScroll,
    hexSend: typeof parsed.hexSend === 'boolean' ? parsed.hexSend : DEFAULT_SERIAL_DEBUGGER_PREFS.hexSend,
    appendCrlf: typeof parsed.appendCrlf === 'boolean' ? parsed.appendCrlf : DEFAULT_SERIAL_DEBUGGER_PREFS.appendCrlf,
    intervalMs: Number.isFinite(rawInterval)
      ? Math.min(3600000, Math.max(50, Math.round(rawInterval)))
      : DEFAULT_SERIAL_DEBUGGER_PREFS.intervalMs,
    checksum: VALID_CHECKSUMS.has(rawChecksum) ? rawChecksum : DEFAULT_SERIAL_DEBUGGER_PREFS.checksum,
    sendData: typeof parsed.sendData === 'string'
      ? parsed.sendData.slice(0, MAX_SAVED_SEND_DATA_LEN)
      : DEFAULT_SERIAL_DEBUGGER_PREFS.sendData,
  }
}

export function loadSerialDebuggerPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(SERIAL_DEBUGGER_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_SERIAL_DEBUGGER_PREFS }
    return normalizeSerialDebuggerPrefs(JSON.parse(raw))
  } catch {
    return { ...DEFAULT_SERIAL_DEBUGGER_PREFS }
  }
}

export function saveSerialDebuggerPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeSerialDebuggerPrefs({ ...loadSerialDebuggerPrefs(), ...patch })
  writeStorage('serial-debugger', SERIAL_DEBUGGER_PREFS_STORAGE_KEY, JSON.stringify(next))
}
