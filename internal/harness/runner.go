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
)

// StreamEvent is a normalized event streamed from a pig-* harness turn over SSE.
type StreamEvent struct {
	Type     string `json:"type"` // start, text_delta, thinking_delta, tool_start, tool_end, message_end, stderr, error, done
	RunID    string `json:"runId,omitempty"`
	Harness  string `json:"harness,omitempty"`
	Text     string `json:"text,omitempty"`
	ToolID   string `json:"toolId,omitempty"`
	ToolName string `json:"toolName,omitempty"`
	Args     string `json:"args,omitempty"`
	Result   string `json:"result,omitempty"`
	IsError  bool   `json:"isError,omitempty"`
	Error    string `json:"error,omitempty"`
}

// RunRequest configures a single non-interactive JSON-streaming turn against a pig* binary.
type RunRequest struct {
	RunID       string
	HarnessID   string
	BinaryPath  string
	Prompt      string
	CWD         string
	SessionPath string
	Model       string
	ExtraArgs   []string
}

// Runner manages active harness turns and supports cancellation by run ID.
type Runner struct {
	mu      sync.Mutex
	active  map[string]context.CancelFunc
	counter atomic.Uint64
}

// NewRunner creates a Runner for executing and cancelling harness turns.
func NewRunner() *Runner {
	return &Runner{
		active: make(map[string]context.CancelFunc),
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
		cancel, ok := r.active[runID]
		if !ok {
			return 0
		}
		delete(r.active, runID)
		cancel()
		return 1
	}

	n := len(r.active)
	for id, cancel := range r.active {
		delete(r.active, id)
		cancel()
	}
	return n
}

// ActiveCount returns the number of currently running harness turns.
func (r *Runner) ActiveCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.active)
}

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
	r.mu.Lock()
	r.active[runID] = cancel
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.active, runID)
		r.mu.Unlock()
		cancel()
	}()

	args := make([]string, 0, len(req.ExtraArgs)+8)
	args = append(args, req.ExtraArgs...)
	args = append(args, "-p", "--mode", "json", "--no-stdin")
	if req.SessionPath != "" {
		args = append(args, "--session", req.SessionPath)
	}
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	args = append(args, "--", req.Prompt)

	cmd := exec.CommandContext(runCtx, req.BinaryPath, args...)
	if req.CWD != "" {
		cmd.Dir = req.CWD
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", req.HarnessID, err)
	}

	var emitMu sync.Mutex
	safeEmit := func(ev StreamEvent) {
		ev.RunID = runID
		ev.Harness = req.HarnessID
		emitMu.Lock()
		emit(ev)
		emitMu.Unlock()
	}

	safeEmit(StreamEvent{Type: "start"})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		scanStderr(stderr, safeEmit)
	}()

	scanNDJSON(stdout, safeEmit)
	wg.Wait()

	waitErr := cmd.Wait()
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
		return StreamEvent{
			Type:     "tool_start",
			ToolID:   id,
			ToolName: name,
			Args:     args,
		}, true

	case "tool_execution_end":
		id := stringField(top, "toolCallId", "id")
		name := stringField(top, "toolName", "name")
		isErr, _ := top["isError"].(bool)
		res := extractToolResult(top["result"])
		return StreamEvent{
			Type:     "tool_end",
			ToolID:   id,
			ToolName: name,
			Result:   res,
			IsError:  isErr,
		}, true

	case "message_end":
		return StreamEvent{Type: "message_end"}, true

	case "error":
		msg := stringField(top, "error", "message")
		if msg == "" {
			msg = string(raw)
		}
		return StreamEvent{Type: "error", Error: msg}, true
	}

	return StreamEvent{}, false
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
