# Shell API Requests for `@piggy/skin-hermes`

The following capabilities are required to reach full parity with Hermes Desktop without working around Piggy's shell API in the page.

## 1. Interactive Approval & Clarify Prompt Stream
- **Requested API**: `shell.getPendingApprovals(): PendingApproval[]`, `shell.respondApproval(id: string, choice: "once" | "session" | "always" | "deny", reason?: string): Promise<void>`, `shell.respondClarify(id: string, answer: unknown): Promise<void>` plus `ShellState.pendingApprovals`.
- **Why**: Piggy's `ShellState` currently exposes `messages` and `streaming`, but not live mid-turn tool approval requests or clarify prompts.
- **Blocked rows**: `chat-transcript:tool:approval-stack`, `chat-transcript:tool:clarify`, `protocol:ws:prompts-approval-clarify`, `shell:prompts:mid-turn-modals`.

## 2. Integrated PTY Terminal WebSocket
- **Requested API**: `shell.openTerminal(opts?: { cwd?: string }): Promise<{ id: string; wsUrl: string }>` and `shell.closeTerminal(id: string): Promise<void>`.
- **Why**: The bottom Terminal deck currently renders a read-only placeholder because Piggy's server does not expose a PTY stream endpoint to web skins.
- **Blocked rows**: `workspace-panes:terminal:xterm`, `workspace-panes:terminal:tabs`, `workspace-panes:terminal:context-menu`.

## 3. Session Mutation Actions (Rename, Pin, Archive, Delete, Export, Mid-turn Steer)
- **Requested API**: `shell.renameSession(id, title)`, `shell.archiveSession(id)`, `shell.deleteSession(id)`, `shell.steerRun(runId, text, mode: "steer" | "interrupt")`.
- **Why**: Currently pin state is stored locally in `localStorage` and follow-up prompts are queued client-side; server-side session lifecycle and mid-turn steering are not exposed on `PiggyShell`.
- **Blocked rows**: `sidebar:sessions:row`, `sidebar:sessions:pinned`, `composer:control:send-stop-steer`, `composer:control:queue-panel`, `protocol:ws:session-lifecycle`.

## 4. Subagent, Context-Usage, and Token/TPS Telemetry
- **Requested API**: `ShellState.contextUsage?: { total: number; limit: number; breakdown: Record<string, number> }`, `ShellState.subagents?: SubagentRun[]`, `ShellState.telemetry?: { tps?: number; cacheHitRate?: number }`.
- **Why**: Statusbar telemetry meters, Agents overlay, and Composer status stack subagent rows require structured runtime metrics from the harness.
- **Blocked rows**: `shell:statusbar:context-usage`, `shell:statusbar:cache-tps`, `shell:statusbar:agents`, `composer:status-stack:subagents`, `overlays:agents:spawn-tree`.

## 5. Git Stage / Unstage / Revert / Commit Helpers on `PiggyShell`
- **Requested API**: `shell.gitStage(paths)`, `shell.gitUnstage(paths)`, `shell.gitDiscard(paths)`, `shell.gitCommit(message)` (wrapping Piggy's existing `/api/workspace/git/*` routes with state refresh).
- **Why**: The Review pane displays `shellState.gitDiff`, and exposing typed helpers avoids duplicating server route contracts inside skins.
- **Blocked rows**: `workspace-panes:review:git-actions`.

## 6. CSP-Safe Skin Stylesheet Injection (`applyActiveSkinVisuals`)
- **Requested API**: In `internal/runtime/web_entry.go`, `applyActiveSkinVisuals()` creates an inline `<style id="piggy-skin-stylesheet">` without a CSP `nonce`, which is blocked by Chord's `style-src` CSP header. Either copy the page script's `nonce` onto `styleEl.nonce` or adopt `new CSSStyleSheet()` via `document.adoptedStyleSheets`.
- **Why**: Without a nonce or `adoptedStyleSheets`, `registerSkin({ css })` rules are silently ignored by the browser under Piggy's default CSP.
- **Blocked rows**: All visual skin stylesheet rules (currently mitigated in `@piggy/skin-hermes` via `document.adoptedStyleSheets`).
