package scan

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

// AlwaysSkipDirs are directory names that are never scanned.
var AlwaysSkipDirs = map[string]bool{
	".git":         true,
	".hg":          true,
	".svn":         true,
	".codeweight":  true,
	"node_modules": true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
	"venv":         true,
	".venv":        true,
	"__pycache__":  true,
}

// AIIgnoreFileNames are the AI tool ignore files codeweight recognises.
var AIIgnoreFileNames = []string{".claudeignore", ".cursorignore", ".aiignore"}

// matcher is a compiled ignore file anchored at a directory (slash path, "." for root).
type matcher struct {
	base string
	m    *ignore.GitIgnore
}

func (m matcher) match(rel string, isDir bool) bool {
	sub := rel
	if m.base != "." {
		if !strings.HasPrefix(rel, m.base+"/") {
			return false
		}
		sub = strings.TrimPrefix(rel, m.base+"/")
	}
	if isDir {
		sub += "/"
	}
	return m.m.MatchesPath(sub)
}

func compileFile(absPath, base string) (matcher, bool) {
	b, err := os.ReadFile(absPath)
	if err != nil {
		return matcher{}, false
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	return matcher{base: base, m: ignore.CompileIgnoreLines(lines...)}, true
}

// Matchers is a set of ignore files; a path is ignored if any of them matches.
type Matchers []matcher

// Match reports whether rel (slash-separated, relative to root) is ignored.
func (ms Matchers) Match(rel string, isDir bool) bool {
	for _, m := range ms {
		if m.match(rel, isDir) {
			return true
		}
	}
	return false
}

// LoadAIIgnore compiles the AI ignore files at root. It returns the matchers
// and the names of the files that exist.
func LoadAIIgnore(root string) (Matchers, []string) {
	var ms Matchers
	var found []string
	for _, name := range AIIgnoreFileNames {
		if m, ok := compileFile(filepath.Join(root, name), "."); ok {
			ms = append(ms, m)
			found = append(found, name)
		}
	}
	return ms, found
}

// parentDirs returns "a", "a/b" for "a/b/c".
func parentDirs(rel string) []string {
	var out []string
	d := path.Dir(rel)
	for d != "." && d != "/" {
		out = append([]string{d}, out...)
		d = path.Dir(d)
	}
	return out
}
