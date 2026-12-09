// Package cli implements the codeweight command line.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/AndrewMeleka/codeweight/internal/report"
	"github.com/AndrewMeleka/codeweight/internal/version"
)

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	if err := NewRoot().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "codeweight:", err)
		return 2
	}
	return 0
}

// flags are shared by every command.
type flags struct {
	noHistory bool
	verbose   bool
}

// openBrowser is replaced in tests.
var openBrowser = OpenBrowser

// NewRoot builds the command tree.
func NewRoot() *cobra.Command {
	var f flags
	buildRun := func(cmd *cobra.Command, args []string) error {
		_, err := build(cmd, pathArg(args), f)
		return err
	}
	root := &cobra.Command{
		Use:   "codeweight [path]",
		Short: "Measure how heavy a codebase is for AI coding tools",
		Long: "codeweight measures every file of a project (tokens, lines, size, extension) and\n" +
			"writes a self-contained HTML page and a Markdown report to .codeweight/.\n" +
			"Each build is also kept in .codeweight/history/<date>/.\n\n" +
			"Files matched by .gitignore, .claudeignore, .cursorignore or .aiignore are not counted.",
		Version:       version.Version,
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          buildRun,
	}
	pf := root.PersistentFlags()
	pf.BoolVar(&f.noHistory, "no-history", false, "do not keep a copy in .codeweight/history/")
	pf.BoolVarP(&f.verbose, "verbose", "v", false, "print scan statistics to stderr")

	root.AddCommand(&cobra.Command{
		Use:   "build [path]",
		Short: "Write .codeweight/index.html and report.md (the default command)",
		Args:  cobra.MaximumNArgs(1),
		RunE:  buildRun,
	}, &cobra.Command{
		Use:   "serve [path]",
		Short: "Build, then open .codeweight/index.html in the browser",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			html, err := build(cmd, pathArg(args), f)
			if err != nil {
				return err
			}
			if err := openBrowser(fileURL(html)); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "codeweight: could not open a browser (%v); open %s manually\n", err, html)
			}
			return nil
		},
	})
	return root
}

func printSummary(w io.Writer, r *report.Report) {
	fmt.Fprintf(w, "%s: %s tokens in %s files, %s lines, %s\n",
		r.Project, report.Num(r.Totals.Tokens), report.Num(r.Totals.Files),
		report.Num(r.Totals.Lines), report.Bytes(r.Totals.Bytes))
	for _, e := range r.Extensions[:min(5, len(r.Extensions))] {
		fmt.Fprintf(w, "  %-14s %12s tokens  %6s  %s files\n", e.Name, report.Num(e.Tokens),
			report.Pct(e.Tokens, r.Totals.Tokens), report.Num(e.Files))
	}
}

func pathArg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return "."
}
