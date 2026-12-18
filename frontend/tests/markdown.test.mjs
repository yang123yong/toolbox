import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { marked } from 'marked'
import { sanitizeMarkdownHtml, escapeHtmlText } from '../src/utils/markdown.js'

test('sanitizeMarkdownHtml removes paired dangerous elements with their content', () => {
  const cases = [
    '<p>前</p><script>alert(1)</script><p>后</p>',
    '<p>前</p><SCRIPT type="text/javascript">alert(1)</SCRIPT><p>后</p>',
    '<style>body { background: url(javascript:alert(1)) }</style><p>正文</p>',
    '<iframe src="https://evil.example"></iframe><p>正文</p>',
    '<object data="x"></object><embed src="x">',
    '<svg onload="alert(1)"><circle r="10"/></svg><p>正文</p>',
    '<math><mtext><script>alert(1)</script></mtext></math><p>正文</p>',
  ]
  for (const input of cases) {
    const out = sanitizeMarkdownHtml(input)
    assert.doesNotMatch(out, /<\s*(script|style|iframe|object|embed|svg|math)\b/i, `未移除危险标签: ${out}`)
    assert.doesNotMatch(out, /alert\(1\)/, `危险内容残留: ${out}`)
  }
})

test('sanitizeMarkdownHtml removes stray or unclosed dangerous tags', () => {
  assert.equal(sanitizeMarkdownHtml('<p>a</p><iframe src="x"/>'), '<p>a</p>')
  assert.doesNotMatch(sanitizeMarkdownHtml('<script>alert(1)'), /<\s*script/i)
  assert.doesNotMatch(sanitizeMarkdownHtml('<img src="x" / >'), /onerror/i)
})

test('sanitizeMarkdownHtml strips event handler attributes in all quoting styles', () => {
  const cases = [
    ['<img src="x" onerror="alert(1)">', 'onerror'],
    ["<img src='x' onerror='alert(1)'>", 'onerror'],
    ['<img src=x onerror=alert(1)>', 'onerror'],
    ['<div onclick="steal()">点我</div>', 'onclick'],
    ['<body onload=alert(1)>', 'onload'],
    ['<iframe srcdoc="<script>alert(1)</script>"></iframe>', 'srcdoc'],
  ]
  for (const [input, attr] of cases) {
    const out = sanitizeMarkdownHtml(input)
    assert.doesNotMatch(out, new RegExp(`\\b${attr}\\b`, 'i'), `未移除属性 ${attr}: ${out}`)
  }
})

test('sanitizeMarkdownHtml neutralizes dangerous URL schemes and keeps safe URLs', () => {
  const blocked = [
    '<a href="javascript:alert(1)">x</a>',
    "<a href='javascript:alert(1)'>x</a>",
    '<a href=javascript:alert(1)>x</a>',
    '<a href="JaVaScRiPt:alert(1)">x</a>',
    '<a href="java&#115;cript:alert(1)">x</a>',
    '<a href="vbscript:msgbox(1)">x</a>',
    '<a href="data:text/html,<script>alert(1)</script>">x</a>',
    '<img src="data:image/svg+xml;base64,PHN2Zz4=">',
    '<form action="javascript:alert(1)"><button>x</button></form>',
  ]
  for (const input of blocked) {
    const out = sanitizeMarkdownHtml(input)
    assert.doesNotMatch(out, /(href|src|action)\s*=\s*["']?\s*(javascript|vbscript|data:text\/html|data:image\/svg)/i, `未中和危险链接: ${out}`)
  }

  assert.match(sanitizeMarkdownHtml('<a href="https://example.com/path?q=1">链接</a>'), /href="https:\/\/example\.com\/path\?q=1"/)
  assert.match(sanitizeMarkdownHtml('<img src="data:image/png;base64,AAAA" alt="图">'), /src="data:image\/png;base64,AAAA"/)
  assert.match(sanitizeMarkdownHtml('<a href="#section-1">锚点</a>'), /href="#section-1"/)
})

test('sanitizeMarkdownHtml preserves pet think cards and notepad task checkboxes', () => {
  const thinkCard = '<details class="pet-think-card" open><summary class="pet-think-summary"><span>💭</span><span>深度思考过程</span></summary><div class="pet-think-content">\n\n先分析问题\n\n</div></details>'
  assert.equal(sanitizeMarkdownHtml(thinkCard), thinkCard)

  const checkbox = '<input checked="" disabled="" type="checkbox"> 任务'
  assert.equal(sanitizeMarkdownHtml(checkbox), checkbox)
})

test('escapeHtmlText escapes raw HTML into plain text', () => {
  assert.equal(
    escapeHtmlText('<img src=x onerror="alert(1)">&\''),
    '&lt;img src=x onerror=&quot;alert(1)&quot;&gt;&amp;&#39;'
  )
  assert.equal(escapeHtmlText(null), '')
})

test('marked output with embedded raw HTML is neutralized before v-html', () => {
  const aiText = [
    '**结论**：这是一段正常回复。',
    '',
    '<img src=x onerror="alert(1)">',
    '',
    '<script>fetch("https://evil.example")</script>',
    '',
    '[恶意链接](javascript:alert(1))',
    '',
    '[正常链接](https://example.com)',
  ].join('\n')
  const html = sanitizeMarkdownHtml(marked.parse(aiText))
  assert.doesNotMatch(html, /onerror/i)
  assert.doesNotMatch(html, /<script/i)
  assert.doesNotMatch(html, /javascript:/i)
  assert.match(html, /<strong>结论<\/strong>/)
  assert.match(html, /href="https:\/\/example\.com"/)
})

test('DocViewerModal sanitizes marked output before v-html', () => {
  const source = readFileSync(new URL('../src/components/DocViewerModal.vue', import.meta.url), 'utf8')
  assert.match(source, /sanitizeMarkdownHtml\(marked\.parse\(/, 'DocViewerModal 应使用 sanitizeMarkdownHtml 净化 marked 输出')
  assert.doesNotMatch(source, /renderedHtml\.value\s*=\s*marked\.parse\(/, 'DocViewerModal 不应把 marked.parse 结果直接交给 v-html')
})
