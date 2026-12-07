# Piggy Plugins

Piggy's web UI and backend extensions are assembled from plugins compiled at runtime by esbuild through Chord.

- **Built-in plugins** live under `<dataDir>/builtin-plugins/`.
- **User plugins** live under `<dataDir>/plugins/` (default `~/.pig/piggy/default/plugins/`).

## Directory Layout

Each plugin is a directory containing `package.json` plus one or more entrypoints:

```text
my-plugin/
  package.json   # Required: { "name": "@scope/my-plugin", "type": "module", "private": true }
  web.ts         # Optional browser UI facet (imports "@piggy/app/v1/web")
  server.ts      # Optional server facet (imports "@piggy/app/v1")
  harness.json   # Optional harness manifest (binds a local CLI binary)
```

## Browser Plugin API (`@piggy/app/v1/web`)

A `web.ts` file exports `default defineFacet((host) => { ... })`. Returning a cleanup function disposes registrations on hot reload or removal.

Common helpers:

- `registerView({ id, slot, title, order?, render })` — contribute a view to `chrome`, `layout`, `home`, `sidebar`, `main`, `inspector`, `transcript`, or `composer`.
- `registerTheme(tokens)` — override CSS custom properties on `:root`.
- `registerPaletteAction({ id, label, category, shortcut?, keywords?, run })` — add an entry to the `Cmd+K` command palette.
- `registerSkin(spec)` — register a replaceable UI skin:
  - `id`, `label`, `description?`, `harnessId?`
  - `tokens?: { dark?: Record<string, string>; light?: Record<string, string> }`
  - `css?: string`
  - `slots?: Partial<Record<SlotName, (el, ctx) => void | (() => void)>>`
  - `routes?: Array<{ id, label, render }>`
- `listSkins()`, `getActiveSkin()`, `setActiveSkin(id | null)` — inspect or switch the active skin (persisted in `localStorage`).
- `renderBrandMark(container?, opts?)` — render PiG's brand mark. If a skin replaces `chrome` without calling `renderBrandMark`, Piggy keeps the brand mark visible automatically.

## Harness Manifest (`harness.json`)

A plugin directory may include `harness.json` to expose an installed CLI binary to `/api/fleet` and `/api/chat/stream`:

```json
{
  "id": "pig-example-skin",
  "label": "Example Skin Harness",
  "binary": "pig-example-skin",
  "args": ["--skin-example"],
  "description": "Optional description",
  "capabilities": ["cli", "json-stream"],
  "accent": "#38bdf8"
}
```

- `id`, `label`, and `binary` (bare executable name, no path separators) are required.
- Invalid manifests are reported in `GET /api/plugins` (`status: "error"`, `harnessError`) without failing the server.
- When an active skin declares `harnessId`, Piggy selects that harness if installed, or displays which harness is missing and keeps the current one.

## Installing and Applying an Example

Copy one of the checked-in examples into your instance's `plugins/` directory and apply:

```bash
cp -R examples/plugins/hello ~/.pig/piggy/default/plugins/hello
piggy apply
# or: curl -X POST http://127.0.0.1:8799/api/plugins/apply
```

Remove the directory and run `piggy apply` again to unload it cleanly. See:

- `examples/plugins/hello/` — view, theme tokens, and palette action.
- `examples/plugins/skin-example/` — skin replacing `chrome` and `layout`, extra route, and `harness.json`.
