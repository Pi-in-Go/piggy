# Piggy Stock UI Parity & Shell API Handover

- **Scope**: Owns `internal/` (except `internal/server/skin_*_e2e_test.go`), `cmd/`, `docs/`, `examples/`. Never edit `skins/` or commit/push. No inline `style=` in markup; nothing invented or inert.
- **Upstream reference**: Run the full 19-plugin upstream `apps/p4` from the upstream checkout via the local startup script (see local handover notes for paths). Seed populated sessions via `testServer({ plugins: [PROBE] })` + `TranscriptProbe` (`probe.say` as `Owner`, `probe.stream`, plus tool calls via `AssistantEntry`/`ToolResultEntry`), authenticate via `localStorage["p4.sign-in"]`, wait for `article` hydration.
- **Piggy isolated run**: Build `./cmd/piggy`, place a fake `pig` binary under `<isolatedRoot>/home/.local/bin/pig` emitting PiG JSON-mode events (`thinking_delta`, `tool_execution_start`/`end`, `text_delta`, `turn_end`), start `piggy server --isolated-root <dir> --cwd <ws> --port <p>`, seed via `POST /api/durable/conversations` + `POST /api/chat/stream`.
- **Captures & matching**: Capture dark/light × `1440×900` and `390×844` in the capture directory using CSP-safe `adoptedStyleSheets` to equalize system sans/mono fonts across both apps. Compare pixel diff % (masking top-left brand `80×64`) and DOM element deltas matched by `(tag, role, text)` choosing closest `y`.
- **Current baseline (R10 matched-font, dark includes PiG's own brand palette `#101c1a`/`#25c99b` from `6f0761a` which is owner-decided and stays — do not count dark palette pixels as a defect)**:
  - `coding_populated`: light `10.35%` (1440), `16.40%` (390); dark (PiG palette) `16.40%` (1440), `29.66%` (390); `avg|dy|` `17.2px` (1440), `10.4px` (390).
  - `coding_empty`: `3.73%` (1440, `avg|dy| 2.7px`), `6.67%` (390).
  - `admin_populated`: `8.52%–13.31%` (deliberate multi-tab `PaneLayout` extension from `76d0ff8`/`9233e13`).
- **Inventory status (`docs/parity/inventory/`)**:
  - `plugin-chrome-layout.jsonl`: 9 ported, 15 partial, 40 missing, 2 n/a.
  - `plugin-coding.jsonl`: 6 ported, 6 partial, 46 missing, 1 n/a.
  - `plugin-transcript.jsonl`: 11 ported, 14 partial, 26 missing, 1 n/a.
  - **Honesty rule**: Mark a row `ported` only when a user can see and use it end to end (live + reload where persisted), with test or DOM/screenshot evidence.
- **Open work (priority order)**:
  1. Give upstream's populated fixture the same two tool calls (`edit` + `bash`) as Piggy and re-measure `avg|dy|` (currently 17.2px on desktop because upstream's fixture lacked tools).
  2. Close remaining vertical rhythm deltas to `< 8px` on desktop and phone.
  3. Port next high-value rows in `plugin-chrome-layout` (40 missing), `plugin-coding` (46 missing), `plugin-transcript` (26 missing), then `things-web` and `native-shells`.
- **Unbackable skin requests**: Shipped PiG harnesses emit no `context_usage`, subagent/skill/websearch/todo/background-job events, or uncached-input/decode-only timings; no multipart upload, MCP toggle, worktree, permission-preset, or scheduler server APIs; CSP `'wasm-unsafe-eval'` is an owner decision.
- **Traps**:
  - Never overwrite `#101c1a`/`#25c99b` dark brand tokens (`6f0761a`).
  - Delete upstream `node_modules/` and `dist/` immediately after captures (disk is tight, ~3.5 GB free).
  - Durable `EntryDraft.Data` requires plain `[]any`/`map[string]any`, not typed Go struct slices (`DurableToolCallView`).
  - esbuild minifies unexported local variable names in the served base bundle; assert on exported/DOM markers or run the JS unit test directly.
  - Local checks: `gofmt -l`, `GOWORK=off GOFLAGS=-p=2 go vet ./...`, `GOOS=windows go vet ./...`, `go test -count=1 ./...` at root and in `cmd/piggy-desktop` (never `-race` locally).
