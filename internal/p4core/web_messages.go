// This file ports upstream apps/p4/src/web/messages.ts: the base page's own
// English message catalog ("pi.page") shown when signed out or in a browser
// too old for Pi.
package p4core

import (
	"fmt"

	"github.com/Pi-in-Go/PiG/chord/next/surfaces"
)

// PagePluginName is the namespace of the base page's messages.
const PagePluginName = "pi.page"

// PageMessageKeys lists all message keys in pi.page in upstream order.
var PageMessageKeys = []string{
	"signedOut",
	"signInHere",
	"ownerLink",
	"tooOld",
	"updateBrowser",
}

var pageMessages = mustDefineMessages(PagePluginName, surfaces.LocaleCatalog{
	Locale: "en",
	Catalog: surfaces.Catalog{
		"signedOut":     "Signed out",
		"signInHere":    "Open a sign-in link to use Piggy here.",
		"ownerLink":     "On the computer Piggy runs on, the piggy command prints the owner's sign-in link.",
		"tooOld":        "This browser is too old for Piggy",
		"updateBrowser": "Open Piggy in a current Chrome, Safari or Firefox, or update this browser.",
	},
})

// PageMessages returns the base page's message catalog ("pi.page").
func PageMessages() *surfaces.Messages {
	return pageMessages
}

func mustDefineMessages(namespace string, catalogs ...surfaces.LocaleCatalog) *surfaces.Messages {
	m, err := surfaces.DefineMessages(namespace, catalogs...)
	if err != nil {
		panic(fmt.Sprintf("p4core: define messages %q: %v", namespace, err))
	}
	return m
}
