import { useMemo, useState } from 'react'
import * as stylex from '@stylexjs/stylex'
import {
  columnFilteringFeature,
  createColumnHelper,
  createFilteredRowModel,
  createPaginatedRowModel,
  createSortedRowModel,
  filterFn_includesString,
  globalFilteringFeature,
  rowPaginationFeature,
  rowSortingFeature,
  sortFn_alphanumeric,
  tableFeatures,
  useTable,
} from '@tanstack/react-table'
import { fmt, fmtBytes, severityRank, type FileSummary } from '../api'
import { colors, space } from '../theme.stylex'
import { sev, sevKey, ui } from '../styles'
import { rootRoute } from '../routes'
import { useReport, useSetSearch } from './hooks'

const features = tableFeatures({
  rowSortingFeature,
  columnFilteringFeature,
  globalFilteringFeature,
  rowPaginationFeature,
  filteredRowModel: createFilteredRowModel(),
  sortedRowModel: createSortedRowModel(),
  paginatedRowModel: createPaginatedRowModel(),
  sortFns: { alphanumeric: sortFn_alphanumeric },
  filterFns: { includesString: filterFn_includesString },
})

const helper = createColumnHelper<typeof features, FileSummary>()

const columns = helper.columns([
  helper.accessor('path', { header: 'File', sortFn: 'alphanumeric' }),
  helper.accessor('ext', { header: 'Ext', sortFn: 'alphanumeric' }),
  helper.accessor('tokens', { header: 'Tokens', sortDescFirst: true }),
  helper.accessor('lines', { header: 'Lines', sortDescFirst: true }),
  helper.accessor('size', { header: 'Size', sortDescFirst: true }),
  helper.accessor((f) => severityRank(f.severity), { id: 'severity', header: 'Severity', sortDescFirst: true }),
  helper.accessor('findings', { header: 'Findings', sortDescFirst: true }),
])

type SevFilter = 'all' | 'any' | 'warn+' | 'error'
const numeric = new Set(['tokens', 'lines', 'size', 'findings'])

export function FileTable() {
  const r = useReport()
  const { q = '' } = rootRoute.useSearch()
  const setSearch = useSetSearch()
  const [sevFilter, setSevFilter] = useState<SevFilter>('all')

  const data = useMemo(() => {
    const min = sevFilter === 'any' ? 1 : sevFilter === 'warn+' ? 2 : sevFilter === 'error' ? 3 : 0
    return min === 0 ? r.files : r.files.filter((f) => severityRank(f.severity) >= min)
  }, [r.files, sevFilter])

  const table = useTable({
    features,
    columns,
    data,
    initialState: { sorting: [{ id: 'tokens', desc: true }], pagination: { pageIndex: 0, pageSize: 50 } },
    state: { globalFilter: q },
    onGlobalFilterChange: (u) => setSearch({ q: (typeof u === 'function' ? u(q) : u) || undefined }, true),
    globalFilterFn: 'includesString',
    getColumnCanGlobalFilter: (c) => c.id === 'path' || c.id === 'ext',
  })

  const total = r.totals.tokens || 1
  const shown = table.getFilteredRowModel().rows

  return (
    <section {...stylex.props(ui.card)}>
      <div {...stylex.props(styles.toolbar)}>
        <h2 {...stylex.props(ui.h2, styles.h2)}>All files</h2>
        <input
          type="search"
          placeholder="Filter by path or extension…"
          value={q}
          onChange={(e) => table.setGlobalFilter(e.target.value)}
          {...stylex.props(ui.input, styles.search)}
          aria-label="Filter files"
        />
        <select value={sevFilter} onChange={(e) => setSevFilter(e.target.value as SevFilter)} {...stylex.props(ui.input)} aria-label="Filter by severity">
          <option value="all">All files</option>
          <option value="any">With findings</option>
          <option value="warn+">Warn or worse</option>
          <option value="error">Errors only</option>
        </select>
        <span {...stylex.props(ui.muted, styles.count)}>
          {fmt(shown.length)} files · {fmt(shown.reduce((s, row) => s + row.original.tokens, 0))} tokens
        </span>
      </div>
      <div {...stylex.props(styles.scroll)}>
        <table {...stylex.props(styles.table)}>
          <thead>
            {table.getHeaderGroups().map((g) => (
              <tr key={g.id}>
                {g.headers.map((h) => {
                  const dir = h.column.getIsSorted()
                  return (
                    <th key={h.id} {...stylex.props(styles.th, numeric.has(h.column.id) && ui.num)} aria-sort={dir === 'asc' ? 'ascending' : dir === 'desc' ? 'descending' : 'none'}>
                      <button type="button" onClick={h.column.getToggleSortingHandler()} {...stylex.props(styles.sortBtn)}>
                        <table.FlexRender header={h} />
                        <span {...stylex.props(styles.arrow)}>{dir === 'asc' ? '▲' : dir === 'desc' ? '▼' : ''}</span>
                      </button>
                    </th>
                  )
                })}
                <th {...stylex.props(styles.th, ui.num)}>Share</th>
              </tr>
            ))}
          </thead>
          <tbody>
            {table.getRowModel().rows.map((row) => {
              const f = row.original
              return (
                <tr key={row.id} {...stylex.props(styles.tr)} onClick={() => setSearch({ file: f.path })}>
                  <td {...stylex.props(styles.td, ui.mono, styles.path)} title={f.path}>
                    {f.path}
                    {f.aiIgnored && <span {...stylex.props(styles.tag)}>AI-ignored</span>}
                  </td>
                  <td {...stylex.props(styles.td, ui.mono, ui.muted)}>{f.ext}</td>
                  <td {...stylex.props(styles.td, ui.num)}>{fmt(f.tokens)}</td>
                  <td {...stylex.props(styles.td, ui.num, ui.muted)}>{fmt(f.lines)}</td>
                  <td {...stylex.props(styles.td, ui.num, ui.muted)}>{fmtBytes(f.size)}</td>
                  <td {...stylex.props(styles.td)}>
                    {f.severity && (
                      <span {...stylex.props(styles.sev)}>
                        <span {...stylex.props(ui.sevDot, sev[sevKey(f.severity)])} />
                        {f.severity}
                      </span>
                    )}
                  </td>
                  <td {...stylex.props(styles.td, ui.num)}>{f.findings || ''}</td>
                  <td {...stylex.props(styles.td, ui.num, ui.muted)}>{((f.tokens / total) * 100).toFixed(1)}%</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
      {table.getPageCount() > 1 && (
        <div {...stylex.props(styles.pager)}>
          <button type="button" {...stylex.props(ui.button)} onClick={() => table.previousPage()} disabled={!table.getCanPreviousPage()}>
            ← Prev
          </button>
          <span {...stylex.props(ui.muted)}>
            Page {table.state.pagination.pageIndex + 1} of {table.getPageCount()}
          </span>
          <button type="button" {...stylex.props(ui.button)} onClick={() => table.nextPage()} disabled={!table.getCanNextPage()}>
            Next →
          </button>
        </div>
      )}
    </section>
  )
}

const styles = stylex.create({
  toolbar: { display: 'flex', gap: space.md, alignItems: 'center', flexWrap: 'wrap', marginBottom: space.md },
  h2: { marginBottom: 0 },
  search: { flex: '1 1 240px', maxWidth: 420 },
  count: { fontSize: 12.5, marginLeft: 'auto' },
  scroll: { overflowX: 'auto' },
  table: { width: '100%', borderCollapse: 'collapse', fontSize: 13 },
  th: {
    textAlign: 'left',
    fontWeight: 600,
    color: colors.muted,
    fontSize: 12,
    paddingBlock: space.sm,
    paddingInline: space.sm,
    borderBottomWidth: 1,
    borderBottomStyle: 'solid',
    borderBottomColor: colors.border,
    whiteSpace: 'nowrap',
    position: 'sticky',
    top: 0,
    backgroundColor: colors.surface,
  },
  sortBtn: {
    appearance: 'none',
    borderWidth: 0,
    backgroundColor: 'transparent',
    padding: 0,
    fontFamily: 'inherit',
    fontSize: 'inherit',
    color: { default: 'inherit', ':hover': colors.text },
    cursor: 'pointer',
    display: 'inline-flex',
    gap: 4,
  },
  arrow: { fontSize: 9, width: 10, alignSelf: 'center' },
  tr: { cursor: 'pointer', backgroundColor: { default: 'transparent', ':hover': colors.surfaceAlt } },
  td: {
    paddingBlock: 6,
    paddingInline: space.sm,
    borderBottomWidth: 1,
    borderBottomStyle: 'solid',
    borderBottomColor: colors.border,
  },
  path: { maxWidth: 520, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  tag: { marginLeft: space.sm, fontSize: 10.5, color: colors.muted, borderWidth: 1, borderStyle: 'solid', borderColor: colors.border, borderRadius: 4, paddingInline: 4 },
  sev: { display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 12 },
  pager: { display: 'flex', alignItems: 'center', justifyContent: 'center', gap: space.md, marginTop: space.md },
})
