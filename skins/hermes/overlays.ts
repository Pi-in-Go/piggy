// Overlays for the Hermes Desktop skin:
// - Command Palette (Cmd+K / Cmd+P) with nested Theme & Mode pages
// - MRU Session Switcher (Ctrl+Tab / Ctrl+Shift+Tab + Ctrl+1..9)
// - Settings overlay (Cmd+,) with split nav, live search, and upstream tabs
// - Command Center overlay (Cmd+.)
// - Model Picker overlay
// - Unified Context Menu & Toast stack
// - Web-honorable keybind dispatcher (`keybinds.jsonl`)

import { escapeHtml, type PiggyShell, type ShellState } from "@piggy/app/v1/web";
import { ICONS } from "./icons";
import type { HermesStore, LayoutPreset, SettingsTab } from "./state";
import { THEME_PRESETS } from "./tokens";

export interface KeybindRow {
  group: string;
  keys: string;
  label: string;
  action: string;
}

export const WEB_KEYBINDS: KeybindRow[] = [
  { group: "Navigation", keys: "⌘K / ⌘P", label: "Open Command Palette", action: "nav.palette" },
  { group: "Navigation", keys: "⌘,", label: "Open Settings", action: "nav.settings" },
  { group: "Navigation", keys: "⌘.", label: "Open Command Center", action: "nav.commandCenter" },
  { group: "Navigation", keys: "⌘/", label: "Open Keybinds Settings", action: "nav.keybinds" },
  { group: "Sessions", keys: "⌘N / Alt+N", label: "New session", action: "session.new" },
  { group: "Sessions", keys: "⌃Tab", label: "Switch recent session (MRU)", action: "session.cycle" },
  { group: "Sessions", keys: "⌘⇧F", label: "Focus sidebar search", action: "session.search" },
  { group: "View", keys: "⌘B", label: "Toggle left sidebar", action: "view.toggleLeft" },
  { group: "View", keys: "⌘J", label: "Toggle right sidebar", action: "view.toggleRight" },
  { group: "View", keys: "⌘G", label: "Toggle Review pane", action: "view.toggleReview" },
  { group: "View", keys: "⌘⇧L", label: "Toggle Preview pane", action: "view.togglePreview" },
  { group: "View", keys: "⌘⇧S", label: "Toggle statusbar", action: "view.toggleStatusbar" },
  { group: "View", keys: "⌘\\", label: "Flip sidebar sides", action: "view.flipPanes" },
  { group: "View", keys: "⌘⇧\\", label: "Toggle layout edit mode", action: "view.layoutEdit" },
  { group: "View", keys: "⌃`", label: "Toggle bottom terminal deck", action: "view.toggleTerminal" },
  { group: "View", keys: "⌘F", label: "Find in transcript", action: "view.find" },
  { group: "View", keys: "⇧X", label: "Toggle dark / light mode", action: "view.toggleTheme" },
  { group: "Composer", keys: "⌘⇧M", label: "Open model picker", action: "composer.modelPicker" },
  { group: "Composer", keys: "/", label: "Focus composer", action: "composer.focus" },
];

const SETTINGS_NAV: Array<{ id: SettingsTab; label: string; group: string }> = [
  { id: "model", label: "Model", group: "General" },
  { id: "chat", label: "Chat", group: "General" },
  { id: "appearance", label: "Appearance", group: "General" },
  { id: "workspace", label: "Workspace", group: "General" },
  { id: "safety", label: "Safety", group: "General" },
  { id: "browser", label: "Browser", group: "Capabilities" },
  { id: "memory", label: "Memory & Context", group: "Capabilities" },
  { id: "voice", label: "Voice", group: "Capabilities" },
  { id: "providers", label: "Providers", group: "Connections" },
  { id: "gateway", label: "Gateways", group: "Connections" },
  { id: "web-access", label: "Web Access", group: "Connections" },
  { id: "keybinds", label: "Keybinds", group: "System" },
  { id: "keys-vault", label: "Keys & Vault", group: "System" },
  { id: "notifications", label: "Notifications", group: "System" },
  { id: "sessions-backup", label: "Sessions & Backup", group: "System" },
  { id: "plugins", label: "Plugins", group: "System" },
  { id: "about", label: "About", group: "System" },
];

export function renderOverlays(
  host: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: HermesStore,
  applyPresetTheme: (presetId: string) => void
): void {
  const s = store.get();
  host.innerHTML = "";

  // Context Menu
  if (s.contextMenu) {
    const catcher = document.createElement("div");
    catcher.style.cssText = "position:fixed;inset:0;z-index:214;";
    catcher.onmousedown = () => store.set({ contextMenu: null });

    const menu = document.createElement("div");
    menu.className = "hd-ctx-menu";
    menu.setAttribute("data-hermes-context-menu", "1");
    menu.style.left = `${Math.min(window.innerWidth - 200, Math.max(8, s.contextMenu.x))}px`;
    menu.style.top = `${Math.min(window.innerHeight - 220, Math.max(8, s.contextMenu.y))}px`;
    for (const item of s.contextMenu.items) {
      if (item.separator) {
        const sep = document.createElement("div");
        sep.style.cssText = "height:1px;background:var(--ui-stroke-tertiary);margin:3px 4px;";
        menu.appendChild(sep);
        continue;
      }
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "hd-ctx-item";
      btn.setAttribute("data-danger", String(Boolean(item.danger)));
      btn.innerHTML = `<span>${item.checked ? "✓ " : ""}${escapeHtml(item.label)}</span>${
        item.shortcut ? `<span class="hd-kbd">${escapeHtml(item.shortcut)}</span>` : ""
      }`;
      btn.onclick = () => {
        store.set({ contextMenu: null });
        item.onSelect?.();
      };
      menu.appendChild(btn);
    }
    host.append(catcher, menu);
  }

  // Toast stack
  if (s.toast) {
    const toast = document.createElement("div");
    toast.className = "hd-toast";
    toast.setAttribute("data-hermes-toast", "1");
    toast.textContent = s.toast.message;
    host.appendChild(toast);
  }

  if (!s.overlay) return;

  const backdrop = document.createElement("div");
  backdrop.className = "hd-overlay-backdrop";
  backdrop.setAttribute("data-hermes-overlay", s.overlay);
  backdrop.onmousedown = (e) => {
    if (e.target === backdrop) store.set({ overlay: null });
  };

  if (s.overlay === "palette") {
    backdrop.appendChild(renderCommandPalette(shell, shellState, store, applyPresetTheme));
  } else if (s.overlay === "switcher") {
    backdrop.appendChild(renderSessionSwitcher(shell, shellState, store));
  } else if (s.overlay === "settings") {
    backdrop.appendChild(renderSettingsOverlay(shell, shellState, store, applyPresetTheme));
  } else if (s.overlay === "command-center") {
    backdrop.appendChild(renderCommandCenterOverlay(shell, shellState, store));
  } else if (s.overlay === "model-picker") {
    backdrop.appendChild(renderModelPickerOverlay(shell, shellState, store));
  }

  host.appendChild(backdrop);
}

function renderCommandPalette(
  shell: PiggyShell,
  shellState: ShellState,
  store: HermesStore,
  applyPresetTheme: (presetId: string) => void
): HTMLElement {
  const s = store.get();
  const card = document.createElement("div");
  card.className = "hd-palette-card";
  card.setAttribute("data-hermes-palette", "1");

  const inputWrap = document.createElement("div");
  inputWrap.style.cssText =
    "display:flex;align-items:center;gap:8px;padding:10px 12px;border-bottom:1px solid var(--dt-border);";
  inputWrap.innerHTML = ICONS.command(14);
  const inp = document.createElement("input");
  inp.type = "text";
  inp.className = "hd-search-input";
  inp.style.fontSize = "0.875rem";
  inp.placeholder =
    s.palettePage === "theme"
      ? "Choose theme preset…"
      : s.palettePage === "mode"
      ? "Choose color mode…"
      : "Search commands, sessions, settings…";
  inp.value = s.paletteQuery;
  inp.oninput = () => store.set({ paletteQuery: inp.value, paletteIndex: 0 });
  inputWrap.appendChild(inp);

  const list = document.createElement("div");
  list.style.cssText = "flex:1;overflow-y:auto;padding:6px;display:flex;flex-direction:column;gap:2px;";

  type PaletteRow = { id: string; label: string; meta?: string; run: () => void };
  let rows: PaletteRow[] = [];

  if (s.palettePage === "theme") {
    rows = [
      { id: "back", label: "← Back to commands", run: () => store.set({ palettePage: "root", paletteQuery: "" }) },
      ...THEME_PRESETS.map((p) => ({
        id: `preset:${p.id}`,
        label: p.label,
        meta: s.presetId === p.id ? "Active" : p.description,
        run: () => {
          applyPresetTheme(p.id);
          store.set({ overlay: null, palettePage: "root", paletteQuery: "" });
        },
      })),
    ];
  } else if (s.palettePage === "mode") {
    rows = [
      { id: "back", label: "← Back to commands", run: () => store.set({ palettePage: "root", paletteQuery: "" }) },
      {
        id: "mode-dark",
        label: "Dark mode",
        meta: shellState.theme === "dark" ? "Active" : "",
        run: () => {
          if (shellState.theme !== "dark") shell.toggleTheme();
          store.set({ overlay: null, palettePage: "root" });
        },
      },
      {
        id: "mode-light",
        label: "Light mode",
        meta: shellState.theme === "light" ? "Active" : "",
        run: () => {
          if (shellState.theme !== "light") shell.toggleTheme();
          store.set({ overlay: null, palettePage: "root" });
        },
      },
    ];
  } else {
    const baseActions: PaletteRow[] = [
      {
        id: "new-session",
        label: "New session",
        meta: "⌘N",
        run: () => {
          shell.createDurableConversation({ title: "New session", cwd: shellState.cwd, model: shellState.activeModel });
          store.set({ overlay: null });
        },
      },
      {
        id: "theme-page",
        label: "Theme preset…",
        meta: s.presetId,
        run: () => store.set({ palettePage: "theme", paletteQuery: "", paletteIndex: 0 }),
      },
      {
        id: "mode-page",
        label: "Color mode (Dark / Light)…",
        meta: shellState.theme,
        run: () => store.set({ palettePage: "mode", paletteQuery: "", paletteIndex: 0 }),
      },
      {
        id: "open-settings",
        label: "Open Settings",
        meta: "⌘,",
        run: () => store.set({ overlay: "settings", settingsTab: "model" }),
      },
      {
        id: "open-cc",
        label: "Open Command Center",
        meta: "⌘.",
        run: () => store.set({ overlay: "command-center" }),
      },
      {
        id: "toggle-left",
        label: "Toggle Left Sidebar",
        meta: "⌘B",
        run: () => store.set({ leftOpen: !s.leftOpen, overlay: null }),
      },
      {
        id: "toggle-right",
        label: "Toggle Right Sidebar",
        meta: "⌘J",
        run: () => store.set({ rightOpen: !s.rightOpen, overlay: null }),
      },
      {
        id: "toggle-term",
        label: "Toggle Terminal Deck",
        meta: "⌃`",
        run: () => store.set({ terminalOpen: !s.terminalOpen, overlay: null }),
      },
      {
        id: "flip-panes",
        label: "Flip Sidebar Sides",
        meta: "⌘\\",
        run: () => store.set({ panesFlipped: !s.panesFlipped, overlay: null }),
      },
      {
        id: "restore-default-ui",
        label: "Restore Default Piggy UI (clear skin)",
        meta: "Skin",
        run: () => {
          store.set({ overlay: null });
          shell.setActiveSkin(null);
        },
      },
    ];
    for (const preset of ["default", "focus", "basic", "terminal", "quad"] as LayoutPreset[]) {
      baseActions.push({
        id: `layout:${preset}`,
        label: `Layout preset: ${preset}`,
        meta: s.layoutPreset === preset ? "Active" : "Layout",
        run: () => {
          store.applyPreset(preset);
          store.set({ overlay: null });
        },
      });
    }
    for (const sess of (shellState.sessions || []).slice(0, 12)) {
      baseActions.push({
        id: `sess:${sess.id}`,
        label: `Session: ${sess.title || sess.id.slice(0, 12)}`,
        meta: sess.harness,
        run: () => {
          shell.selectSession(sess);
          store.set({ overlay: null });
        },
      });
    }
    rows = baseActions;
  }

  const q = s.paletteQuery.trim().toLowerCase();
  const visible = q ? rows.filter((r) => r.label.toLowerCase().includes(q) || (r.meta || "").toLowerCase().includes(q)) : rows;
  const clampedIdx = Math.min(s.paletteIndex, Math.max(0, visible.length - 1));

  inp.onkeydown = (e) => {
    if (e.key === "Escape") {
      store.set({ overlay: null, palettePage: "root", paletteQuery: "" });
    } else if (e.key === "ArrowDown") {
      e.preventDefault();
      store.set({ paletteIndex: Math.min(visible.length - 1, clampedIdx + 1) });
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      store.set({ paletteIndex: Math.max(0, clampedIdx - 1) });
    } else if (e.key === "Enter" && visible[clampedIdx]) {
      e.preventDefault();
      visible[clampedIdx].run();
    }
  };

  for (let i = 0; i < visible.length; i++) {
    const r = visible[i];
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "hd-ctx-item";
    if (i === clampedIdx) {
      btn.style.background = "var(--dt-accent)";
      btn.style.color = "var(--dt-accent-foreground)";
    }
    btn.innerHTML = `<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(
      r.label
    )}</span>${r.meta ? `<span class="hd-kbd">${escapeHtml(r.meta)}</span>` : ""}`;
    btn.onclick = r.run;
    list.appendChild(btn);
  }

  card.append(inputWrap, list);
  setTimeout(() => inp.focus(), 0);
  return card;
}

function renderSessionSwitcher(shell: PiggyShell, shellState: ShellState, store: HermesStore): HTMLElement {
  const s = store.get();
  const card = document.createElement("div");
  card.className = "hd-switcher-card";
  card.setAttribute("data-hermes-switcher", "1");

  const list = shellState.sessions || [];
  if (list.length === 0) {
    card.innerHTML = `<div style="padding:12px;text-align:center;font-size:0.75rem;color:var(--ui-text-tertiary);">No recent sessions</div>`;
    return card;
  }

  list.slice(0, 9).forEach((sess, i) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "hd-ctx-item";
    if (i === s.switcherIndex % list.length) {
      btn.style.background = "var(--dt-accent)";
      btn.style.color = "var(--dt-accent-foreground)";
    }
    btn.innerHTML = `<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(
      sess.title || sess.id.slice(0, 12)
    )}</span><span class="hd-kbd">⌃${i + 1}</span>`;
    btn.onclick = () => {
      shell.selectSession(sess);
      store.set({ overlay: null });
    };
    card.appendChild(btn);
  });
  return card;
}

function renderModelPickerOverlay(shell: PiggyShell, shellState: ShellState, store: HermesStore): HTMLElement {
  const card = document.createElement("div");
  card.className = "hd-palette-card";
  card.setAttribute("data-hermes-model-picker", "1");
  card.innerHTML = `<div style="padding:10px 12px;border-bottom:1px solid var(--dt-border);font-size:0.8125rem;font-weight:600;">Select Model</div>`;
  const list = document.createElement("div");
  list.style.cssText = "padding:6px;overflow-y:auto;display:flex;flex-direction:column;gap:2px;";
  const models = shellState.models || [];
  if (models.length === 0) {
    list.innerHTML = `<div style="padding:12px;color:var(--ui-text-tertiary);font-size:0.75rem;">No models returned by /api/models</div>`;
  } else {
    for (const m of models) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "hd-ctx-item";
      btn.innerHTML = `<span>${m.id === shellState.activeModel ? "✓ " : ""}${escapeHtml(m.model || m.id)}</span><span class="hd-kbd">${escapeHtml(
        m.provider || ""
      )}</span>`;
      btn.onclick = () => {
        shell.setModel(m.id);
        store.set({ overlay: null });
      };
      list.appendChild(btn);
    }
  }
  card.appendChild(list);
  return card;
}

function renderSettingsOverlay(
  shell: PiggyShell,
  shellState: ShellState,
  store: HermesStore,
  applyPresetTheme: (presetId: string) => void
): HTMLElement {
  const s = store.get();
  const card = document.createElement("div");
  card.className = "hd-overlay-card";
  card.setAttribute("data-hermes-settings", "1");

  const header = document.createElement("div");
  header.style.cssText =
    "display:flex;align-items:center;justify-content:space-between;padding:10px 16px;border-bottom:1px solid var(--dt-border);";
  header.innerHTML = `<div style="display:flex;align-items:center;gap:8px;font-weight:600;font-size:0.875rem;">${ICONS.settings(
    15
  )}<span>Settings</span></div>`;
  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.className = "hd-icon-btn";
  closeBtn.innerHTML = ICONS.close(14);
  closeBtn.onclick = () => store.set({ overlay: null });
  header.appendChild(closeBtn);

  const split = document.createElement("div");
  split.style.cssText = "display:flex;flex:1;min-height:0;overflow:hidden;";

  // Left Settings Nav
  const nav = document.createElement("aside");
  nav.style.cssText =
    "width:210px;flex-shrink:0;border-right:1px solid var(--dt-border);background:var(--ui-sidebar-surface-background);padding:10px;overflow-y:auto;display:flex;flex-direction:column;gap:4px;";
  const search = document.createElement("input");
  search.type = "search";
  search.className = "hd-search-input";
  search.style.cssText =
    "border:1px solid var(--dt-border);border-radius:4px;padding:4px 8px;background:var(--dt-input);margin-bottom:6px;";
  search.placeholder = "Filter settings…";
  search.value = s.settingsSearch;
  search.oninput = () => store.set({ settingsSearch: search.value });
  nav.appendChild(search);

  const q = s.settingsSearch.trim().toLowerCase();
  for (const tab of SETTINGS_NAV) {
    if (q && !tab.label.toLowerCase().includes(q) && !tab.group.toLowerCase().includes(q)) continue;
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "hd-nav-btn";
    btn.setAttribute("data-active", String(s.settingsTab === tab.id));
    btn.setAttribute("data-settings-tab", tab.id);
    btn.textContent = tab.label;
    btn.onclick = () => store.set({ settingsTab: tab.id });
    nav.appendChild(btn);
  }

  // Right Settings Content
  const main = document.createElement("div");
  main.style.cssText = "flex:1;min-width:0;overflow-y:auto;padding:20px 28px;display:flex;flex-direction:column;gap:14px;";

  if (s.settingsTab === "model") {
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">Model & Harness</h3>
      <p style="margin:0;font-size:0.78rem;color:var(--ui-text-tertiary);">Active harness: <code>${escapeHtml(
        shellState.activeHarness || "pig-hermes"
      )}</code> · Active model: <code>${escapeHtml(shellState.activeModel || "default")}</code></p>`;
    const row = document.createElement("div");
    row.style.cssText = "display:flex;gap:8px;align-items:center;";
    const pickBtn = document.createElement("button");
    pickBtn.type = "button";
    pickBtn.className = "hd-btn hd-btn-primary";
    pickBtn.textContent = "Choose Model…";
    pickBtn.onclick = () => store.set({ overlay: "model-picker" });
    row.appendChild(pickBtn);
    main.appendChild(row);
  } else if (s.settingsTab === "appearance") {
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">Appearance</h3>`;
    const modeRow = document.createElement("div");
    modeRow.style.cssText = "display:flex;gap:8px;align-items:center;";
    const toggleBtn = document.createElement("button");
    toggleBtn.type = "button";
    toggleBtn.className = "hd-btn";
    toggleBtn.textContent = `Switch to ${shellState.theme === "dark" ? "Light" : "Dark"} mode (⇧X)`;
    toggleBtn.onclick = () => shell.toggleTheme();
    modeRow.appendChild(toggleBtn);
    main.appendChild(modeRow);

    const presetRow = document.createElement("div");
    presetRow.style.cssText = "display:flex;gap:8px;flex-wrap:wrap;";
    for (const p of THEME_PRESETS) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = s.presetId === p.id ? "hd-btn hd-btn-primary" : "hd-btn";
      btn.textContent = p.label;
      btn.onclick = () => applyPresetTheme(p.id);
      presetRow.appendChild(btn);
    }
    main.appendChild(presetRow);

    const simpleBtn = document.createElement("button");
    simpleBtn.type = "button";
    simpleBtn.className = "hd-btn";
    simpleBtn.style.alignSelf = "flex-start";
    simpleBtn.textContent = `Interface tier: ${s.simpleMode ? "Simple" : "Advanced"}`;
    simpleBtn.onclick = () => store.set({ simpleMode: !s.simpleMode, rightOpen: s.simpleMode });
    main.appendChild(simpleBtn);
  } else if (s.settingsTab === "chat") {
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">Chat</h3>`;
    const mkToggle = (label: string, val: boolean, onToggle: () => void) => {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "hd-btn";
      b.style.alignSelf = "flex-start";
      b.textContent = `${val ? "✓ " : ""}${label}`;
      b.onclick = onToggle;
      return b;
    };
    main.append(
      mkToggle("Show reasoning disclosures", s.showReasoning, () => store.set({ showReasoning: !s.showReasoning })),
      mkToggle("Show tool activity rows", s.showToolActivity, () => store.set({ showToolActivity: !s.showToolActivity })),
      mkToggle("Hide inline code diffs", s.hideCodeDiffs, () => store.set({ hideCodeDiffs: !s.hideCodeDiffs }))
    );
  } else if (s.settingsTab === "safety") {
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">Safety & Approvals</h3>`;
    const row = document.createElement("div");
    row.style.cssText = "display:flex;gap:6px;";
    for (const mode of ["manual", "smart", "off"] as const) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = s.approvalMode === mode ? "hd-btn hd-btn-primary" : "hd-btn";
      b.textContent = `Approvals: ${mode}`;
      b.onclick = () => store.set({ approvalMode: mode });
      row.appendChild(b);
    }
    main.appendChild(row);
  } else if (s.settingsTab === "keybinds") {
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">Keybinds</h3>`;
    const table = document.createElement("table");
    table.style.cssText = "width:100%;border-collapse:collapse;font-size:0.78rem;";
    table.innerHTML = WEB_KEYBINDS.map(
      (kb) =>
        `<tr style="border-bottom:1px solid var(--ui-stroke-quaternary);"><td style="padding:6px 4px;color:var(--ui-text-tertiary);">${escapeHtml(
          kb.group
        )}</td><td style="padding:6px 4px;">${escapeHtml(kb.label)}</td><td style="padding:6px 4px;text-align:right;font-family:var(--dt-font-kbd);">${escapeHtml(
          kb.keys
        )}</td></tr>`
    ).join("");
    main.appendChild(table);
  } else if (s.settingsTab === "plugins") {
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">Loaded Piggy Plugins</h3>
      <ul style="margin:0;padding-left:18px;font-size:0.78rem;">${(shellState.loadedPlugins || [])
        .map((p) => `<li><code>${escapeHtml(p)}</code></li>`)
        .join("")}</ul>`;
    const applyBtn = document.createElement("button");
    applyBtn.type = "button";
    applyBtn.className = "hd-btn";
    applyBtn.style.alignSelf = "flex-start";
    applyBtn.textContent = "Reload & Apply Plugins";
    applyBtn.onclick = () => shell.applyPlugins();
    main.appendChild(applyBtn);
  } else if (s.settingsTab === "about") {
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">About PiG · Piggy</h3>
      <p style="margin:0;font-size:0.78rem;color:var(--ui-text-secondary);">Unofficial Hermes Desktop look-alike skin for Piggy, bound to <code>pig-hermes</code>. Not affiliated with Nous Research.</p>`;
    const resetSkin = document.createElement("button");
    resetSkin.type = "button";
    resetSkin.className = "hd-btn";
    resetSkin.style.alignSelf = "flex-start";
    resetSkin.textContent = "Restore Default Piggy UI";
    resetSkin.onclick = () => {
      store.set({ overlay: null });
      shell.setActiveSkin(null);
    };
    main.appendChild(resetSkin);
  } else {
    const meta = SETTINGS_NAV.find((t) => t.id === s.settingsTab);
    main.innerHTML = `<h3 style="margin:0;font-size:1rem;">${escapeHtml(meta?.label || s.settingsTab)}</h3>
      <p style="margin:0;font-size:0.78rem;color:var(--ui-text-tertiary);">Workspace CWD: <code>${escapeHtml(
        shellState.cwd || "."
      )}</code></p>
      <p style="margin:0;font-size:0.78rem;color:var(--ui-text-tertiary);">Additional backend settings for this section are tracked in <code>SHELL-REQUESTS.md</code> where Piggy's shell API does not yet expose dedicated config endpoints.</p>`;
  }

  split.append(nav, main);
  card.append(header, split);
  return card;
}

function renderCommandCenterOverlay(shell: PiggyShell, shellState: ShellState, store: HermesStore): HTMLElement {
  const card = document.createElement("div");
  card.className = "hd-overlay-card";
  card.setAttribute("data-hermes-command-center", "1");

  const header = document.createElement("div");
  header.style.cssText =
    "display:flex;align-items:center;justify-content:space-between;padding:10px 16px;border-bottom:1px solid var(--dt-border);";
  header.innerHTML = `<div style="font-weight:600;font-size:0.875rem;">Command Center</div>`;
  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.className = "hd-icon-btn";
  closeBtn.innerHTML = ICONS.close(14);
  closeBtn.onclick = () => store.set({ overlay: null });
  header.appendChild(closeBtn);

  const body = document.createElement("div");
  body.style.cssText = "flex:1;overflow-y:auto;padding:16px 24px;display:flex;flex-direction:column;gap:14px;font-size:0.8rem;";
  body.innerHTML = `
    <div><strong>Active Harness:</strong> <code>${escapeHtml(shellState.activeHarness || "pig-hermes")}</code></div>
    <div><strong>Workspace:</strong> <code>${escapeHtml(shellState.cwd || ".")}</code></div>
    <div><strong>Sessions:</strong> ${(shellState.sessions || []).length} · <strong>Durable Conversations:</strong> ${
    (shellState.durableConversations || []).length
  } · <strong>Loaded Plugins:</strong> ${(shellState.loadedPlugins || []).length}</div>
  `;
  const refreshBtn = document.createElement("button");
  refreshBtn.type = "button";
  refreshBtn.className = "hd-btn";
  refreshBtn.style.alignSelf = "flex-start";
  refreshBtn.textContent = "Refresh Workspace & Fleet";
  refreshBtn.onclick = () => shell.refreshData();
  body.appendChild(refreshBtn);

  card.append(header, body);
  return card;
}

export function attachKeybinds(shell: PiggyShell, store: HermesStore): () => void {
  const onKeyDown = (e: KeyboardEvent) => {
    const mod = e.metaKey || e.ctrlKey;
    const target = e.target as HTMLElement | null;
    const isEditable =
      Boolean(target) &&
      (target!.tagName === "INPUT" || target!.tagName === "TEXTAREA" || target!.tagName === "SELECT" || target!.isContentEditable);

    // Esc closes overlays/menus
    if (e.key === "Escape") {
      const cur = store.get();
      if (cur.contextMenu) {
        store.set({ contextMenu: null });
        return;
      }
      if (cur.overlay) {
        store.set({ overlay: null, palettePage: "root", paletteQuery: "" });
        return;
      }
    }

    // Cmd+K / Cmd+P -> Command Palette
    if (mod && !e.shiftKey && (e.key.toLowerCase() === "k" || e.key.toLowerCase() === "p")) {
      e.preventDefault();
      store.set({
        overlay: store.get().overlay === "palette" ? null : "palette",
        palettePage: "root",
        paletteQuery: "",
        paletteIndex: 0,
      });
      return;
    }

    // Cmd+, -> Settings
    if (mod && e.key === ",") {
      e.preventDefault();
      store.set({ overlay: store.get().overlay === "settings" ? null : "settings" });
      return;
    }

    // Cmd+. -> Command Center
    if (mod && e.key === ".") {
      e.preventDefault();
      store.set({ overlay: store.get().overlay === "command-center" ? null : "command-center" });
      return;
    }

    // Cmd+/ -> Keybinds panel
    if (mod && e.key === "/") {
      e.preventDefault();
      store.set({ overlay: "settings", settingsTab: "keybinds" });
      return;
    }

    // Cmd+B -> Toggle left sidebar
    if (mod && !e.shiftKey && e.key.toLowerCase() === "b") {
      e.preventDefault();
      store.set({ leftOpen: !store.get().leftOpen });
      return;
    }

    // Cmd+J -> Toggle right sidebar
    if (mod && !e.shiftKey && e.key.toLowerCase() === "j") {
      e.preventDefault();
      store.set({ rightOpen: !store.get().rightOpen });
      return;
    }

    // Cmd+G -> Toggle Review pane
    if (mod && !e.shiftKey && e.key.toLowerCase() === "g") {
      e.preventDefault();
      const cur = store.get();
      if (cur.rightOpen && cur.rightTab === "review") store.set({ rightOpen: false });
      else store.set({ rightOpen: true, rightTab: "review" });
      return;
    }

    // Cmd+Shift+L -> Toggle Preview pane
    if (mod && e.shiftKey && e.key.toLowerCase() === "l") {
      e.preventDefault();
      const cur = store.get();
      if (cur.rightOpen && cur.rightTab === "preview") store.set({ rightOpen: false });
      else store.set({ rightOpen: true, rightTab: "preview" });
      return;
    }

    // Cmd+Shift+S -> Toggle Statusbar
    if (mod && e.shiftKey && e.key.toLowerCase() === "s") {
      e.preventDefault();
      store.set({ statusbarVisible: !store.get().statusbarVisible });
      return;
    }

    // Cmd+\ -> Flip sidebar sides; Cmd+Shift+\ -> Layout edit mode
    if (mod && e.key === "\\") {
      e.preventDefault();
      if (e.shiftKey) store.set({ layoutEditMode: !store.get().layoutEditMode });
      else store.set({ panesFlipped: !store.get().panesFlipped });
      return;
    }

    // Ctrl+` -> Toggle terminal deck
    if (e.ctrlKey && e.key === "`") {
      e.preventDefault();
      store.set({ terminalOpen: !store.get().terminalOpen });
      return;
    }

    // Cmd+Shift+M -> Model picker
    if (mod && e.shiftKey && e.key.toLowerCase() === "m") {
      e.preventDefault();
      store.set({ overlay: "model-picker" });
      return;
    }

    // Cmd+Shift+F -> Focus sidebar search
    if (mod && e.shiftKey && e.key.toLowerCase() === "f") {
      e.preventDefault();
      store.set({ leftOpen: true });
      setTimeout(() => {
        const inp = document.querySelector<HTMLInputElement>('[data-hermes-sidebar-search="1"]');
        inp?.focus();
      }, 20);
      return;
    }

    // Cmd+F -> In-transcript find bar
    if (mod && !e.shiftKey && e.key.toLowerCase() === "f") {
      e.preventDefault();
      store.set({ findBarOpen: !store.get().findBarOpen });
      return;
    }

    // Alt+N -> New session (browser-safe equivalent of Cmd+N)
    if (e.altKey && !mod && e.key.toLowerCase() === "n") {
      e.preventDefault();
      const st = shell.getState();
      shell.createDurableConversation({ title: "New session", cwd: st.cwd, model: st.activeModel });
      return;
    }

    // Ctrl+Tab -> MRU session switcher
    if (e.ctrlKey && e.key === "Tab") {
      e.preventDefault();
      const cur = store.get();
      store.set({
        overlay: "switcher",
        switcherIndex: cur.overlay === "switcher" ? cur.switcherIndex + (e.shiftKey ? -1 : 1) : 0,
      });
      return;
    }

    // Shift+X -> Toggle dark/light theme (when not typing in an input)
    if (!isEditable && !mod && e.shiftKey && e.key === "X") {
      e.preventDefault();
      shell.toggleTheme();
      return;
    }

    // / outside inputs -> focus composer
    if (!isEditable && !mod && e.key === "/") {
      const ta = document.querySelector<HTMLTextAreaElement>('[data-hermes-composer-input="1"]');
      if (ta) {
        e.preventDefault();
        ta.focus();
      }
    }
  };

  window.addEventListener("keydown", onKeyDown);
  return () => window.removeEventListener("keydown", onKeyDown);
}
