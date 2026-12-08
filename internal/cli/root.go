// Package cli implements the codeweight command line.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AndrewMeleka/codeweight/internal/cache"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/report"
	"github.com/AndrewMeleka/codeweight/internal/version"
)

// ExitError makes Execute exit with Code without printing a usage message.
type ExitError struct {
	Code int
	Msg  string
}

func (e *ExitError) Error() string { return e.Msg }

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	cmd := NewRoot()
	if err := cmd.Execute(); err != nil {
		var ee *ExitError
		if errors.As(err, &ee) {
			if ee.Msg != "" {
				fmt.Fprintln(os.Stderr, ee.Msg)
			}
			return ee.Code
		}
		fmt.Fprintln(os.Stderr, "codeweight:", err)
		return 2
	}
	return 0
}

// NewRoot builds the command tree.
func NewRoot() *cobra.Command {
	var sf scanFlags
	var srv serveFlags
	root := &cobra.Command{
		Use:   "codeweight [path]",
		Short: "Find what makes a codebase heavy for AI coding tools",
		Long: "codeweight scans a project, finds what makes it heavy or wasteful for AI coding tools,\n" +
			"and opens a local dashboard. Every finding says what is wrong, how to fix it,\n" +
			"and how many tokens the fix saves.",
		Version:       version.Version,
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return serve(cmd, pathArg(args), sf, srv)
		},
	}
	pf := root.PersistentFlags()
	pf.IntVar(&sf.threshold, "threshold", model.DefaultConfig().LargeFileTokens, "token count at which a file is flagged as large")
	pf.BoolVar(&sf.fresh, "fresh", false, "delete .codeweight/cache before scanning and recompute everything")
	pf.BoolVar(&sf.noCache, "no-cache", false, "do not read or write .codeweight/")
	pf.BoolVarP(&sf.verbose, "verbose", "v", false, "print scan and cache statistics to stderr")
	root.MarkFlagsMutuallyExclusive("fresh", "no-cache")
	root.Flags().StringVar(&srv.host, "host", "127.0.0.1", "address for the dashboard server to listen on (0.0.0.0 for all interfaces)")
	root.Flags().IntVar(&srv.port, "port", 7777, "port for the dashboard server")
	root.Flags().StringSliceVar(&srv.allowHosts, "allow-host", nil, "extra Host name the dashboard answers to, e.g. behind a reverse proxy (repeatable)")
	root.Flags().BoolVar(&srv.noOpen, "no-open", false, "do not open the browser")

	root.AddCommand(reportCmd(&sf), ciCmd(&sf), ignoreCmd(&sf), cacheCmd())
	return root
}

func reportCmd(sf *scanFlags) *cobra.Command {
	var format, out string
	cmd := &cobra.Command{
		Use:   "report [path]",
		Short: "Write a report as json, md or html",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := scan(pathArg(args), *sf, true, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			if out == "" || out == "-" {
				return report.Write(cmd.OutOrStdout(), r, format)
			}
			f, err := os.Create(out)
			if err != nil {
				return err
			}
			if err := report.Write(f, r, format); err != nil {
				f.Close()
				return err
			}
			return f.Close()
		},
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: "+strings.Join(report.Formats, "|"))
	cmd.Flags().StringVarP(&out, "output", "o", "", "write to file instead of stdout")
	return cmd
}

func ciCmd(sf *scanFlags) *cobra.Command {
	var minScore int
	cmd := &cobra.Command{
		Use:   "ci [path]",
		Short: "Exit with status 1 if the health score is below --min-score",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := scan(pathArg(args), *sf, false, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			printSummary(w, r)
			if r.Scores.Overall < minScore {
				return &ExitError{Code: 1, Msg: fmt.Sprintf("codeweight: FAIL: score %d is below --min-score %d", r.Scores.Overall, minScore)}
			}
			fmt.Fprintf(w, "PASS: score %d >= %d\n", r.Scores.Overall, minScore)
			return nil
		},
	}
	cmd.Flags().IntVar(&minScore, "min-score", 70, "minimum overall health score")
	return cmd
}

func ignoreCmd(sf *scanFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "ignore [path]",
		Short: "Print a suggested .claudeignore",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := scan(pathArg(args), *sf, false, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			_, err = io.WriteString(cmd.OutOrStdout(), r.SuggestedIgnore)
			return err
		},
	}
}

func cacheCmd() *cobra.Command {
	c := &cobra.Command{Use: "cache", Short: "Manage the .codeweight/ cache"}
	c.AddCommand(&cobra.Command{
		Use:   "clear [path]",
		Short: "Remove the whole .codeweight/ folder",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := pathArg(args)
			if err := cache.Clear(root); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "removed %s\n", cache.Dir(root))
			return nil
		},
	})
	return c
}

func printSummary(w io.Writer, r *report.Report) {
	fmt.Fprintf(w, "%s: score %d/100, %s tokens in %s files, %d findings (%s tokens saveable)\n",
		r.Project, r.Scores.Overall, report.Num(r.Totals.Tokens), report.Num(r.Totals.Files),
		len(r.Findings), report.Num(r.Totals.TokensSaved))
	for _, c := range model.Categories {
		fmt.Fprintf(w, "  %-12s %3d\n", c, r.Scores.Categories[c])
	}
	n := len(r.Findings)
	if n > 10 {
		n = 10
	}
	for _, f := range r.Findings[:n] {
		fmt.Fprintf(w, "  [%s] %s: %s (saves %s)\n", f.Severity, f.RuleID, f.Message, report.Num(f.TokensSaved))
	}
	if len(r.Findings) > n {
		fmt.Fprintf(w, "  … and %d more\n", len(r.Findings)-n)
	}
}
