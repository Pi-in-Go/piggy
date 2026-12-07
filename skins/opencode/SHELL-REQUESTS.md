# Shell API Requests for `@piggy/skin-opencode`

The Piggy Skin Shell API (`docs/skin-shell-api.md`, landed at `e6434b9`) resolved our previous requests for interactive approval/question/form docks, structured transcript fields (`kind`, `tokens`, `cost`, `retry`, `diffStats`, `diagnostics`, `childSessionId`), session mutations (`renameSession`, `archiveSession`, `deleteSession`, `compactSession`, `revertTurn`, `steerRun`), workspace git helpers, static plugin asset serving (`shell.pluginAssetUrl`), and CSP-safe `registerSkin({ css })`.

Only the following capabilities remain missing from Piggy's shell API:

## 1. Integrated PTY Terminal Stream
- **Requested API**: `shell.openTerminal(opts?: { cwd?: string }): Promise<{ id: string; wsUrl: string }>` and `shell.closeTerminal(id: string): Promise<void>` (deferred in `docs/skin-shell-api.md` §6).
- **Why**: The bottom Terminal pane (`Mod+J`) renders a placeholder until Piggy exposes a confined PTY WebSocket endpoint to web skins.
- **Blocked rows**: `ui:plugin:builtin-gui-plugins`.

## 2. Background Running Shell / Subagent Job Control
- **Requested API**: `shell.backgroundRun(runId: string): Promise<void>` and `ShellState.backgroundJobs?: Array<{ id: string; label: string; status: "running" | "done" | "failed" }>`.
- **Why**: Powers `Ctrl+B` backgrounding of long-running foreground tools and the activity chips bar above the composer.
- **Blocked rows**: `session:command:session-background`, `session:widget:activity-chips`.

## 3. Model Todo Checklist State
- **Requested API**: `ShellState.todos?: Array<{ id: string; content: string; status: "pending" | "in_progress" | "completed" }>`.
- **Why**: Powers the floating todo progress pill above the composer when the harness invokes `todowrite`.
- **Blocked rows**: `session:widget:todo-pill`.
