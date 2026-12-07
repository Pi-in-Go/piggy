// Command Palette, Settings screen (all tabs), Toasts, and web-honourable keyboard shortcuts.

import { escapeHtml, type PiggyShell, type SessionInfo } from "@piggy/app/v1/web";
import { iconSvg } from "./icons";
import { cycleThinkingLevel } from "./session";
import type { OpenCodeStore, SettingsTab, TabLayout } from "./state";

export interface PaletteEntry {
  id: string;
  group: "Commands" | "Recent sessions" | "Files" | "Settings";
  label: string;
  detail?: string;
  time?: string;
  keys?: string[];
  run: () => void;
}

export function renderCommandPalette(
  host: HTMLElement,
  shell: PiggyShell,
  store: OpenCodeStore,
  onOpenSession: (s: SessionInfo) => void,
  onNewSession: () => void
): void {
  const ui = store.get();
  if (!ui.paletteOpen) return;

  const st = shell.getState();
  const q = ui.paletteQuery.trim().toLowerCase();

  const commands: PaletteEntry[] = [
    { id: "cmd:new", group: "Commands", label: "New session", keys: ["⌘", "T"], run: () => { store.set({ paletteOpen: false }); onNewSession(); } },
    { id: "cmd:home", group: "Commands", label: "Go to Home", keys: ["⌘", "B"], run: () => store.set({ paletteOpen: false, view: "home" }) },
    { id: "cmd:review", group: "Commands", label: "Toggle review", keys: ["⌘", "⇧", "R"], run: () => store.set((p) => ({ paletteOpen: false, sidePanelOpen: !p.sidePanelOpen })) },
    { id: "cmd:sidebar", group: "Commands", label: "Toggle sidebar", keys: ["⌘", "⇧", "B"], run: () => store.set((p) => ({ paletteOpen: false, sidebarOpen: !p.sidebarOpen })) },
    { id: "cmd:settings", group: "Commands", label: "Open Settings", keys: ["⌘", ","], run: () => store.set({ paletteOpen: false, view: "settings" }) },
    { id: "cmd:theme", group: "Commands", label: `Switch to ${st.theme === "dark" ? "Light" : "Dark"} theme`, run: () => { store.set({ paletteOpen: false }); shell.toggleTheme(); } },
    { id: "cmd:model", group: "Commands", label: "Choose model", keys: ["⌘", "M"], run: () => store.set({ paletteOpen: false, modelDialogOpen: true, modelDialogQuery: "" }) },
    { id: "cmd:reopen", group: "Commands", label: "Reopen closed tab", keys: ["⌘", "⇧", "T"], run: () => {
      const uiCur = store.get();
      const [last, ...rest] = uiCur.closedTabs;
      if (!last) { store.set({ paletteOpen: false }); return; }
      store.set({ paletteOpen: false, tabs: [...uiCur.tabs, last], closedTabs: rest, activeTabId: last.id, view: last.kind === "draft" ? "draft" : "session" });
    } },
    { id: "cmd:fork", group: "Commands", label: "Fork session from last turn", run: async () => {
      store.set({ paletteOpen: false });
      const convId = st.activeDurableId || st.activeSessionId;
      const lastUser = [...(st.messages || [])].reverse().find((m) => m.role === "user" && m.entryId);
      if (!convId || !lastUser?.entryId || typeof shell.revertTurn !== "function") {
        store.toast("No durable turn available to fork", "warning");
        return;
      }
      try {
        const forked = await shell.revertTurn(convId, lastUser.entryId);
        if (forked?.id) {
          const title = forked.title || `${st.activeSessionTitle || "Session"} (fork)`;
          const newTab = { id: forked.id, kind: "session" as const, title, sessionId: forked.id };
          store.set((prev) => ({
            tabs: prev.tabs.some((t) => t.id === forked.id) ? prev.tabs : [...prev.tabs, newTab],
            activeTabId: forked.id,
            view: "session",
          }));
        }
        store.toast("Session forked from turn", "success");
      } catch (err) {
        store.toast(err instanceof Error ? err.message : String(err), "danger");
      }
    } },
    { id: "cmd:export", group: "Commands", label: "Export session as Markdown", run: () => {
      store.set({ paletteOpen: false });
      const msgs = st.messages || [];
      const md = msgs.map((m) => `## ${m.role === "user" ? "User" : "Assistant"}\n\n${m.content || ""}`).join("\n\n---\n\n");
      const blob = new Blob([md], { type: "text/markdown;charset=utf-8" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${(st.activeSessionTitle || "session").replace(/[^a-zA-Z0-9._-]+/g, "-")}.md`;
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
      store.toast("Session exported as Markdown", "success");
    } },
  ];
  if (ui.terminalSupported) {
    commands.push({
      id: "cmd:term",
      group: "Commands",
      label: "Toggle terminal",
      keys: ["⌘", "J"],
      run: () => store.set((p) => ({ paletteOpen: false, bottomPanelOpen: !p.bottomPanelOpen })),
    });
  }
  if (Array.isArray(st.thinkingLevels) && st.thinkingLevels.length > 0 && typeof shell.setThinkingLevel === "function") {
    commands.push({
      id: "cmd:variant",
      group: "Commands",
      label: "Cycle thinking level",
      keys: ["⌘", "⇧", "D"],
      run: () => {
        store.set({ paletteOpen: false });
        void cycleThinkingLevel(shell, store);
      },
    });
  }
  // Include Piggy host-registered palette actions
  for (const act of shell.getPaletteActions()) {
    commands.push({
      id: `host:${act.id}`,
      group: "Commands",
      label: act.label,
      detail: act.category,
      run: () => {
        store.set({ paletteOpen: false });
        act.run();
      },
    });
  }

  const relTime = (iso?: string): string => {
    if (!iso) return "";
    const ms = Date.now() - Date.parse(iso);
    if (!Number.isFinite(ms) || ms < 60_000) return "now";
    const mins = Math.floor(ms / 60_000);
    if (mins < 60) return `${mins}m ago`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return `${hrs}h ago`;
    return `${Math.floor(hrs / 24)}d ago`;
  };
  const sessions: PaletteEntry[] = (st.sessions || []).slice(0, 12).map((s) => ({
    id: `sess:${s.id}`,
    group: "Recent sessions",
    label: s.title || "Untitled session",
    detail: s.project || "",
    time: relTime(s.updatedAt),
    run: () => {
      store.set({ paletteOpen: false });
      onOpenSession(s);
    },
  }));
  const files: PaletteEntry[] = q
    ? (st.workspaceFiles || [])
        .filter((f) => f.toLowerCase().includes(q))
        .slice(0, 8)
        .map((f) => ({
          id: `file:${f}`,
          group: "Files",
          label: f,
          run: () => {
            store.set({ paletteOpen: false, sidePanelOpen: true, sidePanelTab: "files" });
            void shell.selectFile(f);
          },
        }))
    : [];

  const preferredIds: Record<string, true> = {
    "cmd:new": true,
    "cmd:home": true,
    "cmd:review": true,
    "cmd:settings": true,
    "cmd:theme": true,
  };
  const all = [...commands, ...sessions, ...files].filter((e) => {
    if (!q) return (e.group === "Commands" && Boolean(preferredIds[e.id])) || e.group === "Recent sessions";
    return e.label.toLowerCase().includes(q) || (e.detail || "").toLowerCase().includes(q);
  });
  const scrim = document.createElement("div");
  scrim.className = "oc-overlay-scrim";
  scrim.setAttribute("data-opencode-palette-scrim", "1");
  scrim.onclick = (e) => {
    if (e.target === scrim) store.set({ paletteOpen: false });
  };

  const dialog = document.createElement("div");
  dialog.className = "oc-palette";
  dialog.setAttribute("role", "dialog");
  dialog.setAttribute("aria-label", "Command palette");
  dialog.setAttribute("data-opencode-palette", "1");

  const inputRow = document.createElement("div");
  inputRow.className = "oc-palette-input-row";
  inputRow.innerHTML = iconSvg("magnifying-glass", 15);
  const input = document.createElement("input");
  input.type = "text";
  input.setAttribute("role", "combobox");
  input.className = "oc-palette-input";
  input.placeholder = "Search files, commands, and sessions";
  input.value = ui.paletteQuery;
  input.oninput = () => store.set({ paletteQuery: input.value });
  input.onkeydown = (e) => {
    if (e.key === "Escape") {
      e.preventDefault();
      store.set({ paletteOpen: false });
    } else if (e.key === "Enter" && all.length > 0) {
      e.preventDefault();
      all[0].run();
    }
  };
  inputRow.appendChild(input);
  dialog.appendChild(inputRow);

  const list = document.createElement("div");
  list.className = "oc-palette-list";
  list.setAttribute("role", "listbox");
  const byGroup = new Map<string, PaletteEntry[]>();
  for (const item of all) {
    const arr = byGroup.get(item.group) || [];
    arr.push(item);
    byGroup.set(item.group, arr);
  }

  let first = true;
  for (const [grp, entries] of byGroup.entries()) {
    const grpEl = document.createElement("div");
    grpEl.setAttribute("role", "group");
    const gh = document.createElement("div");
    gh.className = "oc-palette-group";
    gh.textContent = grp;
    grpEl.appendChild(gh);

    for (const entry of entries) {
      const row = document.createElement("button");
      row.type = "button";
      row.className = "oc-palette-row";
      row.setAttribute("role", "option");
      if (first) {
        row.dataset.selected = "true";
        first = false;
      }
      const left = document.createElement("span");
      left.className = "oc-palette-row-left";
      if (entry.group === "Recent sessions") {
        left.innerHTML = `<span class="oc-avatar">${escapeHtml((entry.detail || "P").slice(0, 1))}</span><span>${escapeHtml(entry.label)}</span>${entry.detail ? `<span class="oc-faint-sm">${escapeHtml(entry.detail)}</span>` : ""}`;
      } else {
        left.textContent = entry.label;
      }
      row.appendChild(left);

      if (entry.keys && entry.keys.length > 0) {
        const kbds = document.createElement("span");
        kbds.className = "oc-kbd-group";
        kbds.innerHTML = entry.keys.map((k) => `<kbd class="oc-kbd">${escapeHtml(k)}</kbd>`).join("");
        row.appendChild(kbds);
      } else if (entry.time) {
        const tm = document.createElement("span");
        tm.className = "oc-faint-sm oc-shrink-0";
        tm.textContent = entry.time;
        row.appendChild(tm);
      }
      row.onclick = entry.run;
      grpEl.appendChild(row);
    }
    list.appendChild(grpEl);
  }

  if (all.length === 0) {
    const empty = document.createElement("div");
    empty.style.cssText = "padding:24px;text-align:center;color:var(--v2-text-text-faint);font-size:13px;";
    empty.textContent = "No matching commands, files, or sessions";
    list.appendChild(empty);
  }

  dialog.appendChild(list);
  scrim.appendChild(dialog);
  host.appendChild(scrim);
  queueMicrotask(() => input.focus());
}

export function renderModelDialog(host: HTMLElement, shell: PiggyShell, store: OpenCodeStore): void {
  const ui = store.get();
  if (!ui.modelDialogOpen) return;
  const st = shell.getState();
  const models = st.models || [];
  const q = ui.modelDialogQuery.trim().toLowerCase();
  const filtered = models.filter((m) => {
    if (!q) return true;
    return `${m.provider || ""} ${m.model || ""} ${m.id}`.toLowerCase().includes(q);
  });

  const scrim = document.createElement("div");
  scrim.className = "oc-overlay-scrim";
  scrim.setAttribute("data-opencode-model-dialog-scrim", "1");
  scrim.onclick = (e) => {
    if (e.target === scrim) store.set({ modelDialogOpen: false });
  };

  const dialog = document.createElement("div");
  dialog.className = "oc-palette";
  dialog.setAttribute("role", "dialog");
  dialog.setAttribute("aria-label", "Choose model");
  dialog.setAttribute("data-opencode-model-dialog", "1");

  const inputWrap = document.createElement("div");
  inputWrap.className = "oc-palette-input-wrap";
  inputWrap.innerHTML = iconSvg("magnifying-glass", 16);

  const input = document.createElement("input");
  input.type = "text";
  input.className = "oc-palette-input";
  input.setAttribute("role", "combobox");
  input.setAttribute("aria-expanded", "true");
  input.placeholder = "Search models...";
  input.value = ui.modelDialogQuery;
  input.oninput = () => store.set({ modelDialogQuery: input.value });
  input.onkeydown = (e) => {
    if (e.key === "Escape") {
      e.preventDefault();
      store.set({ modelDialogOpen: false });
    } else if (e.key === "Enter" && filtered[0]) {
      e.preventDefault();
      shell.setModel(filtered[0].id);
      store.set({ modelDialogOpen: false });
      store.toast(`Model set to ${filtered[0].model || filtered[0].id}`, "info");
    }
  };
  inputWrap.appendChild(input);
  dialog.appendChild(inputWrap);

  const list = document.createElement("div");
  list.className = "oc-palette-list";
  list.setAttribute("role", "listbox");

  const byProvider = new Map<string, typeof filtered>();
  for (const m of filtered) {
    const p = m.provider || "Models";
    const arr = byProvider.get(p) || [];
    arr.push(m);
    byProvider.set(p, arr);
  }
  for (const [prov, items] of byProvider.entries()) {
    const grpEl = document.createElement("div");
    grpEl.setAttribute("role", "group");
    const lbl = document.createElement("div");
    lbl.className = "oc-palette-group-label";
    lbl.textContent = prov;
    grpEl.appendChild(lbl);
    for (const m of items) {
      const row = document.createElement("button");
      row.type = "button";
      row.className = "oc-palette-row";
      row.setAttribute("role", "option");
      const active = m.id === st.activeModel;
      row.setAttribute("aria-selected", String(active));
      row.dataset.active = String(active);
      const left = document.createElement("span");
      left.className = "oc-row-gap-8";
      left.innerHTML = `${iconSvg(active ? "check" : "models", 14)}<span>${escapeHtml(m.model || m.id)}</span>`;
      row.appendChild(left);
      const meta: string[] = [];
      if (typeof m.contextWindow === "number" && m.contextWindow > 0) {
        meta.push(`${Math.round(m.contextWindow / 1000)}k`);
      } else if (m.context) {
        meta.push(m.context);
      }
      if (m.thinking) meta.push("thinking");
      if (meta.length > 0) {
        const metaEl = document.createElement("span");
        metaEl.className = "oc-faint-xs";
        metaEl.textContent = meta.join(" · ");
        row.appendChild(metaEl);
      }
      row.onclick = () => {
        shell.setModel(m.id);
        store.set({ modelDialogOpen: false });
        store.toast(`Model set to ${m.model || m.id}`, "info");
      };
      grpEl.appendChild(row);
    }
    list.appendChild(grpEl);
  }
  if (filtered.length === 0) {
    const empty = document.createElement("div");
    empty.className = "oc-palette-empty";
    empty.textContent = models.length === 0 ? "No models reported by active harness" : "No matching models";
    list.appendChild(empty);
  }
  dialog.appendChild(list);
  scrim.appendChild(dialog);
  host.appendChild(scrim);
  queueMicrotask(() => input.focus());
}

const SETTINGS_GROUPS: Array<Array<{ id: SettingsTab; icon: string; label: string }>> = [
  [
    { id: "general", icon: "sliders", label: "Preferences" },
    { id: "appearance", icon: "appearance", label: "Appearance" },
    { id: "shortcuts", icon: "keyboard", label: "Shortcuts" },
  ],
  [
    { id: "providers", icon: "providers", label: "Providers" },
    { id: "models", icon: "models", label: "Models" },
    { id: "extensions", icon: "extensions", label: "Extensions" },
  ],
  [
    { id: "about", icon: "info", label: "About" },
  ],
];

function makeSwitchRow(
  title: string,
  desc: string,
  checked: boolean,
  onToggle: (next: boolean) => void
): HTMLElement {
  const row = document.createElement("div");
  row.className = "oc-settings-row";
  row.innerHTML = `<div><div class="oc-settings-row-title">${escapeHtml(title)}</div><div class="oc-settings-row-desc">${escapeHtml(desc)}</div></div>`;
  const sw = document.createElement("button");
  sw.type = "button";
  sw.className = "oc-switch";
  sw.setAttribute("role", "switch");
  sw.setAttribute("aria-checked", String(checked));
  sw.innerHTML = `<span class="oc-switch-thumb"></span>`;
  sw.onclick = () => onToggle(!checked);
  row.appendChild(sw);
  return row;
}

export function renderSettingsScreen(
  host: HTMLElement,
  shell: PiggyShell,
  store: OpenCodeStore
): void {
  const st = shell.getState();
  const ui = store.get();
  host.innerHTML = "";

  const screen = document.createElement("div");
  screen.className = "oc-settings-screen";
  screen.setAttribute("data-opencode-settings", "1");
  // Left navigation rail
  const nav = document.createElement("aside");
  nav.className = "oc-settings-nav";
  nav.setAttribute("aria-label", "Settings navigation");

  const back = document.createElement("button");
  back.type = "button";
  back.className = "oc-settings-back";
  back.innerHTML = `${iconSvg("arrow-left", 14)}<span>Back to app</span>`;
  back.onclick = () => store.set({ view: st.activeSessionId ? "session" : "home" });
  nav.appendChild(back);

  const search = document.createElement("div");
  search.className = "oc-settings-search";
  search.innerHTML = iconSvg("magnifying-glass", 14);
  const sInput = document.createElement("input");
  sInput.type = "text";
  sInput.setAttribute("role", "combobox");
  sInput.placeholder = "Search";
  sInput.value = ui.settingsSearch;
  sInput.oninput = () => store.set({ settingsSearch: sInput.value });
  search.appendChild(sInput);
  nav.appendChild(search);

  const tabsWrap = document.createElement("div");
  tabsWrap.className = "oc-settings-tabs-strip";
  tabsWrap.setAttribute("role", "tablist");
  const q = ui.settingsSearch.trim().toLowerCase();
  SETTINGS_GROUPS.forEach((group, gi) => {
    if (gi > 0) {
      const sep = document.createElement("div");
      sep.className = "oc-settings-group-sep";
      tabsWrap.appendChild(sep);
    }
    for (const item of group) {
      if (q && !item.label.toLowerCase().includes(q)) continue;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "oc-settings-tab";
      btn.setAttribute("role", "tab");
      btn.dataset.active = String(ui.settingsTab === item.id);
      btn.setAttribute("data-opencode-settings-tab", item.id);
      btn.innerHTML = `${iconSvg(item.icon, 15)}<span>${escapeHtml(item.label)}</span>`;
      btn.onclick = () => store.set({ settingsTab: item.id });
      tabsWrap.appendChild(btn);
    }
  });
  nav.appendChild(tabsWrap);
  // Right settings body
  const body = document.createElement("section");
  body.className = "oc-settings-body";

  const titleMap: Record<SettingsTab, [string, string]> = {
    general: ["Preferences", "Customize interface layout and session behavior"],
    appearance: ["Appearance", "Color scheme and tab layout"],
    shortcuts: ["Shortcuts", "Keyboard shortcuts honored in web sessions"],
    providers: ["Providers", "Connected harnesses discovered by Piggy"],
    models: ["Models", "Available models exposed by Piggy"],
    extensions: ["Extensions", "Loaded Piggy plugins"],
    about: ["About", "PiG with the unofficial OpenCode look-alike skin"],
  };
  const [title, desc] = titleMap[ui.settingsTab];

  const hdr = document.createElement("div");
  hdr.className = "oc-settings-hdr";
  hdr.innerHTML = `<div><h1 class="oc-settings-title">${escapeHtml(title)}</h1><p class="oc-settings-desc">${escapeHtml(desc)}</p></div>`;
  body.appendChild(hdr);
  if (ui.settingsTab === "general") {
    const secHdr = document.createElement("h3");
    secHdr.className = "oc-settings-section-title";
    secHdr.textContent = "General";
    body.appendChild(secHdr);
  }

  const card = document.createElement("div");
  card.className = "oc-settings-card";

  if (ui.settingsTab === "general") {
    // Interface layout row (Top tabs / Side tabs / Inbox) with upstream-matching visual sketches
    const layoutRow = document.createElement("div");
    layoutRow.className = "oc-settings-row";
    layoutRow.dataset.stackMobile = "true";
    layoutRow.innerHTML = `<div><div class="oc-settings-row-title">Interface layout</div><div class="oc-settings-row-desc">Choose how you switch between sessions and keep track of what's running</div></div>`;
    const picker = document.createElement("fieldset");
    picker.className = "oc-layout-picker";
    picker.innerHTML = `<legend class="oc-sr-only">Interface layout</legend>`;
    const layouts: Array<{ id: TabLayout; label: string; sketch: string }> = [
      {
        id: "horizontal",
        label: "Top tabs",
        sketch: `<span class="oc-sketch" data-mode="top"><span class="oc-sketch-tabs"><span class="oc-sketch-tab" data-active="true"></span><span class="oc-sketch-tab"></span><span class="oc-sketch-tab"></span></span></span>`,
      },
      {
        id: "vertical",
        label: "Side tabs",
        sketch: `<span class="oc-sketch" data-mode="side"><span class="oc-sketch-list"><span class="oc-sketch-row" data-active="true"></span><span class="oc-sketch-row"></span><span class="oc-sketch-row"></span></span></span>`,
      },
      {
        id: "inbox",
        label: "Inbox",
        sketch: `<span class="oc-sketch" data-mode="inbox"><span class="oc-sketch-list"><span class="oc-sketch-row" data-active="true"></span><span class="oc-sketch-row"></span><span class="oc-sketch-row"></span></span></span>`,
      },
    ];
    for (const l of layouts) {
      const checked = ui.tabLayout === l.id;
      const c = document.createElement("label");
      c.className = "oc-layout-card";
      c.dataset.checked = String(checked);
      c.setAttribute("data-opencode-layout-option", l.id);
      c.innerHTML = `${l.sketch}<span class="oc-layout-name">${escapeHtml(l.label)}</span>${checked ? `<span class="oc-layout-check">${iconSvg("check", 11)}</span>` : ""}`;
      c.onclick = () => store.set({ tabLayout: l.id, sidebarOpen: l.id !== "horizontal" });
      picker.appendChild(c);
    }
    layoutRow.appendChild(picker);
    card.appendChild(layoutRow);

    const followRow = document.createElement("div");
    followRow.className = "oc-settings-row";
    followRow.innerHTML = `<div><div class="oc-settings-row-title">Follow-up behavior</div><div class="oc-settings-row-desc">Choose whether messages sent while streaming steer or queue</div></div>`;
    const followSel = document.createElement("select");
    followSel.className = "oc-select";
    for (const [val, lbl] of [["steer", "Steer"], ["queue", "Queue"]]) {
      const opt = document.createElement("option");
      opt.value = val;
      opt.textContent = lbl;
      opt.selected = ui.followUpBehavior === val;
      followSel.appendChild(opt);
    }
    followSel.onchange = () => store.set({ followUpBehavior: followSel.value as "steer" | "queue" });
    followRow.appendChild(followSel);
    card.appendChild(followRow);

    card.appendChild(
      makeSwitchRow(
        "Wrap lines",
        "Wrap long lines in diffs and code blocks",
        ui.wrapLines,
        (v) => store.set({ wrapLines: v })
      )
    );
  } else if (ui.settingsTab === "appearance") {
    const themeRow = document.createElement("div");
    themeRow.className = "oc-settings-row";
    themeRow.innerHTML = `<div><div class="oc-settings-row-title">Color scheme</div><div class="oc-settings-row-desc">Switch between dark and light v2 color tokens</div></div>`;
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "oc-btn-neutral";
    btn.textContent = st.theme === "dark" ? "Dark (switch to Light)" : "Light (switch to Dark)";
    btn.onclick = () => shell.toggleTheme();
    themeRow.appendChild(btn);
    card.appendChild(themeRow);

    const layoutRow = document.createElement("div");
    layoutRow.className = "oc-settings-row";
    layoutRow.innerHTML = `<div><div class="oc-settings-row-title">Tab layout</div><div class="oc-settings-row-desc">Horizontal strip, vertical sidebar with hover-peek, or inbox</div></div>`;
    const sel = document.createElement("select");
    sel.className = "oc-select";
    for (const [val, lbl] of [["horizontal", "Top tabs"], ["vertical", "Side tabs"], ["inbox", "Inbox"]]) {
      const opt = document.createElement("option");
      opt.value = val;
      opt.textContent = lbl;
      opt.selected = ui.tabLayout === val;
      sel.appendChild(opt);
    }
    sel.onchange = () => store.set({ tabLayout: sel.value as TabLayout, sidebarOpen: sel.value !== "horizontal" });
    layoutRow.appendChild(sel);
    card.appendChild(layoutRow);
  } else if (ui.settingsTab === "shortcuts") {
    const shortcuts: Array<[string, string]> = [
      ["Open Command Palette", "⌘K / ⌘P"],
      ["New Session", "⌘T / ⌘N"],
      ["Go to Home", "⌘B"],
      ["Toggle Sidebar", "⌘⇧B"],
      ["Toggle Review Side Panel", "⌘⇧R"],
      ["Open Settings", "⌘,"],
      ["Find in Session", "⌘F"],
      ["Toggle Shell Mode", "⌘⇧X"],
    ];
    if (ui.terminalSupported) {
      shortcuts.push(["Toggle Terminal", "⌘J"]);
    }
    if (Array.isArray(st.thinkingLevels) && st.thinkingLevels.length > 0) {
      shortcuts.push(["Cycle Thinking Level", "⌘⇧D"]);
    }
    for (const [label, keys] of shortcuts) {
      const row = document.createElement("div");
      row.className = "oc-settings-row";
      row.innerHTML = `<span class="oc-settings-row-title">${escapeHtml(label)}</span><kbd class="oc-kbd">${escapeHtml(keys)}</kbd>`;
      card.appendChild(row);
    }
  } else if (ui.settingsTab === "providers") {
    for (const h of st.harnesses || []) {
      const row = document.createElement("div");
      row.className = "oc-settings-row";
      row.innerHTML = `<div><div class="oc-settings-row-title">${escapeHtml(h.name || h.id)}</div><div class="oc-settings-row-desc">${escapeHtml(h.binaryPath || h.id)}</div></div><span class="${h.available ? "oc-status-ok" : "oc-faint-sm"}">${h.available ? "Available" : "Missing"}</span>`;
      card.appendChild(row);
    }
  } else if (ui.settingsTab === "models") {
    for (const m of st.models || []) {
      const row = document.createElement("div");
      row.className = "oc-settings-row";
      const ctxTxt = typeof m.contextWindow === "number" && m.contextWindow > 0 ? ` · ${m.contextWindow.toLocaleString()} ctx` : "";
      row.innerHTML = `<div><div class="oc-settings-row-title">${escapeHtml(m.model || m.id)}</div><div class="oc-settings-row-desc">${escapeHtml((m.provider || "") + ctxTxt)}</div></div>`;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = st.activeModel === m.id ? "oc-btn-accent" : "oc-btn-neutral";
      btn.textContent = st.activeModel === m.id ? "Active" : "Select";
      btn.onclick = () => shell.setModel(m.id);
      row.appendChild(btn);
      card.appendChild(row);
    }
  } else if (ui.settingsTab === "extensions") {
    for (const p of st.loadedPlugins || []) {
      const row = document.createElement("div");
      row.className = "oc-settings-row";
      row.innerHTML = `<span class="oc-settings-row-title">${escapeHtml(p)}</span><span class="oc-status-ok">Loaded</span>`;
      card.appendChild(row);
    }
  } else {
    const row = document.createElement("div");
    row.className = "oc-settings-row";
    row.innerHTML = `<div><div class="oc-settings-row-title">PiG · Piggy</div><div class="oc-settings-row-desc">Unofficial look-alike skin of the OpenCode GUI layout, bound to harness pig-opencode. Not affiliated with OpenCode or Anomaly.</div></div>`;
    card.appendChild(row);
  }
  body.appendChild(card);
  screen.append(nav, body);
  host.appendChild(screen);
}

export function renderToasts(host: HTMLElement, store: OpenCodeStore): void {
  const toasts = store.get().toasts;
  if (toasts.length === 0) return;
  const reg = document.createElement("div");
  reg.className = "oc-toast-region";
  reg.setAttribute("data-opencode-toasts", "1");
  for (const t of toasts) {
    const el = document.createElement("div");
    el.className = "oc-toast";
    el.innerHTML = `<span>${escapeHtml(t.title)}</span>`;
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "oc-tb-btn";
    btn.innerHTML = iconSvg("close", 13);
    btn.onclick = () => store.dismissToast(t.id);
    el.appendChild(btn);
    reg.appendChild(el);
  }
  host.appendChild(reg);
}

export function attachKeybinds(
  shell: PiggyShell,
  store: OpenCodeStore,
  onNewSession: () => void
): () => void {
  const onKeyDown = (e: KeyboardEvent) => {
    const mod = e.metaKey || e.ctrlKey;
    const key = e.key.toLowerCase();

    if (mod && (key === "k" || key === "p") && !e.shiftKey) {
      e.preventDefault();
      store.set((p) => ({ paletteOpen: !p.paletteOpen, paletteQuery: "" }));
      return;
    }
    if (mod && key === "," && !e.shiftKey) {
      e.preventDefault();
      store.set((p) => ({ view: p.view === "settings" ? "home" : "settings" }));
      return;
    }
    if (mod && e.shiftKey && key === "b") {
      e.preventDefault();
      store.set((p) => ({ sidebarOpen: !p.sidebarOpen }));
      return;
    }
    if (mod && !e.shiftKey && key === "b") {
      e.preventDefault();
      store.set((p) => ({ view: p.view === "home" ? "session" : "home" }));
      return;
    }
    if (mod && !e.shiftKey && (key === "t" || key === "n")) {
      // Only intercept if focus is not inside an input/textarea unless Alt is held
      const tag = (document.activeElement?.tagName || "").toLowerCase();
      if (tag !== "input" && tag !== "textarea") {
        e.preventDefault();
        onNewSession();
      }
      return;
    }
    if (mod && !e.shiftKey && key === "j" && store.get().terminalSupported) {
      e.preventDefault();
      store.set((p) => ({ bottomPanelOpen: !p.bottomPanelOpen }));
      return;
    }
    if (mod && e.shiftKey && key === "r") {
      e.preventDefault();
      store.set((p) => ({ sidePanelOpen: !p.sidePanelOpen }));
      return;
    }
    if (mod && !e.shiftKey && key === "f" && store.get().view === "session") {
      e.preventDefault();
      store.set((p) => ({ timelineSearchOpen: !p.timelineSearchOpen }));
      return;
    }
    if (mod && e.shiftKey && key === "x") {
      e.preventDefault();
      store.set((p) => ({ composerMode: p.composerMode === "shell" ? "normal" : "shell" }));
      return;
    }
    if (mod && !e.shiftKey && key === "m") {
      e.preventDefault();
      store.set((p) => ({ modelDialogOpen: !p.modelDialogOpen, modelDialogQuery: "" }));
      return;
    }
    if (mod && e.shiftKey && key === "t") {
      e.preventDefault();
      const uiCur = store.get();
      const [last, ...rest] = uiCur.closedTabs;
      if (last) {
        store.set({ tabs: [...uiCur.tabs, last], closedTabs: rest, activeTabId: last.id, view: last.kind === "draft" ? "draft" : "session" });
      }
      return;
    }
    if (mod && !e.shiftKey && !e.altKey && (key === "[" || key === "]")) {
      const tag = (document.activeElement?.tagName || "").toLowerCase();
      if (tag !== "input" && tag !== "textarea") {
        e.preventDefault();
        const uiCur = store.get();
        const nextIdx = key === "[" ? uiCur.navIndex - 1 : uiCur.navIndex + 1;
        const entry = uiCur.navHistory[nextIdx];
        if (entry) {
          store.set({ view: entry.view, activeTabId: entry.tabId, navIndex: nextIdx });
        }
        return;
      }
    }
    if (mod && e.altKey && (key === "[" || key === "]")) {
      const turns = Array.from(document.querySelectorAll<HTMLElement>('[data-opencode-msg="user"]'));
      if (turns.length > 0) {
        e.preventDefault();
        const sc = document.querySelector<HTMLElement>("[data-opencode-timeline]");
        const curTop = sc ? sc.scrollTop : 0;
        const target = key === "["
          ? [...turns].reverse().find((t) => t.offsetTop < curTop - 10) || turns[0]
          : turns.find((t) => t.offsetTop > curTop + 10) || turns[turns.length - 1];
        target?.scrollIntoView({ behavior: "smooth", block: "start" });
        return;
      }
    }
    // Two-stroke chord engine (g -> h home, g -> s settings, g -> n new session; Esc cancels)
    const tag = (document.activeElement?.tagName || "").toLowerCase();
    if (tag !== "input" && tag !== "textarea" && !mod && !e.altKey) {
      const pending = store.get().pendingChord;
      if (pending === "g") {
        if (key === "escape") {
          store.set({ pendingChord: null });
          return;
        }
        store.set({ pendingChord: null });
        if (key === "h") { e.preventDefault(); store.set({ view: "home" }); return; }
        if (key === "s") { e.preventDefault(); store.set({ view: "settings" }); return; }
        if (key === "n") { e.preventDefault(); onNewSession(); return; }
      } else if (key === "g" && !e.shiftKey) {
        store.set({ pendingChord: "g" });
        return;
      }
    }
    if (mod && e.shiftKey && key === "d") {
      e.preventDefault();
      void cycleThinkingLevel(shell, store);
      return;
    }
    if (mod && key >= "1" && key <= "9") {
      const idx = Number(key) - 1;
      const tabs = store.get().tabs;
      if (tabs[idx]) {
        e.preventDefault();
        store.set({ activeTabId: tabs[idx].id, view: tabs[idx].kind === "draft" ? "draft" : "session" });
      }
    }
  };

  window.addEventListener("keydown", onKeyDown);
  return () => window.removeEventListener("keydown", onKeyDown);
}
