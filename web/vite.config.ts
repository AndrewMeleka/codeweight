import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import stylex from '@stylexjs/unplugin'

// The build output (dist/) is committed and embedded into the Go binary, so it
// must be fully self-contained: relative asset paths, no external URLs.
export default defineConfig({
  base: './',
  plugins: [stylex.vite(), react()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    assetsInlineLimit: 0,
    sourcemap: false,
  },
  server: {
    // `pnpm dev` while `codeweight . --no-open` runs on :7777
    proxy: { '/api': 'http://127.0.0.1:7777' },
  },
})
