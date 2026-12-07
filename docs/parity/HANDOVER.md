# Piggy Stock UI Parity & Shell API Handover

- **Scope**: Owns `internal/` (except `internal/server/skin_*_e2e_test.go`), `cmd/`, `docs/`, `examples/`. Never edit `skins/` or commit/push. No inline `style=` in markup; nothing invented or inert.
- **Equal-fixture harness**: Both upstream `apps/p4` (`openPage` + `TranscriptProbe` via `probe.say`, `probe.call` for `edit` diff + `bash` output, `probe.stream` with thinking + heading/list/code/table) and Piggy (`--isolated-root`, fake `pig` emitting PiG JSON events, `POST /api/durable/conversations` + `POST /api/chat/stream` with `durableConversationId`) now render the identical turn in dark/light × `1440×900` and `390×844` with equalized system sans/mono fonts via CSP-safe `adoptedStyleSheets`.
- **Equal-fixture measurements (dark includes PiG's owner-decided `#101c1a`/`#25c99b` palette; palette pixels are not defects)**:
  - `1440×900` baseline → after: light pixel diff `16.54%` → `15.55%`, dark (PiG palette) `41.75%` → `41.42%`, matched `37` → `41`, `avg|dy|` `13.5px` → `5.6px` (target `<8px` met), `avg|dh|` `4.8px` → `3.5px`.
  - `390×844` baseline → after: light pixel diff `31.34%` → `29.29%`, dark (PiG palette) `45.18%` → `39.45%`, matched `33` → `37`, `avg|dy|` `42.7px` → `7.4px` (target `<8px` met), `avg|dh|` `15.2px` → `3.0px`.
- **Ported in this pass**:
  - Upstream CSS rhythm & typography (`16px/24px` prose, `15px/22.5px` inline code, `14px/20px` code blocks, `744px` reading column, `288px` rail, `82px` composer box).
  - Upstream settled activity ticker (`Used N tools`, `N failed`, chevron, running auto-open) and `CallRow` cards (`12px` indent, mono words + right status word in `--err` on failure, `Arguments`/`Output` captions, colored unified diff for `edit`).
  - Responsive `390px` rules (phone topbar place button, session header `☰` rail button + gear, `28px` gutters, `44px` touch targets, single-row composer pickers).
  - Session rail inline pin (`POST .../pin`), inline rename (`PATCH`), two-step delete (`DELETE`), prompt history recall (`ArrowUp`/`ArrowDown`), long-paste chips (`>10` lines), long-quote chips (`>200` chars/`>3` lines), user message quote blocks, send-refusal draft restore + `role="alert"` notice.
- **Inventory (`docs/parity/inventory/`)**:
  - `plugin-chrome-layout.jsonl`: 15 ported (+6), 12 partial, 37 missing, 2 n/a.
  - `plugin-coding.jsonl`: 12 ported (+6), 2 partial, 44 missing, 1 n/a.
  - `plugin-transcript.jsonl`: 20 ported (+9), 9 partial, 22 missing, 1 n/a.
- **Next open work**:
  1. Port remaining `plugin-transcript` rows (virtual list windowing, queued/compacting/run-failed live rows, image grid, codemode script card).
  2. Port remaining `plugin-coding` & `plugin-chrome-layout` rows (Phone PlacesSheet/ViewSheet, ProjectScreen/NewProject, SettingsScreen sections, AdminTree live hierarchy).
- **Traps & checks**:
  - Never overwrite `#101c1a`/`#25c99b` dark brand tokens; never use inline `style="..."` in HTML strings (CSP drops it).
  - Delete upstream `node_modules/` and `dist/` immediately after captures.
  - Local checks: `gofmt -l internal cmd`, `GOWORK=off GOFLAGS=-p=2 go vet ./...`, `GOOS=windows go vet ./...`, `GOWORK=off GOFLAGS=-p=2 go test -count=1 ./...` at root and in `cmd/piggy-desktop`, and `grep -c 'style="' internal/runtime/plugins_p4.go internal/runtime/web_entry.go` = `0`.
