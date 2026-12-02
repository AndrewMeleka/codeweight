import { describe, expect, it } from 'vitest'
import { buildTree, findNode, squarify } from './tree'
import type { FileSummary } from './api'

const f = (path: string, tokens: number, severity?: 'info' | 'warn' | 'error'): FileSummary => ({
  path, ext: '', tokens, lines: 1, size: 1, findings: severity ? 1 : 0, severity,
})

describe('squarify', () => {
  it('fills the rectangle exactly', () => {
    const rects = squarify([6, 6, 4, 3, 2, 2, 1].map((v) => ({ value: v, item: v })), { x: 0, y: 0, w: 6, h: 4 })
    expect(rects).toHaveLength(7)
    const area = rects.reduce((s, r) => s + r.w * r.h, 0)
    expect(area).toBeCloseTo(24)
    for (const r of rects) {
      expect(r.x).toBeGreaterThanOrEqual(-1e-9)
      expect(r.y).toBeGreaterThanOrEqual(-1e-9)
      expect(r.x + r.w).toBeLessThanOrEqual(6 + 1e-9)
      expect(r.y + r.h).toBeLessThanOrEqual(4 + 1e-9)
      expect(r.w * r.h).toBeCloseTo(r.item)
    }
  })
  it('matches the paper example first row', () => {
    const rects = squarify([6, 6, 4, 3, 2, 2, 1].map((v) => ({ value: v, item: v })), { x: 0, y: 0, w: 6, h: 4 })
    expect(rects[0]).toMatchObject({ x: 0, y: 0, w: 3, h: 2 })
    expect(rects[1]).toMatchObject({ x: 0, y: 2, w: 3, h: 2 })
  })
  it('skips zero values and empty input', () => {
    expect(squarify([{ value: 0, item: 1 }], { x: 0, y: 0, w: 1, h: 1 })).toEqual([])
    expect(squarify([], { x: 0, y: 0, w: 1, h: 1 })).toEqual([])
  })
})

describe('buildTree', () => {
  const root = buildTree([f('a/b/x.go', 10, 'warn'), f('a/y.go', 5), f('z.md', 1, 'error')], 'proj')
  it('sums tokens and files', () => {
    expect(root.tokens).toBe(16)
    expect(root.files).toBe(3)
    expect(findNode(root, 'a').tokens).toBe(15)
  })
  it('propagates worst severity', () => {
    expect(root.severity).toBe('error')
    expect(findNode(root, 'a').severity).toBe('warn')
    expect(findNode(root, 'a/b').severity).toBe('warn')
  })
  it('sorts children by tokens', () => {
    expect(root.children.map((c) => c.name)).toEqual(['a', 'z.md'])
  })
  it('falls back to root for unknown paths', () => {
    expect(findNode(root, 'nope/x')).toBe(root)
  })
})
