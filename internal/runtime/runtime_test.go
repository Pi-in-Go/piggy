package runtime

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRuntimeStartApplyAndClose(t *testing.T) {
	homeDir := t.TempDir()
	workDir := t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	rt, err := Start(ctx, Options{
		Name:    "test-inst",
		HomeDir: homeDir,
		CWD:     workDir,
		URL:     "http://127.0.0.1:18799",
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

	// Verify instance.json exists and ListInstances discovers it.
	meta, err := ReadInstance("test-inst", "", homeDir)
	if err != nil {
		t.Fatalf("ReadInstance: %v", err)
	}
	if meta.Name != "test-inst" || meta.PID != os.Getpid() || meta.URL != "http://127.0.0.1:18799" {
		t.Fatalf("unexpected instance metadata: %+v", meta)
	}
	list, err := ListInstances(homeDir)
	if err != nil {
		t.Fatalf("ListInstances: %v", err)
	}
	if len(list) != 1 || !list[0].Alive || list[0].Name != "test-inst" {
		t.Fatalf("unexpected instance list: %+v", list)
	}

	st := rt.Status()
	if !st.DurableActive {
		t.Fatalf("expected DurableActive=true, err=%q", st.DurableError)
	}
	if _, err := os.Stat(st.DurablePath); err != nil {
		t.Fatalf("durable.sqlite missing at %s: %v", st.DurablePath, err)
	}
	if rt.DurableSession() == nil {
		t.Fatalf("expected non-nil DurableSession")
	}
	if len(st.Plugins) == 0 {
		t.Fatalf("expected seeded builtin plugin in status.Plugins")
	}
	if !st.ChordActive {
		t.Fatalf("expected ChordActive=true, err=%q", st.ChordError)
	}
	if st.ChordURL == "" || st.OwnerLink == "" {
		t.Fatalf("expected ChordURL and OwnerLink populated, got url=%q link=%q", st.ChordURL, st.OwnerLink)
	}

	// Edit the seeded plugin's server.ts and hot-apply via Chord without restarting.
	serverTS := filepath.Join(st.BuiltinPluginsDir, DefaultPluginDir, "server.ts")
	raw, err := os.ReadFile(serverTS)
	if err != nil {
		t.Fatalf("read seeded server.ts: %v", err)
	}
	updated := strings.Replace(string(raw), "0.1.0", "0.2.0", 1)
	if err := os.WriteFile(serverTS, []byte(updated), 0o644); err != nil {
		t.Fatalf("write updated server.ts: %v", err)
	}

	// Wait briefly for fsnotify watcher to mark @piggy/core dirty (or apply directly).
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if len(rt.Status().DirtyPlugins) > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	res, err := rt.Apply(ctx)
	if err != nil {
		t.Fatalf("runtime.Apply valid edit: %v (res=%+v)", err, res)
	}
	if !res.OK || res.RolledBack || res.ApplyCount != 1 {
		t.Fatalf("unexpected apply result: %+v", res)
	}

	// Now write a syntactically broken plugin edit and verify auto-rollback keeps runtime healthy.
	if err := os.WriteFile(serverTS, []byte("export default defineFacet(( => { BROKEN SYNTAX"), 0o644); err != nil {
		t.Fatalf("write broken server.ts: %v", err)
	}
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if len(rt.Status().DirtyPlugins) > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	badRes, badErr := rt.Apply(ctx)
	if badErr == nil || badRes.OK || !badRes.RolledBack {
		t.Fatalf("expected failed+rolledBack apply for broken edit, got err=%v res=%+v", badErr, badRes)
	}

	// Close cleanly and verify instance.json is removed and no chord goroutines leak.
	closeCtx, closeCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer closeCancel()
	if err := rt.Close(closeCtx); err != nil {
		t.Fatalf("runtime.Close: %v", err)
	}
	if _, err := ReadInstance("test-inst", "", homeDir); err == nil {
		t.Fatalf("expected instance.json removed after Close")
	}

	assertNoLeakedChordGoroutines(t)
}

func assertNoLeakedChordGoroutines(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		stack := string(buf[:n])
		if !strings.Contains(stack, "chord/nextnode/app.") &&
			!strings.Contains(stack, "chord/nextnode/http.") &&
			!strings.Contains(stack, "chord/nextnode/plugins.") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("chord goroutines leaked after Runtime.Close:\n%s", stack)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
