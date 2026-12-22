import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import {
  buildQrFileName,
  buildQrRenderOptions,
  isSupportedImageFile,
  normalizeHexColor,
  normalizeQrEcc,
  normalizeQrMargin,
  normalizeQrSize,
} from '../src/tools/qrcode/utils/qrHelpers.js'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..')
const read = (relativePath) => fs.readFileSync(path.join(root, relativePath), 'utf8')

test('buildQrRenderOptions 归一化尺寸、边距、纠错等级与颜色', () => {
  assert.deepEqual(buildQrRenderOptions({}), {
    width: 320,
    margin: 2,
    errorCorrectionLevel: 'M',
    color: { dark: '#000000', light: '#ffffff' },
  })

  assert.deepEqual(
    buildQrRenderOptions({
      size: 9999,
      margin: -3,
      errorCorrectionLevel: 'h',
      dark: '#ABCDEF',
      light: 'not-a-color',
    }),
    {
      width: 1024,
      margin: 0,
      errorCorrectionLevel: 'H',
      color: { dark: '#abcdef', light: '#ffffff' },
    }
  )

  assert.equal(normalizeQrSize('abc'), 320)
  assert.equal(normalizeQrSize(1), 120)
  assert.equal(normalizeQrMargin('abc'), 2)
  assert.equal(normalizeQrMargin(99), 10)
  assert.equal(normalizeQrEcc('x'), 'M')
  assert.equal(normalizeHexColor('#12abEF', '#000000'), '#12abef')
  assert.equal(normalizeHexColor('#12345', '#000000'), '#000000')
})

test('isSupportedImageFile 按 MIME 或扩展名判断', () => {
  assert.equal(isSupportedImageFile({ type: 'image/png', name: 'a.bin' }), true)
  assert.equal(isSupportedImageFile({ type: '', name: 'photo.JPG' }), true)
  assert.equal(isSupportedImageFile({ type: '', name: 'notes.txt' }), false)
  assert.equal(isSupportedImageFile(null), false)
})

test('buildQrFileName 生成带时间戳的 PNG 文件名', () => {
  const name = buildQrFileName(new Date(2026, 11, 22, 9, 5, 7))
  assert.equal(name, 'qrcode-20261222-090507.png')
})

test('二维码工具已完成后端注册、前端映射、文档与图标登记', () => {
  const builtinSource = read('internal/tools/builtin/builtin.go')
  assert.match(builtinSource, /toolbox\/internal\/tools\/builtin\/qrcode/)
  assert.match(builtinSource, /r\.Register\(qrcode\.New\(\)\)/)

  const indexSource = read('frontend/src/tools/index.js')
  assert.match(indexSource, /'qrcode': defineAsyncComponent\(\(\) => import\('\.\/qrcode\/QrcodeTool\.vue'\)\)/)

  const readme = read('README.md')
  assert.match(readme, /\| `qrcode` \| \[二维码工具使用说明\.md\]\(docs\/二维码工具使用说明\.md\) \|/)
  assert.ok(fs.existsSync(path.join(root, 'docs', '二维码工具使用说明.md')))

  const iconSource = read('frontend/src/components/IconBase.vue')
  assert.match(iconSource, /qrcode:\s*\[/)
})
