import { useState } from 'react'
import * as stylex from '@stylexjs/stylex'
import { copyText } from '../copy'
import { ui } from '../styles'

export function CopyButton({ text, label = 'Copy', primary }: { text: string; label?: string; primary?: boolean }) {
  const [done, setDone] = useState(false)
  return (
    <button
      type="button"
      {...stylex.props(ui.button, primary && ui.primary)}
      onClick={async (e) => {
        e.stopPropagation()
        if (await copyText(text)) {
          setDone(true)
          setTimeout(() => setDone(false), 1400)
        }
      }}
    >
      {done ? 'Copied ✓' : label}
    </button>
  )
}
