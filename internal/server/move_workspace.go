package server

import (
	"net/http"
	"strings"

	"github.com/Pi-in-Go/piggy/internal/things"
)

// handleThingsWorkspaces serves:
//   - GET  /api/things/workspaces?workspace=<id>  -> { info, children, link, workspaceKinds }
//     (upstream apps/p4/plugins/things/move-dialog.tsx:121-129, workspace.ts:125,134)
//   - POST /api/things/workspaces/move-report     -> { report: *things.MoveReport }
//     (upstream apps/p4/plugins/things/workspace.ts:178, move-report.ts:31)
//   - POST /api/things/workspaces/move            -> { ok: true, uses: things.MovedUses }
//     (upstream apps/p4/plugins/things/workspace.ts:173, move-read.ts:43)
//
// Audience: AudienceSignedIn (each handler enforces per-principal *things.World checks).
func (s *Server) handleThingsWorkspaces(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Runtime == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "runtime not initialized")
		return
	}
	world := s.cfg.Runtime.ThingsWorld()
	if world == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "things world not initialized")
		return
	}
	caller, _, ok := s.callerForRequest(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	sub := strings.TrimPrefix(r.URL.Path, "/api/things/workspaces")
	switch sub {
	case "", "/":
		if r.Method == http.MethodPost {
			var req struct {
				Parent string `json:"parent"`
				Kind   string `json:"kind"`
				Name   string `json:"name"`
			}
			if status, msg := decodeLimitedJSON(r, maxPeopleBodyBytes, &req); status != 0 {
				writeJSONError(w, status, msg)
				return
			}
			req.Parent = strings.TrimSpace(req.Parent)
			if req.Parent == "" {
				req.Parent = world.Pi()
			}
			req.Kind = strings.TrimSpace(req.Kind)
			if req.Kind == "" {
				req.Kind = things.WorkspaceKindPlain
			}
			req.Name = strings.TrimSpace(req.Name)
			if req.Name == "" {
				writeJSONError(w, http.StatusBadRequest, "name is required")
				return
			}
			wsID, err := world.MakeWorkspace(caller, req.Parent, req.Kind, req.Name, nil, things.Without{})
			if err != nil {
				writeThingsError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "workspace": wsID})
			return
		}
		if r.Method != http.MethodGet {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		wsID := strings.TrimSpace(r.URL.Query().Get("workspace"))
		if wsID == "" {
			wsID = world.Pi()
		}
		info, err := world.WorkspaceInfo(caller, wsID)
		if err != nil {
			writeThingsError(w, err)
			return
		}
		children, err := world.WorkspaceChildren(caller, wsID)
		if err != nil {
			writeThingsError(w, err)
			return
		}
		hasLink := false
		if ans := world.Answers(wsID, caller); ans != nil {
			if selfAns := ans[wsID]; selfAns != nil {
				for _, t := range selfAns.Ticks {
					if t == things.TickLink {
						hasLink = true
						break
					}
				}
			}
		}
		type childWithLink struct {
			Workspace string `json:"workspace"`
			Kind      string `json:"kind"`
			Name      string `json:"name"`
			Present   bool   `json:"present"`
			Link      bool   `json:"link"`
		}
		outChildren := make([]childWithLink, 0, len(children))
		for _, ch := range children {
			chLink := false
			if ans := world.Answers(ch.Workspace, caller); ans != nil {
				if selfAns := ans[ch.Workspace]; selfAns != nil {
					for _, t := range selfAns.Ticks {
						if t == things.TickLink {
							chLink = true
							break
						}
					}
				}
			}
			outChildren = append(outChildren, childWithLink{
				Workspace: ch.Workspace,
				Kind:      ch.Kind,
				Name:      ch.Name,
				Present:   ch.Present,
				Link:      chLink,
			})
		}
		kinds := world.KindsView().WorkspaceKinds
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":             true,
			"info":           info,
			"children":       outChildren,
			"link":           hasLink,
			"workspaceKinds": kinds,
		})

	case "/move-report":
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Parent    string `json:"parent"`
			Workspace string `json:"workspace"`
			To        string `json:"to"`
		}
		if status, msg := decodeLimitedJSON(r, maxPeopleBodyBytes, &req); status != 0 {
			writeJSONError(w, status, msg)
			return
		}
		req.Parent = strings.TrimSpace(req.Parent)
		req.Workspace = strings.TrimSpace(req.Workspace)
		req.To = strings.TrimSpace(req.To)
		if req.Parent == "" || req.Workspace == "" || req.To == "" {
			writeJSONError(w, http.StatusBadRequest, "parent, workspace, and to are required")
			return
		}
		report, err := world.MoveReport(caller, req.Parent, req.Workspace, req.To)
		if err != nil {
			writeThingsError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"report": report,
		})

	case "/move":
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Parent    string `json:"parent"`
			Workspace string `json:"workspace"`
			To        string `json:"to"`
		}
		if status, msg := decodeLimitedJSON(r, maxPeopleBodyBytes, &req); status != 0 {
			writeJSONError(w, status, msg)
			return
		}
		req.Parent = strings.TrimSpace(req.Parent)
		req.Workspace = strings.TrimSpace(req.Workspace)
		req.To = strings.TrimSpace(req.To)
		if req.Parent == "" || req.Workspace == "" || req.To == "" {
			writeJSONError(w, http.StatusBadRequest, "parent, workspace, and to are required")
			return
		}
		uses, err := world.MoveWorkspace(caller, req.Parent, req.Workspace, req.To)
		if err != nil {
			writeThingsError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":   true,
			"uses": uses,
		})

	default:
		writeJSONError(w, http.StatusNotFound, "not found")
	}
}
