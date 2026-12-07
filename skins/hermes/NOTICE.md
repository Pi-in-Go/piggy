# Third-Party Notices & Attribution

This plugin (`@piggy/skin-hermes`) is an unofficial look-alike skin of the Hermes Desktop GUI layout for Piggy. It displays PiG's own name and brand mark and is not affiliated with Nous Research.

## Upstream Reference Sources

Design tokens, geometry constants, and interaction patterns were ported from the MIT-licensed Hermes Agent repository (`apps/desktop/` and `apps/shared/`):

| Skin File | Upstream Reference Path | Licence | Notes |
| --- | --- | --- | --- |
| `tokens.ts` | `apps/shared/src/theme-presets.ts`, `apps/desktop/src/styles.css`, `apps/desktop/src/themes/presets.ts` | MIT | Exact `nous`, `github`, and `catppuccin` colour tokens, radii, spacing, and font stacks. |
| `styles.ts` | `apps/desktop/src/styles.css`, `apps/desktop/src/app/shell/titlebar.ts`, `apps/desktop/src/app/layout-constants.ts` | MIT | 34px titlebar, 237px sidebars, 20px statusbar, 640px responsive breakpoint, transcript and composer layout geometry. |
| `chat.ts` | `apps/desktop/src/components/assistant-ui/thread/*`, `apps/desktop/src/components/assistant-ui/tool/*`, `apps/desktop/src/app/chat/composer/*` | MIT | Clean-room TypeScript DOM implementation of sticky user bubbles, folded read/search scaffold rows, tool card variants, pending approval stack, and composer dock. |
| `panes.ts` | `apps/desktop/src/app/chat/sidebar/*`, `apps/desktop/src/app/right-sidebar/*`, `apps/desktop/src/app/chat/right-rail/*` | MIT | Clean-room TypeScript DOM implementation of left sidebar, Files, Review, Preview, and Terminal panes. |
| `overlays.ts` | `apps/desktop/src/app/command-palette/*`, `apps/desktop/src/app/session-switcher.tsx`, `apps/desktop/src/app/settings/*`, `apps/desktop/src/lib/keybinds/actions.ts` | MIT | Clean-room TypeScript DOM implementation of overlays and web-honourable keybinds. |
| `icons.ts` | Clean-room geometric SVGs | MIT | Minimal inline SVG paths replacing `@tabler/icons-react` (MIT) and `@vscode/codicons` (CC-BY-4.0) without bundling third-party icon fonts. |

## Fonts

- **UI Sans**: Uses the upstream system font stack (`Segoe WPC`, `Segoe UI`, `-apple-system`, `BlinkMacSystemFont`, `SF Pro Text`, `system-ui`, `sans-serif`) — no proprietary fonts bundled.
- **Monospace**: References `'JetBrains Mono'` (Apache-2.0 when installed locally) with upstream's system monospace fallback chain (`Cascadia Code`, `DejaVu Sans Mono`, `Liberation Mono`, `SF Mono`, `Menlo`, `Consolas`, `monospace`). Upstream's proprietary `Collapse-Bold.woff2` display face is intentionally not bundled; system UI sans is used instead.
