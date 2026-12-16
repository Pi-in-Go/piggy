package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Pi-in-Go/piggy/internal/terminals"
	"github.com/gorilla/websocket"
)

func TestTerminalCellStream(t *testing.T) {
	if !ptySupported {
		t.Skip("no PTY on this platform")
	}
	root := t.TempDir()
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("HOME", root)
	s, err := New(Config{Host: "127.0.0.1", CWD: root, HomeDir: root, IsolatedRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	defer s.terminals.closeAll()
	resp, raw := doJSONRequest(t, ts.Client(), http.MethodPost, ts.URL+"/api/terminals", map[string]int{"cols": 80, "rows": 12})
	var opened struct {
		WSURL string `json:"wsUrl"`
	}
	if resp.StatusCode != 201 || json.Unmarshal(raw, &opened) != nil {
		t.Fatalf("open: %d %s", resp.StatusCode, raw)
	}
	url := "ws" + strings.TrimPrefix(ts.URL, "http") + opened.WSURL + "&format=cells"
	ws, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {ts.URL}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if err := ws.SetReadDeadline(time.Now().Add(15 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var first terminals.Frame
	if err := ws.ReadJSON(&first); err != nil || len(first.Changed) != 12 || first.Cols != 80 {
		t.Fatalf("initial frame: %d rows at %d cols, %v", len(first.Changed), first.Cols, err)
	}
	for _, msg := range []cellInput{{Type: "resize", Cols: 50, Rows: 10}, {Type: "paste", Text: `printf '\033[2J\033[H\033[1mhello\n'`}, {Type: "key", Key: *terminals.TmuxKey("Enter")}} {
		if err := ws.WriteJSON(msg); err != nil {
			t.Fatal(err)
		}
	}
	for {
		var f terminals.Frame
		if err := ws.ReadJSON(&f); err != nil {
			t.Fatal(err)
		}
		for _, row := range f.Changed {
			if f.Cols == 50 && f.Rows == 10 && row.Y == 0 && len(row.Cells) == 50 && row.Cells[0].Text == "h" && row.Cells[4].Text == "o" && row.Cells[0].Flags&terminals.CellBold != 0 {
				return
			}
		}
	}
}
