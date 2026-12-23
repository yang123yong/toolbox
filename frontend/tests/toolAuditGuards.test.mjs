// toolAuditGuards.test.mjs: 逐工具排查回归守卫（后台标签门控、异步竞态、卸载清理与错误透传）
import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
function read(rel) {
  return readFileSync(join(root, rel), 'utf8')
}

test('全局粘贴监听仅在工具标签激活时响应', () => {
  const qrcode = read('src/tools/qrcode/QrcodeTool.vue')
  assert.match(qrcode, /useToolActive\('qrcode'\)/)
  assert.match(qrcode, /if \(!isToolActive\.value \|\| activeTab\.value !== 'decode'\) return/)

  const imageB64 = read('src/tools/image-base64/components/ImageToB64Card.vue')
  assert.match(imageB64, /useToolActive\('image-base64'\)/)
  assert.match(imageB64, /function onWindowPaste\(e\) \{\s*\/\/[^\n]*\n\s*if \(!isToolActive\.value\) return/)
})

test('哈希计算拖入文件先递增请求序号再校验大小，避免旧请求误清 loading', () => {
  const source = read('src/tools/hash-calc/composables/useHashCalcState.js')
  const fnStart = source.indexOf('async function calcDroppedFile')
  assert.ok(fnStart > 0)
  const fnBody = source.slice(fnStart, fnStart + 900)
  const seqIdx = fnBody.indexOf('const seq = ++fileReqSeq')
  const sizeIdx = fnBody.indexOf('50 * 1024 * 1024')
  assert.ok(seqIdx >= 0, 'calcDroppedFile 应递增请求序号')
  assert.ok(sizeIdx >= 0, 'calcDroppedFile 应保留 50MB 校验')
  assert.ok(seqIdx < sizeIdx, '请求序号必须在 50MB 校验前递增')
})

test('局域网扫描与端口检查轮询按工具激活状态门控', () => {
  const lan = read('src/tools/lan-ip-scan/composables/useLanScanner.js')
  assert.match(lan, /export function useLanScanner\(\{[^}]*isActive[^}]*\}\)/)
  assert.match(lan, /let activePollResume = null/)
  assert.match(lan, /watch\(isActive, \(active\) => \{/)
  assert.match(lan, /const token = \+\+pollToken/)

  const lanTool = read('src/tools/lan-ip-scan/LanIPScanTool.vue')
  assert.match(lanTool, /useToolActive\(props\.tool\?\.id \|\| 'lan-ip-scan'\)/)
  assert.match(lanTool, /\n  isActive,/)

  const port = read('src/tools/port-inspector/composables/usePortInspectorState.js')
  assert.match(port, /const active = isActive \|\| ref\(true\)/)
  assert.match(port, /watch\(active, \(act\) => \{/)

  const portTool = read('src/tools/port-inspector/PortInspectorTool.vue')
  assert.match(portTool, /useToolActive\(props\.tool\?\.id \|\| 'port-inspector'\)/)
  assert.match(portTool, /usePortInspectorState\(\{ isActive \}\)/)
})

test('内置浏览器校验 postMessage 来源，避免跨窗口消息串扰', () => {
  const browser = read('src/tools/web-browser/WebBrowserTool.vue')
  assert.match(browser, /function handleWindowMessage\(e\) \{[\s\S]*?if \(!iframeRef\.value \|\| e\.source !== iframeRef\.value\.contentWindow\) return/)
})

test('SSH 监控手动刷新保留结果且旧请求不会清空新请求状态', () => {
  const monitor = read('src/tools/ssh-client/composables/useSSHMonitor.js')
  assert.match(monitor, /let fetchSeq = 0/)
  assert.match(monitor, /function isStaleFetch\(sessionId, expectedToken\)/)
  assert.match(monitor, /startPolling\(sessionId, \{ skipInitialFetch: true \}\)/)
  assert.match(monitor, /if \(seq === fetchSeq\)/)
})

test('Redis 客户端请求序号、TTL 校验与 URI 解码安全保持接入', () => {
  const detail = read('src/tools/redis-client/composables/useKeyDetail.js')
  assert.match(detail, /let detailReqSeq = 0/)
  assert.match(detail, /ttlCountdown\.reset\(\)/)
  assert.match(detail, /res\.success === false/)

  const browser = read('src/tools/redis-client/composables/useKeyBrowser.js')
  assert.match(browser, /let scanSeq = 0/)
  assert.match(browser, /if \(seq !== scanSeq \|\| !isConnected\.value\) return/)

  const tool = read('src/tools/redis-client/RedisClientTool.vue')
  assert.match(tool, /let isUnmounted = false/)
  assert.match(tool, /isUnmounted = true/)

  const helpers = read('src/tools/redis-client/utils/redisHelpers.js')
  assert.match(helpers, /function decodeUriPartSafe\(value\)/)
})

test('系统信息自动刷新仅在工具标签激活时运行，切回立即补拉', () => {
  const source = read('src/tools/sys-info/composables/useSysInfo.js')
  assert.match(source, /useToolActive\('sys-info'\)/)
  assert.match(source, /if \(!autoRefresh\.value \|\| unmounted \|\| !isActive\.value\) return/)
  assert.match(source, /watch\(isActive, \(active\) => \{[\s\S]*?if \(autoRefresh\.value\) fetchSysInfo\(\{ silent: true \}\)/)
})

test('截图延迟倒计时使用绝对截止时间且取消时结束挂起 Promise', () => {
  const source = read('src/tools/screenshot/composables/useScreenshot.js')
  assert.match(source, /let countdownCancel = null/)
  assert.match(source, /const deadline = Date\.now\(\) \+ totalSec \* 1000/)
  assert.match(source, /countdownCancel = \(\) => finish\(false\)/)
  assert.match(source, /const remainingMs = deadline - Date\.now\(\)/)
  assert.ok(!source.includes('countdown.value -= 1'), '倒计时不应逐秒递减')

  const tool = read('src/tools/screenshot/ScreenshotTool.vue')
  assert.match(tool, /let isUnmounted = false/)
  assert.match(tool, /await window\.go\?\.main\?\.App\?\.GetScreenshotHotkeyStatus\?\.\(\)\s*\n\s*if \(isUnmounted\) return/)
  assert.match(tool, /isUnmounted = true/)
})

test('桌宠与宠物小窝卸载后不残留定时器与全局监听', () => {
  const pet = read('src/pet/components/Pet.vue')
  assert.match(pet, /let isUnmounted = false/)
  assert.match(pet, /if \(isUnmounted\) return/)
  assert.match(pet, /redrawTimers\.forEach\(\(timer\) => clearTimeout\(timer\)\)/)

  const chat = read('src/pet/composables/usePetAIChat.js')
  assert.match(chat, /let copyToastTimer = null/)
  assert.match(chat, /if \(copyToastTimer\) clearTimeout\(copyToastTimer\)/)

  const character = read('src/pet/components/PetCharacter.vue')
  assert.match(character, /onUnmounted\(\(\) => \{[\s\S]*?removeEventListener\('mousemove', onWindowMouseMove\)/)
  assert.match(character, /clearTimeout\(clickTimer\)/)
})
