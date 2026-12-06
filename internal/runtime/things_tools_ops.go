package runtime

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	thingsFileName      = "things.json"
	toolsPolicyFileName = "tools_policy.json"
)

// WorkspaceThing represents a registered workspace surface or bookmark persisted in things.json.
type WorkspaceThing struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Route       string `json:"route"`
	Description string `json:"description"`
	Pinned      bool   `json:"pinned"`
}

// ToolsPolicy configures which agent tool groups are enabled in tools_policy.json.
type ToolsPolicy struct {
	Read  bool `json:"read"`
	Write bool `json:"write"`
	Edit  bool `json:"edit"`
	Bash  bool `json:"bash"`
	MCP   bool `json:"mcp"`
}

type thingsFilePayload struct {
	Things []WorkspaceThing `json:"things"`
}

type toolsPolicyFilePayload struct {
	Ticks ToolsPolicy `json:"ticks"`
}

func defaultWorkspaceThings() []WorkspaceThing {
	return []WorkspaceThing{
		{
			ID:          "home",
			Name:        "Home",
			Kind:        "home.app",
			Route:       "home",
			Description: "Default workspace landing surface and quick-start prompts",
			Pinned:      true,
		},
		{
			ID:          "coding",
			Name:        "Coding",
			Kind:        "coding.workspace",
			Route:       "coding",
			Description: "Workspace files, git diff, and interactive coding session",
			Pinned:      true,
		},
		{
			ID:          "sessions",
			Name:        "Sessions",
			Kind:        "sessions.index",
			Route:       "coding",
			Description: "Unified multi-harness conversation history and active runs",
			Pinned:      false,
		},
		{
			ID:          "notes",
			Name:        "Notes",
			Kind:        "notes.notes",
			Route:       "notes",
			Description: "Persistent workspace scratchpad and shared notebooks",
			Pinned:      false,
		},
		{
			ID:          "plugins",
			Name:        "Plugins",
			Kind:        "plugins.catalog",
			Route:       "plugins",
			Description: "Live-reloaded Chord server and browser facets",
			Pinned:      false,
		},
	}
}

func defaultToolsPolicy() ToolsPolicy {
	return ToolsPolicy{
		Read:  true,
		Write: true,
		Edit:  true,
		Bash:  true,
		MCP:   true,
	}
}

func (r *Runtime) thingsFilePath() (string, error) {
	if r == nil || strings.TrimSpace(r.dataDir) == "" {
		return "", errors.New("runtime data directory is unavailable")
	}
	return filepath.Join(r.dataDir, thingsFileName), nil
}

func (r *Runtime) toolsPolicyFilePath() (string, error) {
	if r == nil || strings.TrimSpace(r.dataDir) == "" {
		return "", errors.New("runtime data directory is unavailable")
	}
	return filepath.Join(r.dataDir, toolsPolicyFileName), nil
}

func (r *Runtime) writeThingsLocked(path string, things []WorkspaceThing) error {
	if things == nil {
		things = []WorkspaceThing{}
	}
	raw, err := json.MarshalIndent(thingsFilePayload{Things: things}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode things: %w", err)
	}
	raw = append(raw, '\n')
	if err := writeFileAtomic0600(path, raw); err != nil {
		return fmt.Errorf("write things: %w", err)
	}
	return nil
}

func (r *Runtime) readOrSeedThingsLocked() ([]WorkspaceThing, string, error) {
	path, err := r.thingsFilePath()
	if err != nil {
		return nil, "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			defaults := defaultWorkspaceThings()
			if werr := r.writeThingsLocked(path, defaults); werr != nil {
				return nil, "", werr
			}
			return defaults, path, nil
		}
		return nil, "", fmt.Errorf("read things: %w", err)
	}
	var payload thingsFilePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, "", fmt.Errorf("decode things: %w", err)
	}
	if payload.Things == nil {
		payload.Things = []WorkspaceThing{}
	}
	return payload.Things, path, nil
}

func newThingID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "thing-" + hex.EncodeToString(b[:])
	}
	return "thing-custom"
}

// ListThings returns all persisted workspace things, seeding the 5 defaults on first read.
func (r *Runtime) ListThings() ([]WorkspaceThing, error) {
	if r == nil {
		return defaultWorkspaceThings(), nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	things, _, err := r.readOrSeedThingsLocked()
	if err != nil {
		return nil, err
	}
	out := make([]WorkspaceThing, len(things))
	copy(out, things)
	return out, nil
}

// CreateThing validates and appends a new workspace thing to <dataDir>/things.json.
func (r *Runtime) CreateThing(in WorkspaceThing) (WorkspaceThing, error) {
	if r == nil {
		return WorkspaceThing{}, errors.New("runtime not initialized")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return WorkspaceThing{}, errors.New("thing name is required")
	}
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		kind = "custom.thing"
	}
	route := strings.TrimSpace(in.Route)
	if route == "" {
		route = "home"
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	things, path, err := r.readOrSeedThingsLocked()
	if err != nil {
		return WorkspaceThing{}, err
	}

	id := strings.TrimSpace(in.ID)
	if id == "" {
		id = newThingID()
	}
	for _, existing := range things {
		if existing.ID == id {
			return WorkspaceThing{}, fmt.Errorf("thing with id %q already exists", id)
		}
	}

	created := WorkspaceThing{
		ID:          id,
		Name:        name,
		Kind:        kind,
		Route:       route,
		Description: strings.TrimSpace(in.Description),
		Pinned:      in.Pinned,
	}
	things = append(things, created)
	if err := r.writeThingsLocked(path, things); err != nil {
		return WorkspaceThing{}, err
	}
	return created, nil
}

// ThingPatch describes partial updates for an existing workspace thing.
type ThingPatch struct {
	Name        *string `json:"name,omitempty"`
	Kind        *string `json:"kind,omitempty"`
	Route       *string `json:"route,omitempty"`
	Description *string `json:"description,omitempty"`
	Pinned      *bool   `json:"pinned,omitempty"`
}

// UpdateThing updates an existing workspace thing by ID and persists <dataDir>/things.json.
func (r *Runtime) UpdateThing(id string, patch ThingPatch) (WorkspaceThing, error) {
	if r == nil {
		return WorkspaceThing{}, errors.New("runtime not initialized")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return WorkspaceThing{}, errors.New("thing id is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	things, path, err := r.readOrSeedThingsLocked()
	if err != nil {
		return WorkspaceThing{}, err
	}

	idx := -1
	for i := range things {
		if things[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return WorkspaceThing{}, fmt.Errorf("thing %q not found", id)
	}

	item := things[idx]
	if patch.Name != nil {
		name := strings.TrimSpace(*patch.Name)
		if name == "" {
			return WorkspaceThing{}, errors.New("thing name cannot be empty")
		}
		item.Name = name
	}
	if patch.Kind != nil {
		kind := strings.TrimSpace(*patch.Kind)
		if kind != "" {
			item.Kind = kind
		}
	}
	if patch.Route != nil {
		route := strings.TrimSpace(*patch.Route)
		if route != "" {
			item.Route = route
		}
	}
	if patch.Description != nil {
		item.Description = strings.TrimSpace(*patch.Description)
	}
	if patch.Pinned != nil {
		item.Pinned = *patch.Pinned
	}

	things[idx] = item
	if err := r.writeThingsLocked(path, things); err != nil {
		return WorkspaceThing{}, err
	}
	return item, nil
}

// DeleteThing removes a workspace thing by ID from <dataDir>/things.json.
func (r *Runtime) DeleteThing(id string) error {
	if r == nil {
		return errors.New("runtime not initialized")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("thing id is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	things, path, err := r.readOrSeedThingsLocked()
	if err != nil {
		return err
	}

	idx := -1
	for i := range things {
		if things[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("thing %q not found", id)
	}

	things = append(things[:idx], things[idx+1:]...)
	return r.writeThingsLocked(path, things)
}

// GetToolsPolicy returns the persisted agent tool-tick policy from <dataDir>/tools_policy.json,
// falling back to all-enabled defaults when the file does not exist yet.
func (r *Runtime) GetToolsPolicy() ToolsPolicy {
	if r == nil {
		return defaultToolsPolicy()
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	path, err := r.toolsPolicyFilePath()
	if err != nil {
		return defaultToolsPolicy()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return defaultToolsPolicy()
	}
	var payload toolsPolicyFilePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return defaultToolsPolicy()
	}
	return payload.Ticks
}

// UpdateToolsPolicy atomically persists the agent tool-tick policy to <dataDir>/tools_policy.json.
func (r *Runtime) UpdateToolsPolicy(policy ToolsPolicy) (ToolsPolicy, error) {
	path, err := r.toolsPolicyFilePath()
	if err != nil {
		return ToolsPolicy{}, err
	}
	raw, err := json.MarshalIndent(toolsPolicyFilePayload{Ticks: policy}, "", "  ")
	if err != nil {
		return ToolsPolicy{}, fmt.Errorf("encode tools policy: %w", err)
	}
	raw = append(raw, '\n')

	r.mu.Lock()
	defer r.mu.Unlock()
	if err := writeFileAtomic0600(path, raw); err != nil {
		return ToolsPolicy{}, fmt.Errorf("write tools policy: %w", err)
	}
	return policy, nil
}
