package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// serve scans and prints a summary. The dashboard server is added in the next step.
func serve(cmd *cobra.Command, path string, sf scanFlags, _ int, _ bool) error {
	r, err := scan(path, sf, true, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	printSummary(cmd.OutOrStdout(), r)
	fmt.Fprintln(cmd.OutOrStdout(), "(dashboard not implemented yet)")
	return nil
}
