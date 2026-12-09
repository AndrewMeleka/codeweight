package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/AndrewMeleka/codeweight/internal/analyze"
	"github.com/AndrewMeleka/codeweight/internal/output"
	"github.com/AndrewMeleka/codeweight/internal/report"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

// build scans path, writes the reports and returns the path of index.html.
func build(cmd *cobra.Command, path string, f flags) (string, error) {
	out := cmd.OutOrStdout()
	r, root, err := scan(path, f, cmd.ErrOrStderr())
	if err != nil {
		return "", err
	}
	res, err := output.Write(output.Dir(root), r, f.noHistory)
	if err != nil {
		return "", err
	}
	printSummary(out, r)
	fmt.Fprintf(out, "\nWrote %s\n      %s\n", res.HTML, res.Markdown)
	if res.History != "" {
		fmt.Fprintf(out, "History: %s\n", res.History)
	}
	return res.HTML, nil
}

// scan measures the project at path. Warnings go to stderr.
func scan(path string, f flags, stderr io.Writer) (*report.Report, string, error) {
	root, err := filepath.Abs(path)
	if err != nil {
		return nil, "", err
	}
	st, err := os.Stat(root)
	if err != nil {
		return nil, "", err
	}
	if !st.IsDir() {
		return nil, "", fmt.Errorf("%s is not a directory", path)
	}
	var warnings []string
	counter, terr := token.Default()
	if terr != nil {
		w := fmt.Sprintf("warning: tokenizer unavailable (%v); using chars/4 estimate", terr)
		warnings = append(warnings, w)
		fmt.Fprintln(stderr, "codeweight:", w)
	}

	start := time.Now()
	res, err := analyze.Run(root, analyze.Options{Counter: counter})
	if err != nil {
		return nil, "", err
	}
	r := report.Build(res, counter.Name(), time.Now())
	r.Warnings = warnings
	if f.verbose {
		s := res.Stats
		fmt.Fprintf(stderr, "codeweight: %d files in %s (skipped: %d ignored, %d binary, %d too large, %d other)\n",
			s.Files, time.Since(start).Round(time.Millisecond),
			s.Skipped.Ignored, s.Skipped.Binary, s.Skipped.TooLarge, s.Skipped.Other)
	}
	return r, root, nil
}
