import { severityRank, type FileSummary, type Severity } from './api'

export interface Node {
  name: string
  path: string // '' for root
  tokens: number
  files: number
  severity?: Severity // worst in subtree
  file?: FileSummary // leaf
  children: Node[]
}

/** Builds a folder tree from file paths, with token sums and worst severity. */
export function buildTree(files: FileSummary[], rootName: string): Node {
  const root: Node = { name: rootName, path: '', tokens: 0, files: 0, children: [] }
  const dirs = new Map<string, Node>([['', root]])
  for (const f of files) {
    const parts = f.path.split('/')
    let parent = root
    for (let i = 0; i < parts.length - 1; i++) {
      const p = parts.slice(0, i + 1).join('/')
      let d = dirs.get(p)
      if (!d) {
        d = { name: parts[i], path: p, tokens: 0, files: 0, children: [] }
        dirs.set(p, d)
        parent.children.push(d)
      }
      parent = d
    }
    parent.children.push({ name: parts[parts.length - 1], path: f.path, tokens: f.tokens, files: 1, severity: f.severity, file: f, children: [] })
  }
  const sum = (n: Node): void => {
    if (n.file) return
    n.tokens = 0
    n.files = 0
    for (const c of n.children) {
      sum(c)
      n.tokens += c.tokens
      n.files += c.files
      if (severityRank(c.severity) > severityRank(n.severity)) n.severity = c.severity
    }
    n.children.sort((a, b) => b.tokens - a.tokens || a.name.localeCompare(b.name))
  }
  sum(root)
  return root
}

/** Finds the node at path ('' = root); falls back to root. */
export function findNode(root: Node, path: string): Node {
  if (!path) return root
  let cur = root
  for (const part of path.split('/')) {
    const next = cur.children.find((c) => c.name === part && !c.file)
    if (!next) return root
    cur = next
  }
  return cur
}

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

/**
 * Squarified treemap layout (Bruls, Huizing, van Wijk 2000). Items with a
 * value <= 0 are omitted. Returns rectangles in input order of the kept items
 * sorted by value descending.
 */
export function squarify<T>(items: { value: number; item: T }[], rect: Rect): (Rect & { item: T })[] {
  const kept = items.filter((i) => i.value > 0).sort((a, b) => b.value - a.value)
  const total = kept.reduce((s, i) => s + i.value, 0)
  const out: (Rect & { item: T })[] = []
  if (total <= 0 || rect.w <= 0 || rect.h <= 0) return out
  const scale = (rect.w * rect.h) / total
  const areas = kept.map((i) => i.value * scale)
  let { x, y, w, h } = rect

  const worst = (sum: number, min: number, max: number, side: number) =>
    Math.max((side * side * max) / (sum * sum), (sum * sum) / (side * side * min))

  let i = 0
  while (i < areas.length) {
    const side = Math.min(w, h)
    let sum = areas[i]
    let min = areas[i]
    let max = areas[i]
    let j = i + 1
    while (j < areas.length) {
      const a = areas[j]
      const nextSum = sum + a
      if (worst(nextSum, Math.min(min, a), Math.max(max, a), side) > worst(sum, min, max, side)) break
      sum = nextSum
      min = Math.min(min, a)
      max = Math.max(max, a)
      j++
    }
    if (w >= h) {
      const rw = sum / h
      let cy = y
      for (let k = i; k < j; k++) {
        const rh = areas[k] / rw
        out.push({ x, y: cy, w: rw, h: rh, item: kept[k].item })
        cy += rh
      }
      x += rw
      w -= rw
    } else {
      const rh = sum / w
      let cx = x
      for (let k = i; k < j; k++) {
        const cw = areas[k] / rh
        out.push({ x: cx, y, w: cw, h: rh, item: kept[k].item })
        cx += cw
      }
      y += rh
      h -= rh
    }
    i = j
  }
  return out
}
