package fleet

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoverHarnessesFiltersBackupsAndVersions(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"pig",
		"pig-codex",
		"pig-dsh",
		"pig-codewhale",
		"pig-opencode",
		"pig-lens",
		"pig-0.9.0",
		"pig-0.5.3.bak",
		"pig-codex.prev",
		"pig-atelier.bak",
		"piggy",
		"pigstyd-green",
		"other-tool",
	}
	for _, name := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\necho ok\n"), 0o755); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	got := DiscoverHarnesses(dir)
	gotIDs := make([]string, len(got))
	for i, h := range got {
		gotIDs[i] = h.ID
	}

	want := []string{"pig-codex", "pig-dsh", "pig-codewhale", "pig-opencode", "pig-lens", "pig"}
	if len(gotIDs) != len(want) {
		t.Fatalf("DiscoverHarnesses() = %v, want %v", gotIDs, want)
	}
	for i := range want {
		if gotIDs[i] != want[i] {
			t.Errorf("got[%d] = %q, want %q", i, gotIDs[i], want[i])
		}
	}

	if h, ok := ResolveHarness("pig-dsh", dir); !ok || h.Name != "DSH" || len(h.Capabilities) == 0 {
		t.Fatalf("ResolveHarness(pig-dsh) = (%+v, %v), want DSH with capabilities", h, ok)
	}
	if _, ok := ResolveHarness("pig-0.9.0", dir); ok {
		t.Fatalf("expected versioned binary pig-0.9.0 to be excluded")
	}
}

func TestDiscoverSessionsMultiHarness(t *testing.T) {
	home := t.TempDir()

	// 1. PiG session
	pigDir := filepath.Join(home, ".pig", "agent", "sessions", "--proj--")
	if err := os.MkdirAll(pigDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pigFile := filepath.Join(pigDir, "2026-12-01_sess-1.jsonl")
	pigData := `{"type":"session","id":"sess-1","cwd":"/tmp/demo-app"}` + "\n" +
		`{"type":"message","message":{"role":"user","content":"Build the router"}}` + "\n"
	if err := os.WriteFile(pigFile, []byte(pigData), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Codex session + session_index.jsonl
	codexDir := filepath.Join(home, ".codex", "sessions", "2026", "12", "05")
	if err := os.MkdirAll(codexDir, 0o755); err != nil {
		t.Fatal(err)
	}
	indexData := `{"id":"codex-abc","thread_name":"Refactor command center"}` + "\n"
	if err := os.WriteFile(filepath.Join(home, ".codex", "session_index.jsonl"), []byte(indexData), 0o644); err != nil {
		t.Fatal(err)
	}
	codexFile := filepath.Join(codexDir, "rollout-2026-12-05-codex-abc.jsonl")
	codexData := `{"type":"session_meta","payload":{"id":"codex-abc","cwd":"/tmp/demo-app"}}` + "\n"
	if err := os.WriteFile(codexFile, []byte(codexData), 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. DSH session
	dshDir := filepath.Join(home, ".dsh", "sessions")
	if err := os.MkdirAll(dshDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dshData := `{"id":"dsh-1","cwd":"/tmp/dsh-proj","goal":"Launch preset pipeline"}` + "\n"
	if err := os.WriteFile(filepath.Join(dshDir, "session-1.jsonl"), []byte(dshData), 0o644); err != nil {
		t.Fatal(err)
	}

	// 4. CodeWhale session
	cwDir := filepath.Join(home, ".codewhale", "sessions")
	if err := os.MkdirAll(cwDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cwData := `{"id":"cw-1","cwd":"/tmp/cw-proj","title":"Verify fleet receipts"}` + "\n"
	if err := os.WriteFile(filepath.Join(cwDir, "fleet-1.jsonl"), []byte(cwData), 0o644); err != nil {
		t.Fatal(err)
	}

	// 5. OpenCode session
	ocDir := filepath.Join(home, ".local", "share", "opencode", "storage", "session", "proj")
	if err := os.MkdirAll(ocDir, 0o755); err != nil {
		t.Fatal(err)
	}
	ocData := `{"id":"oc-1","title":"Theme polish","directory":"/tmp/demo-app","time":{"updated":1764900000}}`
	if err := os.WriteFile(filepath.Join(ocDir, "ses_oc1.json"), []byte(ocData), 0o644); err != nil {
		t.Fatal(err)
	}

	sessions := DiscoverSessions(DiscoverOptions{HomeDir: home, Limit: 20})
	if len(sessions) != 5 {
		t.Fatalf("DiscoverSessions() returned %d sessions, want 5: %+v", len(sessions), sessions)
	}

	seen := map[string]Session{}
	for _, s := range sessions {
		seen[s.Harness] = s
	}
	if seen["pig"].Title != "Build the router" || !seen["pig"].Resumable {
		t.Errorf("unexpected pig session: %+v", seen["pig"])
	}
	if seen["codex"].Title != "Refactor command center" {
		t.Errorf("expected codex title from session_index.jsonl, got %+v", seen["codex"])
	}
	if seen["dsh"].Title != "Launch preset pipeline" {
		t.Errorf("unexpected dsh session: %+v", seen["dsh"])
	}
	if seen["codewhale"].Title != "Verify fleet receipts" {
		t.Errorf("unexpected codewhale session: %+v", seen["codewhale"])
	}
	if seen["opencode"].Title != "Theme polish" {
		t.Errorf("unexpected opencode session: %+v", seen["opencode"])
	}

	groups := GroupSessionsByProject(sessions)
	if len(groups) != 3 {
		t.Fatalf("GroupSessionsByProject() returned %d groups, want 3", len(groups))
	}
}

func TestWorkspacePathContainmentAndPreview(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hello piggy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("top-secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "escape-link.txt"))

	files, err := ListFiles(root, 50)
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("expected non-empty file list")
	}

	prev, err := ReadFilePreview(root, "hello.txt", 1024)
	if err != nil {
		t.Fatalf("ReadFilePreview(hello.txt) failed: %v", err)
	}
	if prev.Content != "hello piggy" || prev.Truncated {
		t.Fatalf("unexpected preview: %+v", prev)
	}

	for _, bad := range []string{"../secret.txt", "/etc/passwd", "escape-link.txt", ""} {
		if _, err := ReadFilePreview(root, bad, 1024); err == nil {
			t.Errorf("expected path containment error for %q", bad)
		}
	}

	// Verify truncation cap
	big := make([]byte, 200)
	for i := range big {
		big[i] = 'a'
	}
	if err := os.WriteFile(filepath.Join(root, "big.txt"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	truncPrev, err := ReadFilePreview(root, "big.txt", 64)
	if err != nil {
		t.Fatal(err)
	}
	if !truncPrev.Truncated || len(truncPrev.Content) != 64 {
		t.Errorf("expected 64-byte truncated preview, got len=%d truncated=%v", len(truncPrev.Content), truncPrev.Truncated)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = GitDiff(ctx, root)
}
