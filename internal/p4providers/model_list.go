package p4providers

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Pi-in-Go/piggy/internal/providers"
)

// ListedModel is a model listed in the model picker with pre-folded search words
// and a stable key across providers.
// Upstream: apps/p4/plugins/providers/model-list.ts:18-25.
type ListedModel struct {
	Key           int
	Provider      ProviderID
	ProviderLabel string
	Info          ModelInfo
	NameWords     []string
	IDWords       []string
}

// ModelGroup is one model provider's models as the picker lists them, sorted by name.
// Upstream: apps/p4/plugins/providers/model-list.ts:31-36.
type ModelGroup struct {
	Provider      ProviderID
	ProviderLabel string
	ProviderWords []string
	Models        []ListedModel
}

// SearchWords folds text with NFKD, drops combining marks, lowercases, and splits
// into runs of Unicode letters and digits.
// Upstream: apps/p4/plugins/providers/search.ts:64-72.
func SearchWords(text string) []string {
	return providers.SearchWords(text)
}

// ProviderWords folds both the provider's own name and its pi-ai provider name,
// deduplicating words in order.
// Upstream: apps/p4/plugins/providers/search.ts:25-28.
func ProviderWords(name, providerName string) []string {
	if name == providerName {
		return SearchWords(name)
	}
	seen := make(map[string]bool)
	var out []string
	for _, w := range SearchWords(name) {
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	for _, w := range SearchWords(providerName) {
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

// FilteredRows filters `rows` by `query` (NFKD word-prefix across provider names,
// model name, or model id), omitting providers with no matching models.
// Upstream: apps/p4/plugins/providers/search.ts:10-22.
func FilteredRows(rows []ProviderRows, query string) []ProviderRows {
	words := SearchWords(query)
	if len(words) == 0 {
		out := make([]ProviderRows, len(rows))
		copy(out, rows)
		return out
	}
	var result []ProviderRows
	for _, row := range rows {
		pWords := ProviderWords(row.Name, row.ProviderName)
		var matched []ModelInfo
		for _, m := range row.Models {
			if providers.Matches(words, pWords, SearchWords(m.Name), SearchWords(string(m.Model))) {
				matched = append(matched, m)
			}
		}
		if len(matched) > 0 {
			result = append(result, ProviderRows{
				Provider:     row.Provider,
				Name:         row.Name,
				ProviderName: row.ProviderName,
				Models:       matched,
			})
		}
	}
	return result
}

// ListedProviders converts `rows` (nearest last) into ModelGroups in rows' order,
// sorting each group's models by name (then id), pre-folding search words once,
// and omitting providers with no models.
// Upstream: apps/p4/plugins/providers/model-list.ts:43-63.
func ListedProviders(rows []ProviderRows) []ModelGroup {
	groups := make([]ModelGroup, 0, len(rows))
	key := 0
	for _, row := range rows {
		if len(row.Models) == 0 {
			continue
		}
		sorted := make([]ModelInfo, len(row.Models))
		copy(sorted, row.Models)
		slices.SortFunc(sorted, func(a, b ModelInfo) int {
			if a.Name != b.Name {
				return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
			}
			return strings.Compare(string(a.Model), string(b.Model))
		})
		// Ensure exact case ties fall back cleanly like JS localeCompare.
		slices.SortStableFunc(sorted, func(a, b ModelInfo) int {
			la, lb := strings.ToLower(a.Name), strings.ToLower(b.Name)
			if la != lb {
				return strings.Compare(la, lb)
			}
			if a.Name != b.Name {
				return strings.Compare(a.Name, b.Name)
			}
			return strings.Compare(string(a.Model), string(b.Model))
		})
		models := make([]ListedModel, len(sorted))
		for i, info := range sorted {
			models[i] = ListedModel{
				Key:           key,
				Provider:      row.Provider,
				ProviderLabel: row.Name,
				Info:          info,
				NameWords:     SearchWords(info.Name),
				IDWords:       SearchWords(string(info.Model)),
			}
			key++
		}
		groups = append(groups, ModelGroup{
			Provider:      row.Provider,
			ProviderLabel: row.Name,
			ProviderWords: ProviderWords(row.Name, row.ProviderName),
			Models:        models,
		})
	}
	return groups
}

// GroupedModels orders `listed` (which comes nearest last) with:
// 1. `current` (provider in use) first
// 2. recently chosen providers (most recent first)
// 3. unused providers nearest first (reversed `listed` order).
// Upstream: apps/p4/plugins/providers/model-list.ts:74-89.
func GroupedModels(listed []ModelGroup, recent map[ProviderID]float64, current ProviderID) []ModelGroup {
	out := make([]ModelGroup, len(listed))
	for i := range listed {
		out[i] = listed[len(listed)-1-i]
	}
	score := func(g ModelGroup) float64 {
		if current != "" && g.Provider == current {
			return math.Inf(1)
		}
		if ts, ok := recent[g.Provider]; ok {
			return ts
		}
		return math.Inf(-1)
	}
	slices.SortStableFunc(out, func(a, b ModelGroup) int {
		x, y := score(a), score(b)
		if x == y {
			return 0
		}
		if y > x {
			return 1
		}
		return -1
	})
	return out
}

// RankedModels returns models in `groups` matching `typed` (already folded by SearchWords),
// ordered by rank (0: name starts word-by-word with last word prefix, 1: all words in name,
// 2: at least one word in provider, 3: id match) and preserving group/model order within each rank.
// Does NOT re-fold model names or IDs during search.
// Upstream: apps/p4/plugins/providers/model-list.ts:98-118.
func RankedModels(groups []ModelGroup, typed []string) []ListedModel {
	lastTyped := len(typed) - 1
	nameStarts := func(name []string) bool {
		if len(typed) == 0 {
			return true
		}
		for at, word := range typed {
			if at >= len(name) {
				return false
			}
			if at == lastTyped {
				if !strings.HasPrefix(name[at], word) {
					return false
				}
			} else if name[at] != word {
				return false
			}
		}
		return true
	}
	allNameWords := func(name []string) bool {
		for _, word := range typed {
			if !providers.StartsOne(word, name) {
				return false
			}
		}
		return true
	}
	anyProviderWord := func(providerWords []string) bool {
		for _, word := range typed {
			if providers.StartsOne(word, providerWords) {
				return true
			}
		}
		return false
	}

	var ranks [4][]ListedModel
	for _, group := range groups {
		for _, model := range group.Models {
			if !providers.Matches(typed, group.ProviderWords, model.NameWords, model.IDWords) {
				continue
			}
			rank := 3
			if nameStarts(model.NameWords) {
				rank = 0
			} else if allNameWords(model.NameWords) {
				rank = 1
			} else if anyProviderWord(group.ProviderWords) {
				rank = 2
			}
			ranks[rank] = append(ranks[rank], model)
		}
	}
	total := len(ranks[0]) + len(ranks[1]) + len(ranks[2]) + len(ranks[3])
	out := make([]ListedModel, 0, total)
	for i := range ranks {
		out = append(out, ranks[i]...)
	}
	return out
}

// RecentStorageKey is the storage key for recent provider choices (`pi.providers.recent-providers`).
// Upstream: apps/p4/plugins/providers/model-list.ts:124.
var RecentStorageKey = PluginID("recent-providers")

// RecentStorage abstracts browser localStorage for recent provider tracking.
type RecentStorage interface {
	GetItem(key string) (string, bool)
	SetItem(key, value string) error
}

// RecentProviders reads when a model of each provider was last chosen on this device.
// Broken JSON or non-numeric entries are ignored.
// Upstream: apps/p4/plugins/providers/model-list.ts:136-151.
func RecentProviders(store RecentStorage) map[ProviderID]float64 {
	recent := make(map[ProviderID]float64)
	if store == nil {
		return recent
	}
	raw, ok := store.GetItem(RecentStorageKey)
	if !ok || raw == "" {
		return recent
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil || parsed == nil {
		return recent
	}
	for k, v := range parsed {
		if n, ok := v.(float64); ok && !math.IsNaN(n) && !math.IsInf(n, 0) {
			recent[ProviderID(k)] = n
		}
	}
	return recent
}

// UsedProvider records that a model of `provider` was chosen at `now()` (defaults to UnixMilli).
// Storage errors are ignored.
// Upstream: apps/p4/plugins/providers/model-list.ts:154-162.
func UsedProvider(store RecentStorage, provider ProviderID, now ...func() int64) {
	if store == nil {
		return
	}
	nowFn := func() int64 { return time.Now().UnixMilli() }
	if len(now) > 0 && now[0] != nil {
		nowFn = now[0]
	}
	recent := RecentProviders(store)
	recent[provider] = float64(nowFn())
	b, err := json.Marshal(recent)
	if err != nil {
		return
	}
	_ = store.SetItem(RecentStorageKey, string(b))
}
