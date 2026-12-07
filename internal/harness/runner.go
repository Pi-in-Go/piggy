package harness

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// TokenUsage reports token counts on assistant turns when the harness stream provides them.
type TokenUsage struct {
	Input      int `json:"input,omitempty"`
	Output     int `json:"output,omitempty"`
	CacheRead  int `json:"cacheRead,omitempty"`
	CacheWrite int `json:"cacheWrite,omitempty"`
}

// RetryInfo describes a retry/backoff event emitted by a harness.
type RetryInfo struct {
	Attempt int    `json:"attempt"`
	NextAt  string `json:"nextAt,omitempty"`
	Message string `json:"message,omitempty"`
}

// DiffStats summarizes added/removed line counts on file-modifying tool calls.
type DiffStats struct {
	Additions int `json:"additions"`
	Deletions int `json:"deletions"`
	Files     int `json:"files,omitempty"`
}

// Diagnostic describes a structured diagnostic (e.g. LSP error/warning) attached to a tool result.
type Diagnostic struct {
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity,omitempty"`
}

// InteractiveOption is one choice in a question/clarify interactive request.
type InteractiveOption struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

// PendingRequest represents a live mid-turn interactive prompt from a running harness:
// kind is "approval" (tool permission), "clarify" / "question" (choice prompt), or "form" / "elicitation".
type PendingRequest struct {
	ID          string              `json:"id"`
	RunID       string              `json:"runId"`
	Kind        string              `json:"kind"` // approval, clarify, question, form, elicitation
	Title       string              `json:"title,omitempty"`
	Prompt      string              `json:"prompt,omitempty"`
	ToolName    string              `json:"toolName,omitempty"`
	ToolArgs    string              `json:"toolArgs,omitempty"`
	Options     []InteractiveOption `json:"options,omitempty"`
	Schema      map[string]any      `json:"schema,omitempty"`
	AllowCustom bool                `json:"allowCustom,omitempty"`
	CreatedAt   string              `json:"createdAt,omitempty"`
}

// InteractiveResponse is written as a single NDJSON line to the harness stdin.
type InteractiveResponse struct {
	Type   string         `json:"type"` // interactive_response
	ID     string         `json:"id"`
	Choice string         `json:"choice,omitempty"` // once, session, always, deny, reject, cancel
	Reason string         `json:"reason,omitempty"`
	Answer any            `json:"answer,omitempty"`
	Values map[string]any `json:"values,omitempty"`
	Cancel bool           `json:"cancel,omitempty"`
}

// ContextUsage reports harness-measured context window usage when the harness stream emits it.
type ContextUsage struct {
	Used   int `json:"used"`
	Window int `json:"window"`
}

// StreamEvent is a normalized event streamed from a pig-* harness turn over SSE.
type StreamEvent struct {
	Type           string          `json:"type"` // start, text_delta, thinking_delta, tool_start, tool_end, message_end, context_usage, retry, compaction, notice, interactive_request, interactive_resolved, stderr, error, done
	RunID          string          `json:"runId,omitempty"`
	Harness        string          `json:"harness,omitempty"`
	EntryKind      string          `json:"entryKind,omitempty"` // user, assistant, shell, notice, compaction, error, retry
	Text           string          `json:"text,omitempty"`
	ToolID         string          `json:"toolId,omitempty"`
	ToolName       string          `json:"toolName,omitempty"`
	Args           string          `json:"args,omitempty"`
	InputParts     []any           `json:"inputParts,omitempty"`
	Result         string          `json:"result,omitempty"`
	OutputParts    []any           `json:"outputParts,omitempty"`
	Metadata       map[string]any  `json:"metadata,omitempty"`
	DiffStats      *DiffStats      `json:"diffStats,omitempty"`
	Diagnostics    []Diagnostic    `json:"diagnostics,omitempty"`
	ChildSessionID string          `json:"childSessionId,omitempty"`
	Tokens         *TokenUsage     `json:"tokens,omitempty"`
	Cost           *float64        `json:"cost,omitempty"`
	ContextUsage   *ContextUsage   `json:"contextUsage,omitempty"`
	DurationMs     *int64          `json:"durationMs,omitempty"`
	TimestampMs    int64           `json:"timestampMs,omitempty"`
	StartedAt      string          `json:"startedAt,omitempty"`
	EndedAt        string          `json:"endedAt,omitempty"`
	Retry          *RetryInfo      `json:"retry,omitempty"`
	Request        *PendingRequest `json:"request,omitempty"`
	RequestID      string          `json:"requestId,omitempty"`
	IsError        bool            `json:"isError,omitempty"`
	Error          string          `json:"error,omitempty"`
}

// RunRequest configures a single JSON-streaming turn against a pig* binary.
type RunRequest struct {
	RunID         string
	HarnessID     string
	BinaryPath    string
	Prompt        string
	CWD           string
	SessionPath   string
	Model         string
	ThinkingLevel string
	ExtraArgs     []string
	Interactive   bool // when true, keep stdin open for interactive_response and steer lines (omit --no-stdin)
}
type activeRun struct {
	cancel  context.CancelFunc
	stdinMu sync.Mutex
	stdin   io.WriteCloser
	pending map[string]PendingRequest
	emit    func(StreamEvent)
}

func (ar *activeRun) writeLine(v any) error {
	if ar == nil {
		return errors.New("run is not active")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	ar.stdinMu.Lock()
	defer ar.stdinMu.Unlock()
	if ar.stdin == nil {
		return errors.New("run stdin is closed")
	}
	_, err = ar.stdin.Write(b)
	return err
}

// Runner manages active harness turns and supports cancellation, steering, and interactive replies by run ID.
type Runner struct {
	mu      sync.Mutex
	active  map[string]*activeRun
	counter atomic.Uint64
}

// NewRunner creates a Runner for executing and cancelling harness turns.
func NewRunner() *Runner {
	return &Runner{
		active: make(map[string]*activeRun),
	}
}

// NextRunID returns a unique run identifier.
func (r *Runner) NextRunID() string {
	return fmt.Sprintf("run-%d", r.counter.Add(1))
}

// Stop cancels an active run by ID. If runID is empty, all active runs are cancelled.
func (r *Runner) Stop(runID string) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	if runID != "" {
		ar, ok := r.active[runID]
		if !ok {
			return 0
		}
		delete(r.active, runID)
		ar.cancel()
		return 1
	}

	n := len(r.active)
	for id, ar := range r.active {
		delete(r.active, id)
		ar.cancel()
	}
	return n
}

// ActiveCount returns the number of currently running harness turns.
func (r *Runner) ActiveCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.active)
}

// PendingRequests returns all currently open interactive requests across active runs
// (or for a specific runID when non-empty).
func (r *Runner) PendingRequests(runID string) []PendingRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []PendingRequest{}
	for id, ar := range r.active {
		if runID != "" && id != runID {
			continue
		}
		for _, req := range ar.pending {
			out = append(out, req)
		}
	}
	return out
}

// Respond delivers an interactive response to a pending request on an active run,
// writing the JSON line to the harness process stdin and clearing the pending entry.
func (r *Runner) Respond(runID, requestID string, resp InteractiveResponse) error {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		return errors.New("request id is required")
	}
	r.mu.Lock()
	var target *activeRun
	if runID != "" {
		if ar, ok := r.active[runID]; ok {
			if _, exists := ar.pending[requestID]; exists {
				target = ar
			}
		}
	} else {
		for _, ar := range r.active {
			if _, exists := ar.pending[requestID]; exists {
				target = ar
				break
			}
		}
	}
	if target == nil {
		r.mu.Unlock()
		return fmt.Errorf("pending request %q not found", requestID)
	}
	delete(target.pending, requestID)
	emit := target.emit
	r.mu.Unlock()

	resp.Type = "interactive_response"
	resp.ID = requestID
	if err := target.writeLine(resp); err != nil {
		return err
	}
	if emit != nil {
		emit(StreamEvent{
			Type:      "interactive_resolved",
			RequestID: requestID,
		})
	}
	return nil
}

// Steer sends a mid-turn steer, queue, or interrupt instruction to an active run's stdin.
func (r *Runner) Steer(runID, text, mode string) error {
	runID = strings.TrimSpace(runID)
	if runID == "" {
		return errors.New("runId is required")
	}
	mode = strings.TrimSpace(mode)
	if mode == "" {
		mode = "steer"
	}
	switch mode {
	case "steer", "queue", "interrupt":
	default:
		return fmt.Errorf("unsupported steer mode %q", mode)
	}
	r.mu.Lock()
	ar, ok := r.active[runID]
	r.mu.Unlock()
	if !ok {
		return fmt.Errorf("active run %q not found", runID)
	}
	if mode == "interrupt" && strings.TrimSpace(text) == "" {
		r.Stop(runID)
		return nil
	}
	return ar.writeLine(map[string]any{
		"type": "steer",
		"mode": mode,
		"text": text,
	})
}

// defaultStopGrace is the grace period given to a cancelled harness process group after
// SIGTERM before escalating to SIGKILL (lets PiG print/JSON mode run disposeRuntime()).
const defaultStopGrace = 500 * time.Millisecond

// Run executes the harness binary in `-p --mode json` mode and invokes emit for each normalized event.
func (r *Runner) Run(ctx context.Context, req RunRequest, emit func(StreamEvent)) error {
	if strings.TrimSpace(req.BinaryPath) == "" {
		return errors.New("harness binary path is required")
	}
	if strings.TrimSpace(req.Prompt) == "" {
		return errors.New("prompt is required")
	}

	runID := req.RunID
	if runID == "" {
		runID = r.NextRunID()
	}

	runCtx, cancel := context.WithCancel(ctx)
	args := make([]string, 0, len(req.ExtraArgs)+8)
	args = append(args, req.ExtraArgs...)
	args = append(args, "-p", "--mode", "json")
	if !req.Interactive {
		args = append(args, "--no-stdin")
	}
	if req.SessionPath != "" {
		args = append(args, "--session", req.SessionPath)
	}
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	if lvl := strings.TrimSpace(req.ThinkingLevel); lvl != "" {
		args = append(args, "--thinking", lvl)
	}
	args = append(args, "--", req.Prompt)
	cmd := exec.CommandContext(runCtx, req.BinaryPath, args...)
	if req.CWD != "" {
		cmd.Dir = req.CWD
	}
	procGuard := configureHarnessProcessTree(cmd, defaultStopGrace)
	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdinPipe.Close()
		cancel()
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = stdinPipe.Close()
		cancel()
		return fmt.Errorf("stderr pipe: %w", err)
	}

	var emitMu sync.Mutex
	safeEmit := func(ev StreamEvent) {
		ev.RunID = runID
		ev.Harness = req.HarnessID
		emitMu.Lock()
		emit(ev)
		emitMu.Unlock()
	}

	ar := &activeRun{
		cancel:  cancel,
		stdin:   stdinPipe,
		pending: make(map[string]PendingRequest),
		emit:    safeEmit,
	}

	r.mu.Lock()
	r.active[runID] = ar
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.active, runID)
		r.mu.Unlock()
		ar.stdinMu.Lock()
		if ar.stdin != nil {
			_ = ar.stdin.Close()
			ar.stdin = nil
		}
		ar.stdinMu.Unlock()
		cancel()
	}()

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", req.HarnessID, err)
	}
	cleanupProc := procGuard.onStart(cmd)
	defer cleanupProc()

	if !req.Interactive {
		// Close stdin immediately for non-interactive runs so binaries waiting on EOF do not hang.
		ar.stdinMu.Lock()
		if ar.stdin != nil {
			_ = ar.stdin.Close()
			ar.stdin = nil
		}
		ar.stdinMu.Unlock()
	}

	turnStart := time.Now()
	safeEmit(StreamEvent{Type: "start", TimestampMs: turnStart.UnixMilli()})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		scanStderr(stderr, safeEmit)
	}()

	scanDone := make(chan struct{})
	go func() {
		defer close(scanDone)
		scanNDJSON(stdout, func(ev StreamEvent) {
			now := time.Now()
			if ev.TimestampMs == 0 {
				ev.TimestampMs = now.UnixMilli()
			}
			switch ev.Type {
			case "tool_start":
				if ev.StartedAt == "" {
					ev.StartedAt = now.UTC().Format(time.RFC3339Nano)
				}
			case "tool_end":
				if ev.EndedAt == "" {
					ev.EndedAt = now.UTC().Format(time.RFC3339Nano)
				}
			case "message_end":
				dur := now.Sub(turnStart).Milliseconds()
				if dur < 0 {
					dur = 0
				}
				ev.DurationMs = &dur
				turnStart = now
			}
			if ev.Type == "interactive_request" && ev.Request != nil {
				ev.Request.RunID = runID
				if ev.Request.CreatedAt == "" {
					ev.Request.CreatedAt = now.UTC().Format(time.RFC3339)
				}
				r.mu.Lock()
				ar.pending[ev.Request.ID] = *ev.Request
				r.mu.Unlock()
			} else if ev.Type == "interactive_resolved" && ev.RequestID != "" {
				r.mu.Lock()
				delete(ar.pending, ev.RequestID)
				r.mu.Unlock()
			}
			safeEmit(ev)
		})
	}()

	// Wait for stdout/stderr readers to drain first (required by os/exec.StdoutPipe contract
	// on normal exits). If the context is cancelled and a descendant holds a pipe open past
	// the grace period, force-kill the process group/job and close the pipes so Wait returns.
	pipesDone := make(chan struct{})
	go func() {
		<-scanDone
		wg.Wait()
		close(pipesDone)
	}()
	select {
	case <-pipesDone:
	case <-runCtx.Done():
		select {
		case <-pipesDone:
		case <-time.After(defaultStopGrace + 250*time.Millisecond):
			procGuard.forceKillTree()
			_ = stdout.Close()
			_ = stderr.Close()
			<-pipesDone
		}
	}
	waitErr := cmd.Wait()
	// Always clean up any orphaned descendants in the process group / job after the parent exits
	// (covers both cancellation and a parent exiting while a background grandchild outlives it).
	procGuard.forceKillTree()
	if runCtx.Err() != nil {
		safeEmit(StreamEvent{Type: "done", Error: "cancelled"})
		return runCtx.Err()
	}
	if waitErr != nil {
		safeEmit(StreamEvent{Type: "error", Error: waitErr.Error()})
		safeEmit(StreamEvent{Type: "done", Error: waitErr.Error()})
		return waitErr
	}

	safeEmit(StreamEvent{Type: "done"})
	return nil
}

func scanStderr(r io.Reader, emit func(StreamEvent)) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 4096), 256*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			emit(StreamEvent{Type: "stderr", Text: line})
		}
	}
}

func scanNDJSON(r io.Reader, emit func(StreamEvent)) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 16*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "{") {
			emit(StreamEvent{Type: "text_delta", Text: line + "\n"})
			continue
		}
		if ev, ok := ParseNDJSONLine([]byte(line)); ok {
			emit(ev)
		}
	}
}

// ParseNDJSONLine normalizes a single PiG `--mode json` NDJSON line into a StreamEvent.
func ParseNDJSONLine(raw []byte) (StreamEvent, bool) {
	var top map[string]any
	if err := json.Unmarshal(raw, &top); err != nil {
		return StreamEvent{}, false
	}

	kind, _ := top["type"].(string)
	switch kind {
	case "message_update":
		sub, _ := top["assistantMessageEvent"].(map[string]any)
		if sub == nil {
			sub, _ = top["event"].(map[string]any)
		}
		if sub == nil {
			return StreamEvent{}, false
		}
		subType, _ := sub["type"].(string)
		switch subType {
		case "text_delta":
			if delta, _ := sub["delta"].(string); delta != "" {
				return StreamEvent{Type: "text_delta", Text: delta}, true
			}
		case "thinking_delta":
			if delta, _ := sub["delta"].(string); delta != "" {
				return StreamEvent{Type: "thinking_delta", Text: delta}, true
			}
		}
		return StreamEvent{}, false

	case "text_delta":
		if delta, _ := top["delta"].(string); delta != "" {
			return StreamEvent{Type: "text_delta", Text: delta}, true
		}
		if text, _ := top["text"].(string); text != "" {
			return StreamEvent{Type: "text_delta", Text: text}, true
		}
		return StreamEvent{}, false

	case "thinking_delta":
		if delta, _ := top["delta"].(string); delta != "" {
			return StreamEvent{Type: "thinking_delta", Text: delta}, true
		}
		return StreamEvent{}, false

	case "tool_execution_start":
		id := stringField(top, "toolCallId", "id")
		name := stringField(top, "toolName", "name")
		args := compactJSON(top["args"])
		ev := StreamEvent{
			Type:           "tool_start",
			ToolID:         id,
			ToolName:       name,
			Args:           args,
			ChildSessionID: stringField(top, "childSessionId", "child_session_id"),
		}
		if parts, ok := top["inputParts"].([]any); ok {
			ev.InputParts = parts
		}
		if meta, ok := top["metadata"].(map[string]any); ok {
			ev.Metadata = meta
		}
		return ev, true

	case "tool_execution_end":
		id := stringField(top, "toolCallId", "id")
		name := stringField(top, "toolName", "name")
		isErr, _ := top["isError"].(bool)
		res := extractToolResult(top["result"])
		ev := StreamEvent{
			Type:           "tool_end",
			ToolID:         id,
			ToolName:       name,
			Result:         res,
			IsError:        isErr,
			ChildSessionID: stringField(top, "childSessionId", "child_session_id"),
			DiffStats:      parseDiffStats(top["diffStats"], top["result"]),
			Diagnostics:    parseDiagnostics(top["diagnostics"], top["result"]),
		}
		if parts := extractOutputParts(top["result"]); len(parts) > 0 {
			ev.OutputParts = parts
		}
		if meta, ok := top["metadata"].(map[string]any); ok {
			ev.Metadata = meta
		} else if rm, ok := top["result"].(map[string]any); ok {
			if m, ok := rm["metadata"].(map[string]any); ok {
				ev.Metadata = m
			}
			if ev.ChildSessionID == "" {
				ev.ChildSessionID = stringField(rm, "childSessionId", "child_session_id", "sessionId")
			}
		}
		return ev, true

	case "message_end":
		ev := StreamEvent{
			Type:         "message_end",
			EntryKind:    stringField(top, "entryKind", "kind"),
			Tokens:       parseTokenUsage(top["usage"], top["tokens"], top["message"]),
			Cost:         parseCost(top["cost"], top["usage"], top["message"]),
			ContextUsage: parseContextUsage(top["contextUsage"]),
		}
		return ev, true

	case "context_usage":
		cu := parseContextUsage(top)
		if cu == nil {
			return StreamEvent{}, false
		}
		return StreamEvent{
			Type:         "context_usage",
			ContextUsage: cu,
		}, true
	case "retry", "session_retry":
		attempt := intField(top, "attempt", "count")
		nextAt := stringField(top, "nextAt", "next_at", "retryAt")
		msg := stringField(top, "message", "error", "reason")
		return StreamEvent{
			Type:      "retry",
			EntryKind: "retry",
			Text:      msg,
			Retry: &RetryInfo{
				Attempt: attempt,
				NextAt:  nextAt,
				Message: msg,
			},
		}, true

	case "compaction", "compaction_end", "compaction_start":
		return StreamEvent{
			Type:      "compaction",
			EntryKind: "compaction",
			Text:      stringField(top, "summary", "text", "message"),
		}, true

	case "notice", "system_notice":
		return StreamEvent{
			Type:      "notice",
			EntryKind: "notice",
			Text:      stringField(top, "text", "message"),
		}, true

	case "approval_request", "permission_request", "clarify_request", "question_request", "form_request", "elicitation_request", "interactive_request":
		req := parsePendingRequest(kind, top)
		if req.ID == "" {
			return StreamEvent{}, false
		}
		return StreamEvent{
			Type:      "interactive_request",
			Request:   &req,
			RequestID: req.ID,
		}, true

	case "interactive_resolved", "approval_resolved", "permission_resolved":
		return StreamEvent{
			Type:      "interactive_resolved",
			RequestID: stringField(top, "id", "requestId", "request_id"),
		}, true

	case "error":
		msg := stringField(top, "error", "message")
		if msg == "" {
			msg = string(raw)
		}
		return StreamEvent{Type: "error", EntryKind: "error", Error: msg}, true
	}

	return StreamEvent{}, false
}

func parsePendingRequest(eventType string, top map[string]any) PendingRequest {
	kind := stringField(top, "kind")
	if kind == "" {
		switch eventType {
		case "approval_request", "permission_request":
			kind = "approval"
		case "clarify_request":
			kind = "clarify"
		case "question_request":
			kind = "question"
		case "form_request":
			kind = "form"
		case "elicitation_request":
			kind = "elicitation"
		default:
			kind = "approval"
		}
	}
	req := PendingRequest{
		ID:       stringField(top, "id", "requestId", "request_id", "toolCallId"),
		Kind:     kind,
		Title:    stringField(top, "title", "label"),
		Prompt:   stringField(top, "prompt", "question", "message", "description"),
		ToolName: stringField(top, "toolName", "tool_name", "tool"),
		ToolArgs: compactJSON(top["toolArgs"]),
	}
	if req.ToolArgs == "" {
		req.ToolArgs = compactJSON(top["args"])
	}
	if ac, ok := top["allowCustom"].(bool); ok {
		req.AllowCustom = ac
	}
	if schema, ok := top["schema"].(map[string]any); ok {
		req.Schema = schema
	}
	if opts, ok := top["options"].([]any); ok {
		for i, rawOpt := range opts {
			switch o := rawOpt.(type) {
			case string:
				req.Options = append(req.Options, InteractiveOption{ID: o, Label: o})
			case map[string]any:
				oid := stringField(o, "id", "value")
				label := stringField(o, "label", "title", "text")
				if oid == "" {
					oid = label
				}
				if oid == "" {
					oid = fmt.Sprintf("opt-%d", i+1)
				}
				if label == "" {
					label = oid
				}
				req.Options = append(req.Options, InteractiveOption{
					ID:          oid,
					Label:       label,
					Description: stringField(o, "description", "detail"),
				})
			}
		}
	}
	return req
}

func intField(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch n := v.(type) {
			case float64:
				return int(n)
			case int:
				return n
			case int64:
				return int(n)
			}
		}
	}
	return 0
}

func floatField(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if n, ok := v.(float64); ok {
				return n, true
			}
		}
	}
	return 0, false
}

// parseTokenUsage extracts normalized token counts where Input is strictly uncached input tokens
// (matching PiG's ai.Usage definition).
// Accepted shapes:
//   - PiG / normalized: { input, output, cacheRead, cacheWrite } (input is already uncached)
//   - Anthropic: { input_tokens, output_tokens, cache_read_input_tokens, cache_creation_input_tokens } (input_tokens is already uncached)
//   - OpenAI: { prompt_tokens, completion_tokens, prompt_tokens_details: { cached_tokens } } (or cache_read/cacheRead):
//     normalized to uncached input = max(0, prompt_tokens - cached_tokens).
func parseTokenUsage(candidates ...any) *TokenUsage {
	for _, c := range candidates {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if u, ok := m["usage"].(map[string]any); ok {
			m = u
		}
		out := intField(m, "output", "outputTokens", "output_tokens", "completion_tokens")
		cr := intField(m, "cacheRead", "cache_read", "cacheReadInputTokens", "cache_read_input_tokens")
		if cr == 0 {
			if details, ok := m["prompt_tokens_details"].(map[string]any); ok {
				cr = intField(details, "cached_tokens")
			}
		}
		cw := intField(m, "cacheWrite", "cache_write", "cacheCreationInputTokens", "cache_creation_input_tokens")

		var in int
		if v, has := intFieldPresent(m, "input", "inputTokens", "input_tokens"); has {
			in = v
		} else if totalPrompt, has := intFieldPresent(m, "prompt_tokens"); has {
			in = totalPrompt - cr
			if in < 0 {
				in = 0
			}
		}
		if in > 0 || out > 0 || cr > 0 || cw > 0 {
			return &TokenUsage{Input: in, Output: out, CacheRead: cr, CacheWrite: cw}
		}
	}
	return nil
}

func intFieldPresent(m map[string]any, keys ...string) (int, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch n := v.(type) {
			case float64:
				return int(n), true
			case int:
				return n, true
			case int64:
				return int(n), true
			}
		}
	}
	return 0, false
}

func parseCost(candidates ...any) *float64 {
	for _, c := range candidates {
		switch v := c.(type) {
		case float64:
			val := v
			return &val
		case map[string]any:
			if n, ok := floatField(v, "total", "totalCost", "total_cost", "cost"); ok {
				return &n
			}
			if cm, ok := v["cost"].(map[string]any); ok {
				if n, ok := floatField(cm, "total", "totalCost"); ok {
					return &n
				}
			}
			if u, ok := v["usage"].(map[string]any); ok {
				if cm, ok := u["cost"].(map[string]any); ok {
					if n, ok := floatField(cm, "total"); ok {
						return &n
					}
				} else if n, ok := floatField(u, "cost", "totalCost"); ok {
					return &n
				}
			}
		}
	}
	return nil
}

func parseDiffStats(candidates ...any) *DiffStats {
	for _, c := range candidates {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if d, ok := m["diffStats"].(map[string]any); ok {
			m = d
		} else if d, ok := m["diff_stats"].(map[string]any); ok {
			m = d
		}
		add := intField(m, "additions", "added", "linesAdded")
		del := intField(m, "deletions", "removed", "linesRemoved")
		files := intField(m, "files", "filesChanged")
		if add > 0 || del > 0 || files > 0 {
			return &DiffStats{Additions: add, Deletions: del, Files: files}
		}
	}
	return nil
}

func parseDiagnostics(candidates ...any) []Diagnostic {
	for _, c := range candidates {
		var list []any
		switch v := c.(type) {
		case []any:
			list = v
		case map[string]any:
			if d, ok := v["diagnostics"].([]any); ok {
				list = d
			}
		}
		if len(list) == 0 {
			continue
		}
		out := make([]Diagnostic, 0, len(list))
		for _, item := range list {
			dm, ok := item.(map[string]any)
			if !ok {
				continue
			}
			msg := stringField(dm, "message", "text")
			if msg == "" {
				continue
			}
			out = append(out, Diagnostic{
				File:     stringField(dm, "file", "path"),
				Line:     intField(dm, "line", "startLine"),
				Message:  msg,
				Severity: stringField(dm, "severity", "level"),
			})
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func extractOutputParts(v any) []any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	if content, ok := m["content"].([]any); ok && len(content) > 0 {
		return content
	}
	if parts, ok := m["parts"].([]any); ok && len(parts) > 0 {
		return parts
	}
	return nil
}

func stringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func compactJSON(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	if len(b) > 2048 {
		return string(b[:2048]) + "..."
	}
	return string(b)
}

func extractToolResult(v any) string {
	switch r := v.(type) {
	case nil:
		return ""
	case string:
		return truncateResult(r)
	case map[string]any:
		if content, ok := r["content"].([]any); ok {
			var parts []string
			for _, item := range content {
				if cm, ok := item.(map[string]any); ok {
					if text, ok := cm["text"].(string); ok && text != "" {
						parts = append(parts, text)
					}
				}
			}
			if len(parts) > 0 {
				return truncateResult(strings.Join(parts, "\n"))
			}
		}
		return truncateResult(compactJSON(r))
	default:
		return truncateResult(compactJSON(r))
	}
}

func truncateResult(s string) string {
	if len(s) > 4096 {
		return s[:4096] + "\n... (truncated)"
	}
	return s
}

// parseContextUsage accepts strictly the documented shape: an object with numeric
// "used" >= 0 and "window" > 0 both explicitly present.
func parseContextUsage(v any) *ContextUsage {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	used, hasUsed := intFieldPresent(m, "used")
	win, hasWin := intFieldPresent(m, "window")
	if !hasUsed || !hasWin || used < 0 || win <= 0 {
		return nil
	}
	return &ContextUsage{Used: used, Window: win}
}
