package runtime

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/MichaelKinsy/PiG/chord/nextnode/plugins/build"
	"github.com/MichaelKinsy/PiG/chord/nextnode/plugins/model"
)

func TestSeedExtrasPlugins(t *testing.T) {
	wantNames := []string{
		"@piggy/git-workbench",
		"@piggy/workspaces",
		"@piggy/export-md",
		"@piggy/command-palette",
		"@piggy/keyboard-shortcuts",
		"@piggy/workspace-search",
		"@piggy/session-pins",
		"@piggy/composer-extras",
		"@piggy/transcript-search",
	}
	if got := ExtrasPluginNames(); !reflect.DeepEqual(got, wantNames) {
		t.Fatalf("ExtrasPluginNames() = %v, want %v", got, wantNames)
	}
	if specs := ExtrasPlugins(); len(specs) != len(wantNames) {
		t.Fatalf("len(ExtrasPlugins()) = %d, want %d", len(specs), len(wantNames))
	}

	root := t.TempDir()
	if realRoot, err := filepath.EvalSymlinks(root); err == nil {
		root = realRoot
	}
	if err := SeedExtrasPlugins(root); err != nil {
		t.Fatalf("SeedExtrasPlugins: %v", err)
	}

	type expectation struct {
		id         string
		pkg        string
		serverNeed []string
		webNeed    []string
	}
	expectations := []expectation{
		{
			id:         "git-workbench",
			pkg:        "@piggy/git-workbench",
			serverNeed: []string{`@piggy/app/v1`, `piggy.git-workbench.status`, `/api/workspace/git`, `stageSupported`, `commitSupported`},
			webNeed:    []string{`@piggy/app/v1/web`, `registerCodingInspectorTab`, `Git Diff`, `piggy-git-workbench`, `/api/workspace/git/stage`, `/api/workspace/git/commit`, `/api/workspace/git/log`, `registerPaletteAction`, `registerShortcutHelp`, `open-git-diff`},
		},
		{
			id:         "workspaces",
			pkg:        "@piggy/workspaces",
			serverNeed: []string{`@piggy/app/v1`, `piggy.workspaces.status`, `/api/workspace`, `recentEnabled`},
			webNeed:    []string{`@piggy/app/v1/web`, `registerChromeToolbarItem`, `piggy-workspace-chip`, `piggy-workspace-popover`, `registerPaletteAction`, `registerShortcutHelp`, `switch-workspace`, `Switch Workspace...`, `Cmd+O`, `/api/workspace/recent`, `/api/workspace/select`},
		},
		{
			id:         "export-md",
			pkg:        "@piggy/export-md",
			serverNeed: []string{`@piggy/app/v1`, `piggy.export-md.status`, `"md"`, `durableSupported`},
			webNeed:    []string{`@piggy/app/v1/web`, `registerTranscriptHeaderExt`, `piggy-export-buttons`, `Export .md`, `Export .json`, `registerPaletteAction`, `export-durable-md`, `Export Current Durable (.md)`, `/api/durable/conversations/`},
		},
		{
			id:         "command-palette",
			pkg:        "@piggy/command-palette",
			serverNeed: []string{`@piggy/app/v1`, `piggy.command-palette.status`, `"Cmd+K"`, `enabled`},
			webNeed:    []string{`@piggy/app/v1/web`, `piggy-cmdk-overlay`, `Command Palette`, `getPaletteActions`, `registerShortcutHelp`, `piggy:open-palette`},
		},
		{
			id:         "keyboard-shortcuts",
			pkg:        "@piggy/keyboard-shortcuts",
			serverNeed: []string{`@piggy/app/v1`, `piggy.keyboard-shortcuts.status`, `"Cmd+/"`, `enabled`},
			webNeed:    []string{`@piggy/app/v1/web`, `piggy-shortcuts-overlay`, `Keyboard Shortcuts`, `getShortcutHelps`, `registerPaletteAction`, `piggy:open-shortcuts`},
		},
		{
			id:         "workspace-search",
			pkg:        "@piggy/workspace-search",
			serverNeed: []string{`@piggy/app/v1`, `piggy.workspace-search.status`, `/api/workspace/search`, `enabled`},
			webNeed:    []string{`@piggy/app/v1/web`, `registerCodingInspectorTab`, `piggy-workspace-search-tab`, `/api/workspace/search`, `Search workspace file contents...`},
		},
		{
			id:         "session-pins",
			pkg:        "@piggy/session-pins",
			serverNeed: []string{`@piggy/app/v1`, `piggy.session-pins.status`, `piggy.pinnedSessions`, `enabled`},
			webNeed:    []string{`@piggy/app/v1/web`, `registerSessionSidebarExt`, `piggy-session-pin-btn`, `piggy-session-count-badge`, `piggy.pinnedSessions`, `Focus Session Filter`},
		},
		{
			id:         "composer-extras",
			pkg:        "@piggy/composer-extras",
			serverNeed: []string{`@piggy/app/v1`, `piggy.composer-extras.status`, `slashCommands`, `fileMentions`, `promptHistory`},
			webNeed:    []string{`@piggy/app/v1/web`, `registerComposerExt`, `piggy.promptHistory`, `Slash commands`, `Workspace files`, `/fork`, `piggy:fork-latest`},
		},
		{
			id:         "transcript-search",
			pkg:        "@piggy/transcript-search",
			serverNeed: []string{`@piggy/app/v1`, `piggy.transcript-search.status`, `enabled`},
			webNeed:    []string{`@piggy/app/v1/web`, `registerTranscriptHeaderExt`, `piggy-transcript-search-toggle`, `piggy-transcript-search`, `Search turns in this transcript...`},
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

		serverPath := filepath.Join(dir, "server.ts")
		rawServer, err := os.ReadFile(serverPath)
		if err != nil {
			t.Fatalf("%s: read server.ts: %v", exp.id, err)
		}
		serverText := string(rawServer)
		if strings.Contains(serverText, "state:") {
			t.Errorf("%s/server.ts must not use reserved Chord member name \"state\"", exp.id)
		}
		for _, needle := range exp.serverNeed {
			if !strings.Contains(serverText, needle) {
				t.Errorf("%s/server.ts missing %q", exp.id, needle)
			}
		}

		webPath := filepath.Join(dir, "web.ts")
		rawWeb, err := os.ReadFile(webPath)
		if err != nil {
			t.Fatalf("%s: read web.ts: %v", exp.id, err)
		}
		webText := string(rawWeb)
		if strings.Contains(webText, `"react"`) || strings.Contains(webText, `'react'`) {
			t.Errorf("%s/web.ts must not import react", exp.id)
		}
		for _, needle := range exp.webNeed {
			if !strings.Contains(webText, needle) {
				t.Errorf("%s/web.ts missing %q", exp.id, needle)
			}
		}

		plugin := model.Plugin{
			Name: exp.pkg,
			Dir:  dir,
			Facets: map[string]string{
				"server": serverPath,
				"web":    webPath,
			},
		}

		builtServer, err := build.BuildFacet(plugin, "server", model.BuildOptions{
			Platform:     model.PlatformNode,
			Api:          apiDef,
			HostPackages: []string{"@piggy/app/v1"},
			Kinds:        []string{"server", "web"},
		}, ctx)
		if err != nil {
			t.Fatalf("%s server facet build error: %v", exp.id, err)
		}
		if builtServer.Kind != model.BuiltFacetScript {
			t.Fatalf("%s server facet failed esbuild: %v", exp.id, builtServer.Errors)
		}

		builtWeb, err := build.BuildFacet(plugin, "web", model.BuildOptions{
			Platform:     model.PlatformBrowser,
			Api:          apiDef,
			HostPackages: []string{"@piggy/app/v1", "@piggy/app/v1/web"},
			Kinds:        []string{"server", "web"},
		}, ctx)
		if err != nil {
			t.Fatalf("%s web facet build error: %v", exp.id, err)
		}
		if builtWeb.Kind != model.BuiltFacetScript {
			t.Fatalf("%s web facet failed esbuild: %v", exp.id, builtWeb.Errors)
		}
	}
}

func TestMinimalModeSkipsExtrasPlugins(t *testing.T) {
	ctx := context.Background()

	t.Run("default seeds extras", func(t *testing.T) {
		t.Setenv("PIGGY_MINIMAL", "")
		rt, err := Start(ctx, Options{
			Name:         "default-extras",
			DataDir:      t.TempDir(),
			DisableChord: true,
		})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer func() { _ = rt.Close(ctx) }()

		for _, spec := range ExtrasPlugins() {
			if _, err := os.Stat(filepath.Join(rt.BuiltinPluginsDir(), spec.ID, "web.ts")); err != nil {
				t.Errorf("expected extras plugin %s to be seeded by default: %v", spec.ID, err)
			}
		}
	})

	t.Run("Options.Minimal skips extras", func(t *testing.T) {
		t.Setenv("PIGGY_MINIMAL", "")
		rt, err := Start(ctx, Options{
			Name:         "minimal-opt",
			DataDir:      t.TempDir(),
			DisableChord: true,
			Minimal:      true,
		})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer func() { _ = rt.Close(ctx) }()

		for _, spec := range ExtrasPlugins() {
			if _, err := os.Stat(filepath.Join(rt.BuiltinPluginsDir(), spec.ID)); !os.IsNotExist(err) {
				t.Errorf("expected extras plugin %s to be skipped in Minimal mode, stat err=%v", spec.ID, err)
			}
		}
		// Upstream core plugins are still seeded.
		for _, spec := range coreP4Plugins {
			if _, err := os.Stat(filepath.Join(rt.BuiltinPluginsDir(), spec.ID, "package.json")); err != nil {
				t.Errorf("expected core plugin %s in Minimal mode: %v", spec.ID, err)
			}
		}
	})

	t.Run("PIGGY_MINIMAL=1 skips extras", func(t *testing.T) {
		t.Setenv("PIGGY_MINIMAL", "1")
		rt, err := Start(ctx, Options{
			Name:         "minimal-env",
			DataDir:      t.TempDir(),
			DisableChord: true,
		})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer func() { _ = rt.Close(ctx) }()

		for _, spec := range ExtrasPlugins() {
			if _, err := os.Stat(filepath.Join(rt.BuiltinPluginsDir(), spec.ID)); !os.IsNotExist(err) {
				t.Errorf("expected extras plugin %s to be skipped when PIGGY_MINIMAL=1, stat err=%v", spec.ID, err)
			}
		}
	})
}

func TestWebEntryCoreHasNoMovedExtrasUI(t *testing.T) {
	// Core web entry must not embed the moved Cmd+K palette or Keyboard Shortcuts modals.
	forbidden := []string{
		"piggy-cmdk-overlay",
		"piggy-shortcuts-overlay",
		"openCmdKOverlay",
		"openShortcutsModal",
		"Command Palette",
		"Keyboard Shortcuts",
		"Switch Workspace...",
		"Open Git Diff & Commit",
		"Export Current Durable (.md)",
	}
	for _, marker := range forbidden {
		if strings.Contains(piggyWebEntryTS, marker) {
			t.Errorf("core piggyWebEntryTS must not contain moved extras marker %q", marker)
		}
	}

	// Core p4 plugins must not embed the moved additive UI markers.
	coreForbidden := []struct {
		name   string
		source string
		needle string
	}{
		{"chrome", p4ChromeWebTS, "piggy-workspace-chip"},
		{"chrome", p4ChromeWebTS, "/api/workspace/recent"},
		{"coding", p4CodingWebTS, "Git Diff"},
		{"coding", p4CodingWebTS, "/api/workspace/git/stage"},
		{"coding", p4CodingWebTS, "/api/workspace/search"},
		{"sessions", p4SessionsWebTS, "piggy.pinnedSessions"},
		{"home", p4HomeWebTS, "piggy.pinnedSessions"},
		{"transcript", p4TranscriptWebTS, "piggy-transcript-search"},
		{"transcript", p4TranscriptWebTS, "Export .md"},
		{"transcript", p4TranscriptWebTS, "piggy.promptHistory"},
		{"transcript", p4TranscriptWebTS, "Slash commands"},
	}
	for _, tc := range coreForbidden {
		if strings.Contains(tc.source, tc.needle) {
			t.Errorf("core @piggy/%s must not contain moved extras marker %q", tc.name, tc.needle)
		}
	}
}

func TestMinimalModeRemovesPreseededExtrasOnRestart(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()

	t.Setenv("PIGGY_MINIMAL", "")
	rtDefault, err := Start(ctx, Options{
		Name:         "toggle-extras",
		DataDir:      dataDir,
		DisableChord: true,
	})
	if err != nil {
		t.Fatalf("Start default: %v", err)
	}
	if rtDefault.Minimal() {
		t.Fatalf("expected default runtime Minimal()=false")
	}
	for _, spec := range ExtrasPlugins() {
		if _, err := os.Stat(filepath.Join(rtDefault.BuiltinPluginsDir(), spec.ID, "web.ts")); err != nil {
			t.Fatalf("expected %s in default mode: %v", spec.ID, err)
		}
	}
	_ = rtDefault.Close(ctx)

	// Restarting the same dataDir in minimal mode must remove the extras dirs so minimal has none.
	rtMinimal, err := Start(ctx, Options{
		Name:         "toggle-extras",
		DataDir:      dataDir,
		DisableChord: true,
		Minimal:      true,
	})
	if err != nil {
		t.Fatalf("Start minimal: %v", err)
	}
	defer func() { _ = rtMinimal.Close(ctx) }()

	if !rtMinimal.Minimal() {
		t.Fatalf("expected minimal runtime Minimal()=true")
	}
	for _, spec := range ExtrasPlugins() {
		if _, err := os.Stat(filepath.Join(rtMinimal.BuiltinPluginsDir(), spec.ID)); !os.IsNotExist(err) {
			t.Errorf("expected %s to be removed in minimal mode, stat err=%v", spec.ID, err)
		}
	}
}
