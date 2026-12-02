import * as stylex from '@stylexjs/stylex'

// Palette: https://colorhunt.co/palette/0f3040464858a56f63d99b7f
// #0F3040 navy · #464858 slate · #A56F63 clay · #D99B7F peach
const DARK = '@media (prefers-color-scheme: dark)'

export const colors = stylex.defineVars({
  bg: { default: '#F6F1ED', [DARK]: '#0A2230' },
  surface: { default: '#FFFFFF', [DARK]: '#0F3040' },
  surfaceAlt: { default: '#EFE6E0', [DARK]: '#163A4C' },
  border: { default: '#E2D5CC', [DARK]: '#24495C' },
  text: { default: '#0F3040', [DARK]: '#F3E9E2' },
  muted: { default: '#464858', [DARK]: '#B5B3C1' },
  accent: { default: '#A56F63', [DARK]: '#D99B7F' },
  accentSoft: { default: '#D99B7F', [DARK]: '#A56F63' },
  onAccent: { default: '#FFFFFF', [DARK]: '#0F3040' },
  sevNone: { default: '#8FA3AE', [DARK]: '#3B5D6E' },
  sevInfo: { default: '#464858', [DARK]: '#7C7F95' },
  sevWarn: { default: '#D99B7F', [DARK]: '#D99B7F' },
  sevError: { default: '#A2473A', [DARK]: '#E0705C' },
  good: { default: '#3E7C6B', [DARK]: '#7CC4AE' },
})

export const space = stylex.defineVars({
  xs: '4px',
  sm: '8px',
  md: '12px',
  lg: '16px',
  xl: '24px',
  xxl: '32px',
})

export const radius = stylex.defineVars({
  sm: '6px',
  md: '10px',
  lg: '14px',
})
