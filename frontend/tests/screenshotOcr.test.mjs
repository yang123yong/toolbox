// screenshotOcr.test.mjs: 静态校验截图 OCR 面板的发送到联动与行数展示
import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import {fileURLToPath} from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const toolSource = fs.readFileSync(path.join(root, 'src/tools/screenshot/ScreenshotTool.vue'), 'utf8')

test('截图 OCR 面板支持发送到文本对比与随手记', () => {
    assert.ok(toolSource.includes("import SendToMenu from '@/components/SendToMenu.vue'"))
    assert.ok(toolSource.includes("import { sendToTool } from '@/composables/useToolLink.js'"))
    assert.ok(toolSource.includes("id: 'text-diff'"))
    assert.ok(toolSource.includes("id: 'quick-notepad'"))
    assert.ok(toolSource.includes("sendToTool(toolId, text, { label: '截图 OCR' })"))
    assert.ok(toolSource.includes('<SendToMenu'))
    assert.ok(toolSource.includes('@select="handleSendOCRTo"'))
})

test('截图 OCR 面板徽标展示识别行数', () => {
    assert.ok(toolSource.includes('ocrMeta.lineCount'))
})
