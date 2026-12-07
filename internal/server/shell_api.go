package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Pi-in-Go/piggy/internal/harness"
)

// requireHostGuard prevents DNS rebinding attacks:
//   - When --allow-remote is false, Host must be loopback or match the configured bind host.
//   - Even when --allow-remote is true, a loopback peer (127.0.0.1 / ::1) must present a
//     loopback Host or the configured bind host so a hostile page cannot DNS-rebind to
//     loopback and bypass remote authentication.
func (s *Server) requireHostGuard(w http.ResponseWriter, r *http.Request) bool {
	isLoopbackPeer := r.RemoteAddr == "" || isLoopbackRemoteAddr(r.RemoteAddr)
	if s.cfg.AllowRemote && !isLoopbackPeer {
		return true
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		return true
	}
	hostname := extractHostname(host)
	if isLoopbackHost(hostname) {
		return true
	}
	cfgHost := extractHostname(strings.TrimSpace(s.cfg.Host))
	if cfgHost != "" && cfgHost != "0.0.0.0" && cfgHost != "::" && strings.EqualFold(hostname, cfgHost) {
		return true
	}
	writeJSONError(w, http.StatusForbidden, "invalid Host header (DNS rebinding refused)")
	return false
}

// isUnauthenticatedPublicPath returns true for endpoints that must remain reachable
// before sign-in completes (sign-in flows, liveness health check).
func isUnauthenticatedPublicPath(p string) bool {
	if p == "/api/health" || p == "/api/signin" || p == "/_p4/signed-in" || p == "/_p4/sign-out" {
		return true
	}
	return strings.HasPrefix(p, "/_p4/sign-in/")
}

// requireRemoteAuth requires a valid SignInController session for any non-loopback peer
// on /api/* and /plugins/* (except explicit sign-in / health endpoints).
func (s *Server) requireRemoteAuth(w http.ResponseWriter, r *http.Request) bool {
	if r.RemoteAddr == "" || isLoopbackRemoteAddr(r.RemoteAddr) {
		return true
	}
	if isUnauthenticatedPublicPath(r.URL.Path) {
		return true
	}
	if s.cfg.Runtime != nil {
		if ctrl := s.cfg.Runtime.SignInController(); ctrl != nil {
			if _, principal, err := ctrl.AuthenticateHTTP(r.Context(), r); err == nil && principal != nil {
				return true
			}
		}
	}
	writeJSONError(w, http.StatusUnauthorized, "authentication required for remote access")
	return false
}

// requireMutationGuard enforces Piggy's Host (DNS rebinding), Content-Type, same-origin
// (Origin / Sec-Fetch-Site CSRF), and remote-authentication rules on mutating endpoints.
func (s *Server) requireMutationGuard(w http.ResponseWriter, r *http.Request) bool {
	if !s.requireHostGuard(w, r) {
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	secFetch := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")))
	if origin != "" {
		if !sameOriginHost(origin, r.Host) {
			writeJSONError(w, http.StatusForbidden, "cross-origin mutation refused")
			return false
		}
	} else if secFetch != "" {
		if secFetch != "same-origin" {
			writeJSONError(w, http.StatusForbidden, "cross-site mutation refused")
			return false
		}
	} else if isBrowserUserAgent(r.Header.Get("User-Agent")) {
		writeJSONError(w, http.StatusForbidden, "Origin or Sec-Fetch-Site: same-origin header required")
		return false
	}
	if !s.requireRemoteAuth(w, r) {
		return false
	}
	// Content-Type check: mutating endpoints require application/json (or multipart/form-data
	// on /api/attachments). Empty-body DELETE/POST calls without Content-Type are allowed only
	// when ContentLength == 0 so non-JSON text/plain CSRF forms are always refused.
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if semi := strings.IndexByte(ct, ';'); semi >= 0 {
		ct = strings.TrimSpace(ct[:semi])
	}
	allowMultipart := r.URL.Path == "/api/attachments"
	if ct != "" {
		validCT := ct == "application/json" || (allowMultipart && ct == "multipart/form-data")
		if !validCT {
			writeJSONError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
			return false
		}
	} else if r.ContentLength > 0 || (r.ContentLength == -1 && r.Body != nil && r.Body != http.NoBody) {
		if r.Method != http.MethodDelete {
			writeJSONError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
			return false
		}
	}
	return true
}

func isBrowserUserAgent(ua string) bool {
	u := strings.ToLower(ua)
	return strings.Contains(u, "mozilla/") || strings.Contains(u, "chrome/") || strings.Contains(u, "safari/") || strings.Contains(u, "firefox/") || strings.Contains(u, "edg/")
}

// guardMutation wraps a handler so GET/HEAD/OPTIONS pass Host + remote-auth checks
// and mutating methods pass requireMutationGuard.
func (s *Server) guardMutation(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			if !s.requireHostGuard(w, r) || !s.requireRemoteAuth(w, r) {
				return
			}
		default:
			if !s.requireMutationGuard(w, r) {
				return
			}
		}
		next(w, r)
	}
}

// wrapAPIHostGuard wraps the server mux so every /api/ and /plugins/ request is
// automatically Host-checked and (for non-loopback peers) sign-in authenticated.
func (s *Server) wrapAPIHostGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/plugins/") {
			if !s.requireHostGuard(w, r) {
				return
			}
			if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" && !sameOriginHost(origin, r.Host) {
				writeJSONError(w, http.StatusForbidden, "cross-origin request refused")
				return
			}
			if !s.requireRemoteAuth(w, r) {
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
func extractHostname(hostport string) string {
	if hostport == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return strings.Trim(h, "[]")
	}
	return strings.Trim(hostport, "[]")
}

func sameOriginHost(origin, reqHost string) bool {
	if strings.EqualFold(origin, "null") {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	if reqHost == "" {
		return isLoopbackHost(u.Hostname())
	}
	return strings.EqualFold(u.Host, reqHost)
}
func (s *Server) handleChatPending(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	runID := strings.TrimSpace(r.URL.Query().Get("runId"))
	pending := s.runner.PendingRequests(runID)
	writeJSON(w, http.StatusOK, map[string]any{
		"pending": pending,
		"count":   len(pending),
	})
}

func (s *Server) handleChatRespond(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !s.requireMutationGuard(w, r) {
		return
	}
	var req struct {
		RunID  string         `json:"runId"`
		ID     string         `json:"id"`
		Choice string         `json:"choice"`
		Reason string         `json:"reason"`
		Answer any            `json:"answer"`
		Values map[string]any `json:"values"`
		Cancel bool           `json:"cancel"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json request body")
		return
	}
	if strings.TrimSpace(req.ID) == "" {
		writeJSONError(w, http.StatusBadRequest, "id is required")
		return
	}
	err := s.runner.Respond(strings.TrimSpace(req.RunID), strings.TrimSpace(req.ID), harness.InteractiveResponse{
		Choice: strings.TrimSpace(req.Choice),
		Reason: strings.TrimSpace(req.Reason),
		Answer: req.Answer,
		Values: req.Values,
		Cancel: req.Cancel,
	})
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"id": strings.TrimSpace(req.ID),
	})
}

func (s *Server) handleChatSteer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !s.requireMutationGuard(w, r) {
		return
	}
	var req struct {
		RunID string `json:"runId"`
		Text  string `json:"text"`
		Mode  string `json:"mode"` // steer, queue, interrupt
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json request body")
		return
	}
	runID := strings.TrimSpace(req.RunID)
	if runID == "" {
		writeJSONError(w, http.StatusBadRequest, "runId is required")
		return
	}
	if err := s.runner.Steer(runID, req.Text, req.Mode); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"runId": runID,
		"mode":  req.Mode,
	})
}

func (s *Server) handleDurableConversationArchive(w http.ResponseWriter, r *http.Request, convID string) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !s.requireMutationGuard(w, r) {
		return
	}
	var req struct {
		Archived *bool `json:"archived"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req)
	}
	archived := true
	if req.Archived != nil {
		archived = *req.Archived
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	conv, err := s.cfg.Runtime.ArchiveDurableConversation(ctx, convID, archived)
	if err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "invalid") {
			status = http.StatusBadRequest
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"conversation": conv,
	})
}

func (s *Server) handleDurableConversationPin(w http.ResponseWriter, r *http.Request, convID string) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !s.requireMutationGuard(w, r) {
		return
	}
	var req struct {
		Pinned *bool `json:"pinned"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req)
	}
	pinned := true
	if req.Pinned != nil {
		pinned = *req.Pinned
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	conv, err := s.cfg.Runtime.PinDurableConversation(ctx, convID, pinned)
	if err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "invalid") {
			status = http.StatusBadRequest
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"conversation": conv,
	})
}

func (s *Server) handleDurableConversationCompact(w http.ResponseWriter, r *http.Request, convID string) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !s.requireMutationGuard(w, r) {
		return
	}
	var req struct {
		Summary string `json:"summary"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	entry, err := s.cfg.Runtime.CompactDurableConversation(ctx, convID, req.Summary)
	if err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "invalid") {
			status = http.StatusBadRequest
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"conversationId": convID,
		"entry":          entry,
	})
}

// handlePluginAsset serves static files from <pluginDir>/assets/* under
// GET /plugins/<pluginName>/assets/<relPath> (supporting scoped @scope/name too).
func (s *Server) handlePluginAsset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.cfg.Runtime == nil {
		http.NotFound(w, r)
		return
	}
	// Strip "/plugins/" prefix; locate "/assets/" separator.
	// Using RawPath when set preserves URL-encoded scoped names (e.g. %40scope%2Fname).
	rawRest := strings.TrimPrefix(r.URL.Path, "/plugins/")
	const marker = "/assets/"
	idx := strings.Index(rawRest, marker)
	if idx <= 0 {
		http.NotFound(w, r)
		return
	}
	pluginID := rawRest[:idx]
	relPath := rawRest[idx+len(marker):]
	if pluginID == "" || relPath == "" {
		http.NotFound(w, r)
		return
	}
	// Reject explicit traversal segments before hitting the filesystem.
	for _, seg := range strings.Split(strings.ReplaceAll(relPath, "\\", "/"), "/") {
		if seg == ".." {
			writeJSONError(w, http.StatusForbidden, "asset path escapes plugin assets directory")
			return
		}
	}

	assetPath, err := s.cfg.Runtime.PluginAssetPath(pluginID, relPath)
	if err != nil {
		switch {
		case strings.Contains(err.Error(), "escapes"):
			writeJSONError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, os.ErrNotExist):
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
		return
	}

	if ct := pluginAssetContentType(assetPath); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	servePluginAsset(w, r, assetPath)
}

// maxInMemoryPluginAsset bounds what servePluginAsset reads into memory.
const maxInMemoryPluginAsset = 32 << 20

// servePluginAsset sends a plugin's asset without keeping the file open while
// the response is written. On Windows an open file cannot be deleted, so a
// plugin directory could not be removed or replaced while a browser was still
// fetching one of its fonts or stylesheets. Larger files are streamed.
func servePluginAsset(w http.ResponseWriter, r *http.Request, assetPath string) {
	info, err := os.Stat(assetPath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if info.Size() > maxInMemoryPluginAsset {
		http.ServeFile(w, r, assetPath)
		return
	}
	data, err := os.ReadFile(assetPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, filepath.Base(assetPath), info.ModTime(), bytes.NewReader(data))
}

func pluginAssetContentType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".ttf":
		return "font/ttf"
	case ".otf":
		return "font/otf"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".txt", ".md", ".license":
		return "text/plain; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	default:
		if ct := mime.TypeByExtension(filepath.Ext(path)); ct != "" {
			return ct
		}
		return ""
	}
}
