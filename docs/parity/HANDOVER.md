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
- **R3 Things primitives & backed Coding/Transcript rows**:
  - Ported shared Things primitives in `internal/runtime/web_entry.go` (`openSheetFrame`, `createNotAvailable`/`createNoView`, `createRenameField`, `createActionError`) and switched session settings, rail rename/delete/NewSession, Things inspector Add/errors, transcript denied/missing, and Admin no-view fallback to them.
  - Wired backed Coding rail rows (`rail-level`, `rail-level-row`, `sheet-make`) and backed Transcript rows (`sender-line`, `codemode`, `entry`, `queued` via `POST /api/chat/steer`, `run-failed`). Remaining unbacked Coding/Transcript rows stay `missing` due to no Chord Things/Selection/Workspace/Permission server endpoints.
  - Added `TestStockUIPrimitivesAndActionsEndToEnd` in `internal/server/plugins_e2e_test.go`.
- **Inventory (`docs/parity/inventory/`)**:
  - `things-web.jsonl`: 13 ported, 8 partial, 77 missing.
  - `plugin-things.jsonl`: 1 ported, 6 partial, 107 missing, 1 n/a.
  - `plugin-transcript.jsonl`: 35 ported, 3 partial, 13 missing, 1 n/a.
  - `plugin-coding.jsonl`: 34 ported, 0 partial, 24 missing, 1 n/a.
  - `plugin-chrome-layout.jsonl`: 27 ported, 5 partial, 32 missing, 2 n/a.
- **Next lanes**:
  - `things-web.jsonl` (82 missing, 9 partial): `NotAvailable` call sites, `FoldedRows`, `ManageDialog` (requires Things server contracts).
  - `native-shells.jsonl` (38 missing, 8 partial): `piHost` webview bridge protocol, `--safe-area-inset-*`, macOS/Windows native chrome.
- **R4 Skin Shell API Matrix (merged from `skins/{hermes,dsh,opencode}/SHELL-REQUESTS.md`)**:

| Requested API | Skins & rows unblocked | Group | Backing / PiG Core Request |
| :--- | :--- | :--- | :--- |
| `missingHarness` boot race fix | OpenCode (host bug) | Group 1 (fixed) | `web_entry.go` `harnessesLoaded` + post-`syncWebScripts` `desiredSkinId` & `computeThinkingState` |
| `uploadAttachment` (file references) + `sendPrompt({attachments, contextSnippets, quote})` | DSH (2), OpenCode (6) = 8 (image-vision rows remain Group 3) | Group 2 (implemented) | `POST /api/attachments`, `POST /api/chat/stream` prompt enrichment (registered IDs only) |
| `listWorktrees` / `createWorktree` / `removeWorktree` | Hermes (1), OpenCode (1) = 2 | Group 2 (implemented) | `GET/POST/DELETE /api/workspace/worktrees` |
| `createFile` / `renameFile` / `deleteFile` | Hermes (1) | Group 2 (implemented) | `POST /api/workspace/file/{create,rename,delete}` (path-jailed) |
| `forkSession` / `exportSession` | OpenCode (2), DSH (1) = 3 | Group 1 (implemented) | `POST /api/durable/conversations/:id/fork`, `GET .../export` |
| `listProjects` / `selectProject` / `removeProject` | OpenCode (1) | Group 1 (implemented) | `GET/DELETE /api/workspace/recent`, `POST /api/workspace/select` |
| `loadingSession`, `sessionStartedAt`, `parentSessionId` | Hermes (2), OpenCode (1) = 3 | Group 1 (implemented) | `selectDurableConversation` / `selectSession` in `web_entry.go` |
| `runShellCommand` | OpenCode (1) | Group 2 (implemented) | `POST /api/chat/shell` (loopback-only unless `--allow-remote-terminal`) |
| `connectProvider` / `reloadServer` | OpenCode (1) | Group 1 (implemented) | `POST /api/secrets`, `POST /api/plugins/apply` |
| Image attachments (multimodal vision), `getNotificationPrefs`, `submitFeedback` | Hermes (1), DSH (1), OpenCode (1) = 3 | Group 3 (PiG core / inert removed) | PiG CLI multimodal image input flag/stdin; feedback & notification prefs removed until consumer exists |
| `contextUsage` / `contextBreakdown` | Hermes (1), DSH (1), OpenCode (1) = 3 | Group 3 (PiG core) | Emit `context_usage` `{used, window, breakdown?: {system, tools, messages}}` on turn/message end |
| `decodeMs` / TPS / `cacheHitRate` | Hermes (1), DSH (2) = 3 | Group 3 (PiG core) | Emit `message_end.decodeMs` (int ms from first output token to message end) |
| `subagents` / `childSessionId` / `subagentCalls` | Hermes (3), OpenCode (3) = 6 | Group 3 (PiG core) | Emit `tool_execution_start/end.childSessionId` and `subagent_status` `{id, agent, childSessionId, state}` |
| `todos` projection | DSH (1), OpenCode (1) = 2 | Group 3 (PiG core) | Emit `todos_update` `{todos: [{id, content, status}]}` on todo tool mutation |
| `agents` / `setAgent` / `permissionPreset` / `planMode` / `approvalMode` | DSH (3), Hermes (2), OpenCode (1) = 6 | Group 3 (PiG core) | Accept `--permission-preset`, `--plan-mode`, `--agent` flags & list agents in CLI `--list-agents` |
| `mcpServers` / `skills` / `tool-skill` | Hermes (2), DSH (1), OpenCode (2) = 5 | Group 3 (PiG core) | Expose MCP/skills catalog from harness CLI and `tool_execution_start.skillName` |
| `compactionState` (`queued`/`running`/`idle`) | OpenCode (1) | Group 3 (PiG core) | Emit distinct `compaction_start` and `compaction_end` NDJSON events |
| `backgroundJobs` / `backgroundRun` / `assistant-events-group` / `websearch` dock | DSH (1), OpenCode (4) = 5 | Group 3 (PiG core) | Emit `background_job`, `assistant_event`, and `websearch_request` NDJSON events |
| Schedules, Remote QR, Plugin Market, Quota, System Resources, Live Logs, Folder Dialog, Inline Edit Rewind | Hermes (4), DSH (7) = 11 | Group 3 (deferred / PiG core or desktop) | Requires scheduler daemon, remote pairing service, marketplace backend, or native OS dialog |
- **Traps & checks**: Never overwrite `#101c1a`/`#25c99b`; delete upstream `node_modules/` and `dist/` after captures; check load `<40`; `gofmt -l internal cmd`, `go vet ./...`, `GOOS=windows go vet ./...`, `go test -count=1 ./...` (root & `cmd/piggy-desktop`), `grep -c 'style="'` = `0`.
- **Security hardening (review 3)**:
  - `wrapAPIHostGuard` (`internal/server/shell_api.go`) now wraps **all** routes with Host DNS-rebinding checks, foreign-`Origin` refusal, explicit same-origin `Origin` on WebSocket upgrades (`/chord`, `/api/terminals/*/ws`), and remote sign-in auth for all data/action routes (`/api/*` except `/api/health` and `/api/signin`, `/_chord/owner`, `/_chord/pair*`, `/chord`, non-asset `/plugins/*`), while keeping browser-navigated/tag-loaded shell & static assets public (`/`, `/index.html`, `/classic`, `/p4`, `/p4/*`, `/_chord/web/*`, `/plugins/<name>/assets/*`, `/tokens.css`, `/fonts/inter/*`, `/logo.png`, `/_p4/sign-in/*`, `/_p4/signed-in`, `/_p4/sign-out`). Chord proxy only rewrites `Origin` after same-origin verification.
  - `/api/health` returns `{"ok":true}` only to non-loopback peers; `/api/runtime` redacts `ownerLink` for non-loopback peers.
  - `/_p4/sign-in/*` caps request bodies at 8 KiB (`413`) and rate-limits `POST /_p4/sign-in/owner/` per remote IP (`429`).
  - `POST /api/workspace/git/discard` uses `os.Root` + `cleanRelWorkspacePath`/`isDotGitSegment` + `verifyNoDotGitAfterSymlinks`; `git diff` and `git log` pass `--no-ext-diff --no-textconv`.
  - Documented `--allow-remote` semantics, signed-in owner scope vs `--allow-remote-terminal`, 400-day bearer token transport, and local reverse-proxy warning in `docs/skin-shell-api.md` §7.
- **Remote browser sign-in client (review 3, round 3)**:
  - `web_entry.go` attaches `localStorage["p4.sign-in"]` as `Authorization: Bearer` only to same-origin requests (`isSameOriginURL`), covers `apiFetch`, `/api/chat/stream`, `/api/attachments`, session export, and built-in plugins (`plugins_p4.go`, `plugins_extras.go`, `plugins_p4_ops.go`, `plugins_p4_workspace.go`), defers plugin facet drain until remote auth is verified, and redirects to `/_p4/sign-in/owner/` on `401` (preserving return path).
  - Added `piggy owner-link` CLI subcommand (`internal/cli/cli.go`) and fixed `POST /_p4/sign-out` revocation via `SignInsController.Revoke`.
  - Verified end-to-end in headless Chromium over LAN IP (`internal/server/testdata/remote_browser_e2e.mjs`).
- **Sign-out revocation, CSP & UI control (review 3, round 4)**:
  - Bound remote terminals, pending terminal tickets, and remote `/api/chat/stream` runs to their `SignInId` via `SignInLinks`; sign-out or session expiry closes that sign-in's terminals/WebSockets, invalidates its tickets, and cancels its in-progress runs without affecting loopback work (`TestRemoteSignOutClosesTerminalsInvalidatesTicketsAndCancelsRuns`).
  - Unknown terminal IDs on `/api/terminals/*/ws` return `401` (preventing ID probing); `RunOwnerLink` uses `base.ExistingDataDir`.
  - Sign-in HTML pages send strict nonce CSP (`default-src 'none'; script-src 'nonce-…'; style-src 'self'; font-src 'self'; connect-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'`), `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store` (`TestSignInPageSecurityHeaders`).
  - Added Sign out button to built-in chrome bar for non-loopback pages (`plugins_p4.go`), exercised in `remote_browser_e2e.mjs`; documented loopback trust model + Windows data-dir note in `docs/skin-shell-api.md` §7.
- **R5 Stock UI Parity (Coding projects contract + Chrome/Layout primitives)**:
  - Server contracts (`internal/runtime/coding_projects.go`, `internal/server/coding_projects.go`, `internal/runtime/parity_contracts.go`, `internal/server/parity_contracts.go`): `p4.coding.coding` + `p4.coding.project` kinds in `*things.World`, starter Coding pass, guarded `/api/coding/projects`, `/api/coding/projects/:id`, `/api/coding/active-sessions`, `/api/coding/read-at` (requires existing non-deleted conversation, clamps `answeredAt` to `now` per `things/marks.ts:55-61` & `transcript/mark-read.ts:9-20`), `/api/things/managed`, `/api/things/locate` (non-oracle `*things.World.Locate`), `/api/control/plugins`. Project bounds (`MaxCodingProjects=200` serialized under `r.projectMu`, `name<=200`, `folder<=4096`, `model<=200`, `machine<=200`); symlinks resolved via `filepath.EvalSymlinks` before remote confinement & `os.OpenRoot`; `POST /api/durable/conversations` strictly refuses outside-workspace explicit `cwd` (403) instead of silently falling back.
  - UI ported: Coding rail `Active` + `Projects` (`rail-active.tsx:24`, `mark-read.ts:13`, `new-project.tsx:19`, `project-screen.tsx:20-55`), Things inspector `Show things from above` / `FromLabel` / `Hidden` fold (`what-is-here.tsx:37`, `from-label.tsx:14-30`, `folded-rows.tsx:52`), Admin `ControlPlugins` `Restart needed` / `Failing now` / `Discovery problems` / `NotAvailable` (`admin/plugins-tab.tsx:26-128`), Chrome remote `Sign out` refusal mapping (`chrome/sign-out.ts:11`), pure n-ary `PaneNode` + per-person LRU `GridStore` (`layout/tree.ts:44`, `grid-store.ts:28`), and phone Admin collapsible sections (`things/settings-view.tsx:76-95,216`) switching to `PaneChips` + swipe only when a tab is explicitly opened (`admin/admin-app.tsx:143-166`).
  - Measurements: dark `admin_populated` 1440px `87.72%` is PiG dark teal vs `#161616` (`11.21%` palette-equalised, light `10.47%`); phone `admin_populated` 390px dropped to `13.91%` light / `62.87%` dark with collapsible sections (down from `16.26%`/`82.17%`).
  - Verified `bun internal/server/testdata/remote_browser_e2e.mjs` (`CONSOLE_ERRORS: []`, `FAILED_REQUESTS: []`) and `TestStockUIPrimitivesAndActionsEndToEnd` (incl. fake harness CWD proof, real symlink retargeting, strict CWD 403, read-at 404 & future-clamp, Locate ready/denied/400/401).
