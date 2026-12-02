import { Suspense } from 'react'
import * as stylex from '@stylexjs/stylex'
import type { QueryClient } from '@tanstack/react-query'
import { Link, Outlet, createRootRouteWithContext, createRoute } from '@tanstack/react-router'
import { reportQuery } from './api'
import { Header } from './components/Header'
import { TopFixes } from './components/TopFixes'
import { Treemap } from './components/Treemap'
import { Breakdowns } from './components/Breakdowns'
import { FileTable } from './components/FileTable'
import { FilePanel } from './components/FilePanel'
import { colors, radius, space } from './theme.stylex'
import { ui } from './styles'

export interface Search {
  file?: string // open file detail panel
  dir?: string // treemap zoom
  q?: string // file table search
}

const str = (v: unknown) => (typeof v === 'string' && v !== '' ? v : undefined)

const rootRoute = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  validateSearch: (s: Record<string, unknown>): Search => ({ file: str(s.file), dir: str(s.dir), q: str(s.q) }),
  loader: ({ context }) => context.queryClient.ensureQueryData(reportQuery),
  component: Layout,
  pendingComponent: () => <div {...stylex.props(styles.center)}>Scanning…</div>,
  errorComponent: ({ error }) => (
    <div {...stylex.props(styles.center)}>
      <div {...stylex.props(ui.card)}>
        <b>Could not load the report.</b>
        <div {...stylex.props(ui.muted)}>{String(error)}</div>
      </div>
    </div>
  ),
})

function Layout() {
  const { file } = rootRoute.useSearch()
  return (
    <div {...stylex.props(styles.page)}>
      <Header />
      <nav {...stylex.props(styles.nav)}>
        <Link to="/" search={(s) => s} activeOptions={{ exact: true, includeSearch: false }} {...stylex.props(styles.tab)} activeProps={stylex.props(styles.tab, styles.tabActive)}>
          Overview
        </Link>
        <Link to="/files" search={(s) => s} activeOptions={{ includeSearch: false }} {...stylex.props(styles.tab)} activeProps={stylex.props(styles.tab, styles.tabActive)}>
          Files
        </Link>
      </nav>
      <Suspense>
        <Outlet />
      </Suspense>
      {file && <FilePanel path={file} />}
    </div>
  )
}

const overviewRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: () => (
    <main {...stylex.props(styles.grid)}>
      <div {...stylex.props(styles.span2)}>
        <TopFixes />
      </div>
      <div {...stylex.props(styles.span2)}>
        <Treemap />
      </div>
      <Breakdowns />
    </main>
  ),
})

const filesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/files',
  component: () => (
    <main>
      <FileTable />
    </main>
  ),
})

export const routeTree = rootRoute.addChildren([overviewRoute, filesRoute])
export { rootRoute }

const styles = stylex.create({
  page: {
    maxWidth: 1280,
    marginInline: 'auto',
    padding: space.xl,
    display: 'flex',
    flexDirection: 'column',
    gap: space.lg,
    color: colors.text,
  },
  center: { display: 'grid', placeItems: 'center', minHeight: '60vh', color: colors.muted },
  nav: {
    display: 'flex',
    gap: space.xs,
    borderBottomWidth: 1,
    borderBottomStyle: 'solid',
    borderBottomColor: colors.border,
  },
  tab: {
    paddingBlock: space.sm,
    paddingInline: space.md,
    color: { default: colors.muted, ':hover': colors.text },
    textDecoration: 'none',
    fontWeight: 550,
    borderBottomWidth: 2,
    borderBottomStyle: 'solid',
    borderBottomColor: 'transparent',
    marginBottom: -1,
    borderTopLeftRadius: radius.sm,
    borderTopRightRadius: radius.sm,
  },
  tabActive: { color: colors.text, borderBottomColor: colors.accent },
  grid: {
    display: 'grid',
    gridTemplateColumns: { default: '1fr 1fr', '@media (max-width: 900px)': '1fr' },
    gap: space.lg,
  },
  span2: { gridColumn: { default: '1 / -1' } },
})
