// Package analyze walks a project and measures every text file concurrently:
// size, extension, lines and tokens.
package analyze

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/scan"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

// Options configures Run.
type Options struct {
	Counter token.Counter
	Workers int
}

// Stats describes what a run looked at and what it skipped.
type Stats struct {
	Files   int          `json:"files"`
	Skipped scan.Skipped `json:"skipped"`
}

// Result is the output of Run.
type Result struct {
	Project *model.Project
	Stats   Stats
}

// Run analyzes the project at root. Files matched by .gitignore or by an AI
// ignore file at the root (.claudeignore, .cursorignore, .aiignore) are not
// read or counted.
func Run(root string, opts Options) (*Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if opts.Counter == nil {
		opts.Counter = token.Estimate{}
	}
	if opts.Workers <= 0 {
		opts.Workers = runtime.GOMAXPROCS(0)
	}
	aiIgnore, ignoreFiles := scan.LoadAIIgnore(root)
	entries, skipped, err := scan.Walk(root, aiIgnore)
	if err != nil {
		return nil, err
	}

	type out struct {
		f      *model.File
		binary bool
		err    bool
	}
	results := make([]out, len(entries))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < opts.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				f, binary, err := analyzeOne(entries[i], opts.Counter)
				results[i] = out{f, binary, err != nil}
			}
		}()
	}
	for i := range entries {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	stats := Stats{Skipped: skipped}
	p := &model.Project{Root: root, Name: filepath.Base(root), IgnoreFiles: ignoreFiles}
	for _, r := range results {
		switch {
		case r.err:
			stats.Skipped.Other++
		case r.binary:
			stats.Skipped.Binary++
		default:
			p.Files = append(p.Files, r.f)
		}
	}
	stats.Files = len(p.Files)
	return &Result{Project: p, Stats: stats}, nil
}

func analyzeOne(e scan.Entry, counter token.Counter) (f *model.File, binary bool, err error) {
	content, err := os.ReadFile(e.Abs)
	if err != nil {
		return nil, false, err
	}
	if scan.IsBinary(content) {
		return nil, true, nil
	}
	return &model.File{
		Path:   e.Rel,
		Ext:    scan.Ext(e.Rel),
		Size:   int64(len(content)),
		Tokens: counter.Count(content),
		Lines:  scan.CountLines(content),
	}, false, nil
}
