# codeweight

**See what makes your codebase heavy for AI coding tools.**

`codeweight` measures every file of a project the way an LLM sees it: **tokens**,
lines, size and extension. It writes a single self-contained `index.html`
(language bar, token map, sortable file list) and a Markdown `report.md`. There's
no server and no dependencies; open the HTML file from disk or commit the
Markdown.

It is a single static binary. It works fully offline: no network calls, no CDN,
and the tokenizer is embedded.

![codeweight report](docs/screenshot.png)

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
codeweight [path]          # same as `codeweight build [path]`
codeweight build [path]    # write .codeweight/index.html and report.md
codeweight serve [path]    # build, then open .codeweight/index.html in the browser
```

| Flag | Meaning |
|---|---|
| `--no-history` | do not keep a copy in `.codeweight/history/` |
| `-v, --verbose` | print scan statistics to stderr |

Tokens are counted with the `o200k_base` encoding. If it cannot be loaded,
codeweight falls back to a chars/4 estimate and says so.

## Output

```
.codeweight/
  .gitignore            "*", so nothing here is committed by accident
  index.html            the latest report
  report.md             the latest report, as Markdown
  history/
    2026-12-09_15-04-05/
      index.html        the report as it was at that build
      report.md
```

- `index.html` is one file. Its CSS, script and data are all inline, and it
  never fetches anything, so it works when opened straight from disk. It shows:
  - totals: tokens, files, lines, size
  - a GitHub-style language bar with each language's share of tokens
  - a treemap sized by tokens, lines or size, that you can click to zoom into folders
  - every file in a table you can sort and filter, with a bar for each file's
    share; on narrow screens the table turns into cards
- `report.md` has the totals, the language, by-extension and by-folder tables, and the 25
  largest files.
- Every build is also saved in `history/<date>/`, and the newest 30 are kept. To
  compare with an earlier run, open that folder's `index.html`.

### What gets scanned

Ignored files and folders are **not counted at all**: they're not read and they
don't appear in totals, the token map or any table. codeweight ignores:

- anything matched by `.gitignore`, including nested ones
- anything matched by an AI ignore file in the project root: `.claudeignore`,
  `.cursorignore` or `.aiignore`
- `.git`, `node_modules`, `vendor`, `dist`, `build`, `venv`/`.venv`,
  `__pycache__` and its own `.codeweight/`
- symlinks, binary files (a NUL byte in the first 8 KB) and files over 5 MB

## Development

```sh
make test      # go test -race ./...
make lint      # go vet, golangci-lint
make build     # build ./codeweight
```

The page template is [`internal/report/report.html`](internal/report/report.html):
plain HTML, CSS and JavaScript, embedded in the binary and rendered with
`html/template`.

## Roadmap

- Function-level size via tree-sitter
- Duplicate code detection
- Import graph and a "context cost" per file
- Git churn hotspots

## License

[MIT](LICENSE)
