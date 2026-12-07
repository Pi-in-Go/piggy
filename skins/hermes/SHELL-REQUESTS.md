# Shell API Requests for `@piggy/skin-hermes`

Items previously requested for interactive approvals/clarify/forms, session mutations/steer, git review helpers, static plugin assets, CSP-safe skin stylesheets, server-backed session pinning (`pinSession`), integrated PTY terminal WebSocket (`openTerminal`/`listTerminals`/`resizeTerminal`/`closeTerminal`), `TerminalInfo.shell`, and per-tool-call `startedAt`/`endedAt` were shipped in Piggy's shell API (`docs/skin-shell-api.md`) and are now adopted by this skin.

The following request remains open:

## 1. Subagent, Context-Usage, and Token/TPS Telemetry
- **Requested API**: `ShellState.contextUsage?: { used: number; window: number; breakdown?: Record<string, number> }`, `ShellState.subagents?: SubagentRun[]`, `ShellState.telemetry?: { tps?: number; cacheHitRate?: number }`.
- **Why**: Per-message `tokens`, `cost`, and `durationMs` are available on `ChatMessage`, but session-level context-window usage events, live subagent spawn trees, and TPS/cache hit-rate telemetry are not yet emitted by Piggy harnesses.
- **Blocked rows**: `shell:statusbar:context-usage`, `shell:statusbar:cache-tps`, `shell:statusbar:agents`, `composer:status-stack:subagents`, `overlays:agents:spawn-tree`.

## 2. Session Timer, Worktree Picker, and Image Attachments
- **Requested API**: `ShellState.sessionStartedAt?: string` (upstream `use-statusbar-items.tsx:760-767`), `shell.openFolderDialog()` / `shell.createWorktree()` (upstream `actions.ts:194-198`), image attachment upload on `shell.sendPrompt()` (`composer:input:paste-image`), and `ShellState.loadingSession?: boolean` (`chat-transcript:state:loading-session`).
- **Why**: These upstream controls require backend/shell backing and are intentionally left unrendered or omitted rather than faked.

## 3. Transcript Media/Directives, File Mutations, and Live Logs
- **Requested API**: `shell.createFile` / `shell.renameFile` / `shell.deleteFile` (upstream `workspace-panes:files:actions`, `app/right-sidebar/files-pane.tsx`); `shell.getLogs()` / SSE log stream (upstream `shell:layout:logs-pane`, `overlays:command-center:system`); `shell.getSkills()` / `shell.getMcpServers()` (upstream `pages:capabilities:skills`, `pages:capabilities:connectors-mcp`); `shell.editMessageRewind()` (`chat-transcript:entry:user-edit-inline`); `ShellState.approvalMode` (`settings:tab:safety`, `shell:statusbar:approval-mode`); `ShellState.systemResources` (`shell:statusbar:system-resources`).
- **Why**: Skin controls are only wired to existing Piggy shell APIs; these surfaces stay unrendered or partial until the shell exposes them.
