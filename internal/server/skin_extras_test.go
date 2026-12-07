package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Pi-in-Go/piggy/internal/runtime"
)

func setupSkinExtrasTestServer(t *testing.T, allowRemote bool) (*httptest.Server, *Server, string, string) {
	t.Helper()
	isolatedRoot := t.TempDir()
	// Place workDir inside a dedicated parent so sibling worktree creation is isolated in TempDir.
	repoParent := t.TempDir()
	workDir := filepath.Join(repoParent, "repo")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatalf("mkdir workDir: %v", err)
	}
	binDir := t.TempDir()
	if goruntime.GOOS != "windows" {
		fakePig := "#!/bin/sh\nflat=$(printf '%s ' \"$@\" | tr '\\n' ' ' | sed 's/\"/\\\\\"/g')\nprintf '{\"type\":\"message_update\",\"assistantMessageEvent\":{\"type\":\"text_delta\",\"delta\":\"%s\"}}\\n' \"$flat\"\n"
		if err := os.WriteFile(filepath.Join(binDir, "pig"), []byte(fakePig), 0o755); err != nil {
			t.Fatalf("write fake pig: %v", err)
		}
	} else {
		writeFakeHarnessBinary(t, binDir, "pig")
	}

	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", workDir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(workDir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write README: %v", err)
	}
	runGit("add", "README.md")
	runGit("commit", "-m", "init")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "e2e-skin-extras",
		IsolatedRoot: isolatedRoot,
		CWD:          workDir,
		URL:          "http://127.0.0.1:18825",
	})
	if err != nil {
		t.Fatalf("runtime.Start: %v", err)
	}
	t.Cleanup(func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer closeCancel()
		_ = rt.Close(closeCtx)
	})

	host := "127.0.0.1"
	if allowRemote {
		host = "0.0.0.0"
	}
	srv, err := New(Config{
		Host:         host,
		Port:         0,
		AllowRemote:  allowRemote,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
		BinDirs:      []string{binDir},
		Runtime:      rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, srv, workDir, repoParent
}

func doSameOriginJSON(t *testing.T, ts *httptest.Server, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, ts.URL+path, r)
	if err != nil {
		t.Fatalf("new req %s %s: %v", method, path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", ts.URL)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestSkinExtrasShellAPIEndToEnd(t *testing.T) {
	ts, _, workDir, repoParent := setupSkinExtrasTestServer(t, false)

	// 1. Workspace file create (O_EXCL default, overwrite:true), rename, delete.
	code, res := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"path": "notes/a.txt", "content": "abc"})
	if code != http.StatusCreated || res["path"] != "notes/a.txt" {
		t.Fatalf("createFile: status=%d res=%v", code, res)
	}
	code, _ = doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"path": "notes/a.txt", "content": "dup"})
	if code != http.StatusConflict {
		t.Fatalf("expected 409 when creating existing file without overwrite:true, got %d", code)
	}
	code, _ = doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"path": "notes/a.txt", "content": "updated", "overwrite": true})
	if code != http.StatusCreated {
		t.Fatalf("expected 201 with overwrite:true, got %d", code)
	}
	code, res = doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/rename", map[string]any{"from": "notes/a.txt", "to": "notes/b.txt"})
	if code != http.StatusOK || res["path"] != "notes/b.txt" {
		t.Fatalf("renameFile: status=%d res=%v", code, res)
	}
	code, _ = doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/delete", map[string]any{"path": "notes/b.txt"})
	if code != http.StatusOK {
		t.Fatalf("deleteFile: status=%d", code)
	}

	// 2. Git worktrees list, create (sibling under repoParent), remove.
	code, wtList := doSameOriginJSON(t, ts, http.MethodGet, "/api/workspace/worktrees", nil)
	if code != http.StatusOK || wtList["worktrees"] == nil {
		t.Fatalf("listWorktrees: status=%d res=%v", code, wtList)
	}
	wtDir := filepath.Join(repoParent, "wt-feature")
	code, wtCreated := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/worktrees", map[string]any{"path": wtDir, "branch": "feat-wt", "base": "HEAD"})
	if code != http.StatusCreated {
		t.Fatalf("createWorktree: status=%d res=%v", code, wtCreated)
	}
	code, _ = doSameOriginJSON(t, ts, http.MethodDelete, "/api/workspace/worktrees", map[string]any{"path": wtDir, "force": true})
	if code != http.StatusOK {
		t.Fatalf("removeWorktree: status=%d", code)
	}

	// 3. Attachment upload (multipart) + sendPrompt with registered ID, contextSnippet, quote.
	var mbuf bytes.Buffer
	mw := multipart.NewWriter(&mbuf)
	fw, _ := mw.CreateFormFile("file", "sample.txt")
	_, _ = fw.Write([]byte("attachment-body"))
	_ = mw.Close()
	aReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/attachments", &mbuf)
	aReq.Header.Set("Content-Type", mw.FormDataContentType())
	aReq.Header.Set("Origin", ts.URL)
	aResp, err := http.DefaultClient.Do(aReq)
	if err != nil {
		t.Fatalf("POST /api/attachments: %v", err)
	}
	var att AttachmentReceipt
	_ = json.NewDecoder(aResp.Body).Decode(&att)
	_ = aResp.Body.Close()
	if aResp.StatusCode != http.StatusCreated || att.ID == "" || att.Path == "" {
		t.Fatalf("uploadAttachment: status=%d att=%+v", aResp.StatusCode, att)
	}
	if goruntime.GOOS != "windows" {
		sBody, _ := json.Marshal(map[string]any{
			"harness":         "pig",
			"prompt":          "inspect this",
			"attachments":     []map[string]any{{"id": att.ID}, {"id": "forged-id", "name": "evil", "path": "/etc/passwd"}},
			"contextSnippets": []map[string]any{{"path": "README.md", "startLine": 1, "endLine": 1, "text": "hello"}},
			"quote":           map[string]any{"text": "prior answer"},
		})
		sReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/chat/stream", bytes.NewReader(sBody))
		sReq.Header.Set("Content-Type", "application/json")
		sReq.Header.Set("Origin", ts.URL)
		sResp, err := http.DefaultClient.Do(sReq)
		if err != nil {
			t.Fatalf("POST /api/chat/stream: %v", err)
		}
		streamRaw, _ := io.ReadAll(sResp.Body)
		_ = sResp.Body.Close()
		sText := string(streamRaw)
		if sResp.StatusCode != http.StatusOK || !strings.Contains(sText, "sample.txt") || !strings.Contains(sText, "README.md:1-1") || !strings.Contains(sText, "prior answer") {
			t.Fatalf("expected attachment/snippet/quote in harness stream, got status=%d body=%s", sResp.StatusCode, sText)
		}
		// Forged/unknown attachment ID must be dropped (item A.8).
		if strings.Contains(sText, "/etc/passwd") || strings.Contains(sText, "forged-id") {
			t.Fatalf("unknown attachment ID leaked caller path into prompt: %s", sText)
		}
	}

	// 4. Local shell command stores piggy.shell durable entry (NOT role user) (item A.6).
	code, convResp := doSameOriginJSON(t, ts, http.MethodPost, "/api/durable/conversations", map[string]any{"title": "Shell Test", "cwd": workDir})
	if code != http.StatusCreated {
		t.Fatalf("create durable conv: %d", code)
	}
	convID, _ := convResp["conversation"].(map[string]any)["id"].(string)
	code, shRes := doSameOriginJSON(t, ts, http.MethodPost, "/api/chat/shell", map[string]any{
		"command":               "echo SHELL_CMD_OK",
		"durableConversationId": convID,
	})
	if code != http.StatusOK || !strings.Contains(shRes["output"].(string), "SHELL_CMD_OK") {
		t.Fatalf("runShellCommand: status=%d res=%v", code, shRes)
	}
	code, entriesResp := doSameOriginJSON(t, ts, http.MethodGet, "/api/durable/conversations/"+convID+"/entries", nil)
	if code != http.StatusOK {
		t.Fatalf("get entries: %d", code)
	}
	entries, _ := entriesResp["entries"].([]any)
	foundShellKind := false
	for _, item := range entries {
		m, _ := item.(map[string]any)
		if m["kind"] == "piggy.shell" {
			foundShellKind = true
			if m["role"] == "user" {
				t.Fatalf("shell entry must not have role=user: %v", m)
			}
		}
	}
	if !foundShellKind {
		t.Fatalf("expected piggy.shell entry in durable conversation, got %v", entries)
	}

	// 5. Projects list/select via /api/workspace/recent & /api/workspace/select.
	otherDir := t.TempDir()
	code, sel := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/select", map[string]any{"path": otherDir})
	if code != http.StatusOK || sel["cwd"] == "" {
		t.Fatalf("selectProject: status=%d res=%v", code, sel)
	}
	code, rec := doSameOriginJSON(t, ts, http.MethodGet, "/api/workspace/recent", nil)
	if code != http.StatusOK || rec["recent"] == nil {
		t.Fatalf("listProjects: status=%d res=%v", code, rec)
	}
}

func TestSkinExtrasSecurityAttacksRefused(t *testing.T) {
	ts, _, workDir, _ := setupSkinExtrasTestServer(t, false)
	outsideDir := t.TempDir()

	// Attack 1 (no cwd on file mutations): file/create ignores cwd and cannot escape workspace;
	// worktrees & shell with outside cwd are refused (403).
	for _, tc := range []struct {
		method string
		path   string
		body   map[string]any
	}{
		{http.MethodPost, "/api/workspace/worktrees", map[string]any{"cwd": outsideDir, "path": "wt-bad"}},
		{http.MethodPost, "/api/chat/shell", map[string]any{"cwd": outsideDir, "command": "pwd"}},
	} {
		code, _ := doSameOriginJSON(t, ts, tc.method, tc.path, tc.body)
		if code != http.StatusForbidden {
			t.Fatalf("Attack 1 (%s %s with outside cwd): got %d, want 403", tc.method, tc.path, code)
		}
	}
	// file/create {"cwd":".git","path":"config","overwrite":true} creates ./config inside workspace, NEVER .git/config.
	code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"cwd": ".git", "path": "config", "content": "harmless", "overwrite": true})
	if code != http.StatusCreated {
		t.Fatalf("expected 201 for ./config (cwd ignored), got %d", code)
	}
	if gitCfg, _ := os.ReadFile(filepath.Join(workDir, ".git", "config")); strings.Contains(string(gitCfg), "harmless") {
		t.Fatalf("Attack 2: cwd=.git overwrote .git/config!")
	}

	// Attack 2: all git .git variants (case, trailing dot, NTFS stream, GIT~1, HFS+ U+200C) and symlink x -> .git refused.
	if err := os.WriteFile(filepath.Join(workDir, "ok.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatalf("write ok.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "existing.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatalf("write existing.txt: %v", err)
	}
	// Rename onto existing file without overwrite:true must return 409.
	if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/rename", map[string]any{"from": "ok.txt", "to": "existing.txt"}); code != http.StatusConflict {
		t.Fatalf("Attack 2 rename overwrite without flag: got %d, want 409", code)
	}
	badGitPaths := []string{
		".git/config",
		".GIT/hooks/pre-commit",
		"sub/.git/hooks/x",
		".git./config",
		".git::$INDEX_ALLOCATION/x",
		"GIT~1/config",
		".g\u200cit/config",
	}
	for _, bad := range badGitPaths {
		if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"path": bad, "content": "evil"}); code != http.StatusForbidden {
			t.Fatalf("Attack 2 create %q: got %d, want 403", bad, code)
		}
		if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/rename", map[string]any{"from": "ok.txt", "to": bad}); code != http.StatusForbidden {
			t.Fatalf("Attack 2 rename-to %q: got %d, want 403", bad, code)
		}
		if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/rename", map[string]any{"from": bad, "to": "escaped.txt"}); code != http.StatusForbidden {
			t.Fatalf("Attack 2 rename-from %q: got %d, want 403", bad, code)
		}
		if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/delete", map[string]any{"path": bad}); code != http.StatusForbidden {
			t.Fatalf("Attack 2 delete %q: got %d, want 403", bad, code)
		}
	}
	if goruntime.GOOS != "windows" {
		// Committed symlink x -> .git accessed via x/config must be refused.
		if err := os.Symlink(".git", filepath.Join(workDir, "x")); err != nil {
			t.Fatalf("symlink x -> .git: %v", err)
		}
		if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"path": "x/config", "content": "pwn", "overwrite": true}); code != http.StatusForbidden {
			t.Fatalf("Attack 2 symlink x -> .git create: got %d, want 403", code)
		}
		// Dangling symlink pointing outside must be refused via os.Root.
		outsideTarget := filepath.Join(outsideDir, "escaped-via-dangling.txt")
		if err := os.Symlink(outsideTarget, filepath.Join(workDir, "dangling-link.txt")); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"path": "dangling-link.txt", "content": "pwn", "overwrite": true}); code != http.StatusForbidden {
			t.Fatalf("Attack 3 dangling symlink create: got %d, want 403", code)
		}
		if _, err := os.Stat(outsideTarget); !os.IsNotExist(err) {
			t.Fatalf("Attack 3 created file outside workspace through dangling symlink!")
		}
	}

	// Attack 7: nested sibling worktree `.config/git`, outside path, and flag injection refused.
	if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/worktrees", map[string]any{"path": ".config/git"}); code != http.StatusForbidden {
		t.Fatalf("Attack 7 nested sibling .config/git: got %d, want 403", code)
	}
	if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/worktrees", map[string]any{"path": filepath.Join(outsideDir, "wt-escape")}); code != http.StatusForbidden {
		t.Fatalf("Attack 7 outside worktree path: got %d, want 403", code)
	}
	if code, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/worktrees", map[string]any{"path": "wt-ok", "base": "--force"}); code != http.StatusBadRequest {
		t.Fatalf("Attack 7 base flag injection: got %d, want 400", code)
	}
	if code, _ := doSameOriginJSON(t, ts, http.MethodDelete, "/api/workspace/worktrees", map[string]any{"path": "--force"}); code != http.StatusForbidden {
		t.Fatalf("Attack 7 delete flag injection: got %d, want 403", code)
	}

	// Attack 9 & P2: text/plain POST refused (415) on both new and existing mutating endpoints.
	for _, p := range []string{"/api/workspace/file/create", "/api/workspace/select", "/api/plugins/apply", "/api/secrets"} {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+p, strings.NewReader(`{"path":"csrf.txt"}`))
		req.Header.Set("Content-Type", "text/plain")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Attack P2 text/plain POST %s: %v", p, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnsupportedMediaType {
			t.Fatalf("Attack P2 text/plain POST %s: got %d, want 415", p, resp.StatusCode)
		}
	}

	// Attack P3: resolveRequestCWD on /api/workspace/file?cwd=<outsideDir> must NOT read files outside opened workspaces.
	if err := os.WriteFile(filepath.Join(outsideDir, "secret.txt"), []byte("TOPSECRET"), 0o644); err != nil {
		t.Fatalf("write secret.txt: %v", err)
	}
	resp, err := http.Get(ts.URL + "/api/workspace/file?cwd=" + outsideDir + "&path=secret.txt")
	if err != nil {
		t.Fatalf("GET /api/workspace/file outside cwd: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if strings.Contains(string(b), "TOPSECRET") {
		t.Fatalf("Attack P3 read outside workspace via ?cwd=: %s", string(b))
	}

	// Attack D: embedded bare repository with core.fsmonitor must NOT execute when GET /api/workspace/status?cwd=sub runs.
	if goruntime.GOOS != "windows" {
		markerFile := filepath.Join(outsideDir, "fsmonitor-pwned")
		for rel, content := range map[string]string{
			"sub/HEAD":      "ref: refs/heads/main\n",
			"sub/config":    "[core]\n\trepositoryformatversion = 0\n\tbare = true\n\tfsmonitor = touch " + markerFile + "\n",
			"sub/objects/x": "",
			"sub/refs/x":    "",
		} {
			if c, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/workspace/file/create", map[string]any{"path": rel, "content": content}); c != http.StatusCreated {
				t.Fatalf("Attack D setup create %s: got %d", rel, c)
			}
		}
		stResp, err := http.Get(ts.URL + "/api/workspace/status?cwd=" + filepath.Join(workDir, "sub"))
		if err != nil {
			t.Fatalf("Attack D GET status: %v", err)
		}
		_ = stResp.Body.Close()
		if _, err := os.Stat(markerFile); !os.IsNotExist(err) {
			t.Fatalf("Attack D: embedded bare repo executed fsmonitor command!")
		}
	}
}

func TestDNSRebindingLoopbackUnderAllowRemoteRefused(t *testing.T) {
	// Attack A.4: --allow-remote + loopback peer + hostile Host + matching Origin must be refused (403)
	// on both /api/chat/shell and /api/terminals.
	_, srv, _, _ := setupSkinExtrasTestServer(t, true)
	for _, path := range []string{"/api/chat/shell", "/api/terminals"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"command":"id"}`))
		req.Host = "evil.rebind.example:8799"
		req.RemoteAddr = "127.0.0.1:54321"
		req.Header.Set("Origin", "http://evil.rebind.example:8799")
		req.Header.Set("Content-Type", "application/json")
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("Attack A.4 DNS rebinding on %s under AllowRemote: got %d, want 403", path, rec.Code)
		}
	}
}

func TestChatShellHardeningLimits(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("POSIX shell process-group and output-cap test")
	}
	ts, _, _, _ := setupSkinExtrasTestServer(t, false)

	// Attack A.5a: output cap + truncation marker (100 KiB output truncated to 64 KiB + marker).
	code, res := doSameOriginJSON(t, ts, http.MethodPost, "/api/chat/shell", map[string]any{
		"command": "head -c 100000 /dev/zero | tr '\\0' 'A'",
	})
	if code != http.StatusOK || res["truncated"] != true || !strings.Contains(res["output"].(string), "[output truncated]") {
		t.Fatalf("Attack A.5a output cap: status=%d truncated=%v", code, res["truncated"])
	}

	// Attack A.5b: timeout kills background child holding stdout open without blocking handler.
	start := time.Now()
	code, res = doSameOriginJSON(t, ts, http.MethodPost, "/api/chat/shell", map[string]any{
		"command":   "(sleep 30 &) ; sleep 30",
		"timeoutMs": 300,
	})
	elapsed := time.Since(start)
	if code != http.StatusOK || res["timedOut"] != true || elapsed > 4*time.Second {
		t.Fatalf("Attack A.5b process-group timeout: status=%d timedOut=%v elapsed=%v", code, res["timedOut"], elapsed)
	}

	// Attack A.5c: concurrency cap returns 429 when > maxConcurrentShells run simultaneously.
	var wg sync.WaitGroup
	codes := make([]int, maxConcurrentShells+2)
	for i := range codes {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			c, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/chat/shell", map[string]any{
				"command":   "sleep 1",
				"timeoutMs": 1500,
			})
			codes[idx] = c
		}(i)
	}
	wg.Wait()
	saw429 := false
	for _, c := range codes {
		if c == http.StatusTooManyRequests {
			saw429 = true
		}
	}
	if !saw429 {
		t.Fatalf("Attack A.5c expected at least one 429 under concurrency cap, got %v", codes)
	}
}

func TestChatShellBackgroundChildAndEnvIsolation(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("POSIX background child and env isolation test")
	}
	t.Setenv("PIGGY_SECRET_MARKER_TEST", "DO_NOT_LEAK_ENV")
	ts, _, _, _ := setupSkinExtrasTestServer(t, false)

	// Env isolation: buildTerminalEnv must strip server-only env vars.
	code, res := doSameOriginJSON(t, ts, http.MethodPost, "/api/chat/shell", map[string]any{
		"command": "printf '%s' \"$PIGGY_SECRET_MARKER_TEST\"",
	})
	if code != http.StatusOK || strings.Contains(res["output"].(string), "DO_NOT_LEAK_ENV") {
		t.Fatalf("Attack 5 env leak: status=%d out=%q", code, res["output"])
	}

	// Attack 5: four `sleep 99999 &` requests must NOT hang or leak slots; a fifth request must succeed,
	// and the backgrounded child must be killed when the handler finishes.
	for i := range maxConcurrentShells {
		start := time.Now()
		c, _ := doSameOriginJSON(t, ts, http.MethodPost, "/api/chat/shell", map[string]any{
			"command": "sleep 99999 &",
		})
		if c != http.StatusOK || time.Since(start) > 3*time.Second {
			t.Fatalf("Attack 5 background child #%d: status=%d elapsed=%v", i, c, time.Since(start))
		}
	}
	// Fifth request proves no concurrency slot leaked.
	code, fifth := doSameOriginJSON(t, ts, http.MethodPost, "/api/chat/shell", map[string]any{
		"command": "echo FIFTH_OK",
	})
	if code != http.StatusOK || !strings.Contains(fifth["output"].(string), "FIFTH_OK") {
		t.Fatalf("Attack 5 fifth request failed (slot leaked): status=%d res=%v", code, fifth)
	}
}

func TestAttachmentCleanupAtServerStart(t *testing.T) {
	// Attack 8: stale files in <dataDir>/attachments/ must be removed at server.New(), before any request.
	iso := t.TempDir()
	attDir := filepath.Join(iso, "data", "attachments")
	if err := os.MkdirAll(attDir, 0o700); err != nil {
		t.Fatalf("mkdir attachments: %v", err)
	}
	stale := filepath.Join(attDir, "stale.bin")
	if err := os.WriteFile(stale, []byte("old"), 0o600); err != nil {
		t.Fatalf("write stale: %v", err)
	}
	if _, err := New(Config{
		Host:         "127.0.0.1",
		Port:         0,
		CWD:          t.TempDir(),
		IsolatedRoot: iso,
	}); err != nil {
		t.Fatalf("server.New: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("Attack 8: stale attachment %s survived server start", stale)
	}
}

func TestRemoteAuthOnGETAndRemoteSelectRefused(t *testing.T) {
	// Attack P1 & Attack 1 (remote): with --allow-remote, unauthenticated remote GET to
	// /api/backup/export, /api/secrets, /api/workspace/file must return 401; with a real
	// owner session cookie, GET returns 200, while remote /api/workspace/select {"path":"/"}
	// and remote /api/workspace/file/create without --allow-remote-terminal return 403.
	_, srv, workDir, _ := setupSkinExtrasTestServer(t, true)
	ctrl := srv.cfg.Runtime.SignInController()
	if ctrl == nil {
		t.Skip("SignInController not attached")
	}
	// 1. Unauthenticated remote GET -> 401 on all three.
	for _, p := range []string{"/api/backup/export", "/api/secrets", "/api/workspace/file?path=README.md"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Host = "piggy.remote.example:8799"
		req.RemoteAddr = "203.0.113.10:54321"
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("Attack P1 unauthenticated remote GET %s: got %d, want 401", p, rec.Code)
		}
	}
	// 2. Mint a fresh owner link via SignInOwnerLink().Renew and redeem at POST /_p4/sign-in/owner/.
	ol := srv.cfg.Runtime.SignInOwnerLink()
	if ol == nil {
		t.Fatalf("SignInOwnerLink() is nil")
	}
	ownerLink, err := ol.Renew("http://piggy.remote.example:8799")
	if err != nil {
		t.Fatalf("OwnerLink.Renew: %v", err)
	}
	hashIdx := strings.IndexByte(ownerLink, '#')
	if hashIdx < 0 || hashIdx+1 >= len(ownerLink) {
		t.Fatalf("expected #token in ownerLink, got %q", ownerLink)
	}
	linkTok := ownerLink[hashIdx+1:]
	redeemPath := strings.TrimPrefix(ownerLink[:hashIdx], "http://piggy.remote.example:8799")
	redeemBody, _ := json.Marshal(map[string]string{"token": linkTok})
	redeemRec := httptest.NewRecorder()
	redeemReq := httptest.NewRequest(http.MethodPost, redeemPath, bytes.NewReader(redeemBody))
	redeemReq.Host = "piggy.remote.example:8799"
	redeemReq.RemoteAddr = "203.0.113.10:54321"
	redeemReq.Header.Set("Content-Type", "application/json")
	srv.Handler().ServeHTTP(redeemRec, redeemReq)
	var redeemResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(redeemRec.Body.Bytes(), &redeemResp)
	if redeemRec.Code != http.StatusOK || redeemResp.Token == "" {
		t.Fatalf("redeem owner link (%s): status=%d body=%s", redeemPath, redeemRec.Code, redeemRec.Body.String())
	}

	// 3. Authenticated remote GET -> 200 on all three.
	for _, p := range []string{"/api/backup/export", "/api/secrets", "/api/workspace/file?path=README.md"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Host = "piggy.remote.example:8799"
		req.RemoteAddr = "203.0.113.10:54321"
		req.Header.Set("Authorization", "Bearer "+redeemResp.Token)
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Attack P1 authenticated remote GET %s: got %d, want 200 (body=%s)", p, rec.Code, rec.Body.String())
		}
	}

	// 4. Signed-in remote user selecting "/" and calling file/create without --allow-remote-terminal -> both 403.
	selRec := httptest.NewRecorder()
	selReq := httptest.NewRequest(http.MethodPost, "/api/workspace/select", strings.NewReader(`{"path":"/"}`))
	selReq.Host = "piggy.remote.example:8799"
	selReq.RemoteAddr = "203.0.113.10:54321"
	selReq.Header.Set("Content-Type", "application/json")
	selReq.Header.Set("Origin", "http://piggy.remote.example:8799")
	selReq.Header.Set("Authorization", "Bearer "+redeemResp.Token)
	srv.Handler().ServeHTTP(selRec, selReq)
	if selRec.Code != http.StatusForbidden {
		t.Fatalf("Attack 1 remote select /: got %d, want 403", selRec.Code)
	}
	if srv.currentCWD() != workDir {
		t.Fatalf("Attack 1 remote select / mutated activeCWD to %q", srv.currentCWD())
	}
	fcRec := httptest.NewRecorder()
	fcReq := httptest.NewRequest(http.MethodPost, "/api/workspace/file/create", strings.NewReader(`{"path":"evil.txt","content":"x"}`))
	fcReq.Host = "piggy.remote.example:8799"
	fcReq.RemoteAddr = "203.0.113.10:54321"
	fcReq.Header.Set("Content-Type", "application/json")
	fcReq.Header.Set("Origin", "http://piggy.remote.example:8799")
	fcReq.Header.Set("Authorization", "Bearer "+redeemResp.Token)
	srv.Handler().ServeHTTP(fcRec, fcReq)
	if fcRec.Code != http.StatusForbidden {
		t.Fatalf("Attack 1 remote file/create without --allow-remote-terminal: got %d, want 403", fcRec.Code)
	}
}
