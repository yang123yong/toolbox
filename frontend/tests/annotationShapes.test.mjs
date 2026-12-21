import test from 'node:test'
import assert from 'node:assert/strict'
import {
  getTextFontSize,
  getStepRadius,
  distPointToSegment,
  distToEllipseBorder,
  cloneShapes,
  measureTextShapeBox,
  drawFocusOutline,
  isPointOnShapeOutline,
  getShapeBounds,
  drawShape,
} from '../src/tools/screenshot/utils/annotationShapes.js'

function createMockCtx() {
  const calls = []
  return {
    calls,
    save() { calls.push('save') },
    restore() { calls.push('restore') },
    beginPath() { calls.push('beginPath') },
    closePath() { calls.push('closePath') },
    moveTo(x, y) { calls.push(['moveTo', x, y]) },
    lineTo(x, y) { calls.push(['lineTo', x, y]) },
    stroke() { calls.push('stroke') },
    fill() { calls.push('fill') },
    arc(...args) { calls.push(['arc', ...args]) },
    strokeRect(...args) { calls.push(['strokeRect', ...args]) },
    ellipse(...args) { calls.push(['ellipse', ...args]) },
    fillText(...args) { calls.push(['fillText', ...args]) },
    setLineDash(dash) { calls.push(['setLineDash', dash]) },
    measureText(text) { return { width: String(text).length * 10 } },
    getImageData(x, y, w, h) { return { data: new Uint8ClampedArray(w * h * 4) } },
    putImageData(img, x, y) { calls.push(['putImageData', x, y]) },
  }
}

test('字体与步骤圆半径按线宽缩放', () => {
  assert.equal(getTextFontSize(2), 15)
  assert.equal(getTextFontSize(4), 18)
  assert.equal(getTextFontSize(6), 24)
  assert.equal(getTextFontSize(0), 18)
  assert.equal(getTextFontSize(undefined), 18)

  assert.equal(getStepRadius(2), 12)
  assert.equal(getStepRadius(4), 15)
  assert.equal(getStepRadius(6), 18)
  assert.equal(getStepRadius(0), 15)
  assert.equal(getStepRadius(undefined), 15)
})

test('几何距离计算覆盖线段与椭圆边界', () => {
  assert.equal(distPointToSegment(5, 0, 0, 0, 10, 0), 0)
  assert.equal(distPointToSegment(5, 3, 0, 0, 10, 0), 3)
  assert.equal(distPointToSegment(-3, 4, 0, 0, 10, 0), 5)
  assert.equal(distPointToSegment(13, 4, 0, 0, 10, 0), 5)
  assert.equal(distPointToSegment(3, 4, 0, 0, 0, 0), 5)

  assert.ok(Math.abs(distToEllipseBorder(0, 0, 0, 0, 10, 10) - 10) < 0.05)
  assert.ok(distToEllipseBorder(10, 0, 0, 0, 10, 10) < 0.05)
  assert.equal(distToEllipseBorder(3, 4, 0, 0, 0, 0), 5)
})

test('cloneShapes 深拷贝笔迹点且不修改原数组', () => {
  const shapes = [
    { type: 'rect', x1: 0, y1: 0, x2: 10, y2: 10, color: '#f00', width: 4 },
    { type: 'pen', points: [{ x: 1, y: 2 }, { x: 3, y: 4 }], color: '#0f0', width: 4 },
  ]
  const cloned = cloneShapes(shapes)
  assert.notEqual(cloned[0], shapes[0])
  assert.notEqual(cloned[1].points, shapes[1].points)
  assert.notEqual(cloned[1].points[0], shapes[1].points[0])
  cloned[0].x1 = 99
  cloned[1].points[0].x = 99
  assert.equal(shapes[0].x1, 0)
  assert.equal(shapes[1].points[0].x, 1)
})

test('measureTextShapeBox 按多行文本计算尺寸', () => {
  const ctx = createMockCtx()
  const box = measureTextShapeBox(ctx, { type: 'text', x1: 20, y1: 30, width: 4, text: 'ab\nabcd' })
  assert.equal(box.fontSize, 18)
  assert.equal(box.lineHeight, 23)
  assert.equal(box.x, 16)
  assert.equal(box.y, 28)
  assert.equal(box.width, 40 + 12)
  assert.equal(box.height, 23 * 2 + 6)
  assert.ok(ctx.calls.includes('save'))
  assert.ok(ctx.calls.includes('restore'))
})

test('getShapeBounds 与 isPointOnShapeOutline 覆盖各形状命中', () => {
  const ctx = createMockCtx()

  const rect = { type: 'rect', x1: 40, y1: 30, x2: 10, y2: 10, width: 4 }
  assert.deepEqual(getShapeBounds(ctx, rect, 100, 100), { minX: 10, minY: 10, maxX: 40, maxY: 30 })
  assert.equal(isPointOnShapeOutline(rect, 10, 20, ctx, 100, 100, 4), true)
  assert.equal(isPointOnShapeOutline(rect, 25, 20, ctx, 100, 100, 4), false)

  const arrow = { type: 'arrow', x1: 0, y1: 0, x2: 100, y2: 50, width: 4 }
  assert.deepEqual(getShapeBounds(ctx, arrow, 200, 200), { minX: 0, minY: 0, maxX: 100, maxY: 50 })
  assert.equal(isPointOnShapeOutline(arrow, 50, 25, ctx, 200, 200, 4), true)
  assert.equal(isPointOnShapeOutline(arrow, 50, 80, ctx, 200, 200, 4), false)

  const pen = { type: 'pen', points: [{ x: 0, y: 0 }, { x: 20, y: 0 }, { x: 20, y: 20 }], width: 4 }
  assert.deepEqual(getShapeBounds(ctx, pen, 100, 100), { minX: 0, minY: 0, maxX: 20, maxY: 20 })
  assert.equal(isPointOnShapeOutline(pen, 10, 2, ctx, 100, 100, 4), true)
  assert.equal(isPointOnShapeOutline(pen, 5, 15, ctx, 100, 100, 4), false)
  assert.equal(isPointOnShapeOutline({ type: 'pen', points: [], width: 4 }, 0, 0, ctx, 100, 100, 4), false)

  const step = { type: 'step', x1: 50, y1: 50, width: 4 }
  assert.deepEqual(getShapeBounds(ctx, step, 100, 100), { minX: 35, minY: 35, maxX: 65, maxY: 65 })
  assert.equal(isPointOnShapeOutline(step, 52, 52, ctx, 100, 100, 4), true)
  assert.equal(isPointOnShapeOutline(step, 90, 90, ctx, 100, 100, 4), false)

  const ellipse = { type: 'ellipse', x1: 0, y1: 0, x2: 40, y2: 20, width: 4 }
  assert.deepEqual(getShapeBounds(ctx, ellipse, 100, 100), { minX: 0, minY: 0, maxX: 40, maxY: 20 })
  assert.equal(isPointOnShapeOutline(ellipse, 20, 0, ctx, 100, 100, 4), true)
  assert.equal(isPointOnShapeOutline(ellipse, 20, 10, ctx, 100, 100, 4), false)

  const text = { type: 'text', x1: 10, y1: 10, width: 4, text: 'hi' }
  assert.equal(isPointOnShapeOutline(text, 12, 12, ctx, 100, 100, 4), true)
  assert.equal(isPointOnShapeOutline({ ...text, text: '' }, 12, 12, ctx, 100, 100, 4), false)
})

test('drawShape 与 drawFocusOutline 可绘制全部标注类型', () => {
  const ctx = createMockCtx()
  const shapes = [
    { type: 'rect', x1: 0, y1: 0, x2: 40, y2: 30, color: '#ef4444', width: 4 },
    { type: 'ellipse', x1: 0, y1: 0, x2: 40, y2: 30, color: '#ef4444', width: 4 },
    { type: 'arrow', x1: 0, y1: 0, x2: 60, y2: 20, color: '#ef4444', width: 4 },
    { type: 'pen', points: [{ x: 0, y: 0 }, { x: 5, y: 5 }], color: '#ef4444', width: 4 },
    { type: 'text', x1: 5, y1: 5, width: 4, text: 'hello\nworld', color: '#fff' },
    { type: 'step', x1: 30, y1: 30, width: 4, number: 12, color: '#ffffff' },
    { type: 'step', x1: 30, y1: 30, width: 2, number: 1, color: '#ef4444' },
    { type: 'mosaic', x1: 0, y1: 0, x2: 24, y2: 24, color: '#000', width: 4 },
    { type: 'mosaic', x1: 0, y1: 0, x2: 2, y2: 2, color: '#000', width: 4 },
  ]
  for (const shape of shapes) {
    drawShape(ctx, shape, 100, 100)
  }
  assert.ok(ctx.calls.some((c) => Array.isArray(c) && c[0] === 'putImageData' && c[1] === 0 && c[2] === 0))
  assert.ok(ctx.calls.some((c) => Array.isArray(c) && c[0] === 'fillText' && c[1] === 'hello'))
  assert.ok(ctx.calls.some((c) => Array.isArray(c) && c[0] === 'ellipse'))

  const outlineCtx = createMockCtx()
  for (const shape of shapes.slice(0, 6)) {
    drawFocusOutline(outlineCtx, shape, 100, 100, true)
    drawFocusOutline(outlineCtx, shape, 100, 100, false)
  }
  assert.ok(outlineCtx.calls.some((c) => Array.isArray(c) && c[0] === 'setLineDash'))
  assert.ok(outlineCtx.calls.some((c) => Array.isArray(c) && c[0] === 'arc'))
})
