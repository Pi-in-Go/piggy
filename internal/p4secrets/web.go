package p4secrets

import (
	"github.com/Pi-in-Go/PiG/chord/next/host"
	"github.com/Pi-in-Go/PiG/chord/next/surfaces"
	"github.com/Pi-in-Go/piggy/internal/base"
)

// ServeWebFacet contributes the secrets plugin's person-facing error translations
// to the host's Translations registry.
// Upstream: apps/p4/plugins/secrets/web.ts:6-8.
func ServeWebFacet(_ host.FacetHost, self host.FacetSelf) error {
	return self.Contribute(base.EraseRegistry(surfaces.Translations), Messages.Translations)
}
