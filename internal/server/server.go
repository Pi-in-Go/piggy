package server

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Pi-in-Go/piggy/internal/fleet"
	"github.com/Pi-in-Go/piggy/internal/harness"
	"github.com/Pi-in-Go/piggy/internal/runtime"
)

// Version is the Piggy server version.
const Version = "0.2.0"

//go:embed static/index.html static/logo.png
var staticFS embed.FS

// Config configures the Piggy HTTP server.
type Config struct {
	Host        string
	Port        int
	AllowRemote bool
	CWD         string
	HomeDir     string
	BinDirs     []string
	Runtime     *runtime.Runtime
	OnStop      func()
}

// Server serves the Piggy multi-harness web UI and REST/SSE API.
type Server struct {
	cfg    Config
	runner *harness.Runner
	mux    *http.ServeMux
	http   *http.Server
}

// ValidateBind checks that non-loopback binds are rejected unless AllowRemote is true.
func ValidateBind(host string, allowRemote bool) error {
	h := strings.TrimSpace(host)
	if h == "" {
		h = "127.0.0.1"
	}
	if allowRemote {
		return nil
	}
	if isLoopbackHost(h) {
		return nil
	}
	return fmt.Errorf("refusing to bind to non-loopback host %q without --allow-remote", host)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// New constructs a Piggy Server.
func New(cfg Config) (*Server, error) {
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if err := ValidateBind(cfg.Host, cfg.AllowRemote); err != nil {
		return nil, err
	}
	if cfg.CWD == "" {
		if wd, err := os.Getwd(); err == nil {
			cfg.CWD = wd
		}
	} else if abs, err := filepath.Abs(cfg.CWD); err == nil {
		cfg.CWD = abs
	}

	s := &Server{
		cfg:    cfg,
		runner: harness.NewRunner(),
		mux:    http.NewServeMux(),
	}
	s.registerRoutes()
	s.http = &http.Server{
		Handler:           s.mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return s, nil
}

// Handler returns the HTTP handler for testing or embedding.
func (s *Server) Handler() http.Handler {
	return s.mux
}

// Listen binds the server socket and returns the listener and resolved http:// URL.
func (s *Server) Listen() (net.Listener, string, error) {
	addr := net.JoinHostPort(s.cfg.Host, fmt.Sprintf("%d", s.cfg.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, "", err
	}
	tcpAddr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return ln, "http://" + ln.Addr().String(), nil
	}
	displayHost := s.cfg.Host
	if displayHost == "" || displayHost == "0.0.0.0" {
		displayHost = "127.0.0.1"
	}
	return ln, fmt.Sprintf("http://%s:%d", displayHost, tcpAddr.Port), nil
}

// Serve serves HTTP requests on ln until Shutdown or error.
func (s *Server) Serve(ln net.Listener) error {
	err := s.http.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Shutdown cancels active harness runs and gracefully shuts down the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.runner.Stop("")
	return s.http.Shutdown(ctx)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/logo.png", s.handleLogo)
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/runtime", s.handleRuntime)
	s.mux.HandleFunc("/api/runtime/stop", s.handleRuntimeStop)
	s.mux.HandleFunc("/api/plugins", s.handlePlugins)
	s.mux.HandleFunc("/api/plugins/apply", s.handlePluginsApply)
	s.mux.HandleFunc("/api/fleet", s.handleFleet)
	s.mux.HandleFunc("/api/sessions", s.handleSessions)
	s.mux.HandleFunc("/api/workspace/files", s.handleWorkspaceFiles)
	s.mux.HandleFunc("/api/workspace/file", s.handleWorkspaceFile)
	s.mux.HandleFunc("/api/workspace/diff", s.handleWorkspaceDiff)
	s.mux.HandleFunc("/api/chat/stream", s.handleChatStream)
	s.mux.HandleFunc("/api/chat/stop", s.handleChatStop)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "embedded ui missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *Server) handleLogo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := staticFS.ReadFile("static/logo.png")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	harnesses := fleet.DiscoverHarnesses(s.cfg.BinDirs...)
	resp := map[string]any{
		"ok":           true,
		"service":      "piggy",
		"version":      Version,
		"cwd":          s.cfg.CWD,
		"harnessCount": len(harnesses),
		"activeRuns":   s.runner.ActiveCount(),
	}
	if s.cfg.Runtime != nil {
		st := s.cfg.Runtime.Status()
		resp["instance"] = st.Name
		resp["chordActive"] = st.ChordActive
		resp["durableActive"] = st.DurableActive
		resp["applyCount"] = st.ApplyCount
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleRuntime(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.cfg.Runtime == nil {
		writeJSON(w, http.StatusOK, runtime.RuntimeStatus{
			Name:         runtime.DefaultInstanceName,
			PID:          os.Getpid(),
			ChordError:   "runtime not attached",
			DurableError: "runtime not attached",
			Plugins:      []runtime.PluginInfo{},
			DirtyPlugins: []string{},
		})
		return
	}
	writeJSON(w, http.StatusOK, s.cfg.Runtime.Status())
}

func (s *Server) handlePlugins(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.cfg.Runtime == nil {
		writeJSON(w, http.StatusOK, runtime.PluginsStatus{
			Plugins:      []runtime.PluginInfo{},
			DirtyPlugins: []string{},
		})
		return
	}
	writeJSON(w, http.StatusOK, s.cfg.Runtime.Plugins())
}

func (s *Server) handlePluginsApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.cfg.Runtime == nil {
		writeJSON(w, http.StatusServiceUnavailable, runtime.ApplyResult{
			OK:              false,
			AppliedAt:       time.Now().UTC(),
			ReloadedPlugins: []string{},
			DirtyPlugins:    []string{},
			Steps:           []string{},
			Error:           "runtime not attached",
			Errors:          []string{"runtime not attached"},
		})
		return
	}
	res, err := s.cfg.Runtime.Apply(r.Context())
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, res)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRuntimeStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"stopping": true,
	})
	if s.cfg.OnStop != nil {
		go func() {
			time.Sleep(50 * time.Millisecond)
			s.cfg.OnStop()
		}()
	} else {
		go func() {
			time.Sleep(50 * time.Millisecond)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.Shutdown(ctx)
		}()
	}
}

func (s *Server) handleFleet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	harnesses := fleet.DiscoverHarnesses(s.cfg.BinDirs...)
	writeJSON(w, http.StatusOK, map[string]any{
		"harnesses": harnesses,
		"count":     len(harnesses),
	})
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessions := fleet.DiscoverSessions(fleet.DiscoverOptions{
		HomeDir: s.cfg.HomeDir,
	})
	groups := fleet.GroupSessionsByProject(sessions)
	writeJSON(w, http.StatusOK, map[string]any{
		"sessions": sessions,
		"groups":   groups,
		"count":    len(sessions),
	})
}

func (s *Server) resolveRequestCWD(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return s.cfg.CWD
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return s.cfg.CWD
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return s.cfg.CWD
	}
	return abs
}

func (s *Server) handleWorkspaceFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	root := s.resolveRequestCWD(r.URL.Query().Get("cwd"))
	files, err := fleet.ListFiles(root, 400)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"cwd":   root,
		"files": files,
		"count": len(files),
	})
}

func (s *Server) handleWorkspaceFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	relPath := r.URL.Query().Get("path")
	if relPath == "" {
		writeJSONError(w, http.StatusBadRequest, "missing path query parameter")
		return
	}
	root := s.resolveRequestCWD(r.URL.Query().Get("cwd"))
	preview, err := fleet.ReadFilePreview(root, relPath, fleet.DefaultMaxPreviewBytes)
	if err != nil {
		switch {
		case errors.Is(err, fleet.ErrPathOutsideWorkspace):
			writeJSONError(w, http.StatusForbidden, err.Error())
		case os.IsNotExist(err):
			writeJSONError(w, http.StatusNotFound, "file not found")
		default:
			writeJSONError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (s *Server) handleWorkspaceDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	root := s.resolveRequestCWD(r.URL.Query().Get("cwd"))
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	res := fleet.GitDiff(ctx, root)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Harness     string `json:"harness"`
		Prompt      string `json:"prompt"`
		CWD         string `json:"cwd"`
		SessionPath string `json:"sessionPath"`
		Model       string `json:"model"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json request body")
		return
	}
	if strings.TrimSpace(req.Prompt) == "" {
		writeJSONError(w, http.StatusBadRequest, "prompt is required")
		return
	}

	harnessID := strings.TrimSpace(req.Harness)
	var h fleet.Harness
	var ok bool
	if harnessID == "" {
		all := fleet.DiscoverHarnesses(s.cfg.BinDirs...)
		if len(all) > 0 {
			h = all[0]
			ok = true
		}
	} else {
		h, ok = fleet.ResolveHarness(harnessID, s.cfg.BinDirs...)
	}
	if !ok {
		writeJSONError(w, http.StatusNotFound, fmt.Sprintf("harness %q not found", harnessID))
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	runID := s.runner.NextRunID()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Piggy-Run-ID", runID)
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	_ = s.runner.Run(r.Context(), harness.RunRequest{
		RunID:       runID,
		HarnessID:   h.ID,
		BinaryPath:  h.BinaryPath,
		Prompt:      req.Prompt,
		CWD:         s.resolveRequestCWD(req.CWD),
		SessionPath: strings.TrimSpace(req.SessionPath),
		Model:       strings.TrimSpace(req.Model),
	}, func(ev harness.StreamEvent) {
		payload, err := json.Marshal(ev)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, payload)
		flusher.Flush()
	})
}

func (s *Server) handleChatStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		RunID string `json:"runId"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req)
	stopped := s.runner.Stop(strings.TrimSpace(req.RunID))
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"stopped": stopped,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{
		"ok":    false,
		"error": msg,
	})
}
