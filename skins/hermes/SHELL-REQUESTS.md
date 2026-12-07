# Shell API Requests for `@piggy/skin-hermes`

Items previously requested for interactive approvals/clarify/forms, session mutations/steer, git review helpers, static plugin assets, and CSP-safe skin stylesheets were shipped in Piggy's shell API (`docs/skin-shell-api.md`) and are now adopted by this skin.

The following requests remain open:

## 1. Integrated PTY Terminal WebSocket
- **Requested API**: `shell.openTerminal(opts?: { cwd?: string }): Promise<{ id: string; wsUrl: string }>` and `shell.closeTerminal(id: string): Promise<void>`.
- **Status**: Designed in `docs/skin-shell-api.md` §6 (`POST /api/terminal`, `GET /api/terminal/<id>/ws`, `DELETE /api/terminal/<id>`), not yet built.
- **Why**: The bottom Terminal deck currently renders a read-only mirror because Piggy's server does not yet expose the PTY WebSocket endpoint.
- **Blocked rows**: `workspace-panes:terminal:xterm`, `workspace-panes:terminal:tabs`, `workspace-panes:terminal:context-menu`.

## 2. Subagent, Context-Usage, and Token/TPS Telemetry
- **Requested API**: `ShellState.contextUsage?: { total: number; limit: number; breakdown: Record<string, number> }`, `ShellState.subagents?: SubagentRun[]`, `ShellState.telemetry?: { tps?: number; cacheHitRate?: number }`.
- **Why**: Per-message `tokens` and `cost` are now available on `ChatMessage`, but session-level context-window breakdown, live subagent spawn trees, and TPS/cache hit-rate telemetry are not yet exposed on `ShellState`.
- **Blocked rows**: `shell:statusbar:context-usage`, `shell:statusbar:cache-tps`, `shell:statusbar:agents`, `composer:status-stack:subagents`, `overlays:agents:spawn-tree`.

## 3. Server-Backed Session Pinning
- **Requested API**: `shell.pinSession(id: string, pinned: boolean): Promise<void>` and `SessionInfo.pinned?: boolean` / `DurableConversation.pinned?: boolean`.
- **Why**: Upstream shows a `PINNED` section above `SESSIONS` synced across windows; Piggy's shell API does not yet expose a pin mutation or pinned field, so the skin omits the `PINNED` group until backed.
- **Blocked rows**: `sidebar:sessions:pinned`.
