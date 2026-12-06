package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const providersConfigFileName = "providers.json"

// ProviderSlot configures the provider, model, and thinking level for a named role.
type ProviderSlot struct {
	Role     string `json:"role"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Thinking string `json:"thinking"`
}

// ProvidersConfig is persisted to <dataDir>/providers.json (mode 0600).
type ProvidersConfig struct {
	DefaultModel    string         `json:"defaultModel"`
	DefaultHarness  string         `json:"defaultHarness"`
	DefaultThinking string         `json:"defaultThinking"`
	Slots           []ProviderSlot `json:"slots"`
}

var defaultProviderSlotRoles = []string{"coding", "planning", "review", "fast"}

var validThinkingLevels = map[string]bool{
	"off":     true,
	"minimal": true,
	"low":     true,
	"medium":  true,
	"high":    true,
	"xhigh":   true,
}

func defaultProvidersConfig() ProvidersConfig {
	slots := make([]ProviderSlot, 0, len(defaultProviderSlotRoles))
	for _, role := range defaultProviderSlotRoles {
		thinking := "medium"
		if role == "fast" {
			thinking = "low"
		}
		slots = append(slots, ProviderSlot{
			Role:     role,
			Provider: "",
			Model:    "",
			Thinking: thinking,
		})
	}
	return ProvidersConfig{
		DefaultModel:    "",
		DefaultHarness:  "pi",
		DefaultThinking: "medium",
		Slots:           slots,
	}
}

func normalizeThinking(raw, fallback string) (string, error) {
	t := strings.ToLower(strings.TrimSpace(raw))
	if t == "" {
		if fallback != "" {
			return fallback, nil
		}
		return "medium", nil
	}
	if !validThinkingLevels[t] {
		return "", fmt.Errorf("invalid thinking level %q: must be one of off|minimal|low|medium|high|xhigh", raw)
	}
	return t, nil
}

func normalizeProvidersConfig(in ProvidersConfig) (ProvidersConfig, error) {
	def := defaultProvidersConfig()
	out := ProvidersConfig{
		DefaultModel:   strings.TrimSpace(in.DefaultModel),
		DefaultHarness: strings.TrimSpace(in.DefaultHarness),
	}
	if out.DefaultHarness == "" {
		out.DefaultHarness = def.DefaultHarness
	}
	thinking, err := normalizeThinking(in.DefaultThinking, def.DefaultThinking)
	if err != nil {
		return ProvidersConfig{}, err
	}
	out.DefaultThinking = thinking

	byRole := make(map[string]ProviderSlot, len(defaultProviderSlotRoles)+len(in.Slots))
	order := make([]string, 0, len(defaultProviderSlotRoles)+len(in.Slots))
	for _, s := range def.Slots {
		byRole[s.Role] = s
		order = append(order, s.Role)
	}

	for _, slot := range in.Slots {
		role := strings.ToLower(strings.TrimSpace(slot.Role))
		if role == "" {
			return ProvidersConfig{}, errors.New("provider slot role is required")
		}
		slotFallback := out.DefaultThinking
		if existing, ok := byRole[role]; ok && existing.Thinking != "" {
			slotFallback = existing.Thinking
		}
		slotThinking, err := normalizeThinking(slot.Thinking, slotFallback)
		if err != nil {
			return ProvidersConfig{}, fmt.Errorf("slot %q: %w", role, err)
		}
		if _, exists := byRole[role]; !exists {
			order = append(order, role)
		}
		byRole[role] = ProviderSlot{
			Role:     role,
			Provider: strings.TrimSpace(slot.Provider),
			Model:    strings.TrimSpace(slot.Model),
			Thinking: slotThinking,
		}
	}

	out.Slots = make([]ProviderSlot, 0, len(order))
	for _, role := range order {
		out.Slots = append(out.Slots, byRole[role])
	}
	return out, nil
}

func (r *Runtime) providersConfigPath() (string, error) {
	if r == nil || strings.TrimSpace(r.dataDir) == "" {
		return "", errors.New("runtime data directory is unavailable")
	}
	return filepath.Join(r.dataDir, providersConfigFileName), nil
}

func (r *Runtime) readProvidersConfigLocked() ProvidersConfig {
	path, err := r.providersConfigPath()
	if err != nil {
		return defaultProvidersConfig()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return defaultProvidersConfig()
	}
	var cfg ProvidersConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return defaultProvidersConfig()
	}
	normalized, err := normalizeProvidersConfig(cfg)
	if err != nil {
		return defaultProvidersConfig()
	}
	return normalized
}

// GetProvidersConfig returns the persisted provider & model slot configuration,
// falling back to sensible defaults if providers.json does not exist yet.
func (r *Runtime) GetProvidersConfig() ProvidersConfig {
	if r == nil {
		return defaultProvidersConfig()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.readProvidersConfigLocked()
}

// UpdateProvidersConfig validates and atomically persists provider configuration to <dataDir>/providers.json (mode 0600).
func (r *Runtime) UpdateProvidersConfig(cfg ProvidersConfig) (ProvidersConfig, error) {
	path, err := r.providersConfigPath()
	if err != nil {
		return ProvidersConfig{}, err
	}
	normalized, err := normalizeProvidersConfig(cfg)
	if err != nil {
		return ProvidersConfig{}, err
	}
	raw, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return ProvidersConfig{}, fmt.Errorf("encode providers config: %w", err)
	}
	raw = append(raw, '\n')

	r.mu.Lock()
	defer r.mu.Unlock()
	if err := writeFileAtomic0600(path, raw); err != nil {
		return ProvidersConfig{}, fmt.Errorf("write providers config: %w", err)
	}
	return normalized, nil
}
