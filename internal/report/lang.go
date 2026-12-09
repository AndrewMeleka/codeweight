package report

import (
	"hash/fnv"
	"sort"
	"strings"
)

// Language is a language's share of the project, for the language bar.
type Language struct {
	Name   string  `json:"name"`
	Color  string  `json:"color"`
	Tokens int     `json:"tokens"`
	Files  int     `json:"files"`
	Lines  int     `json:"lines"`
	Bytes  int64   `json:"bytes"`
	Pct    float64 `json:"pct"` // share of total tokens, 0-100
}

type lang struct{ name, color string }

// Colours follow GitHub Linguist so the bar looks familiar.
var (
	goLang   = lang{"Go", "#00ADD8"}
	tsLang   = lang{"TypeScript", "#3178c6"}
	jsLang   = lang{"JavaScript", "#f1e05a"}
	pyLang   = lang{"Python", "#3572A5"}
	cppLang  = lang{"C++", "#f34b7d"}
	shLang   = lang{"Shell", "#89e051"}
	mdLang   = lang{"Markdown", "#083fa1"}
	yamlLang = lang{"YAML", "#cb171e"}
	htmlLang = lang{"HTML", "#e34c26"}
	textLang = lang{"Text", "#a0a0a0"}
	jsonLang = lang{"JSON", "#5b6b7a"}
	lockLang = lang{"Lockfile", "#7a6a5a"}
)

var langByExt = map[string]lang{
	".go": goLang, "go.mod": {"Go Module", "#375eab"}, "go.sum": {"Go Checksums", "#375eab"},
	".ts": tsLang, ".tsx": tsLang, ".mts": tsLang, ".cts": tsLang,
	".js": jsLang, ".jsx": jsLang, ".mjs": jsLang, ".cjs": jsLang,
	".py": pyLang, ".pyi": pyLang, ".ipynb": {"Jupyter Notebook", "#DA5B0B"},
	".rs": {"Rust", "#dea584"}, ".java": {"Java", "#b07219"}, ".kt": {"Kotlin", "#A97BFF"}, ".kts": {"Kotlin", "#A97BFF"},
	".scala": {"Scala", "#c22d40"}, ".groovy": {"Groovy", "#4298b8"}, ".gradle": {"Gradle", "#02303a"},
	".c": {"C", "#555555"}, ".h": {"C", "#555555"},
	".cc": cppLang, ".cpp": cppLang, ".cxx": cppLang, ".hpp": cppLang, ".hh": cppLang,
	".cs": {"C#", "#178600"}, ".fs": {"F#", "#b845fc"}, ".vb": {"Visual Basic", "#945db7"},
	".swift": {"Swift", "#F05138"}, ".m": {"Objective-C", "#438eff"}, ".mm": {"Objective-C++", "#6866fb"},
	".rb": {"Ruby", "#701516"}, ".php": {"PHP", "#4F5D95"}, ".pl": {"Perl", "#0298c3"}, ".lua": {"Lua", "#000080"},
	".dart": {"Dart", "#00B4AB"}, ".ex": {"Elixir", "#6e4a7e"}, ".exs": {"Elixir", "#6e4a7e"},
	".erl": {"Erlang", "#B83998"}, ".hs": {"Haskell", "#5e5086"}, ".clj": {"Clojure", "#db5855"},
	".ml": {"OCaml", "#ef7a08"}, ".elm": {"Elm", "#60B5CC"}, ".zig": {"Zig", "#ec915c"}, ".nim": {"Nim", "#ffc200"},
	".r": {"R", "#198CE7"}, ".jl": {"Julia", "#a270ba"}, ".sol": {"Solidity", "#AA6746"},
	".sh": shLang, ".bash": shLang, ".zsh": shLang, ".fish": {"Fish", "#4aae47"}, ".ps1": {"PowerShell", "#012456"},
	".html": htmlLang, ".htm": htmlLang, ".css": {"CSS", "#663399"}, ".scss": {"SCSS", "#c6538c"},
	".sass": {"Sass", "#a53b70"}, ".less": {"Less", "#1d365d"},
	".vue": {"Vue", "#41b883"}, ".svelte": {"Svelte", "#ff3e00"}, ".astro": {"Astro", "#ff5a03"},
	".md": mdLang, ".mdx": {"MDX", "#fcb32c"}, ".rst": {"reStructuredText", "#141414"}, ".txt": textLang,
	".json": jsonLang, ".jsonc": jsonLang, ".yaml": yamlLang, ".yml": yamlLang, ".toml": {"TOML", "#9c4221"},
	".xml": {"XML", "#0060ac"}, ".csv": {"CSV", "#237346"}, ".svg": {"SVG", "#ff9900"},
	".sql": {"SQL", "#e38c00"}, ".graphql": {"GraphQL", "#e10098"}, ".proto": {"Protocol Buffer", "#4a90d9"},
	".tf": {"HCL", "#844FBA"}, ".nix": {"Nix", "#7e7eff"},
	".lock": lockLang, "package-lock.json": lockLang, "yarn.lock": lockLang, "pnpm-lock.yaml": lockLang,
	"Makefile": {"Makefile", "#427819"}, "Dockerfile": {"Dockerfile", "#384d54"},
	"LICENSE": textLang, "COPYING": textLang, "NOTICE": textLang,
	".gitignore": {"Ignore List", "#8c8c8c"}, ".claudeignore": {"Ignore List", "#8c8c8c"},
}

// fallback colours for extensions Linguist colours are not listed for.
var fallbackColors = []string{"#2f7ebc", "#d1603d", "#3b9c6c", "#a256b4", "#c99a1d", "#cf4f84", "#2a9fa6", "#7a6bd1"}

// languageOf maps a file (by path and extension) to its language. Lockfiles
// are matched by name first; unknown extensions become their own "language".
func languageOf(p, ext string) lang {
	base := p[strings.LastIndexByte(p, '/')+1:]
	if l, ok := langByExt[base]; ok {
		return l
	}
	if l, ok := langByExt[ext]; ok {
		return l
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(ext))
	return lang{ext, fallbackColors[h.Sum32()%uint32(len(fallbackColors))]}
}

func languages(r *Report) []Language {
	m := map[string]*Language{}
	for _, f := range r.Files {
		l := languageOf(f.Path, f.Ext)
		x := m[l.name]
		if x == nil {
			x = &Language{Name: l.name, Color: l.color}
			m[l.name] = x
		}
		x.Tokens += f.Tokens
		x.Lines += f.Lines
		x.Bytes += f.Size
		x.Files++
	}
	out := make([]Language, 0, len(m))
	for _, x := range m {
		if r.Totals.Tokens > 0 {
			x.Pct = 100 * float64(x.Tokens) / float64(r.Totals.Tokens)
		}
		out = append(out, *x)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tokens != out[j].Tokens {
			return out[i].Tokens > out[j].Tokens
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// barLanguages is ls with everything past the heaviest 8 merged into "Other",
// as GitHub does, so the bar and legend stay readable.
func barLanguages(ls []Language) []Language {
	const keep = 8
	if len(ls) <= keep+1 {
		return ls
	}
	out := append([]Language(nil), ls[:keep]...)
	o := Language{Name: "Other", Color: "#8c8c8c"}
	for _, x := range ls[keep:] {
		o.Tokens += x.Tokens
		o.Lines += x.Lines
		o.Bytes += x.Bytes
		o.Files += x.Files
		o.Pct += x.Pct
	}
	return append(out, o)
}
