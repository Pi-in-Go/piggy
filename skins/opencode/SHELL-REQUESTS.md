# Shell API Requests for `@piggy/skin-opencode`

The Piggy Skin Shell API (`docs/skin-shell-api.md`, landed at `e6434b9` and `7ccf6d5`) resolved our previous requests for interactive approval/question/form docks, structured transcript fields, session mutations (`pinSession`, `renameSession`, `archiveSession`, `deleteSession`, `compactSession`, `revertTurn`, `steerRun`), workspace git helpers, static plugin asset serving (`shell.pluginAssetUrl`), CSP-safe `registerSkin({ css })`, and integrated PTY terminals (`openTerminal`, `resizeTerminal`, `closeTerminal`, `listTerminals`).

Only the following capabilities remain missing from Piggy's shell API:

## 1. CSP `'wasm-unsafe-eval'` for Upstream WASM Terminal (`ghostty-web`) [Owner Decision]
- **Requested directive**: Add `'wasm-unsafe-eval'` to `script-src` in Piggy/Chord's `Content-Security-Policy` header if upstream's `ghostty-web` (`ghostty-vt.wasm`) is desired instead of pure-JS `@xterm/xterm`.
- **Why**: Upstream `opencode-v2.4.3` uses `ghostty-web` which calls `WebAssembly.compile` / `WebAssembly.instantiate` on `ghostty-vt.wasm`. Under the current CSP without `'wasm-unsafe-eval'`, WebAssembly compilation is blocked, so `@piggy/skin-opencode` currently uses `@xterm/xterm@6.0.0` + `@xterm/addon-fit@0.11.0` + `@xterm/addon-webgl@0.19.0`.
- **Blocked rows**: `ui:plugin:builtin-gui-plugins` (upstream `ghostty-web` parity; terminal itself is functional via xterm.js).
## 2. Background Running Shell / Subagent Job Control
- **Requested API**: `shell.backgroundRun(runId: string): Promise<void>` and `ShellState.backgroundJobs?: Array<{ id: string; label: string; status: "running" | "done" | "failed" }>`.
- **Why**: Powers `Ctrl+B` backgrounding of long-running foreground tools and the activity chips bar above the composer.
- **Blocked rows**: `session:command:session-background`, `session:widget:activity-chips`.

## 3. Model Todo Checklist State
- **Requested API**: `ShellState.todos?: Array<{ id: string; content: string; status: "pending" | "in_progress" | "completed" }>`.
- **Why**: Powers the floating todo progress pill above the composer when the harness invokes `todowrite`.
- **Blocked rows**: `session:widget:todo-pill`.


## 4. Re-evaluate `missingHarness` Banner After `/api/fleet` Loads
- **Observed issue**: Even when `pig-opencode` is installed and returned by `GET /api/fleet`, `resolveSkinHarness` runs before `state.harnesses` is populated on initial load and leaves the yellow `"Skin requests harness \"pig-opencode\" (not installed). Using \"pig\"."` banner visible at the top of the page.
- **Requested fix**: Re-run `resolveSkinHarness` inside `refreshData()` after `state.harnesses` updates so installed plugin harnesses clear `state.missingHarness`.