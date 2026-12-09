// Package output writes a report to .codeweight/: the latest index.html and
// report.md at the top, plus a copy of both in history/<date>/ for every build.
package output

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/report"
)

// Names of the files and folders codeweight writes.
const (
	DirName    = ".codeweight"
	HTMLName   = "index.html"
	MDName     = "report.md"
	HistoryDir = "history"
	// HistoryKeep is how many history folders are kept; older ones are removed.
	HistoryKeep = 30
	// TimeFormat names history folders; it sorts chronologically.
	TimeFormat = "2006-01-02_15-04-05"
)

// legacy is what older codeweight versions (with a file cache) left behind.
var legacy = []string{"cache", "meta.json", "last-report.json", "lock"}

// Dir returns the .codeweight directory of a project root.
func Dir(root string) string { return filepath.Join(root, DirName) }

// Result says where a build was written.
type Result struct {
	HTML, Markdown string // top-level (latest) files
	History        string // history folder of this build, "" with noHistory
}

// Write renders r and writes it to dir (normally Dir(root)). Unless noHistory
// is set, it also writes the same files to dir/history/<date>/ and prunes
// history to the newest HistoryKeep folders.
func Write(dir string, r *report.Report, noHistory bool) (Result, error) {
	var html, md bytes.Buffer
	if err := report.WriteHTML(&html, r); err != nil {
		return Result{}, err
	}
	if err := report.WriteMarkdown(&md, r); err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Result{}, err
	}
	// Keep generated output out of git, as before.
	gi := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(gi); os.IsNotExist(err) {
		_ = writeFileAtomic(gi, []byte("*\n"))
	}
	removeLegacy(dir)

	res := Result{HTML: filepath.Join(dir, HTMLName), Markdown: filepath.Join(dir, MDName)}
	if !noHistory {
		h, err := newHistoryDir(filepath.Join(dir, HistoryDir), r.GeneratedAt)
		if err != nil {
			return Result{}, err
		}
		if err := writeBoth(h, html.Bytes(), md.Bytes()); err != nil {
			return Result{}, err
		}
		res.History = h
		prune(filepath.Join(dir, HistoryDir), HistoryKeep)
	}
	if err := writeBoth(dir, html.Bytes(), md.Bytes()); err != nil {
		return Result{}, err
	}
	return res, nil
}

func writeBoth(dir string, html, md []byte) error {
	if err := writeFileAtomic(filepath.Join(dir, HTMLName), html); err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, MDName), md)
}

// newHistoryDir creates history/<date>, adding -2, -3… if that name is taken.
func newHistoryDir(parent string, t time.Time) (string, error) {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	base := t.Local().Format(TimeFormat)
	for i := 1; ; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s-%d", base, i)
		}
		p := filepath.Join(parent, name)
		err := os.Mkdir(p, 0o755)
		if err == nil {
			return p, nil
		}
		if !os.IsExist(err) {
			return "", err
		}
	}
}

// prune keeps the newest keep history folders. Folder names sort chronologically.
func prune(parent string, keep int) {
	ents, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	var dirs []string
	for _, e := range ents {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Strings(dirs)
	for len(dirs) > keep {
		_ = os.RemoveAll(filepath.Join(parent, dirs[0]))
		dirs = dirs[1:]
	}
}

// removeLegacy deletes the file cache and JSON history of older versions.
func removeLegacy(dir string) {
	for _, name := range legacy {
		_ = os.RemoveAll(filepath.Join(dir, name))
	}
	ents, _ := os.ReadDir(filepath.Join(dir, HistoryDir))
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			_ = os.Remove(filepath.Join(dir, HistoryDir, e.Name()))
		}
	}
}

// writeFileAtomic writes data to a temp file in the same directory and
// renames it over path, so readers never see a partial file.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-"+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // no-op after a successful rename
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
