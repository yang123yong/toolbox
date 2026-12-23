import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
function read(rel) {
  return readFileSync(join(root, rel), 'utf8')
}

test('port scan modal pauses polling when page hidden and cleans up on unmount', () => {
  const source = read('src/tools/lan-ip-scan/composables/usePortScanModal.js')
  assert.match(source, /import \{ createVisibilityGate, isPageHidden \} from '\.\.\/\.\.\/\.\.\/utils\/pageVisibility\.js'/)
  assert.match(source, /visibilityGate\.pause\(/)
  assert.match(source, /visibilityGate\.dispose\(\)/)
  assert.match(source, /onUnmounted\(\(\) => \{\s*clearPortScanPoll\(\)/)
  // 启动请求返回前若已停止/关闭/卸载，不应再建立轮询
  assert.match(source, /await RunTool\('lan-ip-scan', JSON\.stringify\(payload\)\)\s*\/\/[^\n]*\n\s*if \(token !== portScanPollToken\) return/)
})

test('web browser and http client keep tabs alive while page or request is active', () => {
  const browser = read('src/tools/web-browser/WebBrowserTool.vue')
  assert.match(browser, /useTabDiscardGuard\('web-browser', \(\) => Boolean\(navState\.currentUrl\)\)/)
  const http = read('src/tools/http-client/HTTPClientTool.vue')
  assert.match(http, /useTabDiscardGuard\('http-client', \(\) => Boolean\(runner\.running\)\)/)
})

test('sftp progress listeners are released when switching sessions or unmounting', () => {
  const source = read('src/tools/ssh-client/composables/useSFTP.js')
  assert.match(source, /onScopeDispose\(\(\) => \{/)
  assert.match(source, /releaseProgressChannel\(uploadProgressChannel\)/)
  assert.match(source, /releaseProgressChannel\(downloadProgressChannel\)/)
  assert.match(source, /for \(const channel of progressChannels\) EventsOff\(channel\)/)
})
