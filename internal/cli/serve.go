package cli

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/AndrewMeleka/codeweight/internal/server"
	"github.com/AndrewMeleka/codeweight/web"
)

// serveFlags configure the dashboard server.
type serveFlags struct {
	host       string
	port       int
	allowHosts []string
	noOpen     bool
}

// serve scans path, starts the dashboard and opens the browser.
func serve(cmd *cobra.Command, path string, sf scanFlags, f serveFlags) error {
	out := cmd.OutOrStdout()
	r, err := scan(path, sf, true, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	printSummary(out, r)

	ln, err := server.Listen(f.host, f.port)
	if err != nil {
		return fmt.Errorf("cannot listen on %s port %d: %w", f.host, f.port, err)
	}
	addr := ln.Addr().(*net.TCPAddr)
	urlHost := "localhost"
	if !addr.IP.IsLoopback() && !addr.IP.IsUnspecified() {
		urlHost = addr.IP.String()
	}
	url := fmt.Sprintf("http://%s/", net.JoinHostPort(urlHost, strconv.Itoa(addr.Port)))
	fmt.Fprintf(out, "\nDashboard: %s  (Ctrl+C to stop)\n", url)
	if !addr.IP.IsLoopback() {
		fmt.Fprintf(cmd.ErrOrStderr(), "codeweight: listening on %s, reachable from other machines; requests must use a loopback host or one given with --allow-host\n", addr)
	}
	if !f.noOpen {
		if err := server.OpenBrowser(url); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "codeweight: could not open a browser (%v); open %s manually\n", err, url)
		}
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return server.Serve(ctx, ln, server.Handler(r, web.Dist(), f.allowHosts...))
}
