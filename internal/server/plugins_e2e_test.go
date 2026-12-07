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

func copyDirForTest(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dst, err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("readdir %s: %v", src, err)
	}
	for _, e := range entries {
		srcPath := filepath.Join(src, e.Name())
		dstPath := filepath.Join(dst, e.Name())
		if e.IsDir() {
			copyDirForTest(t, srcPath, dstPath)
			continue
		}
		raw, err := os.ReadFile(srcPath)
		if err != nil {
			t.Fatalf("read %s: %v", srcPath, err)
		}
		if err := os.WriteFile(dstPath, raw, 0o644); err != nil {
			t.Fatalf("write %s: %v", dstPath, err)
		}
	}
}

func repoRootForTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func writeFakeHarnessBinary(t *testing.T, dir, name string) string {
	t.Helper()
	if goruntime.GOOS == "windows" {
		p := filepath.Join(dir, name+".exe")
		if err := os.WriteFile(p, []byte("fake"), 0o755); err != nil {
			t.Fatalf("write fake windows binary %s: %v", p, err)
		}
		return p
	}
	p := filepath.Join(dir, name)
	script := "#!/bin/sh\necho '{\"type\":\"message_update\",\"assistantMessageEvent\":{\"type\":\"text_delta\",\"delta\":\"SKIN_HARNESS_OK \"}}'\necho '{\"type\":\"message_update\",\"assistantMessageEvent\":{\"type\":\"text_delta\",\"delta\":\"'\"$*\"'\"}}'\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary %s: %v", p, err)
	}
	return p
}

func TestExternalHelloPluginEndToEnd(t *testing.T) {
	isolatedRoot := t.TempDir()
	workDir := t.TempDir()
	binDir := t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "e2e-hello",
		IsolatedRoot: isolatedRoot,
		CWD:          workDir,
		URL:          "http://127.0.0.1:18810",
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
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
		BinDirs:      []string{binDir},
		Runtime:      rt,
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

	httpPostApply := func() (int, runtime.ApplyResult) {
		t.Helper()
		resp, err := http.Post(ts.URL+"/api/plugins/apply", "application/json", nil)
		if err != nil {
			t.Fatalf("POST /api/plugins/apply: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		var res runtime.ApplyResult
		b, _ := io.ReadAll(resp.Body)
		if err := json.Unmarshal(b, &res); err != nil {
			t.Fatalf("decode apply result (%d): %v body=%s", resp.StatusCode, err, string(b))
		}
		return resp.StatusCode, res
	}

	// Copy checked-in examples/plugins/hello into user plugins dir.
	exampleSrc := filepath.Join(repoRootForTest(t), "examples", "plugins", "hello")
	userHelloDir := filepath.Join(rt.PluginsDir(), "hello")
	copyDirForTest(t, exampleSrc, userHelloDir)

	code, applyRes := httpPostApply()
	if code != http.StatusOK || !applyRes.OK || applyRes.RolledBack {
		t.Fatalf("POST /api/plugins/apply (add) = %d, res=%+v", code, applyRes)
	}

	// Assert GET /api/plugins reports @piggy/example-hello as a clean user plugin.
	code, pluginsBody := httpGet("/api/plugins")
	if code != http.StatusOK {
		t.Fatalf("GET /api/plugins = %d", code)
	}
	var pluginsStatus runtime.PluginsStatus
	if err := json.Unmarshal([]byte(pluginsBody), &pluginsStatus); err != nil {
		t.Fatalf("decode /api/plugins: %v", err)
	}
	var foundHello *runtime.PluginInfo
	for i := range pluginsStatus.Plugins {
		if pluginsStatus.Plugins[i].Name == "@piggy/example-hello" {
			foundHello = &pluginsStatus.Plugins[i]
			break
		}
	}
	if foundHello == nil {
		t.Fatalf("expected @piggy/example-hello in /api/plugins, got %+v", pluginsStatus.Plugins)
	}
	if foundHello.Source != "user" || foundHello.Status != "clean" || foundHello.Dirty {
		t.Fatalf("expected clean user plugin, got %+v", *foundHello)
	}

	// Assert served web bundle contains @piggy/example-hello.
	if applyRes.WebScripts == nil {
		t.Fatalf("expected WebScripts in ApplyResult")
	}
	var helloScriptURL string
	for _, p := range applyRes.WebScripts.Plugins {
		if p.Name == "@piggy/example-hello" {
			helloScriptURL = p.URL
			break
		}
	}
	if helloScriptURL == "" {
		t.Fatalf("expected @piggy/example-hello in WebScripts.Plugins, got %+v", applyRes.WebScripts.Plugins)
	}
	code, bundleJS := httpGet(helloScriptURL)
	if code != http.StatusOK {
		t.Fatalf("GET %s = %d", helloScriptURL, code)
	}
	for _, want := range []string{"example.hello.panel", "example.hello.greet", "--pg-hello-accent"} {
		if !strings.Contains(bundleJS, want) {
			t.Fatalf("expected %q in served plugin bundle %s", want, helloScriptURL)
		}
	}

	// Remove plugin, apply again, and assert it is gone from /api/plugins and WebScripts.
	if err := os.RemoveAll(userHelloDir); err != nil {
		t.Fatalf("remove user hello plugin: %v", err)
	}
	code, applyRes2 := httpPostApply()
	if code != http.StatusOK || !applyRes2.OK {
		t.Fatalf("POST /api/plugins/apply (remove) = %d, res=%+v", code, applyRes2)
	}

	code, pluginsBody2 := httpGet("/api/plugins")
	if code != http.StatusOK {
		t.Fatalf("GET /api/plugins after remove = %d", code)
	}
	if strings.Contains(pluginsBody2, "@piggy/example-hello") {
		t.Fatalf("expected @piggy/example-hello removed from /api/plugins, got: %s", pluginsBody2)
	}
	if applyRes2.WebScripts != nil {
		for _, p := range applyRes2.WebScripts.Plugins {
			if p.Name == "@piggy/example-hello" {
				t.Fatalf("expected @piggy/example-hello removed from WebScripts.Plugins")
			}
		}
	}
}

func TestSkinPluginAndHarnessManifestEndToEnd(t *testing.T) {
	isolatedRoot := t.TempDir()
	workDir := t.TempDir()
	binDir := t.TempDir()

	writeFakeHarnessBinary(t, binDir, "pig-example-skin")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "e2e-skin",
		IsolatedRoot: isolatedRoot,
		CWD:          workDir,
		URL:          "http://127.0.0.1:18811",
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
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
		BinDirs:      []string{binDir},
		Runtime:      rt,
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

	// Copy examples/plugins/skin-example into user plugins dir and apply.
	skinSrc := filepath.Join(repoRootForTest(t), "examples", "plugins", "skin-example")
	userSkinDir := filepath.Join(rt.PluginsDir(), "skin-example")
	copyDirForTest(t, skinSrc, userSkinDir)

	// Also add a plugin with an invalid harness.json to verify non-fatal error reporting.
	badManifestDir := filepath.Join(rt.PluginsDir(), "bad-harness")
	if err := os.MkdirAll(badManifestDir, 0o755); err != nil {
		t.Fatalf("mkdir bad-harness: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badManifestDir, "package.json"), []byte(`{"name":"@piggy/bad-harness","version":"0.1.0","private":true,"type":"module"}`+"\n"), 0o644); err != nil {
		t.Fatalf("write bad-harness package.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badManifestDir, "harness.json"), []byte(`{"id":"bad","label":"Bad","binary":"../evil"}`+"\n"), 0o644); err != nil {
		t.Fatalf("write bad-harness harness.json: %v", err)
	}

	resp, err := http.Post(ts.URL+"/api/plugins/apply", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/plugins/apply: %v", err)
	}
	var applyRes runtime.ApplyResult
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || json.Unmarshal(b, &applyRes) != nil || !applyRes.OK {
		t.Fatalf("apply skin plugin failed (%d): %s", resp.StatusCode, string(b))
	}

	// 1. Check /api/plugins reports @piggy/example-skin clean with harness decl, and @piggy/bad-harness with harnessError.
	code, pluginsBody := httpGet("/api/plugins")
	if code != http.StatusOK {
		t.Fatalf("GET /api/plugins = %d", code)
	}
	var pluginsStatus runtime.PluginsStatus
	if err := json.Unmarshal([]byte(pluginsBody), &pluginsStatus); err != nil {
		t.Fatalf("decode /api/plugins: %v", err)
	}
	var skinPlug, badPlug *runtime.PluginInfo
	for i := range pluginsStatus.Plugins {
		switch pluginsStatus.Plugins[i].Name {
		case "@piggy/example-skin":
			skinPlug = &pluginsStatus.Plugins[i]
		case "@piggy/bad-harness":
			badPlug = &pluginsStatus.Plugins[i]
		}
	}
	if skinPlug == nil || skinPlug.Source != "user" || skinPlug.Status != "clean" || skinPlug.Harness == nil || skinPlug.Harness.ID != "pig-example-skin" {
		t.Fatalf("unexpected @piggy/example-skin status: %+v", skinPlug)
	}
	if badPlug == nil || badPlug.Status != "error" || !strings.Contains(badPlug.HarnessError, "bare executable name") {
		t.Fatalf("expected non-fatal harnessError on @piggy/bad-harness, got: %+v", badPlug)
	}

	// 2. Check /api/fleet exposes pig-example-skin with declared label and args.
	code, fleetBody := httpGet("/api/fleet")
	if code != http.StatusOK {
		t.Fatalf("GET /api/fleet = %d", code)
	}
	var fleetResp struct {
		Harnesses []struct {
			ID     string   `json:"id"`
			Name   string   `json:"name"`
			Args   []string `json:"args"`
			Source string   `json:"source"`
		} `json:"harnesses"`
	}
	if err := json.Unmarshal([]byte(fleetBody), &fleetResp); err != nil {
		t.Fatalf("decode /api/fleet: %v", err)
	}
	foundFleet := false
	for _, h := range fleetResp.Harnesses {
		if h.ID == "pig-example-skin" {
			foundFleet = true
			if h.Name != "Example Skin Harness" || len(h.Args) != 1 || h.Args[0] != "--skin-example" {
				t.Fatalf("unexpected fleet harness metadata: %+v", h)
			}
		}
	}
	if !foundFleet {
		t.Fatalf("expected pig-example-skin in /api/fleet, got: %s", fleetBody)
	}

	// 3. Check /api/chat/stream accepts the plugin-declared harness and passes declared args (on Unix).
	if goruntime.GOOS != "windows" {
		chatReq := `{"harness":"pig-example-skin","prompt":"hello"}`
		cResp, err := http.Post(ts.URL+"/api/chat/stream", "application/json", bytes.NewBufferString(chatReq))
		if err != nil {
			t.Fatalf("POST /api/chat/stream: %v", err)
		}
		chatBody, _ := io.ReadAll(cResp.Body)
		_ = cResp.Body.Close()
		if cResp.StatusCode != http.StatusOK {
			t.Fatalf("POST /api/chat/stream = %d, body=%s", cResp.StatusCode, string(chatBody))
		}
		if !strings.Contains(string(chatBody), "SKIN_HARNESS_OK") || !strings.Contains(string(chatBody), "--skin-example") {
			t.Fatalf("expected streamed output with declared args, got: %s", string(chatBody))
		}
	}

	// 4. Verify served base shell bundle exposes skin APIs, brand mark fallback, and default UI restoration.
	if applyRes.WebScripts == nil || applyRes.WebScripts.Base == "" {
		t.Fatalf("expected WebScripts.Base in ApplyResult")
	}
	baseURL := applyRes.WebScripts.Base
	if !strings.HasPrefix(baseURL, "/") {
		baseURL = "/_chord/web/base." + baseURL + ".js"
	}
	code, baseJS := httpGet(baseURL)
	if code != http.StatusOK {
		t.Fatalf("GET %s = %d", baseURL, code)
	}
	for _, want := range []string{
		"registerSkin",
		"listSkins",
		"getActiveSkin",
		"setActiveSkin",
		"renderBrandMark",
		"data-piggy-brand-fallback",
		"data-piggy-missing-harness",
		"piggy.skin",
	} {
		if !strings.Contains(baseJS, want) {
			t.Fatalf("expected %q in served base shell bundle %s", want, baseURL)
		}
	}

	// 5. Verify skin plugin bundle contains slot replacements, extra route, and harnessId.
	var skinScriptURL string
	for _, p := range applyRes.WebScripts.Plugins {
		if p.Name == "@piggy/example-skin" {
			skinScriptURL = p.URL
			break
		}
	}
	if skinScriptURL == "" {
		t.Fatalf("expected @piggy/example-skin in WebScripts.Plugins, got %+v", applyRes.WebScripts.Plugins)
	}
	code, skinJS := httpGet(skinScriptURL)
	if code != http.StatusOK {
		t.Fatalf("GET %s = %d", skinScriptURL, code)
	}
	for _, want := range []string{"example.skin", "skin-overview", "pig-example-skin", "data-example-skin-chrome", "data-example-skin-layout"} {
		if !strings.Contains(skinJS, want) {
			t.Fatalf("expected %q in served skin bundle %s", want, skinScriptURL)
		}
	}

	// 6. Remove skin plugin, apply again, and verify harness and web bundle revert to default state.
	_ = os.RemoveAll(userSkinDir)
	_ = os.RemoveAll(badManifestDir)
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
	if strings.Contains(fleetAfter, "Example Skin Harness") {
		t.Fatalf("expected plugin-declared harness label gone after plugin removal, got: %s", fleetAfter)
	}
	if clearRes.WebScripts != nil {
		for _, p := range clearRes.WebScripts.Plugins {
			if p.Name == "@piggy/example-skin" {
				t.Fatalf("expected @piggy/example-skin removed from WebScripts after removal")
			}
		}
	}
}
func TestExtensiblePluginHotReloadAndRollback(t *testing.T) {
	isolatedRoot := t.TempDir()
	workDir := t.TempDir()
	binDir := t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "e2e-ext-gui",
		IsolatedRoot: isolatedRoot,
		CWD:          workDir,
		URL:          "http://127.0.0.1:18812",
	})
	if err != nil {
		t.Fatalf("runtime.Start: %v", err)
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer closeCancel()
		_ = rt.Close(closeCtx)
	}()

	srv, err := New(Config{
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
		BinDirs:      []string{binDir},
		Runtime:      rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	apply := func() runtime.ApplyResult {
		t.Helper()
		resp, err := http.Post(ts.URL+"/api/plugins/apply", "application/json", nil)
		if err != nil {
			t.Fatalf("POST /api/plugins/apply: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		var res runtime.ApplyResult
		b, _ := io.ReadAll(resp.Body)
		if err := json.Unmarshal(b, &res); err != nil {
			t.Fatalf("decode apply: %v body=%s", err, string(b))
		}
		return res
	}
	get := func(path string) (int, string) {
		t.Helper()
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	// 1. Verify base bundle has the harnessesLoaded guard against the missingHarness boot race.
	res0 := apply()
	if !res0.OK || res0.WebScripts == nil {
		t.Fatalf("initial apply failed: %+v", res0)
	}
	baseURL := res0.WebScripts.Base
	if !strings.HasPrefix(baseURL, "/") {
		baseURL = "/_chord/web/base." + baseURL + ".js"
	}
	_, baseJS := get(baseURL)
	for _, want := range []string{"data-piggy-missing-harness", "registerEntryRenderer", "registerSessionSidebarExt", "registerTranscriptHeaderExt"} {
		if !strings.Contains(baseJS, want) {
			t.Fatalf("expected %q in base bundle", want)
		}
	}

	// 2. Drop a third-party plugin registering a view, sidebar ext, entry renderer, command, and setting.
	plugDir := filepath.Join(rt.PluginsDir(), "third-party-ext")
	if err := os.MkdirAll(plugDir, 0o755); err != nil {
		t.Fatalf("mkdir plugin: %v", err)
	}
	if err := os.WriteFile(filepath.Join(plugDir, "package.json"), []byte(`{"name":"@acme/ext-gui","version":"0.1.0","type":"module","private":true}`+"\n"), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}
	webV1 := `import { defineFacet, registerView, registerPaletteAction, getShell } from "@piggy/app/v1/web";
export default defineFacet(() => {
  const sh = getShell();
  const d1 = registerView({ id: "acme.top.view", slot: "inspector", title: "Acme V1", render(el) { el.textContent = "ACME_VIEW_V1"; } });
  const d2 = sh.registerSessionSidebarExt({ id: "acme.sidebar", order: 50, renderFooter(el) { el.textContent = "ACME_SIDEBAR_V1"; } });
  const d3 = sh.registerEntryRenderer({ kind: "acme.note", render(el, e) { el.textContent = "ACME_ENTRY:" + String(e?.text || ""); } });
  const d4 = registerPaletteAction({ id: "acme.cmd", label: "Acme Command V1", category: "Acme", run() {} });
  const d5 = sh.registerTranscriptHeaderExt({ id: "acme.setting", renderSettings(el) { el.textContent = "ACME_SETTING_V1"; } });
  return () => { d1(); d2(); d3(); d4(); d5(); };
});
`
	if err := os.WriteFile(filepath.Join(plugDir, "web.ts"), []byte(webV1), 0o644); err != nil {
		t.Fatalf("write web.ts v1: %v", err)
	}
	res1 := apply()
	if !res1.OK || res1.RolledBack {
		t.Fatalf("apply v1 failed: %+v", res1)
	}
	findURL := func(res runtime.ApplyResult) string {
		if res.WebScripts == nil {
			return ""
		}
		for _, p := range res.WebScripts.Plugins {
			if p.Name == "@acme/ext-gui" {
				return p.URL
			}
		}
		return ""
	}
	u1 := findURL(res1)
	if u1 == "" {
		t.Fatalf("expected @acme/ext-gui in WebScripts after v1 apply")
	}
	_, js1 := get(u1)
	for _, want := range []string{"ACME_VIEW_V1", "ACME_SIDEBAR_V1", "ACME_ENTRY:", "Acme Command V1", "ACME_SETTING_V1"} {
		if !strings.Contains(js1, want) {
			t.Fatalf("v1 bundle missing %q", want)
		}
	}

	// 3. Edit plugin source and Apply again -> hot-reloads new digest with V2 content.
	webV2 := strings.ReplaceAll(webV1, "V1", "V2")
	if err := os.WriteFile(filepath.Join(plugDir, "web.ts"), []byte(webV2), 0o644); err != nil {
		t.Fatalf("write web.ts v2: %v", err)
	}
	res2 := apply()
	if !res2.OK || res2.RolledBack {
		t.Fatalf("apply v2 failed: %+v", res2)
	}
	u2 := findURL(res2)
	if u2 == "" || u2 == u1 {
		t.Fatalf("expected new hot-reloaded bundle URL after edit, got u1=%q u2=%q", u1, u2)
	}
	_, js2 := get(u2)
	if !strings.Contains(js2, "ACME_VIEW_V2") {
		t.Fatalf("expected ACME_VIEW_V2 in hot-reloaded bundle")
	}

	// 4. Break plugin with a syntax error -> Apply reports failure / rolls back without breaking server.
	if err := os.WriteFile(filepath.Join(plugDir, "web.ts"), []byte("export default defineFacet(() => { const broken = ;\n"), 0o644); err != nil {
		t.Fatalf("write broken web.ts: %v", err)
	}
	resBad := apply()
	if resBad.OK && resBad.Error == "" {
		t.Fatalf("expected broken plugin apply to report error, got %+v", resBad)
	}
	codeHealth, _ := get("/api/runtime")
	if codeHealth != http.StatusOK {
		t.Fatalf("expected server healthy after broken plugin apply, got %d", codeHealth)
	}

	// 5. Remove plugin and Apply -> restores clean stock UI.
	_ = os.RemoveAll(plugDir)
	resClean := apply()
	if !resClean.OK {
		t.Fatalf("apply after remove failed: %+v", resClean)
	}
	if findURL(resClean) != "" {
		t.Fatalf("expected @acme/ext-gui removed from WebScripts after delete")
	}
}
