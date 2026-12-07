package server

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Pi-in-Go/piggy/internal/runtime"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
	"time"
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
		"data-hermes-statusbar",
		"data-hermes-palette",
		"data-hermes-settings",
		"data-hermes-switcher",
		"data-hermes-approval-stack",
		"data-hermes-review-ship-bar",
		"data-hermes-msg-usage",
		"data-hermes-tool-group",
		"thinkingLevels",
		"thinkingLevel",
		"setThinkingLevel",
		"durationMs",
		"getPendingRequests",
		"respondApproval",
		"respondClarify",
		"respondForm",
		"archiveSession",
		"deleteSession",
		"steerRun",
		"gitStage",
		"gitUnstage",
		"gitDiscard",
		"gitCommit",
		"pluginAssetUrl",
		"JetBrainsMono-Regular.woff2",
		"xterm.css",
		"xterm-helper-textarea",
		"listTerminals",
		"openTerminal",
		"resizeTerminal",
		"closeTerminal",
		"pinSession",
		"data-hermes-terminal-deck",
		"data-hermes-error-retry",
		"data-hermes-timeline-rail",
		"data-hermes-drop-overlay",
		"durableConversationId",
		"data-hermes-gateways-list",
		"data-hermes-vault-section",
		"data-hermes-toolsets-section",
		"data-hermes-backup-section",
		"data-hermes-backup-file",
		"What should we tackle?",
	}
	for _, want := range requiredTokensAndContracts {
		if !strings.Contains(skinJS, want) {
			t.Fatalf("expected %q in served @piggy/skin-hermes bundle %s", want, skinScriptURL)
		}
	}
	if strings.Contains(skinJS, `style="`) {
		t.Fatalf("served @piggy/skin-hermes bundle must not contain inline style= attributes (blocked by CSP style-src 'self')")
	}

	// 4b. Verify bundled JetBrains Mono font asset and its licence text are served via /plugins/<name>/assets/*.
	for _, assetPath := range []string{
		"/plugins/@piggy/skin-hermes/assets/JetBrainsMono-Regular.woff2",
		"/plugins/@piggy/skin-hermes/assets/LICENSE-JetBrainsMono.txt",
		"/plugins/@piggy/skin-hermes/assets/xterm.css",
		"/plugins/@piggy/skin-hermes/assets/LICENSE-xterm.txt",
	} {
		respAsset, err := http.Get(ts.URL + assetPath)
		if err != nil {
			t.Fatalf("GET %s: %v", assetPath, err)
		}
		bodyAsset, _ := io.ReadAll(respAsset.Body)
		_ = respAsset.Body.Close()
		if respAsset.StatusCode != http.StatusOK || len(bodyAsset) == 0 {
			t.Fatalf("GET %s = %d (len=%d)", assetPath, respAsset.StatusCode, len(bodyAsset))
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

func TestSkinHermesInteractiveApprovalAndClarifyFlow(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("shell script fake harness runs on Unix")
	}
	isoRoot := t.TempDir()
	workDir := t.TempDir()
	binDir := filepath.Join(isoRoot, "home", ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir binDir: %v", err)
	}

	// Fake pig-hermes harness that emits an approval_request, then a clarify_request, then structured usage.
	fakeBin := filepath.Join(binDir, "pig-hermes")
	script := `#!/bin/sh
printf '%s\n' '{"type":"approval_request","id":"hermes-appr-1","title":"Run tests","toolName":"bash","toolArgs":{"cmd":"go test"}}'
IFS= read -r line1 || exit 0
case "$line1" in
  *'"choice":"once"'*)
    printf '%s\n' '{"type":"clarify_request","id":"hermes-clar-1","title":"Format code?","options":[{"id":"yes","label":"Yes"},{"id":"no","label":"No"}]}'
    IFS= read -r line2 || exit 0
    printf '%s\n' '{"type":"tool_execution_end","toolCallId":"tc-1","toolName":"edit_file","result":{"content":[{"type":"text","text":"edited"}]},"diffStats":{"additions":3,"deletions":1}}'
    printf '%s\n' '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"HERMES_INTERACTIVE_OK"}}'
    printf '%s\n' '{"type":"message_end","usage":{"input":42,"output":18,"cost":{"total":0.0025}}}'
    ;;
  *)
    printf '%s\n' '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"HERMES_DENIED"}}'
    ;;
esac
`
	if err := os.WriteFile(fakeBin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake pig-hermes: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "hermes-interactive",
		IsolatedRoot: isoRoot,
		CWD:          workDir,
		DisableChord: true,
	})
	if err != nil {
		t.Fatalf("runtime.Start: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close(context.Background()) })

	srv, err := New(Config{
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isoRoot,
		Runtime:      rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	streamCtx, streamCancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		streamCancel()
		ts.CloseClientConnections()
		ts.Close()
	})

	// Start interactive stream against pig-hermes in background
	streamDone := make(chan string, 1)
	go func() {
		reqBody := `{"harness":"pig-hermes","prompt":"run interactive","interactive":true}`
		req, err := http.NewRequestWithContext(streamCtx, http.MethodPost, ts.URL+"/api/chat/stream", bytes.NewBufferString(reqBody))
		if err != nil {
			streamDone <- "ERR:" + err.Error()
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			streamDone <- "ERR:" + err.Error()
			return
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		streamDone <- string(b)
	}()

	waitPending := func(wantID string) {
		t.Helper()
		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			resp, err := http.Get(ts.URL + "/api/chat/pending")
			if err == nil {
				raw, _ := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				if strings.Contains(string(raw), wantID) {
					return
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for pending request %q", wantID)
	}

	waitPending("hermes-appr-1")
	r1, err := http.Post(ts.URL+"/api/chat/respond", "application/json", bytes.NewBufferString(`{"id":"hermes-appr-1","choice":"once"}`))
	if err != nil || r1.StatusCode != http.StatusOK {
		t.Fatalf("respond approval failed: err=%v status=%v", err, r1)
	}
	_ = r1.Body.Close()

	waitPending("hermes-clar-1")
	r2, err := http.Post(ts.URL+"/api/chat/respond", "application/json", bytes.NewBufferString(`{"id":"hermes-clar-1","answer":"yes"}`))
	if err != nil || r2.StatusCode != http.StatusOK {
		t.Fatalf("respond clarify failed: err=%v status=%v", err, r2)
	}
	_ = r2.Body.Close()

	select {
	case streamBody := <-streamDone:
		for _, want := range []string{"HERMES_INTERACTIVE_OK", `"additions":3`, `"input":42`} {
			if !strings.Contains(streamBody, want) {
				t.Fatalf("expected %q in interactive SSE stream, got: %s", want, streamBody)
			}
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("timed out waiting for interactive stream completion")
	}
}

func TestSkinHermesThinkingLevelReachesHarness(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("shell script fake harness runs on Unix")
	}
	isoRoot := t.TempDir()
	workDir := t.TempDir()
	binDir := filepath.Join(isoRoot, "home", ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir binDir: %v", err)
	}

	// Fake pig-hermes echoes its CLI arguments so we verify --thinking high reaches the harness.
	fakeBin := filepath.Join(binDir, "pig-hermes")
	script := "#!/bin/sh\nprintf '{\"type\":\"message_update\",\"assistantMessageEvent\":{\"type\":\"text_delta\",\"delta\":\"ARGS:%s\"}}\\n' \"$*\"\n"
	if err := os.WriteFile(fakeBin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake pig-hermes: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "hermes-thinking",
		IsolatedRoot: isoRoot,
		CWD:          workDir,
		DisableChord: true,
	})
	if err != nil {
		t.Fatalf("runtime.Start: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close(context.Background()) })

	srv, err := New(Config{
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isoRoot,
		Runtime:      rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	reqBody := `{"harness":"pig-hermes","prompt":"think hard","thinkingLevel":"high"}`
	resp, err := http.Post(ts.URL+"/api/chat/stream", "application/json", bytes.NewBufferString(reqBody))
	if err != nil {
		t.Fatalf("POST /api/chat/stream: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/chat/stream = %d body=%s", resp.StatusCode, string(body))
	}
	if !strings.Contains(string(body), "--thinking high") {
		t.Fatalf("expected --thinking high in harness args, got: %s", string(body))
	}
}

func TestSkinHermesTerminalPTYAndPinSessionEndToEnd(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("integrated PTY terminal is macOS/Linux only (ConPTY not yet implemented)")
	}

	isoRoot := t.TempDir()
	workDir := filepath.Join(isoRoot, "workspace")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatalf("mkdir workDir: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "e2e-hermes-term",
		IsolatedRoot: isoRoot,
		CWD:          workDir,
		URL:          "http://127.0.0.1:18824",
	})
	if err != nil {
		t.Fatalf("runtime.Start: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close(context.Background()) })

	srv, err := New(Config{
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isoRoot,
		Runtime:      rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	// 1. Verify listTerminals reports supported=true on macOS/Linux loopback.
	respList, err := http.Get(ts.URL + "/api/terminals")
	if err != nil {
		t.Fatalf("GET /api/terminals: %v", err)
	}
	var listRes struct {
		Supported bool `json:"supported"`
	}
	if err := json.NewDecoder(respList.Body).Decode(&listRes); err != nil {
		_ = respList.Body.Close()
		t.Fatalf("decode /api/terminals: %v", err)
	}
	_ = respList.Body.Close()
	if !listRes.Supported {
		t.Fatalf("expected GET /api/terminals supported=true on %s", goruntime.GOOS)
	}

	// 2. Open PTY terminal via POST /api/terminals, attach WebSocket, send resize + echo, read marker back.
	respOpen, err := http.Post(ts.URL+"/api/terminals", "application/json", bytes.NewBufferString(`{"cols":80,"rows":24}`))
	if err != nil {
		t.Fatalf("POST /api/terminals: %v", err)
	}
	var openRes struct {
		ID    string `json:"id"`
		WSURL string `json:"wsUrl"`
	}
	openBody, _ := io.ReadAll(respOpen.Body)
	_ = respOpen.Body.Close()
	if respOpen.StatusCode != http.StatusCreated || json.Unmarshal(openBody, &openRes) != nil || openRes.ID == "" || openRes.WSURL == "" {
		t.Fatalf("POST /api/terminals failed (%d): %s", respOpen.StatusCode, string(openBody))
	}

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + openRes.WSURL
	hdr := http.Header{"Origin": {ts.URL}}
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, hdr)
	if err != nil {
		t.Fatalf("websocket dial %s: %v", wsURL, err)
	}
	defer func() { _ = conn.Close() }()

	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"resize","cols":100,"rows":30}`)); err != nil {
		t.Fatalf("ws resize: %v", err)
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, []byte("echo HERMES_PTY_ROUND8_OK\n")); err != nil {
		t.Fatalf("ws echo write: %v", err)
	}

	deadline := time.Now().Add(8 * time.Second)
	var acc strings.Builder
	for time.Now().Before(deadline) {
		_ = conn.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))
		_, data, rerr := conn.ReadMessage()
		if rerr != nil {
			break
		}
		acc.Write(data)
		if strings.Contains(acc.String(), "HERMES_PTY_ROUND8_OK") {
			break
		}
	}
	if !strings.Contains(acc.String(), "HERMES_PTY_ROUND8_OK") {
		t.Fatalf("expected HERMES_PTY_ROUND8_OK from PTY websocket, got: %q", acc.String())
	}

	delReq, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/terminals/"+openRes.ID, nil)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("DELETE /api/terminals/%s: %v", openRes.ID, err)
	}
	_ = delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK && delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /api/terminals/%s = %d", openRes.ID, delResp.StatusCode)
	}

	// 3. Verify pinSession persistence round-trip on durable conversations.
	respCreate, err := http.Post(ts.URL+"/api/durable/conversations", "application/json", bytes.NewBufferString(`{"title":"Pin test"}`))
	if err != nil {
		t.Fatalf("POST /api/durable/conversations: %v", err)
	}
	var created struct {
		Conversation struct {
			ID string `json:"id"`
		} `json:"conversation"`
	}
	cb, _ := io.ReadAll(respCreate.Body)
	_ = respCreate.Body.Close()
	if respCreate.StatusCode != http.StatusOK && respCreate.StatusCode != http.StatusCreated {
		t.Fatalf("create conversation = %d: %s", respCreate.StatusCode, string(cb))
	}
	_ = json.Unmarshal(cb, &created)
	if created.Conversation.ID == "" {
		t.Fatalf("expected conversation id in %s", string(cb))
	}

	respPin, err := http.Post(ts.URL+"/api/durable/conversations/"+created.Conversation.ID+"/pin", "application/json", bytes.NewBufferString(`{"pinned":true}`))
	if err != nil {
		t.Fatalf("POST pin: %v", err)
	}
	pinBody, _ := io.ReadAll(respPin.Body)
	_ = respPin.Body.Close()
	if respPin.StatusCode != http.StatusOK || !strings.Contains(string(pinBody), `"pinned":true`) {
		t.Fatalf("expected pinned:true, got (%d): %s", respPin.StatusCode, string(pinBody))
	}
}
