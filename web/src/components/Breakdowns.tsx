import * as stylex from '@stylexjs/stylex'
import { fmt, type Breakdown } from '../api'
import { colors, space } from '../theme.stylex'
import { ui } from '../styles'
import { useReport, useSetSearch } from './hooks'

const MAX = 12

export function Breakdowns() {
  const r = useReport()
  const setSearch = useSetSearch()
  return (
    <>
      <Bars title="By folder" rows={r.folders} total={r.totals.tokens} onPick={(b) => b.name !== '.' && setSearch({ dir: b.name })} label={(b) => (b.name === '.' ? '(root files)' : `${b.name}/`)} />
      <Bars title="By extension" rows={r.extensions} total={r.totals.tokens} label={(b) => b.name} />
    </>
  )
}

function Bars({ title, rows, total, label, onPick }: { title: string; rows: Breakdown[]; total: number; label: (b: Breakdown) => string; onPick?: (b: Breakdown) => void }) {
  const shown = rows.slice(0, MAX)
  const max = shown[0]?.tokens || 1
  return (
    <section {...stylex.props(ui.card)}>
      <h2 {...stylex.props(ui.h2)}>{title}</h2>
      <table {...stylex.props(styles.table)}>
        <tbody>
          {shown.map((b) => (
            <tr key={b.name} {...stylex.props(styles.row, onPick && b.name !== '.' && styles.clickable)} onClick={() => onPick?.(b)}>
              <td {...stylex.props(styles.name, ui.mono)} title={b.name}>
                {label(b)}
              </td>
              <td {...stylex.props(styles.barCell)}>
                <div {...stylex.props(styles.bar(Math.max(1, (b.tokens / max) * 100)))} />
              </td>
              <td {...stylex.props(ui.num)}>{fmt(b.tokens)}</td>
              <td {...stylex.props(ui.num, ui.muted, styles.pct)}>{total ? Math.round((b.tokens / total) * 100) : 0}%</td>
              <td {...stylex.props(ui.num, ui.muted, styles.pct)}>{fmt(b.files)} f</td>
            </tr>
          ))}
        </tbody>
      </table>
      {rows.length > MAX && <div {...stylex.props(ui.muted, styles.more)}>+ {rows.length - MAX} more</div>}
    </section>
  )
}

const styles = stylex.create({
  table: { width: '100%', borderCollapse: 'collapse', fontSize: 13 },
  row: { backgroundColor: { default: 'transparent', ':hover': colors.surfaceAlt } },
  clickable: { cursor: 'pointer' },
  name: { paddingBlock: 4, paddingRight: space.sm, maxWidth: 180, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  barCell: { width: '45%', paddingInline: space.sm },
  bar: (pct: number) => ({ width: `${pct}%`, height: 8, borderRadius: 4, backgroundColor: colors.accentSoft }),
  pct: { paddingLeft: space.sm, fontSize: 12 },
  more: { fontSize: 12, marginTop: space.sm },
})
