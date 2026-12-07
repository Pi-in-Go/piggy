package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
	"time"

	"github.com/Pi-in-Go/piggy/internal/runtime"
)

func TestSkinHermesEndToEnd(t *testing.T) {
	homeDir := t.TempDir()
	workDir := t.TempDir()
	binDir := t.TempDir()

	writeFakeHarnessBinary(t, binDir, "pig-hermes")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:    "e2e-skin-hermes",
		HomeDir: homeDir,
		CWD:     workDir,
		URL:     "http://127.0.0.1:18821",
	})
	if err != nil {
		t.Fatalf("runtime.Start: %v", err)
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer closeCancel()
		if err := rt.Close(closeCtx); err != nil {
			t.Errorf("runtime.Close: %v", err)
		}
	}()

	srv, err := New(Config{
		Host:    "127.0.0.1",
		Port:    0,
		CWD:     workDir,
		HomeDir: homeDir,
		BinDirs: []string{binDir},
		Runtime: rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	httpGet := func(path string) (int, string) {
		t.Helper()
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		return resp.StatusCode, string(b)
	}

	// Copy skins/hermes into the temp user plugins dir and apply.
	skinSrc := filepath.Join(repoRootForTest(t), "skins", "hermes")
	userSkinDir := filepath.Join(rt.PluginsDir(), "hermes")
	copyDirForTest(t, skinSrc, userSkinDir)

	resp, err := http.Post(ts.URL+"/api/plugins/apply", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/plugins/apply: %v", err)
	}
	var applyRes runtime.ApplyResult
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || json.Unmarshal(b, &applyRes) != nil || !applyRes.OK {
		t.Fatalf("apply hermes skin failed (%d): %s", resp.StatusCode, string(b))
	}

	// 1. Verify /api/plugins reports @piggy/skin-hermes clean with harness pig-hermes.
	code, pluginsBody := httpGet("/api/plugins")
	if code != http.StatusOK {
		t.Fatalf("GET /api/plugins = %d", code)
	}
	var pluginsStatus runtime.PluginsStatus
	if err := json.Unmarshal([]byte(pluginsBody), &pluginsStatus); err != nil {
		t.Fatalf("decode /api/plugins: %v", err)
	}
	var skinPlug *runtime.PluginInfo
	for i := range pluginsStatus.Plugins {
		if pluginsStatus.Plugins[i].Name == "@piggy/skin-hermes" {
			skinPlug = &pluginsStatus.Plugins[i]
			break
		}
	}
	if skinPlug == nil || skinPlug.Source != "user" || skinPlug.Status != "clean" || skinPlug.Harness == nil || skinPlug.Harness.ID != "pig-hermes" {
		t.Fatalf("unexpected @piggy/skin-hermes status: %+v", skinPlug)
	}

	// 2. Verify /api/fleet exposes pig-hermes harness.
	code, fleetBody := httpGet("/api/fleet")
	if code != http.StatusOK {
		t.Fatalf("GET /api/fleet = %d", code)
	}
	if !strings.Contains(fleetBody, `"id":"pig-hermes"`) {
		t.Fatalf("expected pig-hermes in /api/fleet, got: %s", fleetBody)
	}

	// 3. Verify /api/chat/stream runs against the pig-hermes harness on Unix.
	if goruntime.GOOS != "windows" {
		chatReq := `{"harness":"pig-hermes","prompt":"hello hermes"}`
		cResp, err := http.Post(ts.URL+"/api/chat/stream", "application/json", bytes.NewBufferString(chatReq))
		if err != nil {
			t.Fatalf("POST /api/chat/stream: %v", err)
		}
		chatBody, _ := io.ReadAll(cResp.Body)
		_ = cResp.Body.Close()
		if cResp.StatusCode != http.StatusOK {
			t.Fatalf("POST /api/chat/stream = %d, body=%s", cResp.StatusCode, string(chatBody))
		}
		if !strings.Contains(string(chatBody), "SKIN_HARNESS_OK") {
			t.Fatalf("expected streamed output from fake pig-hermes, got: %s", string(chatBody))
		}
	}

	// 4. Verify compiled web bundle for @piggy/skin-hermes carries exact nous tokens, slots, and DOM contracts.
	if applyRes.WebScripts == nil {
		t.Fatalf("expected WebScripts in ApplyResult")
	}
	var skinScriptURL string
	for _, p := range applyRes.WebScripts.Plugins {
		if p.Name == "@piggy/skin-hermes" {
			skinScriptURL = p.URL
			break
		}
	}
	if skinScriptURL == "" {
		t.Fatalf("expected @piggy/skin-hermes in WebScripts.Plugins, got %+v", applyRes.WebScripts.Plugins)
	}
	code, skinJS := httpGet(skinScriptURL)
	if code != http.StatusOK {
		t.Fatalf("GET %s = %d", skinScriptURL, code)
	}

	// Skin id, harness binding, brand mark, nous dark & light tokens, and main region DOM contracts.
	requiredTokensAndContracts := []string{
		"hermes.desktop",
		"pig-hermes",
		"renderBrandMark",
		// Exact nous dark tokens
		"#0d1117",
		"#010409",
		"#e6edf3",
		"#4a84fe",
		"#07162c",
		"#30363d",
		// Exact nous light tokens
		"#ffffff",
		"#f6f8fa",
		"#1f2328",
		"#0053fd",
		"#dae7fd",
		"#d0d7de",
		// Exact geometry tokens
		"34px",
		"237px",
		"20px",
		// Main DOM region contracts
		"data-hermes-titlebar",
		"data-hermes-shell",
		"data-hermes-sidebar",
		"data-hermes-chat",
		"data-hermes-transcript",
		"data-hermes-composer",
		"data-hermes-model-pill",
		"data-hermes-reasoning-pill",
		"data-hermes-changed-files",
		"data-hermes-clarify-card",
		"data-hermes-scroll-bottom",
		"data-hermes-right-rail",
		"data-hermes-terminal",
		"data-hermes-statusbar",
		"data-hermes-palette",
		"data-hermes-settings",
		"data-hermes-switcher",
		"data-hermes-approval-stack",
		"data-hermes-tool-group",
		"Give PiG a task",
	}
	for _, want := range requiredTokensAndContracts {
		if !strings.Contains(skinJS, want) {
			t.Fatalf("expected %q in served @piggy/skin-hermes bundle %s", want, skinScriptURL)
		}
	}

	// 5. Remove skin plugin, apply again, and verify clean restoration to default UI & fleet.
	if err := os.RemoveAll(userSkinDir); err != nil {
		t.Fatalf("remove userSkinDir: %v", err)
	}
	resp2, err := http.Post(ts.URL+"/api/plugins/apply", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/plugins/apply (clear): %v", err)
	}
	var clearRes runtime.ApplyResult
	b2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK || json.Unmarshal(b2, &clearRes) != nil || !clearRes.OK {
		t.Fatalf("apply after remove failed (%d): %s", resp2.StatusCode, string(b2))
	}
	_, fleetAfter := httpGet("/api/fleet")
	if strings.Contains(fleetAfter, "PiG Hermes") {
		t.Fatalf("expected PiG Hermes harness gone after plugin removal, got: %s", fleetAfter)
	}
	if clearRes.WebScripts != nil {
		for _, p := range clearRes.WebScripts.Plugins {
			if p.Name == "@piggy/skin-hermes" {
				t.Fatalf("expected @piggy/skin-hermes removed from WebScripts after removal")
			}
		}
	}
}
