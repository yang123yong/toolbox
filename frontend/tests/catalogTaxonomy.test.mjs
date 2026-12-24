// catalogTaxonomy.test.mjs: 校验浏览器预览兜底分类与工具清单和 8 类分类方案保持一致
import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import {fileURLToPath} from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const source = fs.readFileSync(path.join(root, 'src/composables/useCatalog.js'), 'utf8')

function extractBlock(name) {
    const start = source.indexOf(`const ${name} = [`)
    assert.ok(start >= 0, `未找到 ${name}`)
    const end = source.indexOf('\n]', start)
    assert.ok(end > start, `${name} 结束标记缺失`)
    return source.slice(start, end)
}

test('兜底分类与后端 8 类方案一致', () => {
    const block = extractBlock('FALLBACK_CATEGORIES')
    const names = [...block.matchAll(/name: '([^']+)'/g)].map((m) => m[1])
    assert.deepEqual(names, [
        '转换与编码',
        '安全与校验',
        '文本与文件',
        '网络工具',
        '通信调试',
        '协议解析',
        '服务与数据',
        '系统与桌面',
        '未分类',
    ])
    assert.ok(!/isDesktop:\s*true/.test(block), '分类不应再标记为桌面特有')
})

test('兜底工具清单覆盖 34 个工具且分类分布符合约束', () => {
    const block = extractBlock('FALLBACK_TOOLS')
    const entries = [...block.matchAll(/\{id: '([^']+)',[^\n]*?category: '([^']+)'/g)]
        .map((m) => ({id: m[1], category: m[2]}))
    assert.equal(entries.length, 34)
    assert.equal(new Set(entries.map((entry) => entry.id)).size, 34)

    const counts = {}
    for (const {category} of entries) {
        counts[category] = (counts[category] || 0) + 1
    }
    assert.equal(Object.keys(counts).length, 8)
    for (const [key, count] of Object.entries(counts)) {
        assert.notEqual(key, 'misc', '不应存在未分类的兜底工具')
        assert.ok(count >= 2 && count <= 7, `分类 ${key} 数量 ${count} 超出 2-7 约束`)
    }
})
