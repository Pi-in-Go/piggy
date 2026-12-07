# Third-Party Notices & Attribution

This plugin (`@piggy/skin-dsh`) is an unofficial look-alike skin of the DSH web GUI layout for Piggy. It renders PiG's own name and brand mark (`renderBrandMark`) and is not affiliated with or endorsed by DeepSeek.

## Brand Guidelines Compliance (`BRAND_GUIDELINES.md`)

Per upstream `BRAND_GUIDELINES.md` at commit `da0d984`:

> - In your project's descriptive text, you may use "DeepSeek Harness" to truthfully and accurately describe your project's relationship with DeepSeek Harness, for example, "built on DeepSeek Harness" or "compatible with DeepSeek Harness."
> - If you wish your project name to reflect its association with the DeepSeek Harness ecosystem, we recommend using the abbreviated "DSH" designation for naming, which is both clear and facilitates communication within the community.
> - When naming your project, please avoid using the full "DeepSeek Harness" trademark directly.
> - Additionally, please avoid using official brand materials in your promotions or presentations in a way that could cause misunderstanding, so as not to give users the false impression of official endorsement, cooperation, or authorization.

Accordingly, this skin:
- Uses only the abbreviated `DSH` designation (`@piggy/skin-dsh`, `dsh.web`, `pig-dsh`) and never uses the full trademark in any UI string or package name.
- Omits all official brand assets (`packages/client/ui-brand-official`, `FishLogo`, `BrandWordmark`, `PixelWhale`, `running-whale@2x.png`) and renders PiG's own brand mark via `renderBrandMark` in `sidebar.brand.*` and the conversation hero.

## Upstream Reference Sources (MIT)

Design tokens, SVG icon glyphs, layout geometry, and interaction patterns were ported from the MIT-licensed repository at commit `da0d984` (`LICENSE:1-21`):

| Skin File | Upstream Reference Path | Licence | Notes |
| --- | --- | --- | --- |
| `tokens.ts` | `packages/client/ui-theme/src/styles/design-platform.css`, `base.css`, `gradient-shadow-text.css` | MIT | Exact `--dsw-*` light/dark colour tokens, radii (`--dsw-radius-panel: 28px`), elevation shadows, and typography scale. |
| `icons.ts` | `packages/client/ui-primitives/src/client/icons/artwork.ts` | MIT | First-party custom SVG stroke/fill UI icons (`non-scaling-stroke`), excluding all brand whale marks. |
| `styles.ts`, `web.ts` | `packages/client/ui-layout/src/client/AppFrame.tsx`, `columns.ts`, `AppFrame.module.css` | MIT | Clean-room TypeScript DOM implementation of the three-column grid frame, responsive breakpoints (`1024px`, `768px`), and drag handles. |
| `sidebar.ts` | `packages/client/ui-sidebar/src/client/SidebarRoot.tsx`, `packages/client/ui-workspace/src/client/rows/WorkspaceBrowser.tsx` | MIT | Clean-room TypeScript DOM implementation of the left sidebar, rail mode, workspace tree, search, and footer More menu. |
| `conversation.ts` | `packages/client/ui-conversation/src/client/skeleton/*`, `packages/client/ui-chat/src/client/chat/*`, `packages/client/ui-tool/src/client/tool/*`, `packages/client/ui-trajectory/src/client/*` | MIT | Clean-room TypeScript DOM implementation of EmptyHero, 76px header, chat transcript, tool cards, 28px composer, and Trajectory view. |
| `panels.ts` | `packages/client/ui-sidebar-right/src/client/shell/*`, `packages/client/ui-settings-general/src/client/*`, `packages/client/ui-plugin-manager/src/client/*`, `packages/client/ui-schedule/src/client/*` | MIT | Clean-room TypeScript DOM implementation of the right sidebar docking panel, Settings modal (`824×800`), Plugins, Schedules, and Shortcuts overlay. |

## Fonts

- **Montserrat** (`packages/client/ui-theme/src/styles/Montserrat-OFL.txt`, weights 300/400/500) is licensed under the **SIL Open Font License 1.1**, which allows bundling and redistribution without restricting non-brand use. However, because Piggy's external plugin loader does not currently serve static font assets from plugin directories (and to avoid any brand-font ambiguity), `tokens.ts` uses the system UI sans stack (`-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', 'Helvetica Neue', Helvetica, Arial, sans-serif`) for both `--dsw-font-family` and `--dsw-font-family-brand`.
