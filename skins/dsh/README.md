# `@piggy/skin-dsh`

Unofficial look-alike skin of the DSH web GUI layout for Piggy, bound to the `pig-dsh` harness. This plugin displays PiG's own name and brand mark (`renderBrandMark`) and is not affiliated with or endorsed by DeepSeek.

## Features

- **Three-column Shell**: 280px left sidebar (56px icon rail below 1024px, overlay drawer below 768px) with pointer-captured drag resize handles, `clamp(680px, 64%, 880px)` chat column, 76px conversation header aligned with the right sidebar's 38px tab strip + 38px pane header, 28px panel radius, and 0.5px hairline strokes inside elevation shadows.
- **Themes**: Exact `--dsw-*` light and dark palettes (`body[data-ds-dark-theme]`).
- **Sidebar & Workspaces**: PiG brand mark + `DSH` pill, New Session elevated button, global panels (Plugins, Automation tasks, More), collapsible workspace tree with search, pin/rename/archive actions, and footer More menu.
- **Conversation & Trajectory**: EmptyHero screen, right-aligned user bubbles with secret masking, collapsible TurnProcess summary with reasoning and typed tool cards (`bash`, `read`, `edit`/`write`/`apply_patch`, `grep`/`glob`, `web_search`/`web_fetch`, `todo_write`), Markdown + code blocks, TurnTail actions, 28px-radius composer with `/` and `@` triggers, and Developer Tools Trajectory view with timeline waterfall and expandable JSON rows.
- **Right Sidebar, Settings & Shortcuts**: Docking right sidebar (Files, Preview, Changes Review, Guide, Terminal placeholder), 824×800 Settings modal (General, Models, Plugins, Agent presets, Remote connection, Shortcuts), and web-honourable keyboard shortcuts.

## Install & Apply

```bash
cp -R skins/dsh ~/.pig/piggy/default/plugins/dsh
piggy apply
```
