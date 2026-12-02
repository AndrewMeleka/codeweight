import { useRef } from 'react'
import * as stylex from '@stylexjs/stylex'
import { CATEGORIES, fmt, fmtBytes } from '../api'
import { colors, radius, space } from '../theme.stylex'
import { ui } from '../styles'
import { download } from '../copy'
import { CopyButton } from './CopyButton'
import { useReport } from './hooks'

function scoreColor(n: number) {
  return n >= 80 ? styles.good : n >= 50 ? styles.warn : styles.bad
}

export function Header() {
  const r = useReport()
  const dialog = useRef<HTMLDialogElement>(null)
  const ignoreName = r.aiIgnoreFiles.length ? 'suggested.claudeignore' : '.claudeignore'
  return (
    <header {...stylex.props(styles.header)}>
      <div {...stylex.props(styles.titleRow)}>
        <div {...stylex.props(styles.titleBlock)}>
          <div {...stylex.props(styles.brand)}>codeweight</div>
          <h1 {...stylex.props(styles.h1)}>{r.project}</h1>
          <div {...stylex.props(ui.muted, styles.meta)}>
            <span>
              <b {...stylex.props(styles.strong)}>{fmt(r.totals.tokens)}</b> tokens
            </span>
            <span>{fmt(r.totals.files)} files</span>
            <span>{fmt(r.totals.lines)} lines</span>
            <span>{fmtBytes(r.totals.bytes)}</span>
            <span>{r.tokenizer}</span>
            {r.totals.tokensSaved > 0 && (
              <span>
                <b {...stylex.props(styles.saving)}>{fmt(r.totals.tokensSaved)}</b> tokens saveable
              </span>
            )}
          </div>
        </div>
        <div {...stylex.props(styles.actions)}>
          <button type="button" {...stylex.props(ui.button, ui.primary)} onClick={() => dialog.current?.showModal()}>
            Ignore file…
          </button>
        </div>
      </div>

      <div {...stylex.props(styles.scores)}>
        <div {...stylex.props(ui.card, styles.overall)}>
          <Ring value={r.scores.overall} />
          <div>
            <div {...stylex.props(styles.label)}>Health score</div>
            <div {...stylex.props(ui.muted, styles.small)}>
              {r.findings.length} finding{r.findings.length === 1 ? '' : 's'}
            </div>
          </div>
        </div>
        {CATEGORIES.map((c) => {
          const v = r.scores.categories[c] ?? 100
          return (
            <div key={c} {...stylex.props(ui.card, styles.cat)}>
              <div {...stylex.props(styles.catTop)}>
                <span {...stylex.props(styles.label)}>{c}</span>
                <b {...stylex.props(scoreColor(v))}>{c === 'duplication' ? '—' : v}</b>
              </div>
              <div {...stylex.props(styles.track)}>
                <div {...stylex.props(styles.fill(c === 'duplication' ? 0 : v), scoreBg(v))} />
              </div>
              {c === 'duplication' && <div {...stylex.props(ui.muted, styles.small)}>coming soon</div>}
            </div>
          )
        })}
      </div>

      {r.warnings?.map((w) => (
        <div key={w} {...stylex.props(styles.warning)}>
          {w}
        </div>
      ))}

      <dialog ref={dialog} {...stylex.props(styles.dialog)} onClick={(e) => e.target === dialog.current && dialog.current?.close()}>
        <div {...stylex.props(styles.dialogHead)}>
          <b>Suggested {r.aiIgnoreFiles.length ? 'additions to your AI ignore file' : '.claudeignore'}</b>
          <button type="button" {...stylex.props(ui.button)} onClick={() => dialog.current?.close()} aria-label="Close">
            ✕
          </button>
        </div>
        <p {...stylex.props(ui.muted, styles.small)}>
          Save as <code>.claudeignore</code> at the project root. The same patterns work in <code>.cursorignore</code> and <code>.aiignore</code>.
          {r.aiIgnoreFiles.length > 0 && <> You already have: {r.aiIgnoreFiles.join(', ')}.</>}
        </p>
        <pre {...stylex.props(styles.pre, ui.mono)}>{r.suggestedIgnore}</pre>
        <div {...stylex.props(styles.actions)}>
          <CopyButton text={r.suggestedIgnore} />
          <button type="button" {...stylex.props(ui.button, ui.primary)} onClick={() => download(ignoreName, r.suggestedIgnore)}>
            Download
          </button>
        </div>
      </dialog>
    </header>
  )
}

function Ring({ value }: { value: number }) {
  const r = 26
  const c = 2 * Math.PI * r
  return (
    <svg width="68" height="68" viewBox="0 0 68 68" role="img" aria-label={`Health score ${value} of 100`}>
      <circle cx="34" cy="34" r={r} fill="none" strokeWidth="7" {...stylex.props(styles.ringTrack)} />
      <circle
        cx="34"
        cy="34"
        r={r}
        fill="none"
        strokeWidth="7"
        strokeLinecap="round"
        strokeDasharray={`${(c * value) / 100} ${c}`}
        transform="rotate(-90 34 34)"
        {...stylex.props(styles.ringValue, ringStroke(value))}
      />
      <text x="34" y="40" textAnchor="middle" {...stylex.props(styles.ringText)}>
        {value}
      </text>
    </svg>
  )
}

const ringStroke = (v: number) => (v >= 80 ? styles.strokeGood : v >= 50 ? styles.strokeWarn : styles.strokeBad)
const scoreBg = (v: number) => (v >= 80 ? styles.bgGood : v >= 50 ? styles.bgWarn : styles.bgBad)

const styles = stylex.create({
  header: { display: 'flex', flexDirection: 'column', gap: space.lg },
  titleRow: { display: 'flex', justifyContent: 'space-between', alignItems: 'flex-end', gap: space.lg, flexWrap: 'wrap' },
  titleBlock: { minWidth: 0 },
  brand: { fontSize: 12, fontWeight: 700, letterSpacing: '0.12em', textTransform: 'uppercase', color: colors.accent },
  h1: { margin: 0, fontSize: 28, lineHeight: 1.2, overflowWrap: 'anywhere' },
  meta: { display: 'flex', flexWrap: 'wrap', columnGap: space.lg, rowGap: space.xs, marginTop: space.xs, fontSize: 13 },
  strong: { color: colors.text },
  saving: { color: colors.accent },
  actions: { display: 'flex', gap: space.sm, justifyContent: 'flex-end' },
  scores: {
    display: 'grid',
    gridTemplateColumns: { default: '1.4fr repeat(5, 1fr)', '@media (max-width: 1000px)': 'repeat(3, 1fr)', '@media (max-width: 560px)': '1fr 1fr' },
    gap: space.md,
  },
  overall: { display: 'flex', alignItems: 'center', gap: space.md, paddingBlock: space.md },
  cat: { display: 'flex', flexDirection: 'column', gap: space.sm, justifyContent: 'center' },
  catTop: { display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', fontSize: 20 },
  label: { fontSize: 13, fontWeight: 600, textTransform: 'capitalize' },
  small: { fontSize: 12 },
  track: { height: 6, borderRadius: 3, backgroundColor: colors.surfaceAlt, overflow: 'hidden' },
  fill: (v: number) => ({ width: `${v}%`, height: '100%', borderRadius: 3 }),
  good: { color: colors.good },
  warn: { color: colors.accent },
  bad: { color: colors.sevError },
  bgGood: { backgroundColor: colors.good },
  bgWarn: { backgroundColor: colors.sevWarn },
  bgBad: { backgroundColor: colors.sevError },
  ringTrack: { stroke: colors.surfaceAlt },
  ringValue: { transition: 'stroke-dasharray 600ms ease' },
  strokeGood: { stroke: colors.good },
  strokeWarn: { stroke: colors.sevWarn },
  strokeBad: { stroke: colors.sevError },
  ringText: { fontSize: 20, fontWeight: 700, fill: colors.text },
  warning: {
    backgroundColor: colors.surfaceAlt,
    borderLeftWidth: 3,
    borderLeftStyle: 'solid',
    borderLeftColor: colors.accent,
    padding: space.sm,
    paddingInline: space.md,
    borderRadius: radius.sm,
    fontSize: 13,
  },
  dialog: {
    width: 'min(680px, 92vw)',
    borderStyle: 'solid',
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: radius.lg,
    backgroundColor: colors.surface,
    color: colors.text,
    padding: space.xl,
    '::backdrop': { backgroundColor: 'rgba(10, 34, 48, 0.55)' },
  },
  dialogHead: { display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: space.md },
  pre: {
    backgroundColor: colors.bg,
    borderRadius: radius.md,
    padding: space.md,
    maxHeight: '50vh',
    overflow: 'auto',
    whiteSpace: 'pre',
  },
})
