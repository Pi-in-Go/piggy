package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Pi-in-Go/piggy/internal/fleet"
	"github.com/Pi-in-Go/piggy/internal/server"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		return runServer(nil)
	}

	switch args[0] {
	case "server", "serve":
		return runServer(args[1:])
	case "harnesses", "fleet":
		return runHarnesses()
	case "sessions":
		return runSessions(args[1:])
	case "version", "--version", "-v":
		fmt.Printf("piggy %s\n", server.Version)
		return 0
	case "help", "--help", "-h":
		printUsage()
		return 0
	default:
		if strings.HasPrefix(args[0], "-") {
			return runServer(args)
		}
		fmt.Fprintf(os.Stderr, "piggy: unknown subcommand %q\n\n", args[0])
		printUsage()
		return 2
	}
}

func printUsage() {
	fmt.Println(`piggy - PiG Multi-Harness Web & Desktop Workbench

Usage:
  piggy [server] [--host 127.0.0.1] [--port 8799] [--cwd .] [--allow-remote]
  piggy harnesses                  List discovered pig-* harness binaries
  piggy sessions [--limit 40]      List discovered multi-harness sessions
  piggy version                    Print piggy version`)
}

func runServer(args []string) int {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	host := fs.String("host", "127.0.0.1", "bind host (loopback-only unless --allow-remote)")
	port := fs.Int("port", 8799, "bind port (0 for ephemeral)")
	cwd := fs.String("cwd", ".", "workspace directory")
	allowRemote := fs.Bool("allow-remote", false, "allow binding to non-loopback addresses")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	srv, err := server.New(server.Config{
		Host:        *host,
		Port:        *port,
		AllowRemote: *allowRemote,
		CWD:         *cwd,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy: %v\n", err)
		return 1
	}

	ln, url, err := srv.Listen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy: listen failed: %v\n", err)
		return 1
	}

	harnesses := fleet.DiscoverHarnesses()
	fmt.Printf("Piggy Workbench listening at %s (%d harnesses discovered)\n", url, len(harnesses))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
		return 0
	case err := <-errCh:
		if err != nil {
			fmt.Fprintf(os.Stderr, "piggy: server error: %v\n", err)
			return 1
		}
		return 0
	}
}

func runHarnesses() int {
	harnesses := fleet.DiscoverHarnesses()
	if len(harnesses) == 0 {
		fmt.Println("No pig* harnesses discovered in ~/.local/bin")
		return 0
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tSIZE\tCAPABILITIES\tBINARY")
	for _, h := range harnesses {
		fmt.Fprintf(w, "%s\t%s\t%.1f MB\t%s\t%s\n",
			h.ID,
			h.Name,
			float64(h.Size)/(1024*1024),
			strings.Join(h.Capabilities, ","),
			h.BinaryPath,
		)
	}
	_ = w.Flush()
	return 0
}

func runSessions(args []string) int {
	fs := flag.NewFlagSet("sessions", flag.ContinueOnError)
	limit := fs.Int("limit", 40, "maximum sessions to display")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	sessions := fleet.DiscoverSessions(fleet.DiscoverOptions{Limit: *limit})
	if len(sessions) == 0 {
		fmt.Println("No multi-harness sessions discovered.")
		return 0
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "HARNESS\tUPDATED\tPROJECT\tTITLE")
	for _, s := range sessions {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			s.Harness,
			s.UpdatedAt.Local().Format("2006-01-02 15:04"),
			s.Project,
			s.Title,
		)
	}
	_ = w.Flush()
	return 0
}
