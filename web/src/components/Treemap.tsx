import { useLayoutEffect, useMemo, useRef, useState } from 'react'
import * as stylex from '@stylexjs/stylex'
import { fmt, fmtShort } from '../api'
import { buildTree, findNode, squarify, type Node, type Rect } from '../tree'
import { colors, space } from '../theme.stylex'
import { sevKey, ui } from '../styles'
import { rootRoute } from '../routes'
import { useReport, useSetSearch } from './hooks'

const HEIGHT = 440
const HEADER = 18 // label strip of a folder
const PAD = 2

interface Tile extends Rect {
  node: Node
  depth: number
}

/** Lays out the children of node, and one more level inside large folders. */
function layout(node: Node, rect: Rect, depth: number, maxDepth: number, out: Tile[]) {
  const rects = squarify(
    node.children.map((c) => ({ value: c.tokens, item: c })),
    rect,
  )
  for (const r of rects) {
    out.push({ ...r, node: r.item, depth })
    const inner = { x: r.x + PAD, y: r.y + HEADER, w: r.w - 2 * PAD, h: r.h - HEADER - PAD }
    if (depth < maxDepth && !r.item.file && inner.w > 40 && inner.h > 30) {
      layout(r.item, inner, depth + 1, maxDepth, out)
    }
  }
}

export function Treemap() {
  const r = useReport()
  const { dir = '' } = rootRoute.useSearch()
  const setSearch = useSetSearch()
  const ref = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(800)
  const [hover, setHover] = useState<Node | null>(null)

  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    setWidth(Math.max(200, el.clientWidth))
    const ro = new ResizeObserver(([e]) => setWidth(Math.max(200, Math.floor(e.contentRect.width))))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  const tree = useMemo(() => buildTree(r.files, r.project), [r])
  const node = findNode(tree, dir)
  const tiles = useMemo(() => {
    const out: Tile[] = []
    layout(node, { x: 0, y: 0, w: width, h: HEIGHT }, 0, 1, out)
    return out
  }, [node, width])

  const crumbs = [tree, ...(node.path ? node.path.split('/').map((_, i, a) => findNode(tree, a.slice(0, i + 1).join('/'))) : [])]
  const open = (n: Node) => (n.file ? setSearch({ file: n.path }) : setSearch({ dir: n.path || undefined }))
  const info = hover ?? node

  return (
    <section {...stylex.props(ui.card)}>
      <div {...stylex.props(styles.head)}>
        <h2 {...stylex.props(ui.h2, styles.h2)}>Token map</h2>
        <nav {...stylex.props(styles.crumbs)} aria-label="Folder path">
          {crumbs.map((c, i) => (
            <span key={c.path || '/'}>
              {i > 0 && <span {...stylex.props(ui.muted)}> / </span>}
              <button type="button" {...stylex.props(styles.crumb, i === crumbs.length - 1 && styles.crumbCur)} onClick={() => open(c)}>
                {c.name}
              </button>
            </span>
          ))}
        </nav>
        <div {...stylex.props(ui.muted, styles.info)}>
          {info.path || info.name}: {fmt(info.tokens)} tokens{!info.file && ` · ${fmt(info.files)} files`}
          {info.severity && ` · worst: ${info.severity}`}
        </div>
      </div>
      <div ref={ref} {...stylex.props(styles.box)}>
        {node.tokens === 0 ? (
          <div {...stylex.props(ui.muted)}>No tokens here.</div>
        ) : (
          <svg width={width} height={HEIGHT} role="img" aria-label="Treemap of files sized by tokens" onMouseLeave={() => setHover(null)}>
            {tiles.map((t) => {
              const folder = !t.node.file
              const k = sevKey(t.node.severity)
              const showLabel = t.w > 46 && t.h > 16
              return (
                <g
                  key={t.node.path}
                  onClick={(e) => {
                    e.stopPropagation()
                    open(t.node)
                  }}
                  onMouseEnter={() => setHover(t.node)}
                  {...stylex.props(styles.tile)}
                >
                  <title>{`${t.node.path}\n${fmt(t.node.tokens)} tokens${t.node.severity ? `\nworst: ${t.node.severity}` : ''}`}</title>
                  <rect
                    x={t.x + 0.5}
                    y={t.y + 0.5}
                    width={Math.max(0, t.w - 1)}
                    height={Math.max(0, t.h - 1)}
                    rx={3}
                    {...stylex.props(folder ? (t.depth === 0 ? styles.folder : styles.folderInner) : fills[k], hover === t.node && styles.hover)}
                  />
                  {folder && (
                    <rect x={t.x + 0.5} y={t.y + 0.5} width={Math.max(0, t.w - 1)} height={Math.min(HEADER - 2, t.h - 1)} rx={3} {...stylex.props(fills[k], styles.strip)} />
                  )}
                  {showLabel && (
                    <text x={t.x + 5} y={t.y + 13} {...stylex.props(styles.label, k === 'error' || k === 'info' ? styles.labelLight : null, folder && styles.folderLabel)}>
                      {clip(`${t.node.name}${folder ? '/' : ''} ${fmtShort(t.node.tokens)}`, t.w - 10)}
                    </text>
                  )}
                </g>
              )
            })}
          </svg>
        )}
      </div>
      <div {...stylex.props(styles.legend, ui.muted)}>
        {(['error', 'warn', 'info', 'none'] as const).map((k) => (
          <span key={k} {...stylex.props(styles.legendItem)}>
            <svg width="10" height="10">
              <rect width="10" height="10" rx="2" {...stylex.props(fills[k])} />
            </svg>
            {k === 'none' ? 'no findings' : k}
          </span>
        ))}
        <span>Click a folder to zoom, a file for details.</span>
      </div>
    </section>
  )
}

function clip(s: string, px: number) {
  const max = Math.floor(px / 6.6)
  return s.length <= max ? s : max > 2 ? s.slice(0, max - 1) + '…' : ''
}

const fills = stylex.create({
  none: { fill: colors.sevNone },
  info: { fill: colors.sevInfo },
  warn: { fill: colors.sevWarn },
  error: { fill: colors.sevError },
})

const styles = stylex.create({
  head: { display: 'flex', alignItems: 'baseline', gap: space.lg, flexWrap: 'wrap', marginBottom: space.md },
  h2: { marginBottom: 0 },
  crumbs: { fontSize: 13 },
  crumb: {
    appearance: 'none',
    borderWidth: 0,
    backgroundColor: 'transparent',
    padding: 0,
    fontFamily: 'inherit',
    fontSize: 'inherit',
    color: { default: colors.accent, ':hover': colors.text },
    cursor: 'pointer',
  },
  crumbCur: { color: colors.text, fontWeight: 600 },
  info: { fontSize: 12.5, marginLeft: 'auto' },
  box: { width: '100%', minHeight: HEIGHT, overflow: 'hidden' },
  tile: { cursor: 'pointer' },
  folder: { fill: colors.surfaceAlt, stroke: colors.border },
  folderInner: { fill: colors.surfaceAlt },
  strip: { opacity: 0.55 },
  hover: { opacity: 0.8 },
  label: { fontSize: 11, fill: '#0F3040', pointerEvents: 'none' },
  labelLight: { fill: '#FFFFFF' },
  folderLabel: { fontWeight: 650, fill: colors.text },
  legend: { display: 'flex', gap: space.lg, flexWrap: 'wrap', fontSize: 12, marginTop: space.sm, alignItems: 'center' },
  legendItem: { display: 'inline-flex', alignItems: 'center', gap: 6, textTransform: 'capitalize' },
})
