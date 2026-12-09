// Package scan walks a project tree, applying ignore rules.
package scan

import (
	"bytes"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// MaxFileSize is the largest file that is scanned (5 MB).
const MaxFileSize = 5 << 20

// Entry is a candidate file found by Walk. Content has not been read yet.
type Entry struct {
	Rel  string // slash-separated, relative to root
	Abs  string
	Size int64
}

// Skipped counts files that were excluded and why.
type Skipped struct {
	Ignored  int `json:"ignored"`
	TooLarge int `json:"tooLarge"`
	Binary   int `json:"binary"`
	Other    int `json:"other"`
}

// Walk lists every candidate file under root, honouring .gitignore files
// (nested ones included), extra (e.g. the AI ignore files from LoadAIIgnore),
// AlwaysSkipDirs, symlinks (skipped) and MaxFileSize. Ignored directories are
// pruned and ignored files are only counted in Skipped.Ignored.
func Walk(root string, extra Matchers) ([]Entry, Skipped, error) {
	var (
		entries []Entry
		skipped Skipped
		gi      = map[string]matcher{} // dir -> its .gitignore
	)
	ignored := func(rel string, isDir bool) bool {
		if extra.Match(rel, isDir) {
			return true
		}
		dirs := append([]string{"."}, parentDirs(rel)...)
		for _, d := range dirs {
			if m, ok := gi[d]; ok && m.match(rel, isDir) {
				return true
			}
		}
		return false
	}
	loadDir := func(abs, rel string) {
		if m, ok := compileFile(filepath.Join(abs, ".gitignore"), rel); ok {
			gi[rel] = m
		}
	}

	err := filepath.WalkDir(root, func(abs string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() && abs != root {
				skipped.Other++
				return fs.SkipDir
			}
			if abs == root {
				return err
			}
			skipped.Other++
			return nil
		}
		relOS, _ := filepath.Rel(root, abs)
		rel := filepath.ToSlash(relOS)
		if d.IsDir() {
			if abs == root {
				loadDir(abs, ".")
				return nil
			}
			if AlwaysSkipDirs[d.Name()] || ignored(rel, true) {
				return fs.SkipDir
			}
			loadDir(abs, rel)
			return nil
		}
		if !d.Type().IsRegular() { // symlinks, devices, sockets
			skipped.Other++
			return nil
		}
		if ignored(rel, false) {
			skipped.Ignored++
			return nil
		}
		info, err := d.Info()
		if err != nil {
			skipped.Other++
			return nil
		}
		if info.Size() > MaxFileSize {
			skipped.TooLarge++
			return nil
		}
		entries = append(entries, Entry{Rel: rel, Abs: abs, Size: info.Size()})
		return nil
	})
	sort.Slice(entries, func(i, j int) bool { return entries[i].Rel < entries[j].Rel })
	return entries, skipped, err
}

// IsBinary reports whether content looks binary (a NUL byte in the first 8 KB).
func IsBinary(content []byte) bool {
	head := content
	if len(head) > 8000 {
		head = head[:8000]
	}
	return bytes.IndexByte(head, 0) >= 0
}

// CountLines counts lines the way editors do: a trailing line without '\n' counts.
func CountLines(content []byte) int {
	if len(content) == 0 {
		return 0
	}
	n := bytes.Count(content, []byte{'\n'})
	if content[len(content)-1] != '\n' {
		n++
	}
	return n
}

// Ext returns the lower-case extension of a slash path, or the file name for
// dotfiles/extensionless files (e.g. "Makefile").
func Ext(rel string) string {
	e := path.Ext(rel)
	if e == "" || e == path.Base(rel) {
		return path.Base(rel)
	}
	return strings.ToLower(e)
}
