package p4providers

import (
	"slices"
	"testing"
)

func testModel(id, name string) ModelInfo {
	return ModelInfo{
		Model:         ModelID(id),
		Name:          name,
		Reasoning:     false,
		ContextWindow: 1000,
	}
}

func testRows(provider, name, providerName string, models ...ModelInfo) ProviderRows {
	return ProviderRows{
		Provider:     ProviderID(provider),
		Name:         name,
		ProviderName: providerName,
		Models:       models,
	}
}

var sampleRows = []ProviderRows{
	testRows("a", "Anthropic", "Anthropic", testModel("sonnet-5", "Claude Sonnet 5"), testModel("opus-4-1", "Claude Opus 4.1")),
	testRows("m", "Mistral", "Mistral", testModel("large", "Mistral Large")),
	testRows("e", "Empty", "Empty"),
	testRows("o", "OpenAI", "OpenAI", testModel("gpt-5", "GPT-5")),
	testRows("r", "OpenRouter", "OpenRouter", testModel("claude-opus", "Anthropic: Claude Opus")),
}

// Ports apps/p4/plugins/providers/test/model-list.test.ts.
func TestModelList(t *testing.T) {
	listed := ListedProviders(sampleRows)

	t.Run("lists providers in rows order sorted by name, omitting empty", func(t *testing.T) {
		if len(listed) != 4 {
			t.Fatalf("len(listed) = %d, want 4", len(listed))
		}
		if listed[0].ProviderLabel != "Anthropic" ||
			listed[0].Models[0].Info.Name != "Claude Opus 4.1" ||
			listed[0].Models[1].Info.Name != "Claude Sonnet 5" {
			t.Fatalf("unexpected first group: %+v", listed[0])
		}
		if listed[3].ProviderLabel != "OpenRouter" || !slices.Equal(listed[3].ProviderWords, []string{"openrouter"}) {
			t.Fatalf("unexpected OpenRouter group: %+v", listed[3])
		}
	})

	t.Run("folds words once and keeps two accounts of one provider apart", func(t *testing.T) {
		opus := listed[0].Models[0]
		if !slices.Equal(opus.NameWords, SearchWords("Claude Opus 4.1")) {
			t.Fatalf("NameWords = %v", opus.NameWords)
		}
		if !slices.Equal(opus.IDWords, SearchWords("opus-4-1")) {
			t.Fatalf("IDWords = %v", opus.IDWords)
		}
		withSecond := append(slices.Clone(sampleRows), testRows("a2", "Personal Anthropic", "Anthropic", sampleRows[0].Models...))
		listed2 := ListedProviders(withSecond)
		last := listed2[len(listed2)-1]
		if last.ProviderLabel != "Personal Anthropic" {
			t.Fatalf("last.ProviderLabel = %q", last.ProviderLabel)
		}
		if !slices.Equal(last.ProviderWords, []string{"personal", "anthropic"}) {
			t.Fatalf("last.ProviderWords = %v", last.ProviderWords)
		}
		seenKeys := map[int]bool{}
		for _, g := range listed2 {
			for _, m := range g.Models {
				if seenKeys[m.Key] {
					t.Fatalf("duplicate key %d", m.Key)
				}
				seenKeys[m.Key] = true
			}
		}
	})

	t.Run("GroupedModels puts current first, then recent descending, then nearest first", func(t *testing.T) {
		recent := map[ProviderID]float64{"o": 20}
		grouped := GroupedModels(listed, recent, "m")
		got := []ProviderID{grouped[0].Provider, grouped[1].Provider, grouped[2].Provider, grouped[3].Provider}
		want := []ProviderID{"m", "o", "r", "a"}
		if !slices.Equal(got, want) {
			t.Fatalf("grouped = %v, want %v", got, want)
		}

		recent2 := map[ProviderID]float64{"a": 30, "o": 20, "r": 10}
		grouped2 := GroupedModels(listed, recent2, "")
		got2 := []ProviderID{grouped2[0].Provider, grouped2[1].Provider, grouped2[2].Provider, grouped2[3].Provider}
		want2 := []ProviderID{"a", "o", "r", "m"}
		if !slices.Equal(got2, want2) {
			t.Fatalf("grouped2 = %v, want %v", got2, want2)
		}
	})

	t.Run("RankedModels matches words at start and ranks accurately", func(t *testing.T) {
		groups := GroupedModels(listed, nil, "a")
		rankIDs := func(q string) []ModelID {
			res := RankedModels(groups, SearchWords(q))
			out := make([]ModelID, len(res))
			for i, m := range res {
				out[i] = m.Info.Model
			}
			return out
		}
		if got := rankIDs("opus 4"); !slices.Equal(got, []ModelID{"opus-4-1"}) {
			t.Fatalf("opus 4 = %v", got)
		}
		if got := rankIDs("pus"); len(got) != 0 {
			t.Fatalf("pus = %v, want empty", got)
		}
		if got := rankIDs("openrouter"); !slices.Equal(got, []ModelID{"claude-opus"}) {
			t.Fatalf("openrouter = %v", got)
		}
		if got := rankIDs("claude"); !slices.Equal(got, []ModelID{"opus-4-1", "sonnet-5", "claude-opus"}) {
			t.Fatalf("claude = %v", got)
		}
		// Even with OpenRouter first, Anthropic models starting with "claude" rank ahead.
		groupsOR := GroupedModels(listed, nil, "r")
		resOR := RankedModels(groupsOR, SearchWords("claude"))
		gotOR := []ModelID{resOR[0].Info.Model, resOR[1].Info.Model, resOR[2].Info.Model}
		if !slices.Equal(gotOR, []ModelID{"opus-4-1", "sonnet-5", "claude-opus"}) {
			t.Fatalf("claude (OR first) = %v", gotOR)
		}
		if got := rankIDs("anthropic"); !slices.Equal(got, []ModelID{"claude-opus", "opus-4-1", "sonnet-5"}) {
			t.Fatalf("anthropic = %v", got)
		}
		if got := rankIDs("large"); !slices.Equal(got, []ModelID{"large"}) {
			t.Fatalf("large = %v", got)
		}
		if got := rankIDs("SÖNNET"); !slices.Equal(got, []ModelID{"sonnet-5"}) {
			t.Fatalf("SÖNNET = %v", got)
		}
	})

	t.Run("RecentProviders and UsedProvider tolerate broken storage", func(t *testing.T) {
		store := &memRecentStorage{data: map[string]string{}}
		if len(RecentProviders(store)) != 0 {
			t.Fatalf("expected empty recent map")
		}
		UsedProvider(store, "o", func() int64 { return 12345 })
		rec := RecentProviders(store)
		if rec["o"] != 12345 {
			t.Fatalf("rec[o] = %v, want 12345", rec["o"])
		}
		store.data[RecentStorageKey] = "{not json"
		if len(RecentProviders(store)) != 0 {
			t.Fatalf("broken json should yield empty map")
		}
		store.data[RecentStorageKey] = `{"o":5,"broken":"x"}`
		rec2 := RecentProviders(store)
		if len(rec2) != 1 || rec2["o"] != 5 {
			t.Fatalf("rec2 = %v, want {o:5}", rec2)
		}
	})
}

type memRecentStorage struct {
	data map[string]string
}

func (m *memRecentStorage) GetItem(k string) (string, bool) {
	v, ok := m.data[k]
	return v, ok
}

func (m *memRecentStorage) SetItem(k, v string) error {
	m.data[k] = v
	return nil
}

// Ports apps/p4/plugins/providers/test/model-offer.test.ts.
func TestModelOffer(t *testing.T) {
	empty := testRows("empty", "Empty", "Empty")
	anthropic := testRows("anthropic", "Anthropic", "Anthropic", testModel("opus", "Opus"))

	if got := CheckModelOffer([]ProviderRows{}, nil); got != OfferNone {
		t.Fatalf("empty nil = %q, want none", got)
	}
	if got := CheckModelOffer([]ProviderRows{empty}, nil); got != OfferNone {
		t.Fatalf("empty-models nil = %q, want none", got)
	}
	if got := CheckModelOffer([]ProviderRows{empty, anthropic}, nil); got != OfferOffered {
		t.Fatalf("with model nil = %q, want offered", got)
	}

	choice := &ModelChoice{Provider: "anthropic", Model: "opus"}
	if got := CheckModelOffer([]ProviderRows{anthropic}, choice); got != OfferOffered {
		t.Fatalf("offered = %q", got)
	}
	sonnetOnly := testRows("anthropic", "Anthropic", "Anthropic", testModel("sonnet", "Sonnet"))
	if got := CheckModelOffer([]ProviderRows{sonnetOnly}, choice); got != OfferGone {
		t.Fatalf("gone = %q", got)
	}
	if got := CheckModelOffer([]ProviderRows{}, choice); got != OfferGone {
		t.Fatalf("empty gone = %q", got)
	}
}

func TestFilteredRowsUsesBothProviderNames(t *testing.T) {
	rows := []ProviderRows{
		testRows("p1", "Personal Radius", "Radius", testModel("r1", "R1")),
	}
	if got := FilteredRows(rows, "personal"); len(got) != 1 || len(got[0].Models) != 1 {
		t.Fatalf("personal query failed: %+v", got)
	}
	if got := FilteredRows(rows, "radius"); len(got) != 1 || len(got[0].Models) != 1 {
		t.Fatalf("radius query failed: %+v", got)
	}
	if got := FilteredRows(rows, "other"); len(got) != 0 {
		t.Fatalf("other query should match none: %+v", got)
	}
}

type fakeFocusEnv struct {
	active       string
	nonCollapsed bool
	microtasks   []func()
	announced    []string
}

func (f *fakeFocusEnv) ActiveElement() string          { return f.active }
func (f *fakeFocusEnv) HasNonCollapsedSelection() bool { return f.nonCollapsed }
func (f *fakeFocusEnv) ScheduleMicrotask(fn func())    { f.microtasks = append(f.microtasks, fn) }
func (f *fakeFocusEnv) Announce(text string, _ bool)   { f.announced = append(f.announced, text) }

func TestReturnFocusController(t *testing.T) {
	env := &fakeFocusEnv{active: "body"}
	calls := 0
	ctrl := NewReturnFocusController(func() { calls++ }, true, env)
	if !ctrl.HasFinalFocus() {
		t.Fatalf("expected HasFinalFocus=true")
	}

	ctrl.Closed(CloseReasonItemPress)
	ctrl.Closed(CloseReasonEscapeKey)
	ctrl.Closed(CloseReasonTriggerPress)
	ctrl.Closed(CloseReasonTabKey)
	ctrl.Closed(CloseReasonOutsidePress)
	if len(env.microtasks) != 3 {
		t.Fatalf("scheduled microtasks = %d, want 3", len(env.microtasks))
	}
	for _, fn := range env.microtasks {
		fn()
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3", calls)
	}

	// FinalFocus when active is body and collapsed -> calls returnFocus, returns false.
	if ctrl.FinalFocus() {
		t.Fatalf("FinalFocus should always return false")
	}
	if calls != 4 {
		t.Fatalf("calls after FinalFocus(body) = %d, want 4", calls)
	}
	// Non-collapsed selection -> does not steal focus.
	env.nonCollapsed = true
	ctrl.FinalFocus()
	if calls != 4 {
		t.Fatalf("calls with non-collapsed selection = %d, want 4", calls)
	}
	// Popup focus -> returns focus.
	env.active = "popup"
	ctrl.FinalFocus()
	if calls != 5 {
		t.Fatalf("calls with popup focus = %d, want 5", calls)
	}
	// Other control focus -> keeps focus there.
	env.active = "other-input"
	ctrl.FinalFocus()
	if calls != 5 {
		t.Fatalf("calls with other-input = %d, want 5", calls)
	}

	ctrl.Picked("Model: Opus (Anthropic)")
	if !slices.Equal(env.announced, []string{"Model: Opus (Anthropic)"}) {
		t.Fatalf("announced = %v", env.announced)
	}
}
