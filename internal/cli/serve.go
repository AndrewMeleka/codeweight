package cli

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/AndrewMeleka/codeweight/internal/server"
	"github.com/AndrewMeleka/codeweight/web"
)

// serve scans path, starts the dashboard on localhost and opens the browser.
func serve(cmd *cobra.Command, path string, sf scanFlags, port int, noOpen bool) error {
	out := cmd.OutOrStdout()
	r, err := scan(path, sf, true, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	printSummary(out, r)

	ln, err := server.Listen(port)
	if err != nil {
		return fmt.Errorf("cannot listen on port %d: %w", port, err)
	}
	url := fmt.Sprintf("http://localhost:%d/", ln.Addr().(*net.TCPAddr).Port)
	fmt.Fprintf(out, "\nDashboard: %s  (Ctrl+C to stop)\n", url)
	if !noOpen {
		if err := server.OpenBrowser(url); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "codeweight: could not open a browser (%v); open %s manually\n", err, url)
		}
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return server.Serve(ctx, ln, server.Handler(r, web.Dist()))
}
