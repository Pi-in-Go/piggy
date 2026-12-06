package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/MichaelKinsy/PiG/ai"
	"github.com/MichaelKinsy/PiG/durable"
	durableharness "github.com/MichaelKinsy/PiG/durable/harness"
	durablesqlite "github.com/MichaelKinsy/PiG/durable/storage/sqlite"
)

const (
	defaultDurableTitle      = "Durable conversation"
	durableMetaEntryKind     = "piggy.meta"
	durableMessageEntryKind  = "message"
	maxDurableTitleRunes     = 80
	defaultDurableEntryLimit = 500
)

// DurableConversationSummary is the JSON summary of one Durable conversation in durable.sqlite.
type DurableConversationSummary struct {
	ID          string `json:"id"`
	ParentID    string `json:"parentId,omitempty"`
	ForkEntryID string `json:"forkEntryId,omitempty"`
	Title       string `json:"title"`
	EntryCount  int    `json:"entryCount"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
	Active      bool   `json:"active"`
}

// DurableEntryView is the JSON view of one Durable transcript entry.
type DurableEntryView struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Role      string `json:"role,omitempty"`
	Text      string `json:"text"`
	Timestamp int64  `json:"timestamp"`
	ParentID  string `json:"parentId,omitempty"`
}

func (r *Runtime) durableHandles() (durableharness.Harness, *durablesqlite.SqliteStorage, error) {
	if r == nil {
		return nil, nil, errors.New("durable runtime not initialized")
	}
	r.mu.Lock()
	h := r.durableSession
	storage := r.durableStorage
	active := r.durableActive
	r.mu.Unlock()
	if !active || h == nil || storage == nil {
		return nil, nil, errors.New("durable runtime is not active")
	}
	return h, storage, nil
}

// ListDurableConversations scans all Durable conversations in durable.sqlite,
// returning summaries with fork ancestry, title, entry count, and timestamps sorted newest-first.
func (r *Runtime) ListDurableConversations(ctx context.Context) ([]DurableConversationSummary, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	h, storage, err := r.durableHandles()
	if err != nil {
		return nil, err
	}

	records := []durable.ConversationRecord{}
	var cursor durable.Cursor
	for {
		page, err := storage.ScanConversations(ctx, durable.ConversationQuery{}, 200, cursor)
		if err != nil {
			return nil, fmt.Errorf("scan durable conversations: %w", err)
		}
		records = append(records, page.Items...)
		if page.Next == nil || len(page.Items) == 0 {
			break
		}
		cursor = *page.Next
	}

	out := make([]DurableConversationSummary, 0, len(records))
	for _, rec := range records {
		summary, err := r.buildDurableConversationSummary(ctx, h, rec)
		if err != nil {
			return nil, err
		}
		out = append(out, summary)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt > out[j].CreatedAt
		}
		idI, _ := strconv.ParseInt(out[i].ID, 10, 64)
		idJ, _ := strconv.ParseInt(out[j].ID, 10, 64)
		return idI > idJ
	})

	return out, nil
}

// CreateDurableConversation creates a new ownerless Durable conversation in durable.sqlite
// and records optional title/cwd metadata.
func (r *Runtime) CreateDurableConversation(ctx context.Context, title, cwd string) (DurableConversationSummary, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	h, _, err := r.durableHandles()
	if err != nil {
		return DurableConversationSummary{}, err
	}

	title = strings.TrimSpace(title)
	cwd = strings.TrimSpace(cwd)
	nowMs := time.Now().UnixMilli()

	opts := durableharness.ConversationCreateOptions{
		Ownership: durable.ConversationOwnership{Kind: durable.ConversationOwnerless},
	}
	if title != "" || cwd != "" {
		meta := map[string]any{"createdAt": nowMs}
		if title != "" {
			meta["title"] = title
		}
		if cwd != "" {
			meta["cwd"] = cwd
		}
		opts.Init = func(tx durable.Tx, convID durable.ConversationId) error {
			_, err := tx.AppendEntry(convID, durable.EntryDraft{
				Kind: durableMetaEntryKind,
				Data: meta,
			})
			return err
		}
	}

	conv, err := h.CreateConversation(ctx, opts)
	if err != nil {
		return DurableConversationSummary{}, fmt.Errorf("create durable conversation: %w", err)
	}

	rec := durable.ConversationRecord{Id: conv.Id()}
	summary, err := r.buildDurableConversationSummary(ctx, h, rec)
	if err != nil {
		return DurableConversationSummary{}, err
	}
	if summary.CreatedAt == 0 {
		summary.CreatedAt = nowMs
	}
	if summary.UpdatedAt == 0 {
		summary.UpdatedAt = summary.CreatedAt
	}
	if title != "" && summary.Title == defaultDurableTitle {
		summary.Title = truncateDurableTitle(title)
	}
	return summary, nil
}

// DurableConversationEntries returns the fork-aware chronological transcript entries of a Durable conversation.
func (r *Runtime) DurableConversationEntries(ctx context.Context, convID string, limit int) ([]DurableEntryView, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	h, _, err := r.durableHandles()
	if err != nil {
		return nil, err
	}
	id, err := parseDurableConversationID(convID)
	if err != nil {
		return nil, err
	}
	conv, err := h.Conversation(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("lookup durable conversation %d: %w", id, err)
	}
	if conv == nil {
		return nil, fmt.Errorf("durable conversation %d not found", id)
	}
	if limit <= 0 {
		limit = defaultDurableEntryLimit
	}

	page, err := conv.Entries(ctx, durable.EntryQuery{}, limit, nil)
	if err != nil {
		return nil, fmt.Errorf("read durable entries for conversation %d: %w", id, err)
	}

	// Entries() returns newest-first by default; reverse to chronological order.
	items := page.Items
	views := make([]DurableEntryView, 0, len(items))
	var prevID string
	for i := len(items) - 1; i >= 0; i-- {
		rec := items[i]
		if rec.Kind == durableMetaEntryKind {
			continue
		}
		view := entryRecordToView(rec, prevID)
		prevID = view.ID
		views = append(views, view)
	}
	return views, nil
}

// AppendDurableMessage commits a user or assistant message entry into a Durable conversation.
func (r *Runtime) AppendDurableMessage(ctx context.Context, convID, role, text string) (DurableEntryView, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	h, _, err := r.durableHandles()
	if err != nil {
		return DurableEntryView{}, err
	}
	id, err := parseDurableConversationID(convID)
	if err != nil {
		return DurableEntryView{}, err
	}
	conv, err := h.Conversation(ctx, id)
	if err != nil {
		return DurableEntryView{}, fmt.Errorf("lookup durable conversation %d: %w", id, err)
	}
	if conv == nil {
		return DurableEntryView{}, fmt.Errorf("durable conversation %d not found", id)
	}

	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		role = "user"
	}
	nowMs := time.Now().UnixMilli()

	var msg ai.Message
	switch role {
	case "user":
		msg = ai.UserMessage{
			Content:   ai.UserText(text),
			Timestamp: nowMs,
		}
	case "assistant":
		msg = ai.AssistantMessage{
			Content:    []ai.AssistantContentBlock{ai.TextContent{Text: text}},
			StopReason: ai.StopReasonStop,
			Timestamp:  nowMs,
		}
	case "system":
		msg = ai.SystemMessage{
			Content:   ai.SystemText(text),
			Timestamp: nowMs,
		}
	default:
		return DurableEntryView{}, fmt.Errorf("unsupported durable message role %q", role)
	}

	rec, err := durable.Commit(ctx, conv, func(tx durable.Tx) (durable.EntryRecord, error) {
		return tx.AppendEntry(conv.Id(), durable.EntryDraft{
			Kind:  durableMessageEntryKind,
			Model: []ai.Message{msg},
		})
	})
	if err != nil {
		return DurableEntryView{}, fmt.Errorf("append durable message to conversation %d: %w", id, err)
	}

	return entryRecordToView(rec, ""), nil
}

// ForkDurableConversation forks an existing Durable conversation at entryID,
// returning the newly created branched conversation summary.
func (r *Runtime) ForkDurableConversation(ctx context.Context, convID, entryID string) (DurableConversationSummary, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	h, _, err := r.durableHandles()
	if err != nil {
		return DurableConversationSummary{}, err
	}
	id, err := parseDurableConversationID(convID)
	if err != nil {
		return DurableConversationSummary{}, err
	}
	at, err := parseDurableEntryID(entryID)
	if err != nil {
		return DurableConversationSummary{}, err
	}
	conv, err := h.Conversation(ctx, id)
	if err != nil {
		return DurableConversationSummary{}, fmt.Errorf("lookup durable conversation %d: %w", id, err)
	}
	if conv == nil {
		return DurableConversationSummary{}, fmt.Errorf("durable conversation %d not found", id)
	}

	branch, err := conv.Fork(ctx, at, durableharness.ConversationCreateOptions{
		Ownership: durable.ConversationOwnership{Kind: durable.ConversationOwnerless},
	})
	if err != nil {
		return DurableConversationSummary{}, fmt.Errorf("fork durable conversation %d at entry %d: %w", id, at, err)
	}

	rec := durable.ConversationRecord{
		Id: branch.Id(),
		Parent: &durable.ConversationParent{
			ConversationId: id,
			At:             at,
		},
	}
	return r.buildDurableConversationSummary(ctx, h, rec)
}

func (r *Runtime) buildDurableConversationSummary(ctx context.Context, h durableharness.Harness, rec durable.ConversationRecord) (DurableConversationSummary, error) {
	summary := DurableConversationSummary{
		ID:     strconv.FormatInt(int64(rec.Id), 10),
		Title:  defaultDurableTitle,
		Active: true,
	}
	if rec.Parent != nil {
		summary.ParentID = strconv.FormatInt(int64(rec.Parent.ConversationId), 10)
		summary.ForkEntryID = strconv.FormatInt(int64(rec.Parent.At), 10)
	}

	conv, err := h.Conversation(ctx, rec.Id)
	if err != nil || conv == nil {
		return summary, nil
	}

	page, err := conv.Entries(ctx, durable.EntryQuery{}, defaultDurableEntryLimit, nil)
	if err != nil {
		return summary, nil
	}

	// Walk chronologically (oldest -> newest) so explicit title or first user prompt wins.
	var metaTitle string
	var firstUserText string
	var createdAt int64
	var updatedAt int64
	count := 0

	for i := len(page.Items) - 1; i >= 0; i-- {
		entry := page.Items[i]
		if entry.Kind == durableMetaEntryKind {
			if t, ts := extractDurableMeta(entry.Data); t != "" || ts > 0 {
				if t != "" && metaTitle == "" {
					metaTitle = t
				}
				if ts > 0 {
					if createdAt == 0 || ts < createdAt {
						createdAt = ts
					}
					if ts > updatedAt {
						updatedAt = ts
					}
				}
			}
			continue
		}
		count++
		role, text, ts := extractEntryContent(entry)
		if ts > 0 {
			if createdAt == 0 || ts < createdAt {
				createdAt = ts
			}
			if ts > updatedAt {
				updatedAt = ts
			}
		}
		if firstUserText == "" && role == "user" && strings.TrimSpace(text) != "" {
			firstUserText = strings.TrimSpace(text)
		}
	}

	summary.EntryCount = count
	summary.CreatedAt = createdAt
	summary.UpdatedAt = updatedAt
	switch {
	case metaTitle != "":
		summary.Title = truncateDurableTitle(metaTitle)
	case firstUserText != "":
		summary.Title = truncateDurableTitle(firstUserText)
	case rec.Parent != nil:
		summary.Title = fmt.Sprintf("Fork of #%d", rec.Parent.ConversationId)
	}
	return summary, nil
}

func entryRecordToView(rec durable.EntryRecord, parentID string) DurableEntryView {
	role, text, ts := extractEntryContent(rec)
	return DurableEntryView{
		ID:        strconv.FormatInt(int64(rec.Id), 10),
		Kind:      rec.Kind,
		Role:      role,
		Text:      text,
		Timestamp: ts,
		ParentID:  parentID,
	}
}

func extractEntryContent(rec durable.EntryRecord) (role, text string, ts int64) {
	if len(rec.Model) > 0 {
		var parts []string
		for _, m := range rec.Model {
			switch typed := m.(type) {
			case ai.UserMessage:
				if role == "" {
					role = "user"
				}
				if typed.Timestamp > ts {
					ts = typed.Timestamp
				}
				if s := extractUserContentText(typed.Content); s != "" {
					parts = append(parts, s)
				}
			case ai.AssistantMessage:
				if role == "" {
					role = "assistant"
				}
				if typed.Timestamp > ts {
					ts = typed.Timestamp
				}
				if s := extractAssistantContentText(typed.Content); s != "" {
					parts = append(parts, s)
				}
			case ai.SystemMessage:
				if role == "" {
					role = "system"
				}
				if typed.Timestamp > ts {
					ts = typed.Timestamp
				}
				if s := extractSystemContentText(typed.Content); s != "" {
					parts = append(parts, s)
				}
			case ai.ToolResultMessage:
				if role == "" {
					role = "tool"
				}
				if typed.Timestamp > ts {
					ts = typed.Timestamp
				}
				for _, block := range typed.Content {
					if tc, ok := block.(ai.TextContent); ok && tc.Text != "" {
						parts = append(parts, tc.Text)
					}
				}
			default:
				if role == "" && m != nil {
					role = m.MessageRole()
				}
			}
		}
		text = strings.Join(parts, "\n")
	}
	if text == "" && rec.Data != nil {
		if raw, err := json.Marshal(rec.Data); err == nil {
			text = string(raw)
		}
	}
	return role, text, ts
}

func extractUserContentText(content ai.UserContent) string {
	switch c := content.(type) {
	case ai.UserText:
		return string(c)
	case ai.UserContentBlocks:
		parts := make([]string, 0, len(c))
		for _, block := range c {
			if tc, ok := block.(ai.TextContent); ok && tc.Text != "" {
				parts = append(parts, tc.Text)
			}
		}
		return strings.Join(parts, "\n")
	default:
		return ""
	}
}

func extractAssistantContentText(blocks []ai.AssistantContentBlock) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if tc, ok := block.(ai.TextContent); ok && tc.Text != "" {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func extractSystemContentText(content ai.SystemContent) string {
	switch c := content.(type) {
	case ai.SystemText:
		return string(c)
	case ai.SystemTextBlocks:
		parts := make([]string, 0, len(c))
		for _, tc := range c {
			if tc.Text != "" {
				parts = append(parts, tc.Text)
			}
		}
		return strings.Join(parts, "\n")
	default:
		return ""
	}
}

func extractDurableMeta(data durable.JsonValue) (title string, createdAt int64) {
	if data == nil {
		return "", 0
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return "", 0
	}
	var m struct {
		Title     string `json:"title"`
		CreatedAt int64  `json:"createdAt"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", 0
	}
	return strings.TrimSpace(m.Title), m.CreatedAt
}

func parseDurableConversationID(raw string) (durable.ConversationId, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, errors.New("conversation id is required")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid conversation id %q", raw)
	}
	return durable.ConversationId(n), nil
}

func parseDurableEntryID(raw string) (durable.EntryId, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, errors.New("entryId is required")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid entryId %q", raw)
	}
	return durable.EntryId(n), nil
}

func truncateDurableTitle(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	runes := []rune(s)
	if len(runes) <= maxDurableTitleRunes {
		return s
	}
	return strings.TrimSpace(string(runes[:maxDurableTitleRunes])) + "…"
}
