package fleet

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

// Harness describes a discovered pig* CLI binary on the local machine.
type Harness struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	BinaryPath   string    `json:"binaryPath"`
	Size         int64     `json:"size"`
	ModTime      time.Time `json:"modTime"`
	Description  string    `json:"description"`
	Capabilities []string  `json:"capabilities"`
	Accent       string    `json:"accent"`
}

type harnessMeta struct {
	name         string
	description  string
	capabilities []string
	accent       string
	order        int
}

var knownHarnesses = map[string]harnessMeta{
	"pig-codex": {
		name:         "Codex",
		description:  "Command center, rollouts, diffs & subagent orchestration",
		capabilities: []string{"command-center", "rollouts", "diffs", "subagents"},
		accent:       "#10b981",
		order:        1,
	},
	"pig-dsh": {
		name:         "DSH",
		description:  "AppFrame workspace with presets, goals & structured workflows",
		capabilities: []string{"presets", "goals", "workflows", "app-frame"},
		accent:       "#6366f1",
		order:        2,
	},
	"pig-codewhale": {
		name:         "CodeWhale",
		description:  "Parallel coding fleets, receipts & verifiable execution",
		capabilities: []string{"fleets", "receipts", "parallel-agents", "audit"},
		accent:       "#0ea5e9",
		order:        3,
	},
	"pig-opencode": {
		name:         "OpenCode",
		description:  "Themeable coding harness with session undo & LSP diagnostics",
		capabilities: []string{"themes", "undo", "sessions", "lsp"},
		accent:       "#f59e0b",
		order:        4,
	},
	"pig-atelier": {
		name:         "Atelier",
		description:  "Design studio & template-driven crafting harness",
		capabilities: []string{"studio", "templates", "design-systems"},
		accent:       "#ec4899",
		order:        5,
	},
	"pig-atelier-batteries": {
		name:         "Atelier Batteries",
		description:  "Full-featured Atelier bundle with batteries-included packs",
		capabilities: []string{"studio", "batteries", "templates"},
		accent:       "#db2777",
		order:        6,
	},
	"pig-hermes": {
		name:         "Hermes",
		description:  "Messaging, routing & multi-channel automation harness",
		capabilities: []string{"messaging", "routing", "automations"},
		accent:       "#8b5cf6",
		order:        7,
	},
	"pig-slate": {
		name:         "Slate",
		description:  "Minimal high-speed coding harness & scratchpad TUI",
		capabilities: []string{"minimal-tui", "fast-edit", "scratchpads"},
		accent:       "#64748b",
		order:        8,
	},
	"pig-lens": {
		name:         "Lens",
		description:  "Deep diagnostics, inspection & telemetry harness",
		capabilities: []string{"diagnostics", "inspection", "telemetry"},
		accent:       "#14b8a6",
		order:        9,
	},
	"pig-community-packs": {
		name:         "Community Packs",
		description:  "Curated community extensions, skills & workflow packs",
		capabilities: []string{"extensions", "community-skills", "packs"},
		accent:       "#f97316",
		order:        10,
	},
	"oh-my-pig": {
		name:         "Oh My PiG",
		description:  "Go port of oh-my-pi (omp) coding harness with powerline TUI",
		capabilities: []string{"omp", "powerline", "skills", "subagents"},
		accent:       "#25c99b",
		order:        11,
	},
	"oh-my-hermes-pig": {
		name:         "Oh My Hermes PiG",
		description:  "Hermes + oh-my-pi fused coding harness",
		capabilities: []string{"hermes", "omp", "automations"},
		accent:       "#8b5cf6",
		order:        12,
	},
	"pig-freehand": {
		name:         "Freehand",
		description:  "Freehand editable-transcript agent harness",
		capabilities: []string{"freehand", "transcript", "minimal"},
		accent:       "#f59e0b",
		order:        13,
	},
	"pig": {
		name:         "PiG Core",
		description:  "Core Pi-in-Go runtime with extensions, MCP & RPC modes",
		capabilities: []string{"core-runtime", "extensions", "mcp", "rpc"},
		accent:       "#e11d48",
		order:        14,
	},
}

var versionedBinaryRe = regexp.MustCompile(`^pig-\d+\.\d+`)

// DefaultBinDirs returns the default binary search directories for pig* harnesses.
func DefaultBinDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	return []string{filepath.Join(home, ".local", "bin")}
}

// DiscoverHarnesses scans binDirs (or ~/.local/bin when empty) for installed pig* binaries.
// Versioned backups (e.g. pig-0.9.0), .bak/.prev files, and piggy itself are excluded.
func DiscoverHarnesses(binDirs ...string) []Harness {
	if len(binDirs) == 0 {
		binDirs = DefaultBinDirs()
	}

	seen := make(map[string]struct{})
	var out []Harness

	for _, dir := range binDirs {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			id := normalizeHarnessID(name)
			if !isHarnessBinaryName(name, id) {
				continue
			}
			if _, dup := seen[id]; dup {
				continue
			}

			fullPath := filepath.Join(dir, name)
			info, err := os.Stat(fullPath)
			if err != nil || info.IsDir() {
				continue
			}
			if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
				continue
			}

			seen[id] = struct{}{}
			out = append(out, buildHarness(id, fullPath, info))
		}
	}

	sort.Slice(out, func(i, j int) bool {
		oi, oki := harnessOrder(out[i].ID)
		oj, okj := harnessOrder(out[j].ID)
		if oki && okj {
			return oi < oj
		}
		if oki != okj {
			return oki
		}
		return out[i].ID < out[j].ID
	})

	return out
}

// ResolveHarness looks up an installed harness by ID from the allowed binDirs.
func ResolveHarness(id string, binDirs ...string) (Harness, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Harness{}, false
	}
	for _, h := range DiscoverHarnesses(binDirs...) {
		if h.ID == id {
			return h, true
		}
	}
	return Harness{}, false
}

func normalizeHarnessID(name string) string {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".exe") {
		return name[:len(name)-4]
	}
	return name
}

func isHarnessBinaryName(rawName, id string) bool {
	lower := strings.ToLower(rawName)
	for _, badSuffix := range []string{".bak", ".prev", ".tmp", ".orig", ".old", ".disabled", "~"} {
		if strings.HasSuffix(lower, badSuffix) {
			return false
		}
	}
	// Include pig, pig-*, and oh-my-*-pig harnesses; exclude piggy itself and daemons like pigstyd-green.
	isPig := id == "pig" || strings.HasPrefix(id, "pig-")
	isOhMy := strings.HasPrefix(id, "oh-my-") && strings.HasSuffix(id, "-pig")
	if !isPig && !isOhMy {
		return false
	}
	if versionedBinaryRe.MatchString(id) {
		return false
	}
	return true
}

func harnessOrder(id string) (int, bool) {
	meta, ok := knownHarnesses[id]
	return meta.order, ok
}

func buildHarness(id, fullPath string, info os.FileInfo) Harness {
	if meta, ok := knownHarnesses[id]; ok {
		caps := make([]string, len(meta.capabilities))
		copy(caps, meta.capabilities)
		return Harness{
			ID:           id,
			Name:         meta.name,
			BinaryPath:   fullPath,
			Size:         info.Size(),
			ModTime:      info.ModTime().UTC(),
			Description:  meta.description,
			Capabilities: caps,
			Accent:       meta.accent,
		}
	}

	display := strings.TrimPrefix(id, "pig-")
	parts := strings.Split(display, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return Harness{
		ID:           id,
		Name:         strings.Join(parts, " "),
		BinaryPath:   fullPath,
		Size:         info.Size(),
		ModTime:      info.ModTime().UTC(),
		Description:  "Installed PiG harness binary",
		Capabilities: []string{"cli", "json-stream"},
		Accent:       "#64748b",
	}
}
