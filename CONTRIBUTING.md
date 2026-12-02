# Contributing to codeweight

Thanks for helping! Issues and pull requests are welcome.

## Setup

- Go (version in `go.mod`)
- [golangci-lint](https://golangci-lint.run/) v2
- Node 22 and pnpm, only if you change the dashboard in `web/`

```sh
git clone https://github.com/AndrewMeleka/codeweight
cd codeweight
make check     # lint + tests
go run ./cmd/codeweight .
```

## Guidelines

- **Keep it offline.** codeweight must never make network calls. The dashboard
  must not load anything from a CDN.
- **Keep dependencies minimal.** If a PR adds a Go module, explain why the
  standard library is not enough.
- **Every rule gets table-driven tests** in `internal/rules/rules_test.go`, using
  the projects in `testdata/` (or a new small one). See "Adding a rule" in the
  README.
- **Findings must be actionable.** Each one needs a clear message, a concrete fix
  and an honest `TokensSaved` estimate.
- If you change the score formula, update `report.Score`, its tests and the README
  together.
- If you change the cache format, bump `cache.SchemaVersion`.
- If you change the dashboard, run `make web` and commit `web/dist`. CI checks
  that it is up to date.
- Before pushing, run `make check`: `go vet`, `golangci-lint run`, `go test -race`,
  `tsc` and the web tests must all pass.

## Commit messages

Use a short imperative subject ("Add duplicate detection rule"), then a body
that explains why if it isn't obvious.

## Releasing

Push a tag `vX.Y.Z`. The release workflow runs GoReleaser and publishes binaries
for linux/darwin/windows on amd64/arm64.
