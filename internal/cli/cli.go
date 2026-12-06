package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Pi-in-Go/piggy/internal/fleet"
	"github.com/Pi-in-Go/piggy/internal/runtime"
	"github.com/Pi-in-Go/piggy/internal/server"
)

// Run dispatches piggy CLI subcommands. If defaultDesktop is non-nil, bare `piggy`
// (or `piggy desktop` / `piggy --cwd ...`) invokes defaultDesktop; otherwise it starts the web server.
func Run(args []string, defaultDesktop func([]string) int) int {
	if os.Getenv(runtime.WorkerEnvVar) == "1" {
		return runtime.RunWorkerProcess(args)
	}
	if len(args) == 0 {
		if defaultDesktop != nil {
			return defaultDesktop(nil)
		}
		return RunServer(nil)
	}

	switch args[0] {
	case "_worker":
		return runtime.RunWorkerProcess(args[1:])
	case "desktop", "gui", "app":
		if defaultDesktop != nil {
			return defaultDesktop(args[1:])
		}
		fmt.Fprintln(os.Stderr, "piggy: desktop GUI not compiled into this headless binary; use `piggy server`")
		return 2
	case "server", "serve":
		return RunServer(args[1:])
	case "apply":
		return RunApply(args[1:])
	case "status":
		return RunStatus(args[1:])
	case "list", "ls":
		return RunList(args[1:])
	case "stop":
		return RunStop(args[1:])
	case "harnesses", "fleet":
		return RunHarnesses()
	case "sessions":
		return RunSessions(args[1:])
	case "version", "--version", "-v":
		fmt.Printf("piggy %s\n", server.Version)
		return 0
	case "help", "--help", "-h":
		PrintUsage(defaultDesktop != nil)
		return 0
	default:
		if strings.HasPrefix(args[0], "-") {
			if defaultDesktop != nil {
				return defaultDesktop(args)
			}
			return RunServer(args)
		}
		fmt.Fprintf(os.Stderr, "piggy: unknown subcommand %q\n\n", args[0])
		PrintUsage(defaultDesktop != nil)
		return 2
	}
}

func PrintUsage(hasDesktop bool) {
	if hasDesktop {
		fmt.Println(`piggy - PiG Desktop & Web App (Chord + Durable + mygo)

Usage:
  piggy [--name default] [--data-dir PATH] [--cwd .] [--devtools]                  Launch native Piggy desktop window
  piggy server [--name default] [--data-dir PATH] [--host 127.0.0.1] [--port 8799] [--cwd .] [--allow-remote]
  piggy apply  [--name default] [--data-dir PATH]   Hot-reload plugins on a running instance (with auto-rollback)
  piggy status [--name default] [--data-dir PATH]   Show Chord, Durable, plugins, and URL for a running instance
  piggy list                                        List instances under ~/.pig/piggy/
  piggy stop   [--name default] [--data-dir PATH]   Gracefully stop a running instance
  piggy harnesses                                   List discovered pig-* harness binaries
  piggy sessions [--limit 40]                       List discovered multi-harness sessions
  piggy version                                     Print piggy version`)
		return
	}
	fmt.Println(`piggy - PiG Self-Hosting Runtime & Web App

Usage:
  piggy [server] [--name default] [--data-dir PATH] [--host 127.0.0.1] [--port 8799] [--cwd .] [--allow-remote]
  piggy apply  [--name default] [--data-dir PATH]   Hot-reload plugins on a running instance (with auto-rollback)
  piggy status [--name default] [--data-dir PATH]   Show Chord, Durable, plugins, and URL for a running instance
  piggy list                                        List instances under ~/.pig/piggy/
  piggy stop   [--name default] [--data-dir PATH]   Gracefully stop a running instance
  piggy harnesses                                   List discovered pig-* harness binaries
  piggy sessions [--limit 40]                       List discovered multi-harness sessions
  piggy version                                     Print piggy version`)
}
func RunServer(args []string) int {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	name := fs.String("name", runtime.DefaultInstanceName, "instance name under ~/.pig/piggy/<name>")
	dataDir := fs.String("data-dir", "", "override instance data directory (default ~/.pig/piggy/<name>)")
	host := fs.String("host", "127.0.0.1", "bind host (loopback-only unless --allow-remote)")
	port := fs.Int("port", 8799, "bind port (0 for ephemeral)")
	cwd := fs.String("cwd", ".", "workspace directory")
	allowRemote := fs.Bool("allow-remote", false, "allow binding to non-loopback addresses")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:    *name,
		DataDir: *dataDir,
		CWD:     *cwd,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy: failed to start runtime: %v\n", err)
		return 1
	}
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = rt.Close(shutCtx)
	}()

	srv, err := server.New(server.Config{
		Host:        *host,
		Port:        *port,
		AllowRemote: *allowRemote,
		CWD:         *cwd,
		Runtime:     rt,
		OnStop:      stop,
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
	if err := rt.SetURL(url); err != nil {
		fmt.Fprintf(os.Stderr, "piggy: warning: could not update instance.json: %v\n", err)
	}

	st := rt.Status()
	harnesses := fleet.DiscoverHarnesses()
	fmt.Printf("Piggy [%s] listening at %s\n", st.Name, url)
	fmt.Printf("  Data dir:    %s\n", st.DataDir)
	fmt.Printf("  Plugins dir: %s\n", st.PluginsDir)
	if st.ChordActive {
		fmt.Printf("  Chord:       active (%s, %d plugins)\n", st.ChordURL, len(st.Plugins))
	} else {
		fmt.Printf("  Chord:       inactive (%s)\n", st.ChordError)
	}
	if st.DurableActive {
		fmt.Printf("  Durable:     active (%s, %d conversations)\n", st.DurablePath, st.DurableSessions)
	} else {
		fmt.Printf("  Durable:     inactive (%s)\n", st.DurableError)
	}
	fmt.Printf("  Harnesses:   %d discovered\n", len(harnesses))
	if st.Name == runtime.DefaultInstanceName {
		fmt.Printf("  Hot reload:  edit plugins in %s, then run `piggy apply`\n", st.PluginsDir)
	} else {
		fmt.Printf("  Hot reload:  edit plugins in %s, then run `piggy apply --name %s`\n", st.PluginsDir, st.Name)
	}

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

func RunApply(args []string) int {
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	name := fs.String("name", runtime.DefaultInstanceName, "instance name")
	dataDir := fs.String("data-dir", "", "override instance data directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	meta, err := runtime.ReadInstance(*name, *dataDir, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy apply: instance %q not found (%v)\n", runtime.NormalizeName(*name), err)
		return 1
	}
	if meta.URL == "" {
		fmt.Fprintf(os.Stderr, "piggy apply: instance %q has no URL recorded\n", meta.Name)
		return 1
	}

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Post(strings.TrimRight(meta.URL, "/")+"/api/plugins/apply", "application/json", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy apply: failed to reach %s: %v\n", meta.URL, err)
		return 1
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result runtime.ApplyResult
	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Fprintf(os.Stderr, "piggy apply: unexpected response (HTTP %d): %s\n", resp.StatusCode, strings.TrimSpace(string(body)))
		return 1
	}

	if result.OK {
		reloaded := "none (already up to date)"
		if len(result.ReloadedPlugins) > 0 {
			reloaded = strings.Join(result.ReloadedPlugins, ", ")
		}
		fmt.Printf("piggy apply [%s]: ok in %dms (apply #%d)\n", meta.Name, result.DurationMs, result.ApplyCount)
		fmt.Printf("  Reloaded: %s\n", reloaded)
		if len(result.Steps) > 0 {
			fmt.Printf("  Steps:    %s\n", strings.Join(result.Steps, " -> "))
		}
		return 0
	}

	if result.RolledBack {
		fmt.Fprintf(os.Stderr, "piggy apply [%s]: FAILED — rolled back to previous good plugins (%dms)\n", meta.Name, result.DurationMs)
	} else {
		fmt.Fprintf(os.Stderr, "piggy apply [%s]: FAILED (%dms)\n", meta.Name, result.DurationMs)
	}
	for _, msg := range result.Errors {
		fmt.Fprintf(os.Stderr, "  error: %s\n", msg)
	}
	if len(result.Errors) == 0 && result.Error != "" {
		fmt.Fprintf(os.Stderr, "  error: %s\n", result.Error)
	}
	return 1
}

func RunStatus(args []string) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	name := fs.String("name", runtime.DefaultInstanceName, "instance name")
	dataDir := fs.String("data-dir", "", "override instance data directory")
	asJSON := fs.Bool("json", false, "output raw JSON status")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	meta, err := runtime.ReadInstance(*name, *dataDir, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy status: instance %q is not running (%v)\n", runtime.NormalizeName(*name), err)
		return 1
	}

	client := &http.Client{Timeout: 5 * time.Second}
	rtResp, err := client.Get(strings.TrimRight(meta.URL, "/") + "/api/runtime")
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy status: instance %q (pid %d) unreachable at %s: %v\n", meta.Name, meta.PID, meta.URL, err)
		return 1
	}
	defer rtResp.Body.Close()

	rtBody, _ := io.ReadAll(rtResp.Body)
	if *asJSON {
		fmt.Println(strings.TrimSpace(string(rtBody)))
		return 0
	}

	var st runtime.RuntimeStatus
	if err := json.Unmarshal(rtBody, &st); err != nil {
		fmt.Fprintf(os.Stderr, "piggy status: invalid JSON from /api/runtime: %v\n", err)
		return 1
	}

	var health struct {
		OK           bool   `json:"ok"`
		Version      string `json:"version"`
		HarnessCount int    `json:"harnessCount"`
		ActiveRuns   int    `json:"activeRuns"`
	}
	if hResp, herr := client.Get(strings.TrimRight(meta.URL, "/") + "/api/health"); herr == nil {
		_ = json.NewDecoder(hResp.Body).Decode(&health)
		_ = hResp.Body.Close()
	}

	fmt.Printf("Instance:    %s (pid %d)\n", st.Name, st.PID)
	fmt.Printf("URL:         %s\n", st.URL)
	if health.Version != "" {
		fmt.Printf("Version:     %s (harnesses: %d, active runs: %d)\n", health.Version, health.HarnessCount, health.ActiveRuns)
	}
	fmt.Printf("Data dir:    %s\n", st.DataDir)
	fmt.Printf("Plugins dir: %s\n", st.PluginsDir)
	if st.ChordActive {
		fmt.Printf("Chord:       active (%s)\n", st.ChordURL)
	} else {
		fmt.Printf("Chord:       inactive (%s)\n", st.ChordError)
	}
	if st.DurableActive {
		fmt.Printf("Durable:     active (%s, %d conversations)\n", st.DurablePath, st.DurableSessions)
	} else {
		fmt.Printf("Durable:     inactive (%s)\n", st.DurableError)
	}
	fmt.Printf("Applies:     %d", st.ApplyCount)
	if st.LastApplyAt != nil {
		fmt.Printf(" (last: %s)", st.LastApplyAt.Local().Format(time.RFC3339))
	}
	fmt.Println()
	if st.LastApplyError != "" {
		fmt.Printf("Last error:  %s\n", st.LastApplyError)
	}
	if len(st.Plugins) > 0 {
		fmt.Println("Plugins:")
		w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(w, "  NAME\tSOURCE\tSTATUS\tPATH")
		for _, p := range st.Plugins {
			fmt.Fprintf(w, "  %s\t%s\t%s\t%s\n", p.Name, p.Source, p.Status, p.Path)
		}
		_ = w.Flush()
	}
	return 0
}

func RunList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return 2
	}

	instances, err := runtime.ListInstances("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy list: %v\n", err)
		return 1
	}
	if len(instances) == 0 {
		fmt.Println("No piggy instances found under ~/.pig/piggy/")
		return 0
	}

	client := &http.Client{Timeout: 2 * time.Second}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSTATE\tPID\tURL\tAPPLIES\tDATA DIR")
	for _, inst := range instances {
		state := "stale"
		if inst.Alive {
			state = "running"
			if inst.URL != "" {
				if resp, err := client.Get(strings.TrimRight(inst.URL, "/") + "/api/health"); err == nil {
					_ = resp.Body.Close()
					if resp.StatusCode == http.StatusOK {
						state = "healthy"
					}
				}
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%d\t%s\n",
			inst.Name,
			state,
			inst.PID,
			inst.URL,
			inst.ApplyCount,
			inst.DataDir,
		)
	}
	_ = w.Flush()
	return 0
}

func RunStop(args []string) int {
	fs := flag.NewFlagSet("stop", flag.ContinueOnError)
	name := fs.String("name", runtime.DefaultInstanceName, "instance name")
	dataDir := fs.String("data-dir", "", "override instance data directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	meta, err := runtime.ReadInstance(*name, *dataDir, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy stop: instance %q not found (%v)\n", runtime.NormalizeName(*name), err)
		return 1
	}

	if meta.URL != "" {
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Post(strings.TrimRight(meta.URL, "/")+"/api/runtime/stop", "application/json", nil)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				fmt.Printf("piggy stop [%s]: shutdown requested at %s\n", meta.Name, meta.URL)
				return 0
			}
		}
	}

	if meta.PID > 0 && runtime.IsProcessAlive(meta.PID) {
		proc, err := os.FindProcess(meta.PID)
		if err == nil {
			if err := proc.Signal(syscall.SIGTERM); err == nil {
				fmt.Printf("piggy stop [%s]: sent SIGTERM to pid %d\n", meta.Name, meta.PID)
				return 0
			}
		}
	}

	if errors.Is(err, os.ErrNotExist) {
		return 1
	}
	fmt.Fprintf(os.Stderr, "piggy stop [%s]: instance (pid %d) is not running\n", meta.Name, meta.PID)
	return 1
}

func RunHarnesses() int {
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

func RunSessions(args []string) int {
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
