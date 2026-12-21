// 截图标注纯绘制与几何命中工具：形状边界、文字测量、高亮框与各类型 Canvas 绘制
import { computeArrowHead, normalizeRectCoords } from './screenshotPrefs.js'

export function getTextFontSize(strokeWidth) {
  return Math.max(15, (Number(strokeWidth) || 4) * 3 + 6)
}

export function getStepRadius(strokeWidth) {
  const w = Number(strokeWidth) || 4
  if (w <= 2) return 12
  if (w <= 4) return 15
  return 18
}

export function distPointToSegment(px, py, x1, y1, x2, y2) {
  const dx = x2 - x1
  const dy = y2 - y1
  const lenSq = dx * dx + dy * dy
  if (lenSq <= 0.0001) {
    return Math.hypot(px - x1, py - y1)
  }
  const t = Math.max(0, Math.min(1, ((px - x1) * dx + (py - y1) * dy) / lenSq))
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy))
}

export function distToEllipseBorder(px, py, cx, cy, rx, ry) {
  if (rx <= 0.5 || ry <= 0.5) {
    return Math.hypot(px - cx, py - cy)
  }
  const steps = 40
  let minD = Infinity
  let prevX = cx + rx
  let prevY = cy
  for (let i = 1; i <= steps; i++) {
    const a = (i / steps) * Math.PI * 2
    const nx = cx + rx * Math.cos(a)
    const ny = cy + ry * Math.sin(a)
    const d = distPointToSegment(px, py, prevX, prevY, nx, ny)
    if (d < minD) minD = d
    prevX = nx
    prevY = ny
  }
  return minD
}

export function cloneShapes(list) {
  return list.map((s) => (Array.isArray(s.points) ? { ...s, points: s.points.map((p) => ({ ...p })) } : { ...s }))
}

export function measureTextShapeBox(ctx, shape) {
  const fontSize = getTextFontSize(shape.width)
  const lineHeight = Math.round(fontSize * 1.3)
  const lines = String(shape.text || '').split('\n')
  ctx.save()
  ctx.font = `600 ${fontSize}px "Segoe UI", "Microsoft YaHei", sans-serif`
  let maxW = 24
  for (const line of lines) {
    const m = ctx.measureText(line || ' ')
    if (m.width > maxW) maxW = m.width
  }
  ctx.restore()
  return {
    x: shape.x1 - 4,
    y: shape.y1 - 2,
    width: Math.ceil(maxW) + 12,
    height: Math.max(lineHeight, lines.length * lineHeight) + 6,
    fontSize,
    lineHeight,
  }
}

export function drawFocusOutline(ctx, shape, maxW, maxH, isSelected) {
  ctx.save()
  ctx.strokeStyle = isSelected ? 'rgba(59, 130, 246, 0.96)' : 'rgba(56, 189, 248, 0.92)'
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'

  if (shape.type === 'text') {
    const box = measureTextShapeBox(ctx, shape)
    ctx.lineWidth = isSelected ? 2 : 1.5
    ctx.setLineDash([4, 3])
    ctx.strokeRect(box.x, box.y, box.width, box.height)
    ctx.restore()
    return
  }

  if (shape.type === 'step') {
    const rad = getStepRadius(shape.width) + 4
    ctx.lineWidth = isSelected ? 2.5 : 2
    if (isSelected) ctx.setLineDash([4, 3])
    ctx.beginPath()
    ctx.arc(shape.x1, shape.y1, rad, 0, Math.PI * 2)
    ctx.stroke()
    ctx.restore()
    return
  }

  ctx.lineWidth = (Number(shape.width) || 4) + (isSelected ? 6 : 5)
  ctx.globalAlpha = isSelected ? 0.65 : 0.5
  if (shape.type === 'rect' || shape.type === 'mosaic') {
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    ctx.strokeRect(r.x, r.y, r.width, r.height)
  } else if (shape.type === 'ellipse') {
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    ctx.beginPath()
    ctx.ellipse(r.x + r.width / 2, r.y + r.height / 2, r.width / 2, r.height / 2, 0, 0, Math.PI * 2)
    ctx.stroke()
  } else if (shape.type === 'arrow') {
    ctx.beginPath()
    ctx.moveTo(shape.x1, shape.y1)
    ctx.lineTo(shape.x2, shape.y2)
    ctx.stroke()
  } else if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length > 0) {
    ctx.beginPath()
    ctx.moveTo(shape.points[0].x, shape.points[0].y)
    for (let i = 1; i < shape.points.length; i++) {
      ctx.lineTo(shape.points[i].x, shape.points[i].y)
    }
    ctx.stroke()
  }
  ctx.restore()
}

export function isPointOnShapeOutline(shape, x, y, ctx, maxW, maxH, baseTol) {
  const tol = baseTol + (Number(shape.width) || 4) * 0.5
  if (shape.type === 'text') {
    if (!shape.text) return false
    const box = measureTextShapeBox(ctx, shape)
    return x >= box.x && x <= box.x + box.width && y >= box.y && y <= box.y + box.height
  }
  if (shape.type === 'step') {
    return Math.hypot(x - shape.x1, y - shape.y1) <= getStepRadius(shape.width) + baseTol
  }
  if (shape.type === 'rect' || shape.type === 'mosaic') {
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    const dTop = distPointToSegment(x, y, r.x, r.y, r.x + r.width, r.y)
    const dBot = distPointToSegment(x, y, r.x, r.y + r.height, r.x + r.width, r.y + r.height)
    const dLeft = distPointToSegment(x, y, r.x, r.y, r.x, r.y + r.height)
    const dRight = distPointToSegment(x, y, r.x + r.width, r.y, r.x + r.width, r.y + r.height)
    return Math.min(dTop, dBot, dLeft, dRight) <= tol
  }
  if (shape.type === 'ellipse') {
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    return distToEllipseBorder(x, y, r.x + r.width / 2, r.y + r.height / 2, r.width / 2, r.height / 2) <= tol
  }
  if (shape.type === 'arrow') {
    if (distPointToSegment(x, y, shape.x1, shape.y1, shape.x2, shape.y2) <= tol) {
      return true
    }
    const head = computeArrowHead(shape.x1, shape.y1, shape.x2, shape.y2, Math.max(12, shape.width * 3.5))
    const d1 = distPointToSegment(x, y, shape.x2, shape.y2, head.left.x, head.left.y)
    const d2 = distPointToSegment(x, y, shape.x2, shape.y2, head.right.x, head.right.y)
    return Math.min(d1, d2) <= tol
  }
  if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length >= 2) {
    let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity
    for (const p of shape.points) {
      if (p.x < minX) minX = p.x
      if (p.y < minY) minY = p.y
      if (p.x > maxX) maxX = p.x
      if (p.y > maxY) maxY = p.y
    }
    if (x < minX - tol || x > maxX + tol || y < minY - tol || y > maxY + tol) {
      return false
    }
    for (let i = 1; i < shape.points.length; i++) {
      const a = shape.points[i - 1]
      const b = shape.points[i]
      if (distPointToSegment(x, y, a.x, a.y, b.x, b.y) <= tol) {
        return true
      }
    }
  }
  return false
}

export function getShapeBounds(ctx, shape, maxW, maxH) {
  if (shape.type === 'text') {
    const b = measureTextShapeBox(ctx, shape)
    return { minX: b.x, minY: b.y, maxX: b.x + b.width, maxY: b.y + b.height }
  }
  if (shape.type === 'step') {
    const rad = getStepRadius(shape.width)
    return { minX: shape.x1 - rad, minY: shape.y1 - rad, maxX: shape.x1 + rad, maxY: shape.y1 + rad }
  }
  if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length > 0) {
    let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity
    for (const p of shape.points) {
      if (p.x < minX) minX = p.x
      if (p.y < minY) minY = p.y
      if (p.x > maxX) maxX = p.x
      if (p.y > maxY) maxY = p.y
    }
    return { minX, minY, maxX, maxY }
  }
  if (shape.type === 'arrow') {
    return {
      minX: Math.min(shape.x1, shape.x2),
      minY: Math.min(shape.y1, shape.y2),
      maxX: Math.max(shape.x1, shape.x2),
      maxY: Math.max(shape.y1, shape.y2),
    }
  }
  const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
  return { minX: r.x, minY: r.y, maxX: r.x + r.width, maxY: r.y + r.height }
}

export function drawShape(ctx, shape, maxW, maxH) {
  ctx.save()
  ctx.strokeStyle = shape.color
  ctx.fillStyle = shape.color
  ctx.lineWidth = shape.width
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'

  if (shape.type === 'rect') {
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    ctx.strokeRect(r.x, r.y, r.width, r.height)
  } else if (shape.type === 'ellipse') {
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    ctx.beginPath()
    ctx.ellipse(r.x + r.width / 2, r.y + r.height / 2, r.width / 2, r.height / 2, 0, 0, Math.PI * 2)
    ctx.stroke()
  } else if (shape.type === 'arrow') {
    ctx.beginPath()
    ctx.moveTo(shape.x1, shape.y1)
    ctx.lineTo(shape.x2, shape.y2)
    ctx.stroke()
    const head = computeArrowHead(shape.x1, shape.y1, shape.x2, shape.y2, Math.max(12, shape.width * 3.5))
    ctx.beginPath()
    ctx.moveTo(shape.x2, shape.y2)
    ctx.lineTo(head.left.x, head.left.y)
    ctx.lineTo(head.right.x, head.right.y)
    ctx.closePath()
    ctx.fill()
  } else if (shape.type === 'pen' && Array.isArray(shape.points) && shape.points.length > 0) {
    ctx.beginPath()
    ctx.moveTo(shape.points[0].x, shape.points[0].y)
    for (let i = 1; i < shape.points.length; i++) {
      ctx.lineTo(shape.points[i].x, shape.points[i].y)
    }
    ctx.stroke()
  } else if (shape.type === 'mosaic') {
    const r = normalizeRectCoords(shape.x1, shape.y1, shape.x2, shape.y2, maxW, maxH)
    if (r.width >= 4 && r.height >= 4) {
      const block = Math.max(8, shape.width * 3)
      const imgData = ctx.getImageData(r.x, r.y, r.width, r.height)
      const d = imgData.data
      for (let py = 0; py < r.height; py += block) {
        for (let px = 0; px < r.width; px += block) {
          const sampleX = Math.min(r.width - 1, px + Math.floor(block / 2))
          const sampleY = Math.min(r.height - 1, py + Math.floor(block / 2))
          const sIdx = (sampleY * r.width + sampleX) * 4
          const rr = d[sIdx]
          const gg = d[sIdx + 1]
          const bb = d[sIdx + 2]
          const aa = d[sIdx + 3]
          const endY = Math.min(r.height, py + block)
          const endX = Math.min(r.width, px + block)
          for (let yy = py; yy < endY; yy++) {
            for (let xx = px; xx < endX; xx++) {
              const idx = (yy * r.width + xx) * 4
              d[idx] = rr
              d[idx + 1] = gg
              d[idx + 2] = bb
              d[idx + 3] = aa
            }
          }
        }
      }
      ctx.putImageData(imgData, r.x, r.y)
    }
  } else if (shape.type === 'text' && shape.text) {
    const fontSize = getTextFontSize(shape.width)
    const lineHeight = Math.round(fontSize * 1.3)
    ctx.font = `600 ${fontSize}px "Segoe UI", "Microsoft YaHei", sans-serif`
    ctx.textBaseline = 'top'
    ctx.shadowColor = 'rgba(0,0,0,0.45)'
    ctx.shadowBlur = 3
    const lines = String(shape.text).split('\n')
    lines.forEach((line, idx) => {
      ctx.fillText(line, shape.x1, shape.y1 + idx * lineHeight)
    })
  } else if (shape.type === 'step') {
    const rad = getStepRadius(shape.width)
    const isWhiteFill = String(shape.color || '').toLowerCase() === '#ffffff'
    ctx.shadowColor = 'rgba(0,0,0,0.35)'
    ctx.shadowBlur = 4
    ctx.beginPath()
    ctx.arc(shape.x1, shape.y1, rad, 0, Math.PI * 2)
    ctx.fill()
    ctx.shadowBlur = 0
    ctx.lineWidth = 2
    ctx.strokeStyle = isWhiteFill ? '#0f172a' : '#ffffff'
    ctx.stroke()

    const label = String(shape.number ?? 1)
    const numFont = label.length >= 2 ? Math.round(rad * 0.96) : Math.round(rad * 1.15)
    ctx.font = `700 ${numFont}px "Segoe UI", "Microsoft YaHei", sans-serif`
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillStyle = isWhiteFill ? '#0f172a' : '#ffffff'
    ctx.fillText(label, shape.x1, shape.y1 + 0.5)
  }

  ctx.restore()
}
