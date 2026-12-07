# Shell API Requests for `@piggy/skin-opencode`

The following capabilities are required from Piggy's shell API to reach full parity with OpenCode v2.4.3 without working around the shell in the page.

## 1. Interactive Permission, Question & MCP Elicitation Stream
- **Requested API**: `ShellState.pendingRequests?: Array<PermissionRequest | QuestionForm | ElicitationForm>`, `shell.replyPermission(id: string, choice: "once" | "always" | "reject"): Promise<void>`, `shell.replyForm(id: string, values: Record<string, unknown>): Promise<void>`, `shell.cancelForm(id: string): Promise<void>`.
- **Why**: OpenCode replaces the composer with `SessionPermissionDock`, `SessionQuestionDock`, and `SessionElicitationDock` during mid-turn interactive prompts. Piggy's `ShellState` currently exposes `messages` and `streaming` without structured mid-turn approval/form requests.
- **Blocked rows**: `session:dock:permission-dock`, `session:dock:question-dock`, `session:dock:elicitation-dock`, `session:dock:websearch-dock`, `protocol:endpoint-group:permissions-and-forms`.

## 2. Structured Transcript Entry Types & Tool Metadata
- **Requested API**: Extend `ChatMessage` with optional `kind?: "user" | "assistant" | "shell" | "notice" | "compaction" | "error" | "retry"`, `tokens?: { input: number; output: number; cacheRead?: number }`, `cost?: number`, `retry?: { attempt: number; nextAt: string; message: string }`, and extend `toolCalls` items with `metadata?: Record<string, unknown>`, `diagnostics?: Array<{ file: string; line: number; message: string; severity: string }>`, and `childSessionId?: string`.
- **Why**: Enables exact rendering of session retry countdowns, quota/error cards, subagent child-session links, LSP diagnostics on edit/write cards, and compaction/notice rows from real harness data.
- **Blocked rows**: `session:transcript-entry:session-error-row`, `session:transcript-entry:session-retry-row`, `session:transcript-entry:compaction-queued`, `session:tool-card:tool-subagent`, `session:tool-card:tool-execute`, `session:widget:todo-pill`, `session:widget:activity-chips`.

## 3. Session Mutation Actions (Archive, Delete, Revert/Undo, Compact, Steer/Queue, Background)
- **Requested API**: `shell.archiveSession(id: string): Promise<void>`, `shell.deleteSession(id: string): Promise<void>`, `shell.compactSession(id: string): Promise<void>`, `shell.revertTurn(id: string, entryId: string): Promise<void>`, `shell.backgroundRun(runId: string): Promise<void>`, `shell.steerRun(runId: string, prompt: string, mode: "steer" | "queue"): Promise<void>`.
- **Why**: Powers Home session archive/delete, `/undo`, `/redo`, `/compact`, `Ctrl+B` backgrounding, and mid-turn steering/queueing directly against the harness.
- **Blocked rows**: `session:command:session-undo-redo`, `session:command:session-compact`, `session:command:session-background`, `composer:ux:submit-steer-queue`.

## 4. Integrated PTY Terminal Stream
- **Requested API**: `shell.openTerminal(opts?: { cwd?: string }): Promise<{ id: string; wsUrl: string }>` and `shell.closeTerminal(id: string): Promise<void>`.
- **Why**: The bottom Terminal pane (`Mod+J`) renders a placeholder until Piggy exposes a PTY WebSocket endpoint to web skins.
- **Blocked rows**: `ui:plugin:builtin-gui-plugins`, `protocol:endpoint-group:pty-shell-jobs-mcp-plugins-skills`.

## 5. Static Plugin Asset Serving (Fonts) & CSP-Safe Skin Stylesheets
- **Requested API**:
  1. Serve static files from `<pluginDir>/assets/` at `/plugins/<pluginName>/assets/*` so SIL OFL 1.1 fonts (`Inter.ttf`, `OpenMono-*.woff2`) can be bundled and loaded via `@font-face`.
  2. In `internal/runtime/web_entry.go`, adopt `skin.css` via `document.adoptedStyleSheets` (or attach the page CSP `nonce`) so `registerSkin({ css })` is not blocked by `style-src`.
- **Why**: Currently `@piggy/skin-opencode` mitigates CSP via `document.adoptedStyleSheets` in `web.ts` and falls back to system fonts when `Inter`/`OpenMono` are not installed locally.
- **Blocked rows**: `ui:tokens:typography-and-fonts`.
