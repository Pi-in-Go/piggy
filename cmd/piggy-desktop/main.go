package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/Pi-in-Go/piggy/internal/cli"
	piggyrt "github.com/Pi-in-Go/piggy/internal/runtime"
	"github.com/Pi-in-Go/piggy/internal/server"
	"github.com/egoist/mygo"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed logo.png
var appIconPNG []byte

const windowTitle = "Piggy"

func main() {
	os.Exit(cli.Run(os.Args[1:], runDesktop))
}

func runDesktop(args []string) int {
	fs := flag.NewFlagSet("piggy", flag.ContinueOnError)
	name := fs.String("name", piggyrt.DefaultInstanceName, "piggy instance name")
	dataDir := fs.String("data-dir", "", "explicit data directory override")
	cwd := fs.String("cwd", ".", "workspace directory")
	devTools := fs.Bool("devtools", false, "enable browser DevTools in desktop WebView")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	mygo.App.SetName("Piggy")
	if (*name == "" || *name == piggyrt.DefaultInstanceName) && !mygo.App.RequestSingleInstanceLock() {
		return 0
	}

	rt, err := piggyrt.Start(context.Background(), piggyrt.Options{
		Name:    *name,
		DataDir: *dataDir,
		CWD:     *cwd,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "piggy: runtime start failed: %v\n", err)
		return 1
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
		fmt.Fprintf(os.Stderr, "piggy: %v\n", err)
		return 1
	}

	ln, baseURL, err := srv.Listen()
	if err != nil {
		_ = rt.Close(context.Background())
		fmt.Fprintf(os.Stderr, "piggy: listen failed: %v\n", err)
		return 1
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

	if runtime.GOOS == "darwin" {
		mygo.App.OnWindowAllClosed(func() {})
	}
	mygo.App.OnQuit(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		_ = rt.Close(ctx)
	})

	var (
		mu             sync.Mutex
		appReady       bool
		pageReady      = map[*mygo.Window]bool{}
		pendingScripts = map[*mygo.Window][]string{}
		pendingLinks   []string
		lastLinkRaw    string
		lastLinkAt     time.Time
	)

	evalScript := func(win *mygo.Window, script string) {
		if win == nil || win.IsDestroyed() {
			return
		}
		mu.Lock()
		ready := pageReady[win]
		if !ready {
			pendingScripts[win] = append(pendingScripts[win], script)
			mu.Unlock()
			return
		}
		mu.Unlock()
		go func(p *mygo.Page, code string) {
			_, _ = p.Eval(code)
		}(win.Page(), script)
	}

	dispatchCustomEvent := func(win *mygo.Window, eventName string, detail any) {
		if win == nil {
			return
		}
		nameJSON, err := json.Marshal(eventName)
		if err != nil {
			return
		}
		var script string
		if detail == nil {
			script = fmt.Sprintf("window.dispatchEvent(new CustomEvent(%s));", nameJSON)
		} else {
			detailJSON, err := json.Marshal(detail)
			if err != nil {
				return
			}
			script = fmt.Sprintf("window.dispatchEvent(new CustomEvent(%s, { detail: %s }));", nameJSON, detailJSON)
		}
		evalScript(win, script)
	}

	openMainWindow := func() *mygo.Window {
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:                windowTitle,
			URL:                  baseURL,
			Width:                1360,
			Height:               860,
			MinWidth:             760,
			MinHeight:            540,
			StateKey:             "piggy-main-window",
			BackgroundColor:      "#101c1a",
			TitleBarStyle:        mygo.TitleBarHiddenInset,
			TitleBarHeight:       42,
			TrafficLightPosition: &mygo.Point{X: 14, Y: 14},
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
		page.OnDidFinishLoad(func() {
			mu.Lock()
			pageReady[w] = true
			queued := pendingScripts[w]
			delete(pendingScripts, w)
			mu.Unlock()
			if len(queued) > 0 {
				go func(p *mygo.Page, scripts []string) {
					for _, s := range scripts {
						_, _ = p.Eval(s)
					}
				}(page, queued)
			}
		})
		w.OnClosed(func() {
			mu.Lock()
			delete(pageReady, w)
			delete(pendingScripts, w)
			mu.Unlock()
		})
		_ = w.SetIcon(appIconPNG)
		w.Show()
		return w
	}

	ensureMainWindow := func(preferred *mygo.Window) *mygo.Window {
		if preferred != nil && !preferred.IsDestroyed() {
			if preferred.IsMinimized() {
				preferred.Restore()
			}
			preferred.Show()
			preferred.Focus()
			return preferred
		}
		if focused := mygo.FocusedWindow(); focused != nil && !focused.IsDestroyed() {
			if focused.IsMinimized() {
				focused.Restore()
			}
			focused.Show()
			focused.Focus()
			return focused
		}
		for _, w := range mygo.Windows() {
			if w != nil && !w.IsDestroyed() {
				if w.IsMinimized() {
					w.Restore()
				}
				w.Show()
				w.Focus()
				return w
			}
		}
		return openMainWindow()
	}

	openWorkspaceDialog := func(preferred *mygo.Window) {
		target := ensureMainWindow(preferred)
		go func() {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Parent:    target,
				Title:     "Open Workspace Folder",
				Directory: true,
			})
			if err != nil || len(paths) == 0 {
				return
			}
			chosen := strings.TrimSpace(paths[0])
			if chosen == "" {
				return
			}
			detail := map[string]any{"cwd": chosen}
			if payload, err := json.Marshal(map[string]string{"path": chosen}); err == nil {
				client := &http.Client{Timeout: 5 * time.Second}
				resp, err := client.Post(baseURL+"/api/workspace/select", "application/json", bytes.NewReader(payload))
				if err == nil {
					defer resp.Body.Close()
					if body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)); err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
						var parsed map[string]any
						if json.Unmarshal(body, &parsed) == nil {
							if c, ok := parsed["cwd"].(string); ok && strings.TrimSpace(c) != "" {
								detail["cwd"] = c
							}
							if recent, ok := parsed["recent"]; ok {
								detail["recent"] = recent
							}
						}
					}
				}
			}
			dispatchCustomEvent(ensureMainWindow(target), "piggy:workspace-changed", detail)
		}()
	}

	handleDeepLink := func(rawURL string) {
		link, ok := parsePigDeepLink(rawURL)
		if !ok {
			return
		}
		mu.Lock()
		now := time.Now()
		if link.Raw == lastLinkRaw && now.Sub(lastLinkAt) < 250*time.Millisecond {
			mu.Unlock()
			return
		}
		lastLinkRaw = link.Raw
		lastLinkAt = now
		if !appReady {
			pendingLinks = append(pendingLinks, link.Raw)
			mu.Unlock()
			return
		}
		mu.Unlock()

		win := ensureMainWindow(nil)
		dispatchCustomEvent(win, "piggy:deeplink", link)
	}

	_ = mygo.App.RegisterURLScheme("pig")
	mygo.App.OnOpenURL(func(rawURL string) {
		handleDeepLink(rawURL)
	})
	mygo.App.OnSecondInstance(func(secondArgs []string, workingDir string) {
		ensureMainWindow(nil)
		for _, rawURL := range extractPigDeepLinks(secondArgs) {
			handleDeepLink(rawURL)
		}
	})

	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			openMainWindow()
		}
	})
	mygo.App.WhenReady(func() {
		_ = mygo.App.Dock.SetIcon(appIconPNG)

		hasWorkspacesPlugin := false
		for _, p := range rt.Plugins().Plugins {
			if p.Name == "@piggy/workspaces" {
				hasWorkspacesPlugin = true
				break
			}
		}

		fileSubmenu := []*mygo.MenuItem{
			{
				Label:       "New Session",
				Accelerator: "CmdOrCtrl+N",
				Click: func(_ *mygo.MenuItem, win *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(win), "piggy:new-session", nil)
				},
			},
			{
				Label:       "New Durable Session",
				Accelerator: "CmdOrCtrl+Shift+N",
				Click: func(_ *mygo.MenuItem, win *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(win), "piggy:new-durable", nil)
				},
			},
		}
		if hasWorkspacesPlugin {
			fileSubmenu = append(fileSubmenu, &mygo.MenuItem{
				Label:       "Open Workspace...",
				Accelerator: "CmdOrCtrl+O",
				Click: func(_ *mygo.MenuItem, win *mygo.Window) {
					openWorkspaceDialog(win)
				},
			})
		}
		fileSubmenu = append(fileSubmenu,
			&mygo.MenuItem{
				Label:       "Open Home",
				Accelerator: "CmdOrCtrl+1",
				Click: func(_ *mygo.MenuItem, win *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(win), "piggy:navigate", map[string]string{"route": "home"})
				},
			},
			&mygo.MenuItem{
				Label:       "Open Coding",
				Accelerator: "CmdOrCtrl+2",
				Click: func(_ *mygo.MenuItem, win *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(win), "piggy:navigate", map[string]string{"route": "coding"})
				},
			},
			&mygo.MenuItem{
				Label:       "Open Admin",
				Accelerator: "CmdOrCtrl+3",
				Click: func(_ *mygo.MenuItem, win *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(win), "piggy:navigate", map[string]string{"route": "admin"})
				},
			},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleClose},
		)

		appMenu := mygo.NewMenu([]*mygo.MenuItem{
			{Role: mygo.RoleAppMenu},
			{
				Label:   "File",
				Submenu: fileSubmenu,
			},
			{Role: mygo.RoleEditMenu},
			{
				Label: "View",
				Submenu: []*mygo.MenuItem{
					{
						Label:       "Reload",
						Accelerator: "CmdOrCtrl+R",
						Click: func(_ *mygo.MenuItem, win *mygo.Window) {
							ensureMainWindow(win).Page().Reload()
						},
					},
					{
						Label:       "Toggle Inspector",
						Accelerator: "CmdOrCtrl+I",
						Click: func(_ *mygo.MenuItem, win *mygo.Window) {
							dispatchCustomEvent(ensureMainWindow(win), "piggy:toggle-inspector", nil)
						},
					},
					{
						Label:       "Toggle Theme",
						Accelerator: "CmdOrCtrl+Shift+T",
						Click: func(_ *mygo.MenuItem, win *mygo.Window) {
							dispatchCustomEvent(ensureMainWindow(win), "piggy:toggle-theme", nil)
						},
					},
				},
			},
			{Role: mygo.RoleWindowMenu},
		})
		mygo.App.SetMenu(appMenu)

		trayItems := []*mygo.MenuItem{
			{
				Label: "Show Piggy",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					ensureMainWindow(nil)
				},
			},
		}
		if hasWorkspacesPlugin {
			trayItems = append(trayItems, &mygo.MenuItem{
				Label: "Open Workspace...",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					openWorkspaceDialog(nil)
				},
			})
		}
		trayItems = append(trayItems,
			&mygo.MenuItem{
				Label: "Home",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(nil), "piggy:navigate", map[string]string{"route": "home"})
				},
			},
			&mygo.MenuItem{
				Label: "Coding",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(nil), "piggy:navigate", map[string]string{"route": "coding"})
				},
			},
			&mygo.MenuItem{
				Label: "Admin",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					dispatchCustomEvent(ensureMainWindow(nil), "piggy:navigate", map[string]string{"route": "admin"})
				},
			},
			mygo.Separator(),
			&mygo.MenuItem{
				Label: "Quit Piggy",
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					mygo.App.Quit()
				},
			},
		)
		trayMenu := mygo.NewMenu(trayItems)
		if tray, err := mygo.NewTray(mygo.TrayOptions{
			ID:      "piggy.tray",
			Icon:    appIconPNG,
			ToolTip: "Piggy — Pi-in-Go Desktop",
			Menu:    trayMenu,
		}); err == nil && tray != nil {
			mygo.App.OnQuit(func() { tray.Destroy() })
		}

		openMainWindow()

		mu.Lock()
		appReady = true
		queuedLinks := pendingLinks
		pendingLinks = nil
		mu.Unlock()
		for _, rawURL := range queuedLinks {
			if link, ok := parsePigDeepLink(rawURL); ok {
				dispatchCustomEvent(ensureMainWindow(nil), "piggy:deeplink", link)
			}
		}
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "piggy: %v\n", err)
		return 1
	}
	return 0
}

func originOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

type pigDeepLink struct {
	Raw   string `json:"url"`
	Route string `json:"route"`
	Tab   string `json:"tab,omitempty"`
	ID    string `json:"id,omitempty"`
}

func parsePigDeepLink(raw string) (pigDeepLink, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return pigDeepLink{}, false
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "pig") {
		return pigDeepLink{}, false
	}
	route := strings.ToLower(strings.TrimSpace(u.Host))
	if route == "" {
		return pigDeepLink{}, false
	}
	cleanPath := strings.Trim(u.Path, "/")
	var parts []string
	if cleanPath != "" {
		parts = strings.Split(cleanPath, "/")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
			if parts[i] == "" {
				return pigDeepLink{}, false
			}
		}
	}

	switch route {
	case "home", "coding":
		if len(parts) > 0 {
			return pigDeepLink{}, false
		}
		return pigDeepLink{
			Raw:   "pig://" + route,
			Route: route,
		}, true
	case "admin":
		if len(parts) > 1 {
			return pigDeepLink{}, false
		}
		link := pigDeepLink{
			Raw:   "pig://admin",
			Route: "admin",
		}
		if len(parts) == 1 {
			link.Tab = parts[0]
			link.Raw = "pig://admin/" + parts[0]
		}
		return link, true
	case "session", "durable":
		if len(parts) != 1 {
			return pigDeepLink{}, false
		}
		return pigDeepLink{
			Raw:   "pig://" + route + "/" + parts[0],
			Route: route,
			ID:    parts[0],
		}, true
	default:
		return pigDeepLink{}, false
	}
}

func extractPigDeepLinks(args []string) []string {
	var out []string
	for _, arg := range args {
		if link, ok := parsePigDeepLink(arg); ok {
			out = append(out, link.Raw)
		}
	}
	return out
}
