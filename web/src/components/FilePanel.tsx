import { useEffect } from 'react'
import * as stylex from '@stylexjs/stylex'
import { fmt, fmtBytes } from '../api'
import { colors, radius, space } from '../theme.stylex'
import { sev, sevKey, ui } from '../styles'
import { CopyButton } from './CopyButton'
import { useReport, useSetSearch } from './hooks'

export function FilePanel({ path }: { path: string }) {
  const r = useReport()
  const setSearch = useSetSearch()
  const file = r.files.find((f) => f.path === path)
  const findings = r.findings.filter((f) => f.file === path)
  const close = () => setSearch({ file: undefined })

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && close()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })

  return (
    <>
      <div {...stylex.props(styles.scrim)} onClick={close} />
      <aside {...stylex.props(styles.panel)} role="dialog" aria-label={`Details for ${path}`}>
        <div {...stylex.props(styles.head)}>
          <div {...stylex.props(ui.mono, styles.path)}>{path}</div>
          <button type="button" {...stylex.props(ui.button)} onClick={close} aria-label="Close">
            ✕
          </button>
        </div>
        {!file ? (
          <p {...stylex.props(ui.muted)}>This file is not in the report.</p>
        ) : (
          <>
            <dl {...stylex.props(styles.stats)}>
              <Stat label="Tokens" value={fmt(file.tokens)} />
              <Stat label="Share" value={`${r.totals.tokens ? ((file.tokens / r.totals.tokens) * 100).toFixed(1) : 0}%`} />
              <Stat label="Lines" value={fmt(file.lines)} />
              <Stat label="Size" value={fmtBytes(file.size)} />
              <Stat label="Tokens / line" value={file.lines ? (file.tokens / file.lines).toFixed(1) : '–'} />
              <Stat label="AI tools" value={file.aiIgnored ? 'ignored' : 'read'} />
            </dl>
            <h3 {...stylex.props(styles.h3)}>Findings ({findings.length})</h3>
            {findings.length === 0 && <p {...stylex.props(ui.muted)}>No findings for this file.</p>}
            {findings.map((f, i) => (
              <div key={i} {...stylex.props(styles.finding)}>
                <div {...stylex.props(styles.fTop)}>
                  <span {...stylex.props(ui.sevDot, sev[sevKey(f.severity)])} />
                  <b>{f.ruleId}</b>
                  {f.line ? <span {...stylex.props(ui.muted)}>line {f.line}</span> : null}
                  <span {...stylex.props(ui.muted, styles.saves)}>saves {fmt(f.tokensSaved)} tokens</span>
                </div>
                <div>{f.message}</div>
                <div {...stylex.props(styles.fix)}>
                  <span>{f.fix}</span>
                  <CopyButton text={f.fix} />
                </div>
              </div>
            ))}
          </>
        )}
      </aside>
    </>
  )
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div {...stylex.props(styles.stat)}>
      <dt {...stylex.props(ui.muted, styles.dt)}>{label}</dt>
      <dd {...stylex.props(styles.dd)}>{value}</dd>
    </div>
  )
}

const slideIn = stylex.keyframes({ from: { transform: 'translateX(24px)', opacity: 0 }, to: { transform: 'none', opacity: 1 } })

const styles = stylex.create({
  scrim: { position: 'fixed', inset: 0, backgroundColor: 'rgba(10, 34, 48, 0.35)', zIndex: 10 },
  panel: {
    position: 'fixed',
    top: 0,
    right: 0,
    bottom: 0,
    width: 'min(480px, 100vw)',
    backgroundColor: colors.surface,
    color: colors.text,
    borderLeftWidth: 1,
    borderLeftStyle: 'solid',
    borderLeftColor: colors.border,
    padding: space.xl,
    overflowY: 'auto',
    zIndex: 11,
    boxShadow: '-12px 0 32px rgba(10, 34, 48, 0.18)',
    animationName: slideIn,
    animationDuration: '160ms',
    animationTimingFunction: 'ease-out',
  },
  head: { display: 'flex', gap: space.md, alignItems: 'flex-start', justifyContent: 'space-between' },
  path: { fontSize: 14, fontWeight: 600, overflowWrap: 'anywhere' },
  stats: { display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: space.sm, marginBlock: space.lg },
  stat: { backgroundColor: colors.bg, borderRadius: radius.md, padding: space.sm },
  dt: { fontSize: 11.5 },
  dd: { margin: 0, fontWeight: 650, fontSize: 16, fontVariantNumeric: 'tabular-nums' },
  h3: { fontSize: 14, marginBottom: space.sm },
  finding: {
    display: 'flex',
    flexDirection: 'column',
    gap: 6,
    paddingBlock: space.md,
    borderTopWidth: 1,
    borderTopStyle: 'solid',
    borderTopColor: colors.border,
    fontSize: 13.5,
  },
  fTop: { display: 'flex', gap: space.sm, alignItems: 'center', flexWrap: 'wrap' },
  saves: { marginLeft: 'auto', fontSize: 12 },
  fix: { display: 'flex', gap: space.sm, alignItems: 'center', justifyContent: 'space-between', backgroundColor: colors.bg, borderRadius: radius.sm, padding: space.sm },
})
