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

func TestSkinDshEndToEnd(t *testing.T) {
	homeDir := t.TempDir()
	workDir := t.TempDir()
	binDir := t.TempDir()

	writeFakeHarnessBinary(t, binDir, "pig-dsh")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:    "e2e-skin-dsh",
		HomeDir: homeDir,
		CWD:     workDir,
		URL:     "http://127.0.0.1:18829",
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

	// Copy skins/dsh into the temp user plugins dir and apply.
	skinSrc := filepath.Join(repoRootForTest(t), "skins", "dsh")
	userSkinDir := filepath.Join(rt.PluginsDir(), "dsh")
	copyDirForTest(t, skinSrc, userSkinDir)

	resp, err := http.Post(ts.URL+"/api/plugins/apply", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/plugins/apply: %v", err)
	}
	var applyRes runtime.ApplyResult
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || json.Unmarshal(b, &applyRes) != nil || !applyRes.OK {
		t.Fatalf("apply dsh skin failed (%d): %s", resp.StatusCode, string(b))
	}

	// 1. Verify /api/plugins reports @piggy/skin-dsh clean with harness pig-dsh.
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
		if pluginsStatus.Plugins[i].Name == "@piggy/skin-dsh" {
			skinPlug = &pluginsStatus.Plugins[i]
			break
		}
	}
	if skinPlug == nil || skinPlug.Source != "user" || skinPlug.Status != "clean" || skinPlug.Harness == nil || skinPlug.Harness.ID != "pig-dsh" {
		t.Fatalf("unexpected @piggy/skin-dsh status: %+v", skinPlug)
	}

	// 2. Verify /api/fleet exposes pig-dsh harness.
	code, fleetBody := httpGet("/api/fleet")
	if code != http.StatusOK {
		t.Fatalf("GET /api/fleet = %d", code)
	}
	if !strings.Contains(fleetBody, `"id":"pig-dsh"`) {
		t.Fatalf("expected pig-dsh in /api/fleet, got: %s", fleetBody)
	}

	// 3. Verify /api/chat/stream runs against the pig-dsh harness on Unix.
	if goruntime.GOOS != "windows" {
		chatReq := `{"harness":"pig-dsh","prompt":"hello dsh"}`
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
			t.Fatalf("expected streamed output from fake pig-dsh, got: %s", string(chatBody))
		}
	}

	// 4. Verify compiled web bundle carries exact --dsw-* tokens, geometry, slots, and DOM contracts.
	if applyRes.WebScripts == nil {
		t.Fatalf("expected WebScripts in ApplyResult")
	}
	var skinScriptURL string
	for _, p := range applyRes.WebScripts.Plugins {
		if p.Name == "@piggy/skin-dsh" {
			skinScriptURL = p.URL
			break
		}
	}
	if skinScriptURL == "" {
		t.Fatalf("expected @piggy/skin-dsh in WebScripts.Plugins, got %+v", applyRes.WebScripts.Plugins)
	}
	code, skinJS := httpGet(skinScriptURL)
	if code != http.StatusOK {
		t.Fatalf("GET %s = %d", skinScriptURL, code)
	}

	requiredTokensAndContracts := []string{
		"dsh.web",
		"pig-dsh",
		"renderBrandMark",
		// Exact --dsw-* light & dark tokens
		"--dsw-alias-bg-base",
		"--dsw-specific-sidebar-fill",
		"--dsw-specific-bubble",
		"--dsw-specific-input-major",
		"--dsw-radius-panel",
		"28px",
		"rgb(249, 250, 251)",
		"rgb(21, 21, 23)",
		"rgb(27, 27, 28)",
		"rgb(237, 243, 254)",
		"rgb(65, 118, 230)",
		"rgb(122, 170, 255)",
		// Exact geometry contracts
		"clamp(680px, 64%, 880px)",
		"min-height: 76px",
		"824px",
		// Main DOM region contracts
		"dsh-shell",
		"dsh-sidebar-col",
		"dsh-center-col",
		"dsh-conv-header",
		"dsh-hero-headline",
		"dsh-composer-card",
		"dsh-traj-wrap",
		"dsh-rightbar-col",
		"dsh-settings-panel",
		"Into the Unknown",
	}
	for _, want := range requiredTokensAndContracts {
		if !strings.Contains(skinJS, want) {
			t.Fatalf("expected %q in served @piggy/skin-dsh bundle %s", want, skinScriptURL)
		}
	}

	// Brand compliance: must not contain upstream full trademark in UI bundle.
	if strings.Contains(skinJS, "DeepSeek Harness") {
		t.Fatalf("unexpected upstream full trademark in @piggy/skin-dsh bundle")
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
	if strings.Contains(fleetAfter, "PiG DSH") {
		t.Fatalf("expected PiG DSH harness gone after plugin removal, got: %s", fleetAfter)
	}
	if clearRes.WebScripts != nil {
		for _, p := range clearRes.WebScripts.Plugins {
			if p.Name == "@piggy/skin-dsh" {
				t.Fatalf("expected @piggy/skin-dsh removed from WebScripts after removal")
			}
		}
	}
}
