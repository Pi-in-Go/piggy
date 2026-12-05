package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateBind(t *testing.T) {
	if err := ValidateBind("127.0.0.1", false); err != nil {
		t.Fatalf("expected 127.0.0.1 allowed: %v", err)
	}
	if err := ValidateBind("localhost", false); err != nil {
		t.Fatalf("expected localhost allowed: %v", err)
	}
	if err := ValidateBind("0.0.0.0", false); err == nil {
		t.Fatalf("expected 0.0.0.0 rejected without AllowRemote")
	}
	if err := ValidateBind("0.0.0.0", true); err != nil {
		t.Fatalf("expected 0.0.0.0 allowed with AllowRemote: %v", err)
	}
}

func TestServerEndpoints(t *testing.T) {
	binDir := t.TempDir()
	homeDir := t.TempDir()
	workDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(binDir, "pig-codex"), []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pigSessDir := filepath.Join(homeDir, ".pig", "agent", "sessions", "demo")
	if err := os.MkdirAll(pigSessDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(pigSessDir, "s1.jsonl"),
		[]byte(`{"type":"session","id":"s1","cwd":"`+filepath.ToSlash(workDir)+`"}`+"\n"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	srv, err := New(Config{
		Host:    "127.0.0.1",
		Port:    0,
		CWD:     workDir,
		HomeDir: homeDir,
		BinDirs: []string{binDir},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	h := srv.Handler()

	// GET /
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "<title>Piggy</title>") || !strings.Contains(body, "#101c1a") || !strings.Contains(body, "#25c99b") {
		t.Fatalf("GET / = %d, expected embedded Piggy HTML with official PiG brand tokens", rec.Code)
	}

	// GET /logo.png
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/logo.png", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || rec.Body.Len() == 0 {
		t.Fatalf("GET /logo.png = %d (%s, %d bytes)", rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len())
	}
	// GET /api/health
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health = %d", rec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil || health["ok"] != true {
		t.Fatalf("unexpected health body: %s", rec.Body.String())
	}

	// GET /api/fleet
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/fleet", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "pig-codex") {
		t.Fatalf("GET /api/fleet = %d, body=%s", rec.Code, rec.Body.String())
	}

	// GET /api/sessions
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"id":"s1"`) {
		t.Fatalf("GET /api/sessions = %d, body=%s", rec.Code, rec.Body.String())
	}

	// GET /api/workspace/files
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/workspace/files", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "main.go") {
		t.Fatalf("GET /api/workspace/files = %d, body=%s", rec.Code, rec.Body.String())
	}

	// GET /api/workspace/file traversal blocked
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=../etc/passwd", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for traversal, got %d", rec.Code)
	}

	// GET /api/workspace/file valid
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=main.go", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "package main") {
		t.Fatalf("GET /api/workspace/file?path=main.go = %d, body=%s", rec.Code, rec.Body.String())
	}

	// POST /api/chat/stop
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/chat/stop", strings.NewReader(`{"runId":"run-999"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/chat/stop = %d", rec.Code)
	}
}
