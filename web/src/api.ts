import { queryOptions } from '@tanstack/react-query'

// Mirrors internal/report.Report in Go.
export type Severity = 'info' | 'warn' | 'error'

export interface Finding {
  ruleId: string
  category: string
  file?: string
  message: string
  fix: string
  severity: Severity
  line?: number
  tokensSaved: number
}

export interface FileSummary {
  path: string
  ext: string
  tokens: number
  lines: number
  size: number
  severity?: Severity
  findings: number
  aiIgnored?: boolean
}

export interface Breakdown {
  name: string
  tokens: number
  files: number
  lines: number
}

export interface Report {
  schemaVersion: number
  version: string
  project: string
  root: string
  generatedAt: string
  tokenizer: string
  totals: { tokens: number; files: number; lines: number; bytes: number; tokensSaved: number }
  scores: { overall: number; categories: Record<string, number> }
  findings: Finding[]
  files: FileSummary[]
  folders: Breakdown[]
  extensions: Breakdown[]
  aiIgnoreFiles: string[]
  suggestedIgnore: string
  warnings?: string[]
  config: { largeFileTokens: number }
}

export const CATEGORIES = ['size', 'noise', 'duplication', 'structure', 'config'] as const

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`${url}: ${res.status} ${res.statusText}`)
  return (await res.json()) as T
}

export const reportQuery = queryOptions({
  queryKey: ['report'],
  queryFn: () => getJSON<Report>('api/report'),
  staleTime: Infinity,
})

export const severityRank = (s?: string) => (s === 'error' ? 3 : s === 'warn' ? 2 : s === 'info' ? 1 : 0)

export const fmt = (n: number) => n.toLocaleString('en-US')

export const fmtShort = (n: number) =>
  n >= 1_000_000 ? `${(n / 1_000_000).toFixed(1)}M` : n >= 10_000 ? `${Math.round(n / 1000)}k` : n >= 1000 ? `${(n / 1000).toFixed(1)}k` : String(n)

export const fmtBytes = (n: number) =>
  n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : n >= 1024 ? `${(n / 1024).toFixed(1)} KB` : `${n} B`
