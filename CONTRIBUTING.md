# Contributing to codeweight

Thanks for helping! Issues and pull requests are welcome.

## Setup

- Go (version in `go.mod`)
- [golangci-lint](https://golangci-lint.run/) v2

```sh
git clone https://github.com/AndrewMeleka/codeweight
cd codeweight
make check     # lint + tests
go run ./cmd/codeweight .
```

## Guidelines

- **Keep it offline.** codeweight must never make network calls, and the
  generated `index.html` must stay one self-contained file: no CDN, no external
  assets, no `fetch`.
- **Keep dependencies minimal.** If a PR adds a Go module, explain why the
  standard library is not enough. The page is plain HTML, CSS and JavaScript in
  `internal/report/report.html`, so there is no frontend toolchain.
- **Ignored means not counted.** Anything matched by `.gitignore` or an AI ignore
  file must never be read or show up in any number.
- Before pushing, run `make check`: `go vet`, `golangci-lint run` and
  `go test -race` must all pass.

## Commit messages

Use a short imperative subject ("Add duplicate detection rule"), then a body
that explains why if it isn't obvious.

## Releasing

Push a tag `vX.Y.Z`. The release workflow runs GoReleaser and publishes binaries
for linux/darwin/windows on amd64/arm64.
