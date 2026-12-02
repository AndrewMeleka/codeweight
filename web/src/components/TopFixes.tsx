import { useState } from 'react'
import * as stylex from '@stylexjs/stylex'
import { fmt } from '../api'
import { colors, radius, space } from '../theme.stylex'
import { sev, sevKey, ui } from '../styles'
import { CopyButton } from './CopyButton'
import { useReport, useSetSearch } from './hooks'

const SHOWN = 8

export function TopFixes() {
  const r = useReport()
  const setSearch = useSetSearch()
  const [all, setAll] = useState(false)
  const isFile = (p?: string) => !!p && r.files.some((f) => f.path === p)
  const list = all ? r.findings : r.findings.slice(0, SHOWN)

  return (
    <section {...stylex.props(ui.card)}>
      <h2 {...stylex.props(ui.h2)}>
        Top fixes <span {...stylex.props(ui.muted, styles.count)}>sorted by tokens saved</span>
      </h2>
      {r.findings.length === 0 ? (
        <p {...stylex.props(ui.muted)}>Nothing to fix. This project is lean. 🎉</p>
      ) : (
        <ol {...stylex.props(styles.list)}>
          {list.map((f, i) => (
            <li key={`${f.ruleId}:${f.file}:${f.line}:${i}`} {...stylex.props(styles.item)}>
              <span {...stylex.props(ui.sevDot, sev[sevKey(f.severity)], styles.dot)} title={f.severity} />
              <div {...stylex.props(styles.body)}>
                <div {...stylex.props(styles.top)}>
                  <span {...stylex.props(styles.rule)}>{f.ruleId}</span>
                  {f.file &&
                    (isFile(f.file) ? (
                      <button type="button" {...stylex.props(styles.fileLink, ui.mono)} onClick={() => setSearch({ file: f.file })}>
                        {f.file}
                        {f.line ? `:${f.line}` : ''}
                      </button>
                    ) : (
                      <span {...stylex.props(ui.mono, ui.muted)}>{f.file}/</span>
                    ))}
                </div>
                <div>{f.message}</div>
                <div {...stylex.props(styles.fix)}>
                  <span {...stylex.props(styles.fixText)}>{f.fix}</span>
                  <CopyButton text={f.fix} />
                </div>
              </div>
              <div {...stylex.props(styles.saved)}>
                <b>{fmt(f.tokensSaved)}</b>
                <span {...stylex.props(ui.muted, styles.count)}>tokens</span>
              </div>
            </li>
          ))}
        </ol>
      )}
      {r.findings.length > SHOWN && (
        <button type="button" {...stylex.props(ui.button, styles.more)} onClick={() => setAll(!all)}>
          {all ? 'Show fewer' : `Show all ${r.findings.length}`}
        </button>
      )}
    </section>
  )
}

const styles = stylex.create({
  count: { fontSize: 12, fontWeight: 400 },
  list: { listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column' },
  item: {
    display: 'grid',
    gridTemplateColumns: 'auto 1fr auto',
    gap: space.md,
    paddingBlock: space.md,
    borderTopWidth: 1,
    borderTopStyle: 'solid',
    borderTopColor: { default: colors.border, ':first-child': 'transparent' },
  },
  dot: { marginTop: 7 },
  body: { minWidth: 0, display: 'flex', flexDirection: 'column', gap: 4 },
  top: { display: 'flex', gap: space.sm, alignItems: 'center', flexWrap: 'wrap' },
  rule: {
    fontSize: 11.5,
    fontWeight: 650,
    paddingInline: 7,
    paddingBlock: 1,
    borderRadius: 999,
    backgroundColor: colors.surfaceAlt,
    color: colors.muted,
  },
  fileLink: {
    appearance: 'none',
    borderWidth: 0,
    backgroundColor: 'transparent',
    padding: 0,
    color: { default: colors.accent, ':hover': colors.text },
    cursor: 'pointer',
    textAlign: 'left',
    overflowWrap: 'anywhere',
  },
  fix: {
    display: 'flex',
    alignItems: 'center',
    gap: space.sm,
    backgroundColor: colors.bg,
    borderRadius: radius.sm,
    paddingBlock: 6,
    paddingInline: space.sm,
    fontSize: 13,
  },
  fixText: { flex: 1, minWidth: 0 },
  saved: { textAlign: 'right', display: 'flex', flexDirection: 'column', fontVariantNumeric: 'tabular-nums', whiteSpace: 'nowrap' },
  more: { marginTop: space.sm },
})
