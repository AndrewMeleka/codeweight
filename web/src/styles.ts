import * as stylex from '@stylexjs/stylex'
import { colors, radius, space } from './theme.stylex'

// Shared component styles.
export const ui = stylex.create({
  card: {
    backgroundColor: colors.surface,
    borderColor: colors.border,
    borderStyle: 'solid',
    borderWidth: 1,
    borderRadius: radius.lg,
    padding: space.lg,
    minWidth: 0,
  },
  h2: {
    fontSize: 15,
    fontWeight: 650,
    margin: 0,
    marginBottom: space.md,
    display: 'flex',
    alignItems: 'center',
    gap: space.sm,
  },
  muted: { color: colors.muted },
  mono: { fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace', fontSize: 12.5 },
  num: { fontVariantNumeric: 'tabular-nums', textAlign: 'right', whiteSpace: 'nowrap' },
  button: {
    appearance: 'none',
    borderStyle: 'solid',
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: { default: colors.surface, ':hover': colors.surfaceAlt },
    color: colors.text,
    borderRadius: radius.sm,
    paddingBlock: 5,
    paddingInline: 10,
    fontFamily: 'inherit',
    fontSize: 13,
    cursor: 'pointer',
    whiteSpace: 'nowrap',
  },
  primary: {
    backgroundColor: { default: colors.accent, ':hover': colors.accentSoft },
    borderColor: colors.accent,
    color: colors.onAccent,
  },
  input: {
    fontFamily: 'inherit',
    fontSize: 13,
    color: colors.text,
    backgroundColor: colors.bg,
    borderStyle: 'solid',
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: radius.sm,
    paddingBlock: 6,
    paddingInline: 10,
    outlineStyle: { default: 'none', ':focus-visible': 'solid' },
    outlineWidth: 2,
    outlineColor: colors.accent,
  },
  sevDot: { display: 'inline-block', width: 8, height: 8, borderRadius: '50%', flexShrink: 0 },
})

export const sev = stylex.create({
  none: { backgroundColor: colors.sevNone },
  info: { backgroundColor: colors.sevInfo },
  warn: { backgroundColor: colors.sevWarn },
  error: { backgroundColor: colors.sevError },
})

export const sevText = stylex.create({
  none: { color: colors.muted },
  info: { color: colors.sevInfo },
  warn: { color: colors.accent },
  error: { color: colors.sevError },
})

export function sevKey(s?: string): 'none' | 'info' | 'warn' | 'error' {
  return s === 'info' || s === 'warn' || s === 'error' ? s : 'none'
}
