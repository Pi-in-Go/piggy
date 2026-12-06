package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Pi-in-Go/piggy/internal/runtime"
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

func TestDurableConversationsAndWorkersEndpoints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	workDir := t.TempDir()
	rt, err := runtime.Start(ctx, runtime.Options{
		DataDir:      filepath.Join(t.TempDir(), "instance"),
		CWD:          workDir,
		DisableChord: true,
	})
	if err != nil {
		t.Fatalf("runtime.Start: %v", err)
	}
	t.Cleanup(func() {
		_ = rt.Close(context.Background())
	})

	srv, err := New(Config{
		Host:    "127.0.0.1",
		Port:    0,
		CWD:     workDir,
		Runtime: rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	h := srv.Handler()

	// GET /api/workers
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/workers", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/workers = %d, body=%s", rec.Code, rec.Body.String())
	}
	var workersResp runtime.WorkerStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &workersResp); err != nil {
		t.Fatalf("decode /api/workers: %v", err)
	}
	if workersResp.IdleMs <= 0 || workersResp.Kinds == nil {
		t.Fatalf("unexpected /api/workers payload: %+v", workersResp)
	}

	// POST /api/durable/conversations
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/durable/conversations", strings.NewReader(`{"title":"API Design"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/durable/conversations = %d, body=%s", rec.Code, rec.Body.String())
	}
	var createResp struct {
		Conversation runtime.DurableConversationSummary `json:"conversation"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	convID := createResp.Conversation.ID
	if convID == "" || createResp.Conversation.Title != "API Design" {
		t.Fatalf("unexpected created conversation: %+v", createResp.Conversation)
	}

	// POST /api/durable/conversations/{id}/entries (user + assistant)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/durable/conversations/"+convID+"/entries", strings.NewReader(`{"role":"user","text":"Hello durable world"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST entries user = %d, body=%s", rec.Code, rec.Body.String())
	}
	var userEntryResp struct {
		ConversationID string                   `json:"conversationId"`
		Entry          runtime.DurableEntryView `json:"entry"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &userEntryResp); err != nil {
		t.Fatalf("decode user entry response: %v", err)
	}
	if userEntryResp.Entry.ID == "" || userEntryResp.Entry.Role != "user" || userEntryResp.Entry.Text != "Hello durable world" {
		t.Fatalf("unexpected user entry: %+v", userEntryResp.Entry)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/durable/conversations/"+convID+"/entries", strings.NewReader(`{"role":"assistant","text":"Hi there!"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST entries assistant = %d, body=%s", rec.Code, rec.Body.String())
	}

	// GET /api/durable/conversations/{id}/entries
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/durable/conversations/"+convID+"/entries", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET entries = %d, body=%s", rec.Code, rec.Body.String())
	}
	var entriesResp struct {
		ConversationID string                     `json:"conversationId"`
		Entries        []runtime.DurableEntryView `json:"entries"`
		Count          int                        `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &entriesResp); err != nil {
		t.Fatalf("decode entries response: %v", err)
	}
	if entriesResp.Count != 2 || len(entriesResp.Entries) != 2 || entriesResp.Entries[0].Text != "Hello durable world" || entriesResp.Entries[1].Text != "Hi there!" {
		t.Fatalf("unexpected entries: %+v", entriesResp)
	}

	// POST /api/durable/conversations/{id}/fork
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/durable/conversations/"+convID+"/fork", strings.NewReader(`{"entryId":"`+userEntryResp.Entry.ID+`"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST fork = %d, body=%s", rec.Code, rec.Body.String())
	}
	var forkResp struct {
		Conversation runtime.DurableConversationSummary `json:"conversation"`
		ParentID     string                             `json:"parentId"`
		ForkEntryID  string                             `json:"forkEntryId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &forkResp); err != nil {
		t.Fatalf("decode fork response: %v", err)
	}
	if forkResp.Conversation.ID == "" || forkResp.ParentID != convID || forkResp.ForkEntryID != userEntryResp.Entry.ID {
		t.Fatalf("unexpected fork response: %+v", forkResp)
	}

	// GET /api/durable/conversations/{forkId}/entries inherits only up to fork entry
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/durable/conversations/"+forkResp.Conversation.ID+"/entries", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET fork entries = %d, body=%s", rec.Code, rec.Body.String())
	}
	var forkEntriesResp struct {
		Entries []runtime.DurableEntryView `json:"entries"`
		Count   int                        `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &forkEntriesResp); err != nil {
		t.Fatalf("decode fork entries response: %v", err)
	}
	if forkEntriesResp.Count != 1 || forkEntriesResp.Entries[0].ID != userEntryResp.Entry.ID {
		t.Fatalf("expected 1 inherited entry on fork, got %+v", forkEntriesResp)
	}

	// GET /api/durable/conversations lists both original and forked conversations
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/durable/conversations", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/durable/conversations = %d, body=%s", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Conversations []runtime.DurableConversationSummary `json:"conversations"`
		Count         int                                  `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if listResp.Count < 2 {
		t.Fatalf("expected at least 2 conversations in list, got %+v", listResp)
	}
}
