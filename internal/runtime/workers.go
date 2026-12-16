package runtime

import (
	"context"
	"fmt"
	"github.com/Pi-in-Go/PiG/chord/delta"
	"github.com/Pi-in-Go/PiG/chord/next/contracts"
	"github.com/Pi-in-Go/PiG/chord/next/data"
	chordhost "github.com/Pi-in-Go/PiG/chord/next/host"
	chordapp "github.com/Pi-in-Go/PiG/chord/nextnode/app"
	"github.com/Pi-in-Go/PiG/chord/nextnode/plugins"
	"github.com/Pi-in-Go/PiG/chord/nextnode/plugins/model"
	"github.com/Pi-in-Go/PiG/chord/nextnode/workers"
	"github.com/Pi-in-Go/piggy/internal/base"
	"github.com/Pi-in-Go/piggy/internal/files"
	"github.com/Pi-in-Go/piggy/internal/harness"
	"github.com/Pi-in-Go/piggy/internal/harness/environments"
	"github.com/Pi-in-Go/piggy/internal/harness/tools"
	"github.com/Pi-in-Go/piggy/internal/mentions"
	"github.com/Pi-in-Go/piggy/internal/providers"
	"github.com/Pi-in-Go/piggy/internal/terminals"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	// WorkerEnvVar signals that this piggy process was spawned as a Chord worker.
	WorkerEnvVar = "PIGGY_CHORD_WORKER"
	// WorkerAPIEnvVar passes the server's @piggy/app/v1 module path to spawned workers.
	WorkerAPIEnvVar = "PIGGY_CHORD_API_MODULE"
	// WorkerWebAPIEnvVar passes the server's @piggy/app/v1/web module path to spawned workers.
	WorkerWebAPIEnvVar = "PIGGY_CHORD_WEB_API_MODULE"
	// DefaultWorkerIdleTimeout is the idle shutdown duration for Chord session workers.
	DefaultWorkerIdleTimeout = 5 * time.Minute
)

// SessionHostKind is Piggy's per-session Chord worker host kind (`session`, param `session`).
var SessionHostKind = base.SessionHostKind

// WorkerStatus describes the runtime's Chord worker configuration and live worker count.
type WorkerStatus struct {
	Enabled       bool     `json:"enabled"`
	Kinds         []string `json:"kinds"`
	ActiveWorkers int      `json:"activeWorkers"`
	IdleMs        int64    `json:"idleMs"`
}

// SessionAccessChecker evaluates whether a principal may reach a session worker.
// When non-nil, it backs AppWorkerKind.Authorize alongside the Chord route admission
// (base.AdmitRoute / base.SessionAccess).
type SessionAccessChecker func(principal data.Principal, session base.SessionId) bool

func buildWorkerKinds(apiModulePath, webAPIModulePath string, checkAccess SessionAccessChecker) []chordapp.AppWorkerKind {
	exe, err := os.Executable()
	if err != nil || strings.TrimSpace(exe) == "" {
		return nil
	}
	env := map[string]string{
		WorkerEnvVar:       "1",
		WorkerAPIEnvVar:    apiModulePath,
		WorkerWebAPIEnvVar: webAPIModulePath,
	}
	return []chordapp.AppWorkerKind{
		{
			Kind:     SessionHostKind,
			Entry:    exe,
			ExecArgv: []string{"_worker"},
			Env:      env,
			Facet:    "worker",
			Start: func(address contracts.Address, _ context.Context) (delta.JsonValue, error) {
				sess, _ := address.Params.Value("session").(string)
				return delta.JsonObjectOf(
					"kind", address.Kind,
					"key", address.Key,
					"session", sess,
				), nil
			},
			Authorize: func(principal data.Principal, address contracts.Address) bool {
				parsed, ok := base.ParsePrincipal(principal)
				if !ok {
					return false
				}
				switch parsed.Kind {
				case "server":
					return true
				case "worker":
					// A worker never reaches another session's worker (apps/p4/src/server.ts:658).
					return false
				case "person":
					if checkAccess == nil {
						// Until a sessions plugin serves SessionAccess, no person reaches a worker.
						return false
					}
					sess, _ := address.Params.Value("session").(string)
					return checkAccess(principal, base.SessionId(sess))
				default:
					return false
				}
			},
			IdleMs: func() time.Duration { return DefaultWorkerIdleTimeout },
		},
	}
}

// BuildWorkerFacets returns the Go Chord worker host facets for a session worker:
// harness registries, Things harness-parts registries, environments worker facet,
// terminal tools, and the CodingTools harness part contribution.
func BuildWorkerFacets(rt *base.WorkerRuntime, bindings mentions.WorkerBindings, envsGetter func() map[base.KindName]environments.MachineEnvironment) []chordhost.HostFacet {
	if envsGetter == nil {
		envsGetter = func() map[base.KindName]environments.MachineEnvironment {
			return map[base.KindName]environments.MachineEnvironment{
				base.KindName(environments.ThisDevice.Name): environments.ThisDeviceWorkerEnv(),
			}
		}
	}
	return []chordhost.HostFacet{
		{Name: "p4.worker", Facet: base.WorkerCoreFacet(rt)},
		{Name: "p4.harness", Facet: harness.HarnessWorkerFacet()},
		{Name: "p4.things.harness", Facet: harness.ThingsHarnessRegistriesFacet()},
		{Name: "p4.environments.worker", Facet: environments.WorkerFacet(envsGetter)},
		{Name: mentions.PluginName, Facet: mentions.WorkerFacet(bindings)},
		{Name: files.PluginName, Facet: files.WorkerFacet()},
		{Name: terminals.PluginName, Facet: terminals.WorkerFacet()},
		{
			Name: "p4.tools.worker",
			Facet: chordhost.DefineFacet(func(_ chordhost.FacetHost, self chordhost.FacetSelf) error {
				return self.Contribute(
					base.EraseRegistry(harness.ThingHarnessPartsRegistry),
					[]harness.ThingHarness{tools.CodingPart(nil)},
				)
			}),
		},
		{
			Name: "p4.providers.worker",
			Facet: chordhost.DefineFacet(func(h chordhost.FacetHost, self chordhost.FacetSelf) error {
				return providers.ServeWorkerFacet(h, self)
			}),
		},
	}
}

// RunWorkerProcess runs the current process as a Chord worker host.
// It resolves the API module path from args (`--api-module PATH`) or PIGGY_CHORD_API_MODULE,
// then hands off to chordapp.StartWorker (which blocks until the server stops this worker).
func RunWorkerProcess(args []string) int {
	apiModulePath := strings.TrimSpace(os.Getenv(WorkerAPIEnvVar))
	webAPIModulePath := strings.TrimSpace(os.Getenv(WorkerWebAPIEnvVar))

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--api-module":
			if i+1 < len(args) {
				apiModulePath = args[i+1]
				i++
			}
		case "--web-api-module":
			if i+1 < len(args) {
				webAPIModulePath = args[i+1]
				i++
			}
		}
	}

	if apiModulePath == "" {
		tmpDir, err := os.MkdirTemp("", "piggy-worker-api-*")
		if err != nil {
			fmt.Fprintf(os.Stderr, "piggy worker: create api temp dir: %v\n", err)
			return 1
		}
		defer os.RemoveAll(tmpDir)
		apiModulePath = tmpDir + string(os.PathSeparator) + "v1.mjs"
		if err := os.WriteFile(apiModulePath, []byte(piggyAPIv1MJS), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "piggy worker: write fallback api module: %v\n", err)
			return 1
		}
	}

	modules := plugins.HostPackages{
		"@piggy/app/v1": apiModulePath,
	}
	if webAPIModulePath != "" {
		modules["@piggy/app/v1/web"] = webAPIModulePath
	}

	chordapp.StartWorker(chordapp.WorkerOptions{
		API: chordapp.AppAPI{
			Name:     "@piggy/app",
			Versions: []string{"v1"},
			Modules:  modules,
		},
		Kinds: []chordapp.AppKindEntry{
			{Name: "server", Kind: chordapp.AppKind{Platform: model.PlatformNode}},
			{Name: "worker", Kind: chordapp.AppKind{Platform: model.PlatformNode}},
		},
		WorkerKinds: []*contracts.HostKind{SessionHostKind},
		OnError: func(err any) {
			fmt.Fprintf(os.Stderr, "piggy worker error: %v\n", err)
		},
	})
	return 0
}

// WorkerStatus returns the runtime's Chord worker status snapshot.
func (r *Runtime) WorkerStatus() WorkerStatus {
	r.mu.Lock()
	chordApp := r.chordApp
	chordActive := r.chordActive
	r.mu.Unlock()

	status := WorkerStatus{
		Enabled:       false,
		Kinds:         []string{},
		ActiveWorkers: 0,
		IdleMs:        DefaultWorkerIdleTimeout.Milliseconds(),
	}
	if !chordActive || chordApp == nil || len(chordApp.Workers) == 0 {
		return status
	}

	status.Enabled = true
	for kindName, component := range chordApp.Workers {
		status.Kinds = append(status.Kinds, kindName)
		if component == nil {
			continue
		}
		stateObj, _ := component.State().Value().(*delta.JsonObject)
		if stateObj == nil {
			continue
		}
		for _, key := range stateObj.Keys() {
			entry, _ := stateObj.Value(key).(*delta.JsonObject)
			if entry == nil {
				continue
			}
			st, _ := entry.Value("status").(string)
			if st == string(workers.WorkerRunning) {
				status.ActiveWorkers++
			}
		}
	}
	sort.Strings(status.Kinds)
	return status
}
