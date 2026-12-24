// 前端「工具模块」组件登记表。
//
// 约定：key 必须与后端 tools.Info.ID 完全一致；value 为该工具对应的 Vue 页面组件。
// 新增工具时只需在这里补一行映射，侧边栏入口由后端 ListTools 自动下发。
import {defineAsyncComponent} from 'vue'

export const toolComponents = {
    'pet-care': defineAsyncComponent(() => import('./pet-care/PetCareTool.vue')),
    'json-formatter': defineAsyncComponent(() => import('./json-formatter/JSONFormatter.vue')),
    'hj212': defineAsyncComponent(() => import('./hj212/HJ212Tool.vue')),
    'net-ip': defineAsyncComponent(() => import('./net-ip/NetIPTool.vue')),
    'lan-ip-scan': defineAsyncComponent(() => import('./lan-ip-scan/LanIPScanTool.vue')),
    'sys-info': defineAsyncComponent(() => import('./sys-info/SysInfoTool.vue')),
    'timestamp-conv': defineAsyncComponent(() => import('./timestamp-conv/TimestampConvTool.vue')),
    'image-base64': defineAsyncComponent(() => import('./image-base64/ImageBase64Tool.vue')),
    'qrcode': defineAsyncComponent(() => import('./qrcode/QrcodeTool.vue')),
    'w200p-watch': defineAsyncComponent(() => import('./w200p-watch/W200PWatchTool.vue')),
    'quick-notepad': defineAsyncComponent(() => import('./quick-notepad/QuickNotepadTool.vue')),
    'static-server': defineAsyncComponent(() => import('./static-server/StaticServerTool.vue')),
    'tcp-debugger': defineAsyncComponent(() => import('./tcp-debugger/TCPDebuggerTool.vue')),
    'serial-debugger': defineAsyncComponent(() => import('./serial-debugger/SerialDebuggerTool.vue')),
    'socket-sniffer': defineAsyncComponent(() => import('./socket-sniffer/SocketSnifferTool.vue')),
    'http-client': defineAsyncComponent(() => import('./http-client/HTTPClientTool.vue')),
    'web-browser': defineAsyncComponent(() => import('./web-browser/WebBrowserTool.vue')),
    'hex-convert': defineAsyncComponent(() => import('./hex-convert/HexConvertTool.vue')),
    'hash-calc': defineAsyncComponent(() => import('./hash-calc/HashCalcTool.vue')),
    'text-diff': defineAsyncComponent(() => import('./text-diff/TextDiffTool.vue')),
    'port-inspector': defineAsyncComponent(() => import('./port-inspector/PortInspectorTool.vue')),
    'ping-trace': defineAsyncComponent(() => import('./ping-trace/PingTraceTool.vue')),
    'modbus-debugger': defineAsyncComponent(() => import('./modbus-debugger/ModbusDebuggerTool.vue')),
    'mqtt-client': defineAsyncComponent(() => import('./mqtt-client/MQTTClientTool.vue')),
    'mqtt-server': defineAsyncComponent(() => import('./mqtt-server/MQTTServerTool.vue')),
    'redis-client': defineAsyncComponent(() => import('./redis-client/RedisClientTool.vue')),
    'database-client': defineAsyncComponent(() => import('./database-client/DatabaseClientTool.vue')),
    'license-issuer': defineAsyncComponent(() => import('./license-issuer/LicenseIssuerTool.vue')),
    'ssh-client': defineAsyncComponent(() => import('./ssh-client/SSHClientTool.vue')),
    'websocket-debugger': defineAsyncComponent(() => import('./websocket-debugger/WebSocketDebuggerTool.vue')),
    'code-editor': defineAsyncComponent(() => import('./code-editor/CodeEditorTool.vue')),
    'log-viewer': defineAsyncComponent(() => import('./log-viewer/LogViewerTool.vue')),
    'archiver': defineAsyncComponent(() => import('./archiver/ArchiverTool.vue')),
    'screenshot': defineAsyncComponent(() => import('./screenshot/ScreenshotTool.vue')),
}

// resolveToolComponent 按工具 ID 解析出对应的页面组件；未登记时返回 null。
export function resolveToolComponent(id) {
    return toolComponents[id] || null
}
