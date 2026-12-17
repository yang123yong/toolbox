import test from 'node:test'
import assert from 'node:assert/strict'
import { formatThinkTags, renderChatMarkdown } from '../src/pet/utils/petChatMarkdown.js'

test('formatThinkTags strips think content when thinking is disabled', () => {
  const out = formatThinkTags('<think>内部推理</think>正文回答', { enableThinking: false })
  assert.equal(out, '正文回答')
  assert.doesNotMatch(out, /内部推理/)
})

test('formatThinkTags renders collapsible card when thinking is enabled', () => {
  const out = formatThinkTags('<think>先想一想</think>最终答案', { enableThinking: true })
  assert.match(out, /<details class="pet-think-card" open>/)
  assert.match(out, /先想一想/)
  assert.match(out, /最终答案/)
})

test('formatThinkTags handles streaming unclosed think tag', () => {
  const empty = formatThinkTags('<think>', { enableThinking: true, isTyping: true })
  assert.match(empty, /思考中\.\.\./)

  const closed = formatThinkTags('<think>正在分析', { enableThinking: true, isTyping: true })
  assert.match(closed, /深度思考过程/)
  assert.match(closed, /正在分析/)
})

test('renderChatMarkdown sanitizes AI output and keeps typing cursor', () => {
  const html = renderChatMarkdown('**你好** <img src=x onerror=alert(1)>', { enableThinking: false, isTyping: true })
  assert.doesNotMatch(html, /onerror/i)
  assert.match(html, /<span class="typing-cursor">▌<\/span>/)
  assert.match(html, /<strong>你好<\/strong>/)
})

test('renderChatMarkdown returns empty or cursor for blank input', () => {
  assert.equal(renderChatMarkdown('', { isTyping: false }), '')
  assert.equal(renderChatMarkdown('', { isTyping: true }), '<span class="typing-cursor">▌</span>')
})
