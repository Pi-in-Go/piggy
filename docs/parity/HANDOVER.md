# Piggy Stock UI Parity & Shell API Handover

- **Scope**: Owns `internal/` (except `internal/server/skin_*_e2e_test.go`), `cmd/`, `docs/`, `examples/`. Never edit `skins/` or commit/push. No inline `style=` in markup; nothing invented or inert.
- **Equal-fixture + matched-font harness**: Upstream prose resolves to Elanor's `Mallos Serif` (`--semantic-font-family-prose`); R2 captures equalize `--semantic-font-family-{ui,prose,heading,code}` via CSP-safe `adoptedStyleSheets` across all 10 views.
- **R2 matched-font measurements (dark includes PiG's `#101c1a`/`#25c99b` palette)**:
  - `coding_populated`: `1440×900` dark `41.41%`, light `15.58%` (matched `41`, `avg|dy| 5.6px`); `390×844` dark `39.29%`, light `29.20%` (matched `37`, `avg|dy| 7.4px`).
  - `coding_empty`: dark `32.80%` (1440), `26.07%` (390).
  - `admin_populated`: light `10.47%` (1440), `12.07%` (390); dark `87.72%` (1440), `55.66%` (390).
- **R2 review cleanup**:
  - Wired real `loading` (`piggy:session-loading`), `missing` (HTTP 404), and `denied` (HTTP 401/403) states via `apiFetch` `err.status`, browser-verified.
  - Removed inert `compacting`, invented `Retry` button, non-upstream 80-line tool output toggle (full scrollable snippet matches `rows/call-row.tsx:78-91`), and non-upstream shortcuts modal/bindings (`?`, `/`, `Ctrl/Cmd+B`, `Ctrl/Cmd+Shift+O`).
  - Mobile drawer keeps only Elanor `Drawer.Root` focus behaviour (focus into drawer on open, return to trigger on close, `Escape` closes).
- **Inventory (`docs/parity/inventory/`)**:
  - `plugin-transcript.jsonl`: 30 ported, 5 partial, 16 missing, 1 n/a.
  - `plugin-coding.jsonl`: 19 ported, 0 partial, 39 missing, 1 n/a.
  - `plugin-chrome-layout.jsonl`: 20 ported, 8 partial, 36 missing, 2 n/a.
- **Next lanes (scoped, not started)**:
  - `things-web.jsonl` (89 missing, 9 partial): `SheetFrame`, `NotAvailable`/`NoView`, `RenameField`, `ActionError`, `FoldedRows`, `ManageDialog`.
  - `native-shells.jsonl` (38 missing, 8 partial): `piHost` webview bridge protocol, `--safe-area-inset-*`, macOS/Windows native chrome.
- **Traps & checks**: Never overwrite `#101c1a`/`#25c99b`; delete upstream `node_modules/` and `dist/` after captures; check load `<40`; `gofmt -l internal cmd`, `go vet ./...`, `GOOS=windows go vet ./...`, `go test -count=1 ./...` (root & `cmd/piggy-desktop`), `grep -c 'style="'` = `0`.
