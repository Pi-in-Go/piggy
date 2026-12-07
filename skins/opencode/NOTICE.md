# Third-Party Notices & Attribution

This plugin (`@piggy/skin-opencode`) is an unofficial look-alike skin of the OpenCode GUI layout for Piggy. It displays PiG's own name and brand mark and is not affiliated with OpenCode or Anomaly.

## Upstream Reference Sources

Design tokens, SVG icon glyphs, layout geometry, and interaction patterns were ported from the MIT-licensed OpenCode repository (`opencode-v2.4.3`, Copyright (c) 2025 opencode):

| Skin File | Upstream Reference Path | Licence | Notes |
| --- | --- | --- | --- |
| `tokens.ts` | `packages/ui/src/styles/tokens/colors.css`, `packages/ui/src/styles/tokens/theme.css`, `packages/ui/src/styles/theme.css` | MIT | Exact v2 colour primitives, light/dark semantic tokens, elevations, typography scale, and radii. |
| `icons.ts` | `packages/ui/src/icons/catalog.ts` | MIT | Exact inline SVG stroke/fill glyphs for UI icons. |
| `styles.ts`, `web.ts` | `packages/app/src/shell/shell.tsx`, `packages/app/src/shell/titlebar/titlebar.tsx` | MIT | Clean-room TypeScript DOM implementation of deep-canvas shell, horizontal/vertical/inbox tab layouts, hover-peek sidebar, and toasts. |
| `home.ts` | `packages/app/src/home/route.tsx`, `packages/app/src/new-session/view.tsx` | MIT | Clean-room TypeScript DOM implementation of Home 2-column overview and New-Session draft screen. |
| `highlight.ts` | `packages/ui/src/context/highlight-theme.tsx`, `packages/ui/src/styles/theme.css`, `packages/session-ui/src/pierre/index.ts` | MIT | Uses OpenCode's exact `OpenCodeTheme` CSS syntax variables and intra-line diff emphasis tokens. Upstream uses `@pierre/highlights` (WASM TextMate grammars) + `@pierre/diffs`; to keep the runtime-compiled plugin lightweight without bundling WASM grammars, `highlight.ts` implements a lightweight multi-language tokenizer and prefix/suffix intra-line word diff highlighter. |
| `session.ts` | `packages/app/src/session/screen.tsx`, `packages/session-ui/src/timeline/`, `packages/session-ui/src/tools/tool-renderer.tsx`, `packages/app/src/composer/` | MIT | Clean-room TypeScript DOM implementation of grouped timeline, tool cards, composer, and interactive docks. |
| `overlays.ts` | `packages/app/src/shell/commands/dialog.tsx`, `packages/app/src/settings/shell.tsx` | MIT | Clean-room TypeScript DOM implementation of Command Palette, Settings navigation/tabs, and web-honourable keybinds. |

## Fonts

- **Inter** (variable sans-serif, SIL OFL 1.1) and **OpenMono** (Iosevka-based monospace, SIL OFL 1.1; `packages/app/public/assets/OpenMono-OFL.txt`, Copyright (c) 2015–2026 Renzhi Li, 2025 Ahmed Hatem, 2026 Anomaly) are both licensed under SIL OFL 1.1, which permits bundling. Because Piggy's external plugin loader compiles TypeScript entrypoints without serving static plugin font assets yet (see `SHELL-REQUESTS.md`), `tokens.ts` references `"Inter"` and `"OpenMono"` first in the font stacks and falls back cleanly to system UI sans (`ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`) and system monospace (`ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace`).
