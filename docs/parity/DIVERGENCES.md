# Piggy Intentional Divergences from Upstream `apps/p4`

This document records intentional architectural and security divergences between Piggy (`Pi-in-Go/piggy`) and upstream `earendil-works/pi` (`apps/p4` at `v1.10.0`, `23b38e60d3506a7fefc2b31db65e680f4d7a8350`). Items marked `n/a` in `docs/parity/PORT_MAP.md` trace back to these decisions.

1. **Consolidated Single-Binary Distribution (`cmd/piggy` + `cmd/piggy-desktop`)**
   - Upstream `apps/p4` ships a Node.js server/CLI (`minimum-node.ts` >= 26.3.1), separate macOS runtime payload staging (`Runtime.swift`), and release scripts.
   - Piggy compiles the CLI, HTTP server, Durable session engine, and Chord host into native Go binaries (`piggy-cli` and `piggy`), eliminating Node runtime version checks (`apps/p4/src/minimum-node.ts`) and external bundle payload staging.

2. **Cross-Platform `mygo` Desktop Shell vs Platform-Native Swift/WinUI (`cmd/piggy-desktop`)**
   - Upstream maintains separate Swift/AppKit (`apps/p4-mac`) and C#/WinUI 3 (`apps/p4-windows`) native wrappers.
   - Piggy uses official upstream `github.com/egoist/mygo` (`v1.0.0-beta.13`) directly in `cmd/piggy-desktop` for macOS, Linux, and Windows while implementing the `ERNDL-1474` `host-bridge` v1 protocol (`piHost` + `pi-host` events, `--safe-area-inset-*`, `--titlebar-area-*`, `appearance`, `route`, `ready`, `bye`, `signedOut`).

3. **Dynamic Skin System (`#13` / `#14` / `#27`, `skins/`)**
   - Upstream provides a single stock React+Elanor web UI.
   - Piggy preserves the stock web UI entry (`internal/runtime/web_entry.go`) and adds a dynamic, CSP-safe skin plugin architecture (`skins/dsh`, `skins/hermes`, `skins/opencode`) plus an offline fallback classic workbench (`internal/server/static/`) that runs without Chord.

4. **Strict `#30` Content Security Policy (`internal/server/`, `internal/signin/`, `internal/runtime/`)**
   - Piggy enforces strict CSP across all served surfaces (`style-src 'self'`, per-request nonces for Chord/sign-in inline scripts, zero `wasm-unsafe-eval`, zero `eval`/`new Function`, and zero `style="..."` HTML attributes across `internal/` including `internal/server/static/`).

5. **Host-Provided Chord, Durable, and Coding Packages (`Pi-in-Go/PiG`)**
   - Upstream implements or bundles low-level runtime infrastructure inside `apps/p4` (`route-recovery.ts`, `testing.ts` plugin test harness).
   - Piggy delegates Chord runtime/routing recovery (`chord/nextnode/app`), Durable SQLite session storage (`durable`), and AI model/tool primitives (`ai`, `coding`) to the `github.com/Pi-in-Go/PiG` library and tests Go plugins directly via standard `go test` suites (`internal/runtime`, `internal/server`, `internal/things`).

6. **Local / Self-Hosted Scope vs Cloud Radius Relay (`apps/p4/plugins/radius/*`, `about-radius.tsx`)**
   - Upstream `apps/p4/plugins/radius` (and `home/about-radius.tsx`, `backup/radius*.ts`) integrates with Earendil's hosted Radius cloud account and relay tunneling service.
   - Radius cloud account enrollment and relay tunneling are out of scope for Piggy's self-hosted local-first runtime (`n/a`).

7. **Non-product inputs (96 rows)**
   - `apps/p4/bench/` (44) benchmarks the upstream runtime; `apps/p4/docs/` (48) includes documentation and its example views; `apps/p4/scripts/` (3) runs upstream tooling. None ships as a Piggy product feature.
   - `plugins/coding/fixtures/rail.ts` is fixture data, not the coding rail itself. Product views keep their own statuses.

8. **TypeScript and browser framework infrastructure (7 rows)**
   - `src/api/v1/web/css.d.ts` declares bundler types; `src/api/v1/testing/{browser,open-page}.ts` drives the upstream browser test harness. Piggy tests its own browser surface.
   - `src/things/use-{move,opens-with,view-order}.ts` and `plugins/transcript/transcript-context.ts` bind React hooks and context. This exclusion covers the React lifecycle only, not the views or their behavior.

9. **Server-only terminal emulation (3 rows)**
   - `plugins/terminals/{ghostty,ghostty-module,ghostty-wasm}.ts` are JavaScript bindings, a browser loader and a Node plugin-file loader. Strict CSP precludes browser WASM, and neither JS loader is part of the Go runtime. The VT behavior is required: both binaries embed libghostty-vt 1.0.1, run it with wazero on the server and fall back to a lightweight Go emulator if initialization fails.
   - Classic requests JSON cell frames over the owner-only terminal socket. Existing byte-stream skins remain supported. The browser draws and selects text, forwards keyboard, mouse and touch input, and asks the server to hold frames during selection. No UI view or PiG-blocked subagent row is excluded by this decision.
   - Classic adapts the nine browser helpers to a dialog. Its session folder is the active session's own working directory or, for a new conversation, the workspace. The connected server is the only PTY machine; new and restarted shells remain subject to workspace containment. Hide keeps sockets open; Kill checks the foreground process group first. The `#~side/pi.terminals.pane/<id>` route can only select a terminal attached to this session in this page. Reload closes the sockets; a link never launches a shell or reuses a ticket.

10. **Isolated `~/.piggy` Storage Root & `piggy eat` Migration (`D681`, `internal/base/`, `internal/cli/eat.go`, `internal/runtime/`)**
    - Upstream `apps/p4` writes instance directories, uploads, global `AGENTS.md`, `mcp.json`, prompts, and skills directly under `~/.pi/p4`.
    - Matching PiG's `D681` storage-isolation rule, Piggy unifies its writable storage root across both desktop and CLI binaries under `$PIGGY_HOME` or `~/.piggy` (`~/.piggy/<name>`, `~/.piggy/uploads`, `~/.piggy/mcp.json`, `~/.piggy/prompts`, `~/.piggy/skills`, and global context `~/.piggy/AGENTS.md`) and never writes to `~/.pi/p4`. Read-only coexistence fallback remains supported for machine `~/.pi/p4/mcp.json`.
    - `piggy eat` (alias `piggy migrate`) imports portable configuration, `mcp.json`, context docs, prompts, skills, and uploads from upstream `~/.pi/p4` (`p4`) or legacy `~/.pig/piggy` (`legacy`) into an isolated `~/.piggy/imports/<name>` (or `--to`) snapshot without touching the source or executing plugins/extensions. Credentials (`--include-auth`, `0600`) and stopped-instance SQLite databases (`--include-data`) remain opt-in.

11. **Product Branding Invariant (`PiG` / `Piggy` vs Upstream `Pi` / `p4` / `pi-roam`, `scripts/check-branding.py`)**
    - Every user-facing string in UI plugins (`internal/runtime/p4gui/`), `web_entry.go`, desktop/CLI output and flags (`piggy on ...`, `piggy: ...`), domain error/status catalogs, and localized i18n catalogs (`internal/i18n/de/`) must brand the application and host as **Piggy** / **PiG** and user storage as `~/.piggy/...` (rather than `Pi`, `p4`, `pi-roam`, or `~/.pi/p4/...`).
    - Explicitly scoped exceptions are limited to: (a) upstream migration copy that names the source being imported (`piggy eat p4`, `~/.pi/p4` source description in `internal/cli/eat.go`, `"Pi / PiG auth.json"` / `"your existing Pi or PiG"` in `loginimport` / `auth_providers`), (b) real on-disk compatibility filenames/binaries (`.pi/mcp.json`, `pi-env`, `pi.json`), (c) backwards-compatible CLI flag alias (`--pi`), and (d) internal wire/route/CSS/plugin IDs (`piHost`, `pi-host`, `/api/p4/...`, `/_p4/...`, `pi.*`, `p4.*`, `slot: "inspector"`).
    - Enforced permanently via `make branding-check` (`python3 scripts/check-branding.py`) and CI.
