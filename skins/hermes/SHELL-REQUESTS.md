# Shell API Requests for `@piggy/skin-hermes`

Items previously requested for interactive approvals/clarify/forms, session mutations/steer, git review helpers, static plugin assets, CSP-safe skin stylesheets, server-backed session pinning (`pinSession`), and integrated PTY terminal WebSocket (`openTerminal`/`listTerminals`/`resizeTerminal`/`closeTerminal`) were shipped in Piggy's shell API (`docs/skin-shell-api.md`) and are now adopted by this skin.

The following request remains open:

## 1. Subagent, Context-Usage, and Token/TPS Telemetry
- **Requested API**: `ShellState.contextUsage?: { used: number; window: number; breakdown?: Record<string, number> }`, `ShellState.subagents?: SubagentRun[]`, `ShellState.telemetry?: { tps?: number; cacheHitRate?: number }`.
- **Why**: Per-message `tokens`, `cost`, and `durationMs` are available on `ChatMessage`, but session-level context-window usage events, live subagent spawn trees, and TPS/cache hit-rate telemetry are not yet emitted by Piggy harnesses.
- **Blocked rows**: `shell:statusbar:context-usage`, `shell:statusbar:cache-tps`, `shell:statusbar:agents`, `composer:status-stack:subagents`, `overlays:agents:spawn-tree`.

## 2. Shell Name on `TerminalInfo`
- **Requested API**: `TerminalInfo.shell?: string` (basename of the spawned login shell, e.g. `zsh`, `bash`, `fish`).
- **Why**: Upstream titles terminal tabs with the active shell name when reported by the PTY backend (`use-terminal-session.ts:272`). Without `TerminalInfo.shell`, the skin uses neutral `Terminal N` labels.
- **Blocked rows**: `workspace-panes:terminal:tabs` (shell-name label parity).
