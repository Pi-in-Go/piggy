package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"net/url"
	"os"
	"runtime"
	"time"

	piggyrt "github.com/Pi-in-Go/piggy/internal/runtime"
	"github.com/Pi-in-Go/piggy/internal/server"
	"github.com/egoist/mygo"
)

//go:embed logo.png
var appIconPNG []byte

const windowTitle = "Piggy"

func main() {
	name := flag.String("name", piggyrt.DefaultInstanceName, "piggy instance name")
	dataDir := flag.String("data-dir", "", "explicit data directory override")
	cwd := flag.String("cwd", ".", "workspace directory")
	devTools := flag.Bool("devtools", false, "enable browser DevTools in desktop WebView")
	flag.Parse()

	rt, err := piggyrt.Start(context.Background(), piggyrt.Options{
		Name:    *name,
		DataDir: *dataDir,
		CWD:     *cwd,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy-desktop: runtime start failed: %v\n", err)
		os.Exit(1)
	}

	srv, err := server.New(server.Config{
		Host:    "127.0.0.1",
		Port:    0, // OS-assigned ephemeral loopback port
		CWD:     *cwd,
		Runtime: rt,
		OnStop: func() {
			mygo.App.Quit()
		},
	})
	if err != nil {
		_ = rt.Close(context.Background())
		fmt.Fprintf(os.Stderr, "piggy-desktop: %v\n", err)
		os.Exit(1)
	}

	ln, baseURL, err := srv.Listen()
	if err != nil {
		_ = rt.Close(context.Background())
		fmt.Fprintf(os.Stderr, "piggy-desktop: listen failed: %v\n", err)
		os.Exit(1)
	}
	_ = rt.SetURL(baseURL)

	go func() {
		_ = srv.Serve(ln)
	}()
	allowedOrigin := originOf(baseURL)
	dt := mygo.DevToolsDisabled
	if *devTools || mygo.IsDev() {
		dt = mygo.DevToolsEnabled
	}

	mygo.App.SetName("Piggy")
	if runtime.GOOS == "darwin" {
		mygo.App.OnWindowAllClosed(func() {})
	}
	mygo.App.OnQuit(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		_ = rt.Close(ctx)
	})

	openMainWindow := func() {
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:           windowTitle,
			URL:             baseURL,
			Width:           1360,
			Height:          860,
			MinWidth:        760,
			MinHeight:       540,
			StateKey:        "piggy-main-window",
			BackgroundColor: "#101c1a",
			Page: mygo.PageOptions{
				Untrusted: true,
				DevTools:  dt,
			},
		})
		page := w.Page()
		page.OnPageTitleUpdated(func(e *mygo.TitleEvent) { e.PreventDefault() })
		page.OnWillNavigate(func(e *mygo.NavigateEvent) {
			if e.URL == "about:blank" || originOf(e.URL) == allowedOrigin {
				return
			}
			e.PreventDefault()
			if e.UserInitiated {
				_ = mygo.Shell.OpenExternal(e.URL)
			}
		})
		page.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
			if req.UserInitiated {
				_ = mygo.Shell.OpenExternal(req.URL)
			}
			return nil
		})
		_ = w.SetIcon(appIconPNG)
		w.Show()
	}

	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			openMainWindow()
		}
	})
	mygo.App.WhenReady(func() {
		_ = mygo.App.Dock.SetIcon(appIconPNG)
		openMainWindow()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "piggy-desktop: %v\n", err)
		os.Exit(1)
	}
}

func originOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}
