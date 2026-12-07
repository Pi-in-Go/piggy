# Shell API Requests for `@piggy/skin-opencode`

The Piggy Skin Shell API (`docs/skin-shell-api.md`, landed through `fec4918`) provides interactive approval/question/form docks, structured transcript fields (`kind`, `tokens`, `cost`, `durationMs`, `retry`, `diffStats`, `diagnostics`, `startedAt`/`endedAt`, `childSessionId`), session mutations (`pinSession`, `renameSession`, `archiveSession`, `deleteSession`, `compactSession`, `revertTurn`, `steerRun`), workspace git helpers, static plugin asset serving (`shell.pluginAssetUrl`), CSP-safe `registerSkin({ css })`, and integrated PTY terminals (`openTerminal`, `resizeTerminal`, `closeTerminal`, `listTerminals`, `TerminalInfo.shell`).

## A. Host Shell Bug Fix (High Priority)

### 1. `missingHarness` Banner Race on Initial Boot
- **File & functions**: `internal/runtime/web_entry.go` — `boot()` (`:4008`), `refreshData()` (`:1946–2004`), `syncWebScripts()` (`:1878`), `registerSkin()` (`:1438–1456`), and `resolveSkinHarness()` (`:1364–1374`).
- **Observed order**: On page load with `localStorage["piggy.skin"] = "opencode.app"`, `refreshData()` runs first (`:4008`). Inside `refreshData()`, `resolveSkinHarness(activeSkinObj, harnesses)` (`:1961`) runs **before** `syncWebScripts(rt.webScripts)` (`:2003`) has loaded `@piggy/skin-opencode` — so `skins.get("opencode.app")` is `undefined` at `:1959`. When `syncWebScripts` then executes the plugin and calls `registerSkin()` (`:1446`), if `/api/fleet` has not yet updated `state.harnesses` (or if `registerSkin` runs during initial plugin load before `setState({ harnesses })` commits), `resolveSkinHarness(rec, state.harnesses)` sets `state.missingHarness = "pig-opencode"`, rendering the yellow `"Skin requests harness \"pig-opencode\" (not installed). Using \"pig\"."` banner (`:3575`) even though `GET /api/fleet` returns `pig-opencode`.
- **Expected fix**: Re-run `resolveSkinHarness` **after** `await syncWebScripts(rt.webScripts)` in `refreshData()` (using the freshly fetched `harnesses`), and/or do not set `missingHarness` inside `registerSkin()` while `state.harnesses.length === 0` (initial boot before `/api/fleet` resolves).

## B. Owner Decision (CSP)

### 2. CSP `'wasm-unsafe-eval'` for Upstream WASM Terminal (`ghostty-web`)
- **Requested directive**: Add `'wasm-unsafe-eval'` to `script-src` in Piggy/Chord's `Content-Security-Policy` header if upstream's `ghostty-web` (`ghostty-vt.wasm`) is desired instead of pure-JS `@xterm/xterm@6.0.0`.
- **Why**: Upstream `opencode-v2.4.3` uses `ghostty-web`, which requires `WebAssembly.compile`/`WebAssembly.instantiate`. Currently `@piggy/skin-opencode` runs real `@xterm/xterm@6.0.0` + `addon-fit` + `addon-webgl` with 0 CSP violations.

## C. Session Header & Composer Missing Shell Data (Confirmed Absent in `docs/skin-shell-api.md`)

- **Context usage pill (`2k`)** (`session:widget:context-pill`): Confirmed in `docs/skin-shell-api.md` §8 (`:252, :257`) that `ShellState.contextUsage?: { used: number; window: number }` exists in the type, but shipped PiG harnesses emit **no** `context_usage` / `message_end.contextUsage` event yet. Request: emit `context_usage` from PiG harnesses so `ShellState.contextUsage` is populated.
- **Agent selector chip (`build`)** (`composer:widget:agent-chip`): Confirmed absent from `docs/skin-shell-api.md` — no `ShellState.agents` or `shell.setAgent` exists. Request: `ShellState.agents?: Array<{ id: string; name: string; color?: string }>`, `ShellState.activeAgent?: string`, and `shell.setAgent(agentId: string): Promise<void>`.

## D. 24 Inventory Rows Blocked on Shell API (One Line Each)

1. `composer:widget:attachments-and-uploads`: `shell.uploadAttachment(file: File): Promise<{ id: string; path: string; mime: string }>` + `attachments` option on `shell.sendPrompt`.
2. `shell:widget:upload-toast-host`: `shell.uploadAttachment` progress callback `onProgress?: (pct: number) => void`.
3. `screens:widget:new-session-dropzone`: `shell.uploadAttachment` support on draft/new-session composer before session creation.
4. `composer:widget:quote-comments-and-context`: `contextSnippets?: Array<{ path: string; startLine?: number; endLine?: number; text: string }>` option on `shell.sendPrompt`.
5. `session:widget:timeline-text-quote`: `quote?: { messageId: string; text: string }` option on `shell.sendPrompt`.
6. `session:command:context-add-selection`: `shell.getSelectedFileRange?()` or passing line-range context snippets into `shell.sendPrompt`.
7. `composer:command:connect-and-reload-slash`: `shell.connectProvider(id: string, apiKey: string): Promise<void>` and `shell.reloadServer(): Promise<void>`.
8. `session:widget:todo-pill`: `ShellState.todos?: Array<{ id: string; content: string; status: "pending" | "in_progress" | "completed" }>`.
9. `session:widget:activity-chips`: `ShellState.backgroundJobs?: Array<{ id: string; label: string; kind: "shell" | "subagent"; status: "running" | "done" | "failed" }>`.
10. `session:command:session-background`: `shell.backgroundRun(runId: string): Promise<void>`.
11. `session:transcript-entry:assistant-events-group`: `ChatMessage.kind = "events"` with `events?: Array<{ id: string; label: string; status: string }>` on `ShellState.messages`.
12. `session:widget:subagent-bar`: `ShellState.parentSessionId?: string` and `ShellState.subagentStatus?: { agent: string; state: "running" | "done" | "error" }`.
13. `session:transcript-entry:assistant-subagent-group`: `ChatMessage.subagentCalls?: Array<{ id: string; agent: string; childSessionId: string; status: string }>`.
14. `session:tool-card:tool-subagent`: `ToolCallItem.childSessionId` populated on live/saved subagent calls + `shell.openChildSession(childId: string): Promise<void>`.
15. `session:tool-card:tool-skill`: `ToolCallItem.skillName?: string` (or `kind: "skill"`) when a harness loads a skill.
16. `session:transcript-entry:user-shell-message`: `shell.runShellCommand(cmd: string, opts?: { cwd?: string }): Promise<void>` appending a `kind: "shell"` user message without invoking the LLM.
17. `session:transcript-entry:compaction-queued`: `ShellState.compactionState?: "queued" | "running" | "idle"`.
18. `session:dock:websearch-dock`: `PendingRequest.kind = "websearch"` with `providers?: Array<{ id: string; name: string }>` and `shell.respondWebSearch(id, providerId)`.
19. `session:command:session-fork`: `shell.forkSession(sessionId: string, entryId?: string): Promise<DurableConversation | null>` (distinct from `revertTurn` which rewinds in place).
20. `session:command:session-export`: `shell.exportSession(sessionId: string, format: "markdown" | "json"): Promise<string>`.
21. `session:command:mcp-and-autoaccept`: `ShellState.mcpServers?: Array<{ id: string; name: string; connected: boolean }>`, `shell.toggleMcpServer(id, enabled)`, and `shell.setAutoApprove(enabled: boolean)`.
22. `settings:screen:settings-projects`: `shell.listProjects(): Promise<Array<{ id: string; path: string; name: string }>>` and `shell.updateProject(id, patch)`.
23. `settings:screen:settings-workspaces`: `shell.listWorktrees(cwd?: string)`, `shell.createWorktree(opts)`, `shell.removeWorktree(path)`.
24. `settings:screen:settings-notifications`: `shell.getNotificationPrefs()` / `shell.setNotificationPrefs(prefs)` persisted on server.
