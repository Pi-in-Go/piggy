package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// TestTerminalGuardsCrossPlatform exercises terminal guards that do not require a PTY
// so they run identically on Linux, macOS, and Windows.
func TestTerminalGuardsCrossPlatform(t *testing.T) {
	isolatedRoot := t.TempDir()
	workDir := filepath.Join(isolatedRoot, "workspace")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatalf("mkdir workspace: %v", err)
	}

	srv, err := New(Config{
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// 1. Cross-origin POST /api/terminals refused (403).
	rec := httptest.NewRecorder()
	req := newLoopbackRequest(http.MethodPost, "/api/terminals", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://evil.example")
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin POST /api/terminals = %d, want 403", rec.Code)
	}

	// 2. DNS rebinding Host on GET/POST /api/terminals and WS route refused (403).
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/terminals"},
		{http.MethodPost, "/api/terminals"},
		{http.MethodGet, "/api/terminals/term-1/ws?ticket=abc"},
	} {
		rec = httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		r.Host = "evil.example:8799"
		r.RemoteAddr = "127.0.0.1:54321"
		r.Header.Set("Origin", "http://evil.example:8799")
		srv.Handler().ServeHTTP(rec, r)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("DNS rebinding %s %s = %d, want 403", tc.method, tc.path, rec.Code)
		}
	}

	// 3. Remote client refused (403, supported:false) when AllowRemoteTerminal is false, even if AllowRemote is true.
	remoteNoTerm, err := New(Config{
		Host:                "0.0.0.0",
		Port:                0,
		AllowRemote:         true,
		AllowRemoteTerminal: false,
		CWD:                 workDir,
		IsolatedRoot:        isolatedRoot,
	})
	if err != nil {
		t.Fatalf("server.New remoteNoTerm: %v", err)
	}
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/terminals"},
		{http.MethodPost, "/api/terminals"},
		{http.MethodDelete, "/api/terminals/term-1"},
		{http.MethodGet, "/api/terminals/term-1/ws?ticket=abc"},
	} {
		rec = httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		r.Host = "piggy.internal:8799"
		r.RemoteAddr = "203.0.113.55:54321"
		remoteNoTerm.Handler().ServeHTTP(rec, r)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("remote without AllowRemoteTerminal %s %s = %d, want 403 body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if tc.method == http.MethodGet && tc.path == "/api/terminals" {
			if !strings.Contains(rec.Body.String(), `"supported":false`) || !strings.Contains(rec.Body.String(), "--allow-remote-terminal") {
				t.Fatalf("expected supported:false with reason, got %s", rec.Body.String())
			}
		}
	}

	// 4. With AllowRemote=true and AllowRemoteTerminal=true, GET /api/terminals passes the loopback gate,
	//    while POST still enforces authentication (401 without credentials).
	remoteWithTerm, err := New(Config{
		Host:                "0.0.0.0",
		Port:                0,
		AllowRemote:         true,
		AllowRemoteTerminal: true,
		CWD:                 workDir,
		IsolatedRoot:        isolatedRoot,
	})
	if err != nil {
		t.Fatalf("server.New remoteWithTerm: %v", err)
	}
	rec = httptest.NewRecorder()
	rGet := httptest.NewRequest(http.MethodGet, "/api/terminals", nil)
	rGet.Host = "piggy.internal:8799"
	rGet.RemoteAddr = "203.0.113.55:54321"
	remoteWithTerm.Handler().ServeHTTP(rec, rGet)
	if rec.Code != http.StatusOK {
		t.Fatalf("AllowRemoteTerminal GET /api/terminals = %d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	rPost := httptest.NewRequest(http.MethodPost, "/api/terminals", strings.NewReader(`{}`))
	rPost.Host = "piggy.internal:8799"
	rPost.RemoteAddr = "203.0.113.55:54321"
	remoteWithTerm.Handler().ServeHTTP(rec, rPost)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("AllowRemoteTerminal unauthenticated POST /api/terminals = %d, want 401", rec.Code)
	}

	// 5. Platform behavior: Windows returns supported:false + 501; Unix rejects malformed JSON with 400.
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, newLoopbackRequest(http.MethodGet, "/api/terminals", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/terminals = %d body=%s", rec.Code, rec.Body.String())
	}
	if goruntime.GOOS == "windows" {
		if !strings.Contains(rec.Body.String(), `"supported":false`) {
			t.Fatalf("Windows GET /api/terminals expected supported:false, got %s", rec.Body.String())
		}
		rec = httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, newLoopbackRequest(http.MethodPost, "/api/terminals", strings.NewReader(`{}`)))
		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("Windows POST /api/terminals = %d, want 501", rec.Code)
		}
		return
	}

	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, newLoopbackRequest(http.MethodPost, "/api/terminals", strings.NewReader(`{not-json`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON POST /api/terminals = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
}

// TestTerminalPTYLifecycle exercises Unix PTY spawning, WebSocket echo/resize/read-limit,
// ticket reaping on expiry, concurrency cap, and kill-on-close.
func TestTerminalPTYLifecycle(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("Unix PTY lifecycle test skipped on Windows (ConPTY not yet implemented)")
	}

	isolatedRoot := t.TempDir()
	workDir := filepath.Join(isolatedRoot, "workspace")
	subDir := filepath.Join(workDir, "sub")
	outsideDir := t.TempDir()
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}

	srv, err := New(Config{
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	srv.terminals.maxOpen = 2

	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		srv.terminals.closeAll()
		ts.Close()
	})

	// 1. CWD escape outside workspace root refused (403).
	for _, badCWD := range []string{outsideDir, "../", filepath.Join(workDir, "..")} {
		r, rb := doJSONRequest(t, ts.Client(), http.MethodPost, ts.URL+"/api/terminals", map[string]any{"cwd": badCWD})
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("POST /api/terminals cwd=%q = %d, want 403 body=%s", badCWD, r.StatusCode, string(rb))
		}
	}

	// 2. Open valid terminal (empty body allowed too, tested later) in subdirectory.
	resp, raw := doJSONRequest(t, ts.Client(), http.MethodPost, ts.URL+"/api/terminals", map[string]any{
		"cwd":  "sub",
		"cols": 80,
		"rows": 24,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/terminals = %d body=%s", resp.StatusCode, string(raw))
	}
	var opened struct {
		ID     string       `json:"id"`
		Ticket string       `json:"ticket"`
		WSURL  string       `json:"wsUrl"`
		Term   TerminalInfo `json:"terminal"`
	}
	if err := json.Unmarshal(raw, &opened); err != nil || opened.ID == "" || opened.Ticket == "" {
		t.Fatalf("decode open terminal: %v body=%s", err, string(raw))
	}
	if strings.TrimSpace(opened.Term.Shell) == "" {
		t.Fatalf("expected non-empty TerminalInfo.Shell, got %+v", opened.Term)
	}
	u, _ := url.Parse(ts.URL)
	wsBase := "ws://" + u.Host
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second}

	// 3. Cross-origin WS upgrade refused (403).
	_, httpResp, err := dialer.Dial(wsBase+opened.WSURL, http.Header{
		"Origin": []string{"https://evil.example"},
	})
	if err == nil || httpResp == nil || httpResp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin WS upgrade = %v/%v, want 403", err, httpResp)
	}

	// 4. Missing ticket refused (401).
	_, httpResp, err = dialer.Dial(wsBase+"/api/terminals/"+opened.ID+"/ws", http.Header{
		"Origin": []string{"http://" + u.Host},
	})
	if err == nil || httpResp == nil || httpResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing ticket WS upgrade = %v/%v, want 401", err, httpResp)
	}

	// 5. Valid same-origin WS upgrade succeeds; reused ticket refused (401).
	conn, httpResp, err := dialer.Dial(wsBase+opened.WSURL, http.Header{
		"Origin": []string{"http://" + u.Host},
	})
	if err != nil {
		t.Fatalf("valid WS upgrade failed: %v (resp=%v)", err, httpResp)
	}
	_, httpResp, err = dialer.Dial(wsBase+opened.WSURL, http.Header{
		"Origin": []string{"http://" + u.Host},
	})
	if err == nil || httpResp == nil || httpResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("reused ticket WS upgrade = %v/%v, want 401", err, httpResp)
	}

	// 6. Echo round trip + resize (WS & HTTP).
	if err := conn.WriteMessage(websocket.BinaryMessage, []byte("echo PIGGY_PTY_OK\n")); err != nil {
		t.Fatalf("write to pty ws: %v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var out strings.Builder
	for !strings.Contains(out.String(), "PIGGY_PTY_OK") {
		_, chunk, rerr := conn.ReadMessage()
		if rerr != nil {
			t.Fatalf("read from pty ws before marker: %v (got %q)", rerr, out.String())
		}
		out.Write(chunk)
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"resize","cols":100,"rows":30}`)); err != nil {
		t.Fatalf("ws resize frame: %v", err)
	}
	resp, raw = doJSONRequest(t, ts.Client(), http.MethodPost, ts.URL+"/api/terminals/"+opened.ID+"/resize", map[string]any{
		"cols": 120,
		"rows": 40,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST resize = %d body=%s", resp.StatusCode, string(raw))
	}

	// 7. Concurrent cap (empty body allowed on POST): 2nd succeeds, 3rd returns 429.
	resp2, raw2 := doJSONRequest(t, ts.Client(), http.MethodPost, ts.URL+"/api/terminals", nil)
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("2nd POST /api/terminals (empty body) = %d body=%s", resp2.StatusCode, string(raw2))
	}
	var opened2 struct {
		ID    string `json:"id"`
		WSURL string `json:"wsUrl"`
	}
	_ = json.Unmarshal(raw2, &opened2)

	resp3, raw3 := doJSONRequest(t, ts.Client(), http.MethodPost, ts.URL+"/api/terminals", map[string]any{})
	if resp3.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("3rd POST /api/terminals = %d, want 429 body=%s", resp3.StatusCode, string(raw3))
	}

	// 8. Oversized WS frame (> 1 MiB) closes the connection without killing the server.
	conn2, _, err := dialer.Dial(wsBase+opened2.WSURL, http.Header{
		"Origin": []string{"http://" + u.Host},
	})
	if err != nil {
		t.Fatalf("2nd WS upgrade failed: %v", err)
	}
	oversized := bytes.Repeat([]byte("A"), maxTerminalWSReadBytes+1024)
	_ = conn2.WriteMessage(websocket.BinaryMessage, oversized)
	_ = conn2.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		if _, _, rerr := conn2.ReadMessage(); rerr != nil {
			break
		}
	}
	_ = conn2.Close()
	// Server is still healthy after oversized frame.
	hResp, _ := doJSONRequest(t, ts.Client(), http.MethodGet, ts.URL+"/api/health", nil)
	if hResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/health after oversized WS frame = %d, want 200", hResp.StatusCode)
	}

	// 9. Kill on close via DELETE /api/terminals/<id>.
	resp, raw = doJSONRequest(t, ts.Client(), http.MethodDelete, ts.URL+"/api/terminals/"+opened.ID, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE terminal = %d body=%s", resp.StatusCode, string(raw))
	}
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		if _, _, rerr := conn.ReadMessage(); rerr != nil {
			break
		}
	}
	_ = conn.Close()

	// 10. Unattached session ticket expiry reaps the session and frees its slot.
	srv.terminals.ticketTTL = 80 * time.Millisecond
	rExp, rawExp := doJSONRequest(t, ts.Client(), http.MethodPost, ts.URL+"/api/terminals", map[string]any{})
	if rExp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/terminals for reaper test = %d body=%s", rExp.StatusCode, string(rawExp))
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(srv.terminals.list()) == 0 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if got := len(srv.terminals.list()); got != 0 {
		t.Fatalf("expected unattached expired terminal to be reaped, still %d open", got)
	}
}

func TestSessionPinPersistence(t *testing.T) {
	ts, _, _ := startM3TestServer(t, "pin-test", true)
	client := ts.Client()

	resp, raw := doJSONRequest(t, client, http.MethodPost, ts.URL+"/api/durable/conversations", map[string]any{
		"title": "Pin Me",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create conversation = %d body=%s", resp.StatusCode, string(raw))
	}
	var created struct {
		Conversation struct {
			ID string `json:"id"`
		} `json:"conversation"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || created.Conversation.ID == "" {
		t.Fatalf("decode created: %v body=%s", err, string(raw))
	}
	convID := created.Conversation.ID

	// Pin
	resp, raw = doJSONRequest(t, client, http.MethodPost, ts.URL+"/api/durable/conversations/"+convID+"/pin", map[string]any{"pinned": true})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"pinned":true`) {
		t.Fatalf("pin = %d body=%s", resp.StatusCode, string(raw))
	}
	// Confirm persisted in list
	resp, raw = doJSONRequest(t, client, http.MethodGet, ts.URL+"/api/durable/conversations", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"pinned":true`) {
		t.Fatalf("list after pin = %d body=%s", resp.StatusCode, string(raw))
	}
	// Unpin
	resp, raw = doJSONRequest(t, client, http.MethodPost, ts.URL+"/api/durable/conversations/"+convID+"/pin", map[string]any{"pinned": false})
	if resp.StatusCode != http.StatusOK || strings.Contains(string(raw), `"pinned":true`) {
		t.Fatalf("unpin = %d body=%s", resp.StatusCode, string(raw))
	}
	// Missing conversation fails with 404 + readable error
	resp, raw = doJSONRequest(t, client, http.MethodPost, ts.URL+"/api/durable/conversations/999999/pin", map[string]any{"pinned": true})
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(raw), "not found") {
		t.Fatalf("pin missing = %d body=%s", resp.StatusCode, string(raw))
	}
}
