# Piggy (`Pi-in-Go/piggy`)

Native Go desktop & web GUI for **PiG**, porting upstream `earendil-works/pi` `apps/p4` (Chord + Durable + built-in plugins) and wrapping it with **`mygo`** (`egoist/mygo` / `Pi-in-Go/mygo-pig`) so one Go codebase runs:
1. **Standalone web UI** (any browser — Chrome, Safari, Firefox — or embedded directly as a portal tab inside host platforms like MainstAI).
2. **Native desktop app** (macOS, Windows, Linux via `mygo` WebView + `host-bridge` floating window controls & safe areas, replacing upstream's separate SwiftUI `apps/p4-mac` and C#/WinUI `apps/p4-windows`).
3. **Mobile-ready responsive web UI** (matching `apps/p4`'s phone/desktop layout & safe-area contract).

## Architecture

- **Core server & plugins:** Go on top of `PiG`'s `chord`, `durable`, `coding`, `ai`, and `env` packages.
- **Desktop shell:** `mygo` (`egoist/mygo`; keep `Pi-in-Go/mygo-pig` until we verify whether any `host-bridge` / WebView / floating-caption-button hooks need a patch).
- **Host / Multi-Harness Bridge:** Plugin-extensible harness backend (`plugins/harness` + `plugins/environments` + `plugins/sessions`) so Piggy works both locally (default PiG) and against remote multi-harness backends (Claude Code, Codex, GitHub Copilot, OpenCode, Hermes, Antigravity, PiG Durable) without losing interactive session trees, branch navigation, credential slots, or 24/7 durable session resume.

## Development

```bash
go build ./cmd/piggy
./piggy
```
