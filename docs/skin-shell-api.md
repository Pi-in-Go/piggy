# Piggy Skin Shell API Reference

> **Rule for skins:** A skin draws a figure or a control **only** when the shell provides the data or the action; otherwise it is not drawn. Never hard-code metrics (such as tok/s), assume context window sizes, or wire local-only controls that do not reach the harness.

This document describes the shell state fields, actions, events, HTTP endpoints, and isolation flags added for Piggy UI skins (`@piggy/app/v1/web`).

## 1. Data Isolation (`--isolated-root` / `PIGGY_ISOLATED_ROOT`)

- `--dir <path>` scopes only the PiG instance data directory (`durable.sqlite`, `plugins/`, `chord/`, `instance.json`). For normal users, session and harness discovery still reads `$HOME`.
- `--isolated-root <path>` (or env `PIGGY_ISOLATED_ROOT=<path>`) roots **every** lookup under `<path>`:
  - Instance data: `<path>/data/<pi>` (unless `--dir` is also passed)
  - Home root for session discovery and `/api/sessions/messages`: `<path>/home`
  - Harness binary discovery: `<path>/home/.local/bin`
  - Agent dir env (`PIG_CODING_AGENT_DIR`, `PI_CODING_AGENT_DIR`): `<path>/home/.pig/agent`

Example:
```sh
piggy server --isolated-root /tmp/piggy-iso --cwd /tmp/workspace --port 0
```

## 2. Interactive Approvals, Clarify Prompts, and Forms

### State & Types
```ts
export interface InteractiveOption {
  id: string;
  label: string;
  description?: string;
}

export interface PendingRequest {
  id: string;
  runId: string;
  kind: "approval" | "clarify" | "question" | "form" | "elicitation";
  title?: string;
  prompt?: string;
  toolName?: string;
  toolArgs?: string;
  options?: InteractiveOption[];
  schema?: Record<string, any>;
  allowCustom?: boolean;
  createdAt?: string;
}

// On ShellState:
pendingRequests: PendingRequest[];
```

### Shell Actions
```ts
shell.sendPrompt(prompt: string, opts?: {
  harness?: string;
  cwd?: string;
  sessionPath?: string;
  model?: string;
  durableConversationId?: string;
  interactive?: boolean; // keep harness stdin open for approvals/steer
}): Promise<void>;

shell.getPendingRequests(): PendingRequest[];
shell.respondApproval(id: string, choice: "once" | "session" | "always" | "deny" | "reject", reason?: string): Promise<void>;
shell.respondClarify(id: string, answer: unknown): Promise<void>;
shell.respondForm(id: string, values: Record<string, unknown>): Promise<void>;
shell.cancelRequest(id: string): Promise<void>;
```

### Events & Endpoints
- Window `CustomEvent`s: `piggy:interactive-request` (`detail: PendingRequest`), `piggy:interactive-resolved` (`detail: { id: string }`).
- SSE frames on `POST /api/chat/stream`: `interactive_request`, `interactive_resolved`.
- `GET /api/chat/pending[?runId=<id>]` — list open interactive requests.
- `POST /api/chat/respond` — body `{ runId?, id, choice?, reason?, answer?, values?, cancel? }` (loopback/same-origin/auth guarded).

Example:
```ts
const pending = shell.getPendingRequests();
if (pending[0]?.kind === "approval") {
  await shell.respondApproval(pending[0].id, "once");
}
```

## 3. Structured Transcript Detail

### Types
```ts
// input is strictly uncached input tokens (matching PiG's ai.Usage; OpenAI prompt_tokens has cached_tokens subtracted).
export interface TokenUsage { input?: number; output?: number; cacheRead?: number; cacheWrite?: number; }
export interface RetryInfo { attempt: number; nextAt?: string; message?: string; }
export interface DiffStats { additions: number; deletions: number; files?: number; }
export interface ToolDiagnostic { file?: string; line?: number; message: string; severity?: string; }

export interface ToolCallItem {
  id?: string;
  name: string;
  input?: string;
  inputParts?: any[];
  output?: string;
  outputParts?: any[];
  status?: string;
  metadata?: Record<string, any>;
  diffStats?: DiffStats;
  diagnostics?: ToolDiagnostic[];
  startedAt?: string; // RFC3339Nano measured on tool_start; absent when not measured
  endedAt?: string;   // RFC3339Nano measured on tool_end; absent when not measured
}
// Added optional fields on ChatMessage:
kind?: "user" | "assistant" | "shell" | "notice" | "compaction" | "error" | "retry";
tokens?: TokenUsage;
cost?: number;
durationMs?: number; // measured wall time (ms) from run start / previous message_end to this message_end; absent when not measured
retry?: RetryInfo;
toolCalls?: ToolCallItem[];
```
### Source Coverage by Harness
| Field | Live NDJSON Stream (`pig*`) | Saved PiG v3 JSONL | Codex Rollout JSONL | DSH v4 JSONL |
| --- | --- | --- | --- | --- |
| `kind` | Yes (`message_end`, `retry`, `compaction`, `notice`, `error`) | Yes (`user`, `assistant`, `compaction`) | Partial (`user`, `assistant`) | Partial (`user`, `assistant`) |
| `tokens`, `cost` | Yes (`message_end.usage` / `cost`) | Yes (`message.usage` / `usage.cost.total`) | Absent at source | Absent at source |
| `retry` | Yes (`retry` / `session_retry`) | Absent at source | Absent at source | Absent at source |
| `toolCalls[].inputParts` / `outputParts` | Yes (`tool_execution_start` / `end`) | Absent (flattened to text) | Absent | Absent |
| `toolCalls[].diffStats` / `diagnostics` / `metadata` | Yes when emitted by harness | Absent at source | Absent at source | Absent at source |
| `toolCalls[].childSessionId` | Yes when emitted by harness | Absent at source | Absent at source | Absent at source |

## 4. Session Mutation Actions & Workspace Git Helpers

```ts
shell.renameSession(id: string, title: string): Promise<DurableConversation | null>;
shell.archiveSession(id: string, archived?: boolean): Promise<DurableConversation | null>;
shell.pinSession(id: string, pinned?: boolean): Promise<DurableConversation | null>; // persisted in durable metadata; exposed as DurableConversation.pinned
shell.deleteSession(id: string): Promise<void>;
shell.revertTurn(id: string, entryId: string): Promise<DurableConversation | null>; // forks at entryId
shell.steerRun(runId: string, text: string, mode?: "steer" | "queue" | "interrupt"): Promise<void>;
shell.stopRun(runId?: string): Promise<void>;

// Workspace git helpers (wrap /api/workspace/git/* and refresh state.gitDiff):
shell.gitStage(paths: string | string[]): Promise<any>;
shell.gitUnstage(paths: string | string[]): Promise<any>;
shell.gitDiscard(paths: string | string[]): Promise<any>;
shell.gitCommit(message: string, opts?: { stageAll?: boolean }): Promise<any>;
```

Endpoints (all new mutating endpoints enforce same-origin + loopback/auth guard):
- `PATCH /api/durable/conversations/<id>` (`{ title }`)
- `POST /api/durable/conversations/<id>/archive` (`{ archived?: boolean }`)
- `POST /api/durable/conversations/<id>/pin` (`{ pinned?: boolean }`)
- `DELETE /api/durable/conversations/<id>`
- `POST /api/durable/conversations/<id>/fork` (`{ entryId }`)
- `POST /api/chat/steer` (`{ runId, text, mode: "steer" | "queue" | "interrupt" }`)
- `POST /api/chat/stop` (`{ runId? }`)

Example:
```ts
await shell.archiveSession(conv.id, true);
await shell.steerRun(state.activeRunId!, "Skip tests for now", "steer");
```

## 5. Static Plugin Assets & CSP-Safe Skin Stylesheets

- Place static files (fonts, images, licence texts) under `<pluginDir>/assets/`.
- Served at `GET /plugins/<pluginName>/assets/<relPath>` (matches either `package.json` `name` or plugin directory name) with content types (`font/woff2`, `font/ttf`, `image/svg+xml`, `text/plain`, etc.), `Cache-Control: public, max-age=3600`, and `X-Content-Type-Options: nosniff`. Path traversal and symlink escapes outside `assets/` are refused.
- Helper: `shell.pluginAssetUrl(pluginName: string, assetPath: string): string`.
- `registerSkin({ css })` applies stylesheets via `new CSSStyleSheet()` + `document.adoptedStyleSheets` (falling back to `<style nonce="...">` copying the page script nonce), so skin CSS works under Chord's strict `style-src` CSP without loosening the policy.

Example:
```ts
const fontUrl = shell.pluginAssetUrl("@piggy/skin-opencode", "Inter.woff2");
registerSkin({
  id: "opencode",
  label: "OpenCode",
  css: `@font-face { font-family: "Inter"; src: url("${fontUrl}") format("woff2"); }`,
});
```

## 6. Integrated PTY Terminal

### Shell Actions & Types
```ts
export interface TerminalInfo {
  id: string;
  cwd: string;
  shell?: string; // resolved shell binary actually started
  cols: number;
  rows: number;
  createdAt: string;
}

export interface OpenTerminalResult {
  id: string;
  wsUrl: string; // includes single-use ?ticket=<token>
  terminal: TerminalInfo;
}

shell.openTerminal(opts?: { cwd?: string; cols?: number; rows?: number }): Promise<OpenTerminalResult>;
shell.closeTerminal(id: string): Promise<void>;
shell.resizeTerminal(id: string, cols: number, rows: number): Promise<void>;
shell.listTerminals(): Promise<{ supported: boolean; reason?: string; terminals: TerminalInfo[]; max: number }>;
```
- **Endpoints:**
  - `GET /api/terminals` — returns `{ supported, reason?, terminals, count, max }`. On Windows, `supported` is `false` (ConPTY not yet implemented) and `POST /api/terminals` returns `501 Not Implemented`.
  - `POST /api/terminals` (`{ cwd?, cols?, rows? }`) — spawns a Unix PTY (`setsid` process group), returns `{ id, terminal, ticket, wsUrl }`. Returns `400` on malformed JSON (empty body is allowed).
  - `GET /api/terminals/<id>/ws?ticket=<token>` — WebSocket carrying raw PTY bytes (binary frames both ways, 1 MiB read limit) plus JSON resize control messages (`{"type":"resize","cols":N,"rows":M}` on text frames).
  - `POST /api/terminals/<id>/resize` (`{ cols, rows }`) — HTTP resize fallback.
  - `DELETE /api/terminals/<id>` — kills the PTY process group and closes the WebSocket.
- **Threat model & guards:**
  - **Cross-site WebSocket hijacking (CSWSH):** browsers do not apply CORS to WebSocket upgrades. Both `POST /api/terminals` and `GET /api/terminals/<id>/ws` enforce `requireMutationGuard` (Host check against DNS rebinding, strict `http`/`https` same-origin `Origin` check rejecting `null` and foreign origins) plus `websocket.Upgrader.CheckOrigin`.
  - **One-time ticket:** `POST /api/terminals` issues a cryptographically random, 60 s TTL, single-use ticket that travels in the WebSocket URL query string (`?ticket=<token>`) and is consumed atomically on upgrade; missing, expired, or reused tickets return `401`. Unattached sessions are reaped automatically when their ticket expires (killing the PTY process group and freeing the slot).
  - **Loopback-only by default (`--allow-remote-terminal`):** even when `--allow-remote` is enabled, non-loopback requests to any `/api/terminals*` route are refused (`403`, `supported: false` with a reason) unless the server is explicitly started with `--allow-remote-terminal`, because a remote shell bypasses the harness's tool-approval policy.
  - **Scope & non-goals (not a sandbox):** the `cwd` check constrains **only the starting directory** (symlink-resolved under the workspace root); once started, the shell runs with the user's full privileges and can `cd` anywhere. `--isolated-root` is test isolation, not a sandbox, and does not confine a running terminal. Environment is filtered to a minimal allow-list (`PATH`, `HOME`, `USER`, `SHELL`, `TERM`, `LANG`, `PIG_CODING_AGENT_DIR`, etc.). Concurrent terminals are capped (default 8; excess returns `429`), WebSocket reads are capped at 1 MiB, and every PTY process group is killed on `DELETE`, WebSocket disconnect, ticket expiry, and server shutdown.
Example:
```ts
const { supported } = await shell.listTerminals();
if (supported) {
  const { id, wsUrl } = await shell.openTerminal({ cols: 100, rows: 30 });
  const ws = new WebSocket(wsUrl);
  ws.binaryType = "arraybuffer";
  ws.onopen = () => ws.send(JSON.stringify({ type: "resize", cols: 120, rows: 40 }));
}
```
## 7. Security

All mutating `/api/*` endpoints (`/api/runtime/stop`, `/api/plugins/apply`, `/api/chat/stream`, `/api/chat/stop`, `/api/chat/respond`, `/api/chat/steer`, `/api/durable/conversations*`, `/api/workspace/select`, `/api/workspace/recent`, `/api/workspace/git/*`, `/api/secrets`, `/api/providers`, `/api/things*`, `/api/tools`, `/api/backup/import`) are wrapped in `guardMutation` (`requireMutationGuard`):

1. **Host check (DNS rebinding):** Applied at the server mux level (`wrapAPIHostGuard`) to **every** `/api/*` and `/plugins/*` route by default. Unless started with `--allow-remote`, the `Host` header hostname must be loopback (`localhost`, `127.0.0.1`, `[::1]`) or match the configured bind host; otherwise `403`.
2. **Origin check (CSRF):** When an `Origin` header is present, it must not be `null`, must use `http` or `https`, and its `host:port` must match the request `Host`; otherwise `403`. Requests without `Origin` (e.g. CLI tools) remain allowed on loopback.
3. **Remote authentication:** Requests from non-loopback `RemoteAddr` (when `--allow-remote` is enabled) must present a valid `SignInController.AuthenticateHTTP` session; otherwise `401`.

Embedded cross-origin portals (such as MainstAI hosting Piggy from a different origin) should reverse-proxy Piggy under the same origin or use a future explicit `--allow-origin` allow-list rather than weakening the default same-origin rule.

## 8. Reasoning Level, Turn Timing, Context Window & Action Errors

### Reasoning Level
```ts
// On ShellState:
thinkingLevels?: string[]; // levels accepted by active harness & model; absent/empty when unsupported
thinkingLevel?: string;    // active level (synced with /api/providers defaultThinking)

// On PiggyShell:
shell.setThinkingLevel(level: string): Promise<void>;
```
- PiG harnesses (`pig`, `pig-*`, `oh-my-*-pig`) accept `["off","minimal","low","medium","high","xhigh","max"]` via `--thinking <level>` on `POST /api/chat/stream`. Plugin harnesses may declare `"thinkingLevels": [...]` in `harness.json`; harnesses without support omit `thinkingLevels`, and models with `thinking: false` clear `thinkingLevels` on `ShellState`.
- Example:
```ts
if (state.thinkingLevels?.length) {
  await shell.setThinkingLevel("high");
}
```

### Turn Timing & Context Window / Usage
```ts
// On ModelInfo (ShellState.models[]):
contextWindow?: number; // parsed from provider/CLI model catalogue; absent when unknown
// On ShellState:
contextUsage?: { used: number; window: number }; // requires both numeric used >= 0 and window > 0 in a context_usage event or message_end.contextUsage
sessionTokens?: { input?: number; output?: number; cacheRead?: number; cacheWrite?: number }; // cumulative tokens reported by message_end events in the active session; absent when the harness emits no usage

// On ChatMessage:
durationMs?: number; // wall-clock milliseconds from run start (or previous message_end) to message_end; absent for historical messages
```
- **Current harness support for `contextUsage`:** **none yet.** Shipped PiG (`pig`, `pig-*`, `oh-my-*-pig`) JSON stream mode does not currently emit `context_usage` or `message_end.contextUsage` (and Piggy does not guess it from `max_tokens` or token sums), so skins should omit context-usage rings/meters until a harness emits that event. `sessionTokens` accumulates real `message_end.tokens` when emitted and resets when switching sessions.
- **Durable tool timing replay:** persisted durable assistant turns store and replay `startedAt`, `endedAt`, and `durationMs` on every tool call (`DurableToolCallView`).
- **Harness banner race:** `ShellState.missingHarness` stays `null` until `/api/fleet` finishes loading once (`harnessesLoaded`), and re-resolves after `syncWebScripts` registers skins.
### Action Error Contract
`archiveSession`, `deleteSession`, `renameSession`, `respondApproval`, `respondClarify`, `respondForm`, `gitStage`, `gitUnstage`, `gitDiscard`, `gitCommit`, and `setThinkingLevel` reject their returned `Promise` with an `Error` containing the server's readable message (or validation message) on failure. Skins should show success/error toasts **after** awaiting the promise.
