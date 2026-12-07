package runtime

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/MichaelKinsy/PiG/chord/nextnode/plugins/build"
	"github.com/MichaelKinsy/PiG/chord/nextnode/plugins/model"
)

func TestSeedCoreP4Plugins(t *testing.T) {
	wantNames := []string{
		"@piggy/chrome",
		"@piggy/layout",
		"@piggy/home",
		"@piggy/sessions",
		"@piggy/coding",
		"@piggy/harness",
		"@piggy/runner",
		"@piggy/transcript",
	}
	if got := CoreP4PluginNames(); !reflect.DeepEqual(got, wantNames) {
		t.Fatalf("CoreP4PluginNames() = %v, want %v", got, wantNames)
	}

	root := t.TempDir()
	if realRoot, err := filepath.EvalSymlinks(root); err == nil {
		root = realRoot
	}
	if err := SeedCoreP4Plugins(root); err != nil {
		t.Fatalf("SeedCoreP4Plugins: %v", err)
	}

	type expectation struct {
		id         string
		pkg        string
		hasServer  bool
		hasWeb     bool
		serverNeed []string
		webNeed    []string
	}
	expectations := []expectation{
		{
			id:      "chrome",
			pkg:     "@piggy/chrome",
			hasWeb:  true,
			webNeed: []string{`@piggy/app/v1/web`, `slot: "chrome"`, `/logo.png`, `Live Reload`, `pig.dark`, `pig.light`},
		},
		{
			id:      "layout",
			pkg:     "@piggy/layout",
			hasWeb:  true,
			webNeed: []string{`@piggy/app/v1/web`, `slot: "layout"`, `piggy.layout.grid`},
		},
		{
			id:         "home",
			pkg:        "@piggy/home",
			hasServer:  true,
			hasWeb:     true,
			serverNeed: []string{`@piggy/app/v1`, `piggy.home.info`},
			webNeed:    []string{`@piggy/app/v1/web`, `slot: "home"`, `/logo.png`},
		},
		{
			id:         "sessions",
			pkg:        "@piggy/sessions",
			hasServer:  true,
			hasWeb:     true,
			serverNeed: []string{`@piggy/app/v1`, `piggy.sessions.index`},
			webNeed:    []string{`@piggy/app/v1/web`, `slot: "sidebar"`, `+ New`, `CodeWhale`, `OpenCode`},
		},
		{
			id:         "coding",
			pkg:        "@piggy/coding",
			hasServer:  true,
			hasWeb:     true,
			serverNeed: []string{`@piggy/app/v1`, `piggy.coding.workspace`},
			webNeed:    []string{`@piggy/app/v1/web`, `slot: "inspector"`, `Files`, `Apply Changes`, `Backends`, `getCodingInspectorTabs`},
		},
		{
			id:         "harness",
			pkg:        "@piggy/harness",
			hasServer:  true,
			serverNeed: []string{`@piggy/app/v1`, `piggy.harness.registry`},
		},
		{
			id:         "runner",
			pkg:        "@piggy/runner",
			hasServer:  true,
			serverNeed: []string{`@piggy/app/v1`, `piggy.runner.status`},
		},
		{
			id:      "transcript",
			pkg:     "@piggy/transcript",
			hasWeb:  true,
			webNeed: []string{`@piggy/app/v1/web`, `slot: "transcript"`, `slot: "composer"`, `/api/chat/stream`, `/api/chat/stop`},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	apiDef := &model.AppApi{
		Name:     "@piggy/app",
		Versions: []string{"v1"},
	}

	for _, exp := range expectations {
		dir := filepath.Join(root, exp.id)
		rawPkg, err := os.ReadFile(filepath.Join(dir, "package.json"))
		if err != nil {
			t.Fatalf("%s: read package.json: %v", exp.id, err)
		}
		var pkg struct {
			Name    string `json:"name"`
			Private bool   `json:"private"`
			Type    string `json:"type"`
		}
		if err := json.Unmarshal(rawPkg, &pkg); err != nil {
			t.Fatalf("%s: parse package.json: %v", exp.id, err)
		}
		if pkg.Name != exp.pkg || !pkg.Private || pkg.Type != "module" {
			t.Fatalf("%s: unexpected package.json: %+v", exp.id, pkg)
		}

		facets := map[string]string{}
		if exp.hasServer {
			serverPath := filepath.Join(dir, "server.ts")
			raw, err := os.ReadFile(serverPath)
			if err != nil {
				t.Fatalf("%s: read server.ts: %v", exp.id, err)
			}
			text := string(raw)
			for _, needle := range exp.serverNeed {
				if !strings.Contains(text, needle) {
					t.Errorf("%s/server.ts missing %q", exp.id, needle)
				}
			}
			facets["server"] = serverPath
		}
		if exp.hasWeb {
			webPath := filepath.Join(dir, "web.ts")
			raw, err := os.ReadFile(webPath)
			if err != nil {
				t.Fatalf("%s: read web.ts: %v", exp.id, err)
			}
			text := string(raw)
			if strings.Contains(text, `"react"`) || strings.Contains(text, `'react'`) {
				t.Errorf("%s/web.ts must not import react", exp.id)
			}
			for _, needle := range exp.webNeed {
				if !strings.Contains(text, needle) {
					t.Errorf("%s/web.ts missing %q", exp.id, needle)
				}
			}
			facets["web"] = webPath
		}

		plugin := model.Plugin{
			Name:   exp.pkg,
			Dir:    dir,
			Facets: facets,
		}

		if exp.hasServer {
			built, err := build.BuildFacet(plugin, "server", model.BuildOptions{
				Platform:     model.PlatformNode,
				Api:          apiDef,
				HostPackages: []string{"@piggy/app/v1"},
				Kinds:        []string{"server", "web"},
			}, ctx)
			if err != nil {
				t.Fatalf("%s server facet build error: %v", exp.id, err)
			}
			if built.Kind != model.BuiltFacetScript {
				t.Fatalf("%s server facet failed esbuild: %v", exp.id, built.Errors)
			}
		}
		if exp.hasWeb {
			built, err := build.BuildFacet(plugin, "web", model.BuildOptions{
				Platform:     model.PlatformBrowser,
				Api:          apiDef,
				HostPackages: []string{"@piggy/app/v1", "@piggy/app/v1/web"},
				Kinds:        []string{"server", "web"},
			}, ctx)
			if err != nil {
				t.Fatalf("%s web facet build error: %v", exp.id, err)
			}
			if built.Kind != model.BuiltFacetScript {
				t.Fatalf("%s web facet failed esbuild: %v", exp.id, built.Errors)
			}
		}
	}

	// Verify idempotency: existing user edits inside a seeded plugin directory are preserved.
	markerPath := filepath.Join(root, "chrome", "custom.txt")
	if err := os.WriteFile(markerPath, []byte("keep-me"), 0o644); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	if err := SeedBuiltinPlugins(root); err != nil {
		t.Fatalf("second SeedBuiltinPlugins: %v", err)
	}
	gotMarker, err := os.ReadFile(markerPath)
	if err != nil || string(gotMarker) != "keep-me" {
		t.Fatalf("expected existing plugin dir preserved, got %q err=%v", string(gotMarker), err)
	}
}

// TestResolveSkinHarnessBootRace executes the real resolveSkinHarness implementation from
// piggyWebEntryTS in Node (when available) to prove missingHarness stays null until the
// harness list has loaded once, then resolves to null when installed or wanted when absent.
func TestResolveSkinHarnessBootRace(t *testing.T) {
	if _, err := os.Stat(filepath.Join("web_entry.go")); err != nil {
		t.Fatalf("web_entry.go not readable: %v", err)
	}
	// Extract resolveSkinHarness function directly from piggyWebEntryTS so the test exercises the real code.
	start := strings.Index(piggyWebEntryTS, "function resolveSkinHarness(")
	if start < 0 {
		t.Fatal("resolveSkinHarness not found in piggyWebEntryTS")
	}
	end := strings.Index(piggyWebEntryTS[start:], "\n  }\n")
	if end < 0 {
		t.Fatal("could not find end of resolveSkinHarness in piggyWebEntryTS")
	}
	fnSrc := piggyWebEntryTS[start : start+end+4]
	if !strings.Contains(fnSrc, "loaded") || !strings.Contains(piggyWebEntryTS, "harnessesLoaded = true") {
		t.Fatalf("expected harnessesLoaded guard in resolveSkinHarness and refreshData; got:\n%s", fnSrc)
	}
	// Verify refreshData re-resolves active skin harness after syncWebScripts.
	syncIdx := strings.Index(piggyWebEntryTS, "await syncWebScripts(rt.webScripts)")
	if syncIdx < 0 {
		t.Fatal("await syncWebScripts(rt.webScripts) not found in piggyWebEntryTS")
	}
	afterSync := piggyWebEntryTS[syncIdx : syncIdx+650]
	if !strings.Contains(afterSync, "desiredSkinId") || !strings.Contains(afterSync, "resolveSkinHarness(postSkin, state.harnesses, true)") || !strings.Contains(afterSync, "computeThinkingState") {
		t.Fatalf("expected post-syncWebScripts desiredSkinId + resolveSkinHarness + computeThinkingState, got:\n%s", afterSync)
	}
	// Also run the extracted function in node if node is on PATH (fails on the old unguarded order).
	nodePath, err := lookPathNode()
	if err != nil {
		return
	}
	// Strip TS type annotations for direct execution in node.
	jsFn := strings.ReplaceAll(fnSrc, "skin: RegisteredSkin | undefined, harnesses: Array<{ id: string }>, loaded = harnessesLoaded): { activeHarness?: string; missingHarness: string | null }", "skin, harnesses, loaded = harnessesLoaded)")
	script := `let harnessesLoaded = false;` + "\n" + jsFn + `
const skin = { id: "s1", harnessId: "pig-opencode" };
// 1. Before /api/fleet loads (harnessesLoaded=false, harnesses=[]): must NOT flag missingHarness.
const rBoot = resolveSkinHarness(skin, []);
if (rBoot.missingHarness !== null) {
  console.error("BOOT RACE: expected missingHarness=null before load, got", rBoot);
  process.exit(1);
}
// 2. After /api/fleet loads with harness installed: activeHarness selected, missingHarness=null.
harnessesLoaded = true;
const rInstalled = resolveSkinHarness(skin, [{ id: "pig" }, { id: "pig-opencode" }]);
if (rInstalled.activeHarness !== "pig-opencode" || rInstalled.missingHarness !== null) {
  console.error("INSTALLED: unexpected", rInstalled);
  process.exit(2);
}
// 3. After /api/fleet loads without harness: missingHarness="pig-opencode".
const rAbsent = resolveSkinHarness(skin, [{ id: "pig" }]);
if (rAbsent.missingHarness !== "pig-opencode") {
  console.error("ABSENT: expected missingHarness=pig-opencode, got", rAbsent);
  process.exit(3);
}
`
	out, err := runNodeScript(nodePath, script)
	if err != nil {
		t.Fatalf("node resolveSkinHarness check failed: %v\n%s", err, out)
	}
}

func lookPathNode() (string, error) {
	return exec.LookPath("node")
}

func runNodeScript(nodePath, script string) (string, error) {
	cmd := exec.Command(nodePath, "-e", script)
	b, err := cmd.CombinedOutput()
	return string(b), err
}
