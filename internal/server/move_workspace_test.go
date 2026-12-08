package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MichaelKinsy/PiG/chord/next/contracts"
	"github.com/Pi-in-Go/piggy/internal/runtime"
	"github.com/Pi-in-Go/piggy/internal/things"
)

func TestWorkspaceMoveReportAndMoveRoutesAndAudience(t *testing.T) {
	isolatedRoot := t.TempDir()
	workDir := t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "e2e-move-report",
		IsolatedRoot: isolatedRoot,
		CWD:          workDir,
		URL:          "http://127.0.0.1:18829",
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
		AllowRemote:  true,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
		Runtime:      rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	world := rt.ThingsWorld()
	ownerID := world.MachineOwner()
	piID := world.Pi()
	ownerCaller := things.PersonCaller(ownerID)

	// 1. Non-loopback peer audience checks (unauthenticated -> 401; foreign Origin -> 403).
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/things/workspaces", ""},
		{http.MethodPatch, "/api/things/workspaces", `{"parent":"a","workspace":"b","name":"X"}`},
		{http.MethodPost, "/api/things/workspaces/archive", `{"parent":"a","workspace":"b","archived":true}`},
		{http.MethodGet, "/api/things/workspaces/linkable", ""},
		{http.MethodPost, "/api/things/workspaces/make-thing", `{"workspace":"a","kind":"k","name":"n"}`},
		{http.MethodPost, "/api/things/workspaces/link-thing", `{"workspace":"a","thing":"t"}`},
		{http.MethodPost, "/api/things/workspaces/unlink-thing", `{"workspace":"a","thing":"t","expect":"delete"}`},
		{http.MethodPatch, "/api/things/workspaces/thing", `{"workspace":"a","thing":"t","name":"n"}`},
		{http.MethodPost, "/api/things/workspaces/move-report", `{"parent":"a","workspace":"b","to":"c"}`},
		{http.MethodPost, "/api/things/workspaces/move", `{"parent":"a","workspace":"b","to":"c"}`},
	} {
		// Unauthenticated non-loopback peer -> 401.
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, "http://10.0.0.5:8080"+tc.path, strings.NewReader(tc.body))
		req.RemoteAddr = "10.0.0.99:54321"
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("non-loopback unauth %s %s = %d, want 401", tc.method, tc.path, rec.Code)
		}

		// Foreign Origin -> 403.
		recOrig := httptest.NewRecorder()
		reqOrig := httptest.NewRequest(tc.method, "http://127.0.0.1:8080"+tc.path, strings.NewReader(tc.body))
		reqOrig.RemoteAddr = "127.0.0.1:54321"
		reqOrig.Header.Set("Origin", "https://evil.example")
		if tc.body != "" {
			reqOrig.Header.Set("Content-Type", "application/json")
		}
		srv.Handler().ServeHTTP(recOrig, reqOrig)
		if recOrig.Code != http.StatusForbidden {
			t.Fatalf("foreign origin %s %s = %d, want 403", tc.method, tc.path, recOrig.Code)
		}
	}

	// 2. Seed two plain child workspaces under Pi, and a movable child workspace under wsA.
	wsA, err := world.MakeWorkspace(ownerCaller, piID, things.WorkspaceKindPlain, "Alpha", nil, things.Without{})
	if err != nil {
		t.Fatalf("MakeWorkspace Alpha: %v", err)
	}
	wsB, err := world.MakeWorkspace(ownerCaller, piID, things.WorkspaceKindPlain, "Beta", nil, things.Without{})
	if err != nil {
		t.Fatalf("MakeWorkspace Beta: %v", err)
	}
	wsChild, err := world.MakeWorkspace(ownerCaller, wsA, things.WorkspaceKindPlain, "Child", nil, things.Without{})
	if err != nil {
		t.Fatalf("MakeWorkspace Child: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	doJSON := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		var r io.Reader
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			r = bytes.NewReader(b)
		}
		req, err := http.NewRequest(method, ts.URL+path, r)
		if err != nil {
			t.Fatalf("new req: %v", err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do %s %s: %v", method, path, err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	// 3. GET /api/things/workspaces returns root info, children, link, and workspaceKinds.
	code, snap := doJSON(http.MethodGet, "/api/things/workspaces?workspace="+piID, nil)
	if code != http.StatusOK || snap["ok"] != true {
		t.Fatalf("GET /api/things/workspaces = %d %v", code, snap)
	}
	if snap["link"] != true {
		t.Fatalf("expected owner link=true on Pi, got %v", snap["link"])
	}

	// 4. POST /api/things/workspaces/move-report previews moving Child from Alpha to Beta.
	code, rep := doJSON(http.MethodPost, "/api/things/workspaces/move-report", map[string]string{
		"parent":    wsA,
		"workspace": wsChild,
		"to":        wsB,
	})
	if code != http.StatusOK || rep["ok"] != true {
		t.Fatalf("POST move-report = %d %v", code, rep)
	}
	if rep["report"] == nil {
		t.Fatalf("expected non-nil report, got %v", rep)
	}

	// 5. Self-move refused with 400.
	code, _ = doJSON(http.MethodPost, "/api/things/workspaces/move-report", map[string]string{
		"parent":    wsA,
		"workspace": wsChild,
		"to":        wsChild,
	})
	if code != http.StatusBadRequest {
		t.Fatalf("self move-report = %d, want 400", code)
	}

	// 6. POST /api/things/workspaces/move commits the move and updates parent to Beta.
	code, mv := doJSON(http.MethodPost, "/api/things/workspaces/move", map[string]string{
		"parent":    wsA,
		"workspace": wsChild,
		"to":        wsB,
	})
	if code != http.StatusOK || mv["ok"] != true {
		t.Fatalf("POST move = %d %v", code, mv)
	}
	info, err := world.WorkspaceInfo(ownerCaller, wsChild)
	if err != nil {
		t.Fatalf("WorkspaceInfo after move: %v", err)
	}
	if info.Parent != wsB {
		t.Fatalf("Child parent after move = %q, want %q", info.Parent, wsB)
	}
}

func TestWorkspaceSettingsAddThingAndUnlinkRoutes(t *testing.T) {
	isolatedRoot := t.TempDir()
	workDir := t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	rt, err := runtime.Start(ctx, runtime.Options{
		Name:         "e2e-settings-add-thing",
		IsolatedRoot: isolatedRoot,
		CWD:          workDir,
		URL:          "http://127.0.0.1:18830",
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
		AllowRemote:  true,
		CWD:          workDir,
		IsolatedRoot: isolatedRoot,
		Runtime:      rt,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	world := rt.ThingsWorld()
	piID := world.Pi()
	noteKind, err := things.DefineThing("test.note", things.ThingDeclaration{
		Version: 1,
		Makers:  things.MakersAnyone,
		Ticks: map[string]things.TickDeclaration{
			"read": {Label: &contracts.MessageData{Namespace: "test", Key: "read", Params: []any{}}},
		},
		DefaultTicks: things.DefaultTicks{
			Everyone: []string{"read"},
		},
	})
	if err != nil {
		t.Fatalf("DefineThing: %v", err)
	}
	world.RegisterKind(noteKind)

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	doJSON := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		var r io.Reader
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			r = bytes.NewReader(b)
		}
		req, err := http.NewRequest(method, ts.URL+path, r)
		if err != nil {
			t.Fatalf("new req: %v", err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do %s %s: %v", method, path, err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	// 1. Create a child workspace with AddThing POST /api/things/workspaces.
	code, wsResp := doJSON(http.MethodPost, "/api/things/workspaces", map[string]any{
		"parent": piID,
		"kind":   things.WorkspaceKindPlain,
		"name":   "SubSpace",
	})
	if code != http.StatusCreated || wsResp["workspace"] == nil {
		t.Fatalf("POST /api/things/workspaces = %d %v", code, wsResp)
	}
	subID := wsResp["workspace"].(string)

	// 2. Rename & set Opens with on SubSpace via PATCH /api/things/workspaces.
	code, patchResp := doJSON(http.MethodPatch, "/api/things/workspaces", map[string]any{
		"parent":    piID,
		"workspace": subID,
		"name":      "SubSpace Renamed",
		"view":      "coding",
	})
	if code != http.StatusOK || patchResp["ok"] != true {
		t.Fatalf("PATCH /api/things/workspaces = %d %v", code, patchResp)
	}
	infoMap := patchResp["info"].(map[string]any)
	if infoMap["name"] != "SubSpace Renamed" || infoMap["view"] != "coding" {
		t.Fatalf("unexpected updated workspace info: %v", infoMap)
	}

	// 3. Make a thing in Pi with default ticks omitted (without: {everyone: "all"}).
	code, mkResp := doJSON(http.MethodPost, "/api/things/workspaces/make-thing", map[string]any{
		"workspace": piID,
		"kind":      "test.note",
		"name":      "Runbook",
		"without":   map[string]string{"everyone": "all"},
	})
	if code != http.StatusCreated || mkResp["thing"] == nil {
		t.Fatalf("POST /api/things/workspaces/make-thing = %d %v", code, mkResp)
	}
	thingID := mkResp["thing"].(string)

	// 4. Linkable list from SubSpace includes Runbook from Pi.
	code, lnkList := doJSON(http.MethodGet, "/api/things/workspaces/linkable?workspace="+subID, nil)
	if code != http.StatusOK || lnkList["ok"] != true {
		t.Fatalf("GET /api/things/workspaces/linkable = %d %v", code, lnkList)
	}
	rows, _ := lnkList["rows"].([]any)
	found := false
	for _, raw := range rows {
		if m, ok := raw.(map[string]any); ok && m["thing"] == thingID {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected thing %s in linkable rows, got %v", thingID, rows)
	}

	// 5. Link Runbook into SubSpace, then remove from SubSpace, then test lastLink escalation on Pi.
	code, _ = doJSON(http.MethodPost, "/api/things/workspaces/link-thing", map[string]any{
		"workspace": subID,
		"thing":     thingID,
	})
	if code != http.StatusOK {
		t.Fatalf("POST /api/things/workspaces/link-thing = %d", code)
	}
	code, unlSub := doJSON(http.MethodPost, "/api/things/workspaces/unlink-thing", map[string]any{
		"workspace": subID,
		"thing":     thingID,
		"expect":    "remove",
	})
	if code != http.StatusOK || unlSub["outcome"] != "removed" {
		t.Fatalf("POST unlink-thing (remove) = %d %v", code, unlSub)
	}
	// Last link on Pi with expect="remove" returns 400 + messageKey="lastLink".
	code, unlLast := doJSON(http.MethodPost, "/api/things/workspaces/unlink-thing", map[string]any{
		"workspace": piID,
		"thing":     thingID,
		"expect":    "remove",
	})
	if code != http.StatusBadRequest || unlLast["messageKey"] != "lastLink" {
		t.Fatalf("lastLink refusal = %d %v, want 400 messageKey=lastLink", code, unlLast)
	}
	// Confirming delete succeeds.
	code, unlDel := doJSON(http.MethodPost, "/api/things/workspaces/unlink-thing", map[string]any{
		"workspace": piID,
		"thing":     thingID,
		"expect":    "delete",
	})
	if code != http.StatusOK || unlDel["outcome"] != "deleted" {
		t.Fatalf("POST unlink-thing (delete) = %d %v", code, unlDel)
	}

	// 6. Archive SubSpace via POST /api/things/workspaces/archive.
	code, archResp := doJSON(http.MethodPost, "/api/things/workspaces/archive", map[string]any{
		"parent":    piID,
		"workspace": subID,
		"archived":  true,
	})
	if code != http.StatusOK || archResp["ok"] != true {
		t.Fatalf("POST /api/things/workspaces/archive = %d %v", code, archResp)
	}
}
