# codeweight

**Find what makes your codebase heavy for AI coding tools, and fix it.**

`codeweight` scans a project, counts tokens the way LLMs do, and finds what wastes
an AI assistant's context: lock files, generated and minified code, data pasted
into source, giant files, sprawling folders, bloated agent instructions. Then it
opens a local dashboard. Every finding says **what's wrong, how to fix it, and how
many tokens the fix saves**.

It is a single static binary. It works fully offline: no network calls, no CDN,
and the tokenizer is embedded.

![codeweight dashboard](docs/screenshot.png)

## Install

```sh
go install github.com/AndrewMeleka/codeweight/cmd/codeweight@latest
```

With Homebrew:

```sh
brew tap AndrewMeleka/codeweight https://github.com/AndrewMeleka/codeweight
brew install --cask AndrewMeleka/codeweight/codeweight
```

With the install script (Linux/macOS, prebuilt binary):

```sh
curl -fsSL https://raw.githubusercontent.com/AndrewMeleka/codeweight/main/install.sh | sh
```

Or download a binary for Linux, macOS or Windows (amd64/arm64) from
[Releases](https://github.com/AndrewMeleka/codeweight/releases).

## Usage

```sh
codeweight [path]                       # scan, start the dashboard, open the browser
  --port 7777 --no-open --threshold 8000
  --host 0.0.0.0 --allow-host dash.example.com   # serve beyond localhost, e.g. behind a proxy

codeweight report [path] --format json|md|html -o file
codeweight ci [path] --min-score 70     # exit 1 if the health score is below
codeweight ignore [path]                # print a suggested .claudeignore
codeweight cache clear [path]           # remove .codeweight/
```

Flags for every scanning command:

| Flag | Meaning |
|---|---|
| `--threshold N` | token count at which a file is "large" (default 8000) |
| `--fresh` | delete `.codeweight/cache/` first and recompute everything (history is kept) |
| `--no-cache` | do not read or write `.codeweight/` (handy in CI) |
| `-v, --verbose` | print scan and cache statistics to stderr |

Tokens are counted with the `o200k_base` encoding. If it cannot be loaded,
codeweight falls back to a chars/4 estimate and says so.

### What gets scanned

codeweight respects `.gitignore` files, including nested ones. It always skips
`.git`, `node_modules`, `vendor`, `dist`, `build`, `venv`/`.venv`, `__pycache__`
and its own `.codeweight/`. It also skips symlinks, binary files (a NUL byte in
the first 8 KB) and files over 5 MB.

## Rules

| Rule | Category | Flags | Tokens saved |
|---|---|---|---|
| `large-file` | size | files with ≥ `--threshold` tokens (error at 3×). Lock, generated and agent-config files are left to their own rules | tokens above the threshold |
| `lock-file` | noise | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `go.sum`, `poetry.lock`, `Cargo.lock`, `Gemfile.lock`, `composer.lock`, … not excluded by an AI ignore file | the whole file |
| `generated-or-minified` | noise | `.min.` in the name, a `Code generated … DO NOT EDIT` or `@generated` comment, or ≥ 5 KB with an average line over 300 chars | the whole file |
| `embedded-data` | noise | in source files: base64 blobs, static inline SVG ≥ 1 KB, ≥ 50-line data literals, lines over 500 chars | estimated size of the embedded data |
| `big-folder` | structure | folders with more than 100 direct files | cost of listing the folder |
| `missing-ai-ignore` | config | no `.claudeignore` / `.cursorignore` / `.aiignore` while noise exists | sum of the noise |
| `big-agent-config` | config | `CLAUDE.md`, `AGENTS.md`, `.cursorrules`, `GEMINI.md`, … over 2000 tokens (error at 2×) | tokens above the limit |

Findings for files that an AI ignore file already excludes are dropped, because
those files are already handled.

## Health score

Every finding adds a penalty to its category:

```
penalty = severityWeight × 100 × min(tokensSaved, totalTokens) / totalTokens  +  severityFloor
```

| severity | weight | floor |
|---|---|---|
| info  | 0.25 | 0.5 |
| warn  | 1    | 1   |
| error | 2    | 3   |

- The floor counts small but real issues. Floors are capped at **15 per rule**, so
  hundreds of tiny findings cannot zero a score on their own.
- **Category score** = `100 − Σ penalties`, clamped to 0–100.
- **Overall score** = the weighted mean of the category scores: size 30%, noise 30%,
  config 25%, structure 15%, duplication 0% (no duplication rules yet).

The formula lives in one function, `report.Score` in
[`internal/report/score.go`](internal/report/score.go).

## The `.codeweight/` cache

Scanning creates `.codeweight/` in the project root. It contains a `.gitignore`
with `*`, so it is never committed.

```
.codeweight/
  meta.json          schema version, codeweight version, tokenizer, config hash
  cache/files.json   per-file results: size, mtime, sha256, tokens, lines, findings
  last-report.json   full report from the last run
  history/           one summary per run (newest 30 kept)
  lock               held while a run uses the cache
```

- If a file's size and mtime are unchanged, its cached entry is reused without
  reading the file. If they changed but the sha256 matches, the entry is reused
  too. Otherwise the file is re-analyzed. Entries for deleted files are dropped.
- Project-wide rules always re-run, using the cached per-file data.
- The whole cache is ignored when `meta.json` is missing or corrupt, or when the
  schema version, codeweight version, tokenizer or rule configuration changes.
- Writes are atomic (temp file + rename). If another run holds the lock,
  codeweight waits about 2 s, then runs without the cache and warns. A
  read-only project runs without the cache, with a notice. A corrupt cache is
  rebuilt; it never crashes the tool.

## Adding a rule

1. Create `internal/rules/<your_rule>.go` with a type that implements `Rule`:

   ```go
   type Rule interface {
       ID() string
       Category() string // size | noise | duplication | structure | config
       Check(p *model.Project) []model.Finding
   }
   ```

   If the rule only needs one file's content, also implement `FileRule`
   (`CheckFile(f, content, cfg)`) and have `Check` return `collect(p, r.ID())`.
   Its results are then cached per file. Project-wide rules implement only
   `Check`; they re-run on every scan from the cached per-file data.
2. Fill in every `Finding` field: a message, a concrete fix and an honest `TokensSaved`.
3. Register it in `All()` in `internal/rules/rule.go`. Order matters only for rules
   that read earlier findings.
4. Add cases to the table in `internal/rules/rules_test.go`, with a testdata
   project if you need one.
5. Adding a rule changes the cache config hash, so old caches are rebuilt
   automatically.

## Development

```sh
make test      # go test -race ./... and web unit tests
make lint      # go vet, golangci-lint, tsc
make web       # rebuild the dashboard into web/dist (needs Node 22 + pnpm)
make build     # build ./codeweight
```

The dashboard is React, Vite and TypeScript, styled with StyleX and using
TanStack Router, Query and Table. Its build output (`web/dist`) is committed and
embedded with `embed.FS`, so `go install` works without Node. CI fails if
`web/dist` is stale. For live UI work, run `codeweight . --no-open` and
`pnpm --dir web dev`. Vite proxies `/api` to port 7777.

## Roadmap

- Function-level size via tree-sitter
- Duplicate code detection (the `duplication` category)
- Import graph and a "context cost" per file
- Circular dependency detection
- Git churn hotspots
- Config file (`.codeweight.yaml`) for thresholds and disabled rules
- Score trend over time, using `.codeweight/history`

## License

[MIT](LICENSE)
