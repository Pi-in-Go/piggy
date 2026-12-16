//go:build ios || android

package main

import (
	_ "embed"
	"log"
	"path/filepath"
	"strings"

	"github.com/Pi-in-Go/piggy/internal/mobilehost"
	"github.com/egoist/mygo"
)

//go:embed logo.png
var appIconPNG []byte

func main() {
	mygo.App.SetName("Piggy")
	var home string
	var page *mygo.Page
	// Never accept an owner token, destination, or command via a custom scheme.
	mygo.App.OnOpenURL(func(raw string) {
		if page != nil && strings.TrimSuffix(raw, "/") == "piggy://home" {
			_ = page.LoadURL(home)
		}
	})
	mygo.App.WhenReady(func() {
		dir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			mygo.Dialog.Error("Piggy", "App storage is unavailable.")
			return
		}
		host, err := mobilehost.Start(filepath.Join(dir, "mobile"), appIconPNG)
		if err != nil {
			mygo.Dialog.Error("Piggy", "Could not open the private mobile workspace.")
			return
		}
		mygo.App.OnQuit(host.Close)
		home = host.URL
		// The remote origin is never trusted with native bindings. Its own sign-in
		// page redeems owner links, exactly as in a browser.
		var open func()
		open = func() {
			w := mygo.NewWindow(mygo.WindowOptions{Title: "Piggy", URL: home, Page: mygo.PageOptions{Untrusted: true, DevTools: mygo.DevToolsDisabled, SwipeNavigation: true, PinchZoom: true}})
			current := w.Page()
			page = current
			current.OnWillNavigate(func(e *mygo.NavigateEvent) {
				if !host.CanNavigate(e.URL) {
					e.PreventDefault()
				}
			})
			// Android can commit redirects without asking OnWillNavigate. Never
			// navigate with an owner token, even on the first hop.
			current.OnDidNavigate(func(raw string) {
				if !host.CanNavigate(raw) {
					current.Stop()
					_ = current.LoadURL(home)
				}
			})
			current.OnRenderProcessGone(func(string) {
				if current == page {
					open()
					w.Destroy()
				}
			})
			current.OnDidFailLoad(func(e *mygo.LoadError) {
				if current == page && strings.HasPrefix(e.URL, "https://") {
					_ = current.LoadURL(home)
					mygo.Dialog.Error("Connection failed", "Check the server address, network and TLS certificate.")
				}
			})
			w.Show()
		}
		open()
	})
	if err := mygo.App.Run(); err != nil {
		log.Print("Piggy mobile host stopped: ", err)
	}
}
