// Right sidebar docking panel (38px tab strip + 38px pane header = 76px aligned with conversation header),
// full-page Plugins & Automation tasks panels, Settings modal (824x800, 28px panel radius),
// and Keyboard Shortcuts reference overlay.

import { escapeHtml, type PiggyShell, type ShellState } from "@piggy/app/v1/web";
import { svgIcon } from "./icons";
import type { DshStore, PermissionPreset, SettingsSectionId, WorkDetailsMode } from "./state";
export function renderRightSidebar(
  el: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: DshStore,
  isNarrow: boolean
): void {
  const ui = store.get();
  el.className = "dsh-rightbar-col";
  el.dataset.open = ui.rightbarOpen ? "true" : "false";
  el.dataset.fullscreen = ui.rightbarFullscreen || (isNarrow && ui.rightbarOpen) ? "true" : "false";
  el.innerHTML = "";
  if (!ui.rightbarOpen) return;

  // 1. 38px Tab Strip
  const strip = document.createElement("div");
  strip.className = "dsh-right-tabstrip";

  const tabsWrap = document.createElement("div");
  tabsWrap.className = "dsh-right-tabs";
  tabsWrap.setAttribute("role", "tablist");

  for (const tab of ui.rightTabs) {
    const isActive = tab.id === ui.activeRightTabId;
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "dsh-right-tab";
    btn.setAttribute("role", "tab");
    btn.dataset.active = isActive ? "true" : "false";
    btn.innerHTML = `<span>${escapeHtml(tab.title)}</span>`;
    btn.onclick = () => store.set({ activeRightTabId: tab.id });

    const closeBtn = document.createElement("span");
    closeBtn.innerHTML = svgIcon("close", 11);
    closeBtn.style.display = "inline-flex";
    closeBtn.style.opacity = "0.6";
    closeBtn.onclick = (ev) => {
      ev.stopPropagation();
      store.closeRightTab(tab.id);
    };
    btn.appendChild(closeBtn);
    tabsWrap.appendChild(btn);
  }
  strip.appendChild(tabsWrap);

  const stripActions = document.createElement("div");
  stripActions.style.display = "flex";
  stripActions.style.alignItems = "center";
  stripActions.style.gap = "2px";

  const plusBtn = document.createElement("button");
  plusBtn.type = "button";
  plusBtn.className = "dsh-icon-btn";
  plusBtn.setAttribute("aria-label", "New tab");
  plusBtn.innerHTML = svgIcon("plus", 14);
  plusBtn.onclick = () => store.openRightTab("guide", "New Tab");
  stripActions.appendChild(plusBtn);

  const fsBtn = document.createElement("button");
  fsBtn.type = "button";
  fsBtn.className = "dsh-icon-btn";
  fsBtn.setAttribute("aria-label", "Toggle fullscreen");
  fsBtn.innerHTML = svgIcon("fullscreen", 14);
  fsBtn.onclick = () => store.set({ rightbarFullscreen: !ui.rightbarFullscreen });
  stripActions.appendChild(fsBtn);

  const closeRightBtn = document.createElement("button");
  closeRightBtn.type = "button";
  closeRightBtn.className = "dsh-icon-btn";
  closeRightBtn.setAttribute("aria-label", "Close right sidebar");
  closeRightBtn.innerHTML = svgIcon("close", 14);
  closeRightBtn.onclick = () => store.set({ rightbarOpen: false, rightbarFullscreen: false });
  stripActions.appendChild(closeRightBtn);

  strip.appendChild(stripActions);
  el.appendChild(strip);

  // 2. 38px Pane Header
  const activeTab = ui.rightTabs.find((t) => t.id === ui.activeRightTabId) || ui.rightTabs[0];
  const paneHead = document.createElement("div");
  paneHead.className = "dsh-right-pane-header";
  paneHead.innerHTML = `<span>${escapeHtml(activeTab?.filePath || activeTab?.title || "Workspace")}</span>`;
  el.appendChild(paneHead);

  // 3. Pane Body
  const body = document.createElement("div");
  body.className = "dsh-right-pane-body";

  if (!activeTab || activeTab.kind === "guide") {
    const grid = document.createElement("div");
    grid.className = "dsh-card-grid";
    const entries: Array<{ kind: "files" | "changes" | "terminal"; title: string; desc: string; icon: "folder-open" | "files-diff" | "terminal" }> = [
      { kind: "files", title: "Files", desc: "Browse workspace files and preview documents", icon: "folder-open" },
      { kind: "changes", title: "Changes Review", desc: "Inspect git diff hunks across modified files", icon: "files-diff" },
      { kind: "terminal", title: "Terminal", desc: "Interactive shell tab (requires PTY shell API)", icon: "terminal" },
    ];
    for (const entry of entries) {
      const card = document.createElement("button");
      card.type = "button";
      card.className = "dsh-card";
      card.style.cursor = "pointer";
      card.style.textAlign = "left";
      card.style.border = "0";
      card.innerHTML = `<div style="display:flex;align-items:center;gap:8px;font-weight:500">${svgIcon(entry.icon, 16)}<span>${entry.title}</span></div><div style="font-size:12px;color:var(--dsw-alias-label-tertiary)">${entry.desc}</div>`;
      card.onclick = () => store.openRightTab(entry.kind, entry.title);
      grid.appendChild(card);
    }
    body.appendChild(grid);
  } else if (activeTab.kind === "files") {
    const files = shellState.workspaceFiles || [];
    if (files.length === 0) {
      body.innerHTML = `<div style="color:var(--dsw-alias-label-tertiary);font-size:13px">No workspace files indexed yet.</div>`;
    } else {
      for (const f of files.slice(0, 120)) {
        const row = document.createElement("button");
        row.type = "button";
        row.className = "dsh-file-row";
        row.innerHTML = `${svgIcon("file", 14)}<span>${escapeHtml(f)}</span>`;
        row.onclick = () => {
          void shell.selectFile(f);
          store.openRightTab("preview", f.split("/").pop() || f, f);
        };
        body.appendChild(row);
      }
    }
  } else if (activeTab.kind === "preview") {
    const pre = document.createElement("pre");
    pre.className = "dsh-code-pre";
    pre.style.background = "var(--dsw-alias-markdown-code-block)";
    pre.style.borderRadius = "var(--dsw-radius-md)";
    pre.style.padding = "12px";
    pre.textContent = shellState.selectedFileContent || `// Select a file to preview (${activeTab.filePath || ""})`;
    body.appendChild(pre);
  } else if (activeTab.kind === "changes") {
    const diff = shellState.gitDiff || "";
    if (!diff.trim()) {
      body.innerHTML = `<div style="color:var(--dsw-alias-label-tertiary);font-size:13px">Working tree clean — no uncommitted diffs.</div>`;
    } else {
      const pre = document.createElement("pre");
      pre.className = "dsh-code-pre";
      pre.innerHTML = diff
        .split("\n")
        .map((line) => {
          if (line.startsWith("+") && !line.startsWith("+++")) return `<span class="dsh-diff-add">${escapeHtml(line)}</span>`;
          if (line.startsWith("-") && !line.startsWith("---")) return `<span class="dsh-diff-del">${escapeHtml(line)}</span>`;
          return `<span>${escapeHtml(line)}</span>`;
        })
        .join("\n");
      body.appendChild(pre);
    }
  } else if (activeTab.kind === "terminal") {
    body.innerHTML = `<div class="dsh-card"><strong>Interactive Terminal</strong><div style="font-size:12px;color:var(--dsw-alias-label-tertiary)">Requires Piggy PTY WebSocket shell API (requested in SHELL-REQUESTS.md).</div></div>`;
  }

  el.appendChild(body);
}

export function renderPluginsPage(
  el: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: DshStore
): void {
  const wrap = document.createElement("div");
  wrap.className = "dsh-page-wrap";
  const inner = document.createElement("div");
  inner.className = "dsh-page-inner";

  const head = document.createElement("div");
  head.className = "dsh-page-head";
  head.innerHTML = `<h1 class="dsh-page-title">Plugins</h1>`;
  const applyBtn = document.createElement("button");
  applyBtn.type = "button";
  applyBtn.className = "dsh-outline-btn";
  applyBtn.textContent = shellState.applying ? "Applying..." : "Reload Plugins";
  applyBtn.onclick = () => {
    void shell.applyPlugins();
    store.showToast("Applying plugins...");
  };
  head.appendChild(applyBtn);
  inner.appendChild(head);

  const grid = document.createElement("div");
  grid.className = "dsh-card-grid";
  const plugins = shellState.loadedPlugins || [];
  if (plugins.length === 0) {
    grid.innerHTML = `<div class="dsh-card"><strong>No plugins loaded</strong><div style="font-size:12px;color:var(--dsw-alias-label-tertiary)">Install plugins in your Piggy plugins directory and reload.</div></div>`;
  } else {
    for (const name of plugins) {
      const card = document.createElement("div");
      card.className = "dsh-card";
      card.innerHTML =
        `<div style="display:flex;align-items:center;justify-content:space-between;gap:8px">` +
          `<strong>${escapeHtml(name)}</strong>` +
          `<span class="dsh-exit-badge">active</span>` +
        `</div>` +
        `<div style="font-size:12px;color:var(--dsw-alias-label-tertiary)">Loaded via Piggy Chord runtime</div>`;
      grid.appendChild(card);
    }
  }
  inner.appendChild(grid);
  wrap.appendChild(inner);
  el.appendChild(wrap);
}

export function renderSchedulesPage(
  el: HTMLElement,
  store: DshStore
): void {
  const ui = store.get();
  const wrap = document.createElement("div");
  wrap.className = "dsh-page-wrap";
  const inner = document.createElement("div");
  inner.className = "dsh-page-inner";

  const head = document.createElement("div");
  head.className = "dsh-page-head";
  head.innerHTML = `<h1 class="dsh-page-title">Automation tasks</h1>`;
  const addBtn = document.createElement("button");
  addBtn.type = "button";
  addBtn.className = "dsh-outline-btn";
  addBtn.textContent = "+ New task";
  addBtn.onclick = () => {
    const title = window.prompt("Task title:", "Weekly release summary");
    if (!title || !title.trim()) return;
    store.set({
      schedules: [
        ...ui.schedules,
        {
          id: `sched-${Date.now().toString(36)}`,
          title: title.trim(),
          prompt: "Summarize recent changes.",
          frequency: "Weekly (Mon 09:00)",
          timezone: "UTC",
          status: "active",
          lastRun: "Never",
          nextRun: "Next Monday 09:00",
        },
      ],
    });
  };
  head.appendChild(addBtn);
  inner.appendChild(head);

  const grid = document.createElement("div");
  grid.className = "dsh-card-grid";
  for (const task of ui.schedules) {
    const card = document.createElement("div");
    card.className = "dsh-card";
    card.innerHTML =
      `<div style="display:flex;align-items:center;justify-content:space-between;gap:8px">` +
        `<strong>${escapeHtml(task.title)}</strong>` +
        `<span class="dsh-exit-badge">${escapeHtml(task.status)}</span>` +
      `</div>` +
      `<div style="font-size:12px;color:var(--dsw-alias-label-secondary)">${escapeHtml(task.frequency)} · ${escapeHtml(task.timezone)}</div>` +
      `<div style="font-size:12px;color:var(--dsw-alias-label-tertiary)">${escapeHtml(task.prompt)}</div>`;
    grid.appendChild(card);
  }
  inner.appendChild(grid);
  wrap.appendChild(inner);
  el.appendChild(wrap);
}

export function renderSettingsModal(
  parent: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: DshStore
): void {
  const ui = store.get();
  if (!ui.settingsOpen) return;

  const overlay = document.createElement("div");
  overlay.className = "dsh-modal-overlay";
  overlay.setAttribute("role", "dialog");
  overlay.setAttribute("aria-modal", "true");
  overlay.setAttribute("aria-label", "Settings");

  const mask = document.createElement("div");
  mask.className = "dsh-modal-mask";
  mask.onclick = () => store.set({ settingsOpen: false });
  overlay.appendChild(mask);

  const panel = document.createElement("div");
  panel.className = "dsh-settings-panel";
  panel.setAttribute("data-dsh-rounded", "");

  // Title cell
  const titleEl = document.createElement("div");
  titleEl.className = "dsh-settings-title";
  titleEl.textContent = "Settings";
  panel.appendChild(titleEl);

  // Left navigation rail
  const nav = document.createElement("nav");
  nav.className = "dsh-settings-nav";
  nav.setAttribute("aria-label", "Settings sections");

  const sections: Array<{ id: SettingsSectionId; label: string; icon: "settings" | "database" | "plugins" | "preset" | "remote" | "keyboard" }> = [
    { id: "general", label: "General", icon: "settings" },
    { id: "models", label: "Models", icon: "database" },
    { id: "plugins", label: "Plugins", icon: "plugins" },
    { id: "presets", label: "Agent presets", icon: "preset" },
    { id: "remote", label: "Remote connection", icon: "remote" },
    { id: "shortcuts", label: "Shortcuts", icon: "keyboard" },
  ];

  for (const sec of sections) {
    const cell = document.createElement("button");
    cell.type = "button";
    cell.className = "dsh-settings-nav-cell";
    cell.setAttribute("aria-selected", String(ui.settingsSection === sec.id));
    cell.innerHTML = `${svgIcon(sec.icon, 16)}<span>${escapeHtml(sec.label)}</span>`;
    cell.onclick = () => store.set({ settingsSection: sec.id });
    nav.appendChild(cell);
  }
  panel.appendChild(nav);

  // Header row
  const header = document.createElement("div");
  header.className = "dsh-settings-header";
  const activeMeta = sections.find((s) => s.id === ui.settingsSection) || sections[0];
  const heading = document.createElement("span");
  heading.className = "dsh-settings-section-heading";
  heading.textContent = activeMeta.label;
  header.appendChild(heading);

  const headRight = document.createElement("div");
  headRight.style.display = "flex";
  headRight.style.alignItems = "center";
  headRight.style.gap = "8px";

  const cfgBtn = document.createElement("button");
  cfgBtn.type = "button";
  cfgBtn.className = "dsh-outline-btn dsh-settings-cfg-btn";
  cfgBtn.textContent = "Open configuration file";
  cfgBtn.onclick = () => store.showToast("Configuration managed by Piggy runtime");
  headRight.appendChild(cfgBtn);

  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.className = "dsh-icon-btn";
  closeBtn.setAttribute("aria-label", "Close");
  closeBtn.innerHTML = svgIcon("close", 16);
  closeBtn.onclick = () => store.set({ settingsOpen: false });
  headRight.appendChild(closeBtn);

  header.appendChild(headRight);
  panel.appendChild(header);

  // Options content area
  const options = document.createElement("div");
  options.className = "dsh-settings-options";

  if (ui.settingsSection === "general") {
    // Group 1: Preferences
    const prefGroup = document.createElement("div");
    prefGroup.innerHTML = `<div class="dsh-settings-group-label">Preferences</div>`;
    const prefCard = document.createElement("div");
    prefCard.className = "dsh-settings-card";

    // Language row
    const langRow = document.createElement("div");
    langRow.className = "dsh-settings-row";
    langRow.innerHTML = `<div class="dsh-settings-row-title">Language</div>`;
    const langSel = document.createElement("select");
    langSel.className = "dsh-select-chip";
    langSel.setAttribute("aria-label", "Language");
    for (const [val, label] of [["en", "English"], ["zh", "简体中文"], ["ja", "日本語"]]) {
      const o = document.createElement("option");
      o.value = val;
      o.textContent = label;
      if (ui.language === val) o.selected = true;
      langSel.appendChild(o);
    }
    langSel.onchange = () => store.set({ language: langSel.value });
    langRow.appendChild(langSel);
    prefCard.appendChild(langRow);

    // Appearance row (Light / Dark / System 3-card selector)
    const appRow = document.createElement("div");
    appRow.className = "dsh-settings-row";
    appRow.style.flexDirection = "column";
    appRow.style.alignItems = "stretch";
    appRow.innerHTML = `<div class="dsh-settings-row-title">Appearance</div>`;
    const appGrid = document.createElement("div");
    appGrid.className = "dsh-appearance-grid";

    const addThemeCard = (mode: "light" | "dark" | "system", label: string, icon: "sun" | "moon" | "monitor") => {
      const c = document.createElement("button");
      c.type = "button";
      c.className = "dsh-appearance-card";
      c.dataset.selected = shellState.theme === mode ? "true" : "false";
      c.innerHTML = `${svgIcon(icon, 18)}<span>${label}</span>`;
      c.onclick = () => {
        if ((mode === "dark" && shellState.theme !== "dark") || (mode === "light" && shellState.theme !== "light")) {
          shell.toggleTheme();
        }
      };
      appGrid.appendChild(c);
    };
    addThemeCard("light", "Light", "sun");
    addThemeCard("dark", "Dark", "moon");
    addThemeCard("system", "System", "monitor");
    appRow.appendChild(appGrid);
    prefCard.appendChild(appRow);

    // Font size row
    const fontRow = document.createElement("div");
    fontRow.className = "dsh-settings-row";
    fontRow.innerHTML = `<div><div class="dsh-settings-row-title">Font size</div><div class="dsh-settings-row-desc">Only affects conversation content</div></div>`;
    const fontSel = document.createElement("select");
    fontSel.className = "dsh-select-chip";
    fontSel.setAttribute("aria-label", "Font size");
    for (const sz of [12, 13, 14, 15, 16, 18]) {
      const o = document.createElement("option");
      o.value = String(sz);
      o.textContent = `${sz} px`;
      if (ui.contentFontSize === sz) o.selected = true;
      fontSel.appendChild(o);
    }
    fontSel.onchange = () => store.set({ contentFontSize: Number(fontSel.value) });
    fontRow.appendChild(fontSel);
    prefCard.appendChild(fontRow);
    prefGroup.appendChild(prefCard);
    options.appendChild(prefGroup);

    // Group 2: Chat experience
    const chatGroup = document.createElement("div");
    chatGroup.innerHTML = `<div class="dsh-settings-group-label">Chat experience</div>`;
    const chatCard = document.createElement("div");
    chatCard.className = "dsh-settings-card";

    // Default permission
    const permRow = document.createElement("div");
    permRow.className = "dsh-settings-row";
    permRow.innerHTML = `<div><div class="dsh-settings-row-title">Default session permission</div><div class="dsh-settings-row-desc">Choose the default permission mode for new sessions</div></div>`;
    const permSel = document.createElement("select");
    permSel.className = "dsh-select-chip";
    for (const [val, label] of [["workspace-write", "Workspace Write"], ["read-only", "Read-only"], ["full-access", "Full Access"]]) {
      const o = document.createElement("option");
      o.value = val;
      o.textContent = label;
      if (ui.permissionPreset === val) o.selected = true;
      permSel.appendChild(o);
    }
    permSel.onchange = () => store.set({ permissionPreset: permSel.value as PermissionPreset });
    permRow.appendChild(permSel);
    chatCard.appendChild(permRow);

    // Work details
    const detRow = document.createElement("div");
    detRow.className = "dsh-settings-row";
    detRow.innerHTML = `<div><div class="dsh-settings-row-title">Work details</div><div class="dsh-settings-row-desc">Choose how much detail to show for tool calls</div></div>`;
    const detSel = document.createElement("select");
    detSel.className = "dsh-select-chip";
    for (const [val, label] of [["detailed", "Detailed"], ["compact", "Compact"]]) {
      const o = document.createElement("option");
      o.value = val;
      o.textContent = label;
      if (ui.workDetails === val) o.selected = true;
      detSel.appendChild(o);
    }
    detSel.onchange = () => store.set({ workDetails: detSel.value as WorkDetailsMode });
    detRow.appendChild(detSel);
    chatCard.appendChild(detRow);

    // Developer Tools switch
    const devRow = document.createElement("div");
    devRow.className = "dsh-settings-row";
    devRow.innerHTML = `<div><div class="dsh-settings-row-title">Developer Tools</div><div class="dsh-settings-row-desc">Enable Trajectory inspection tab in conversation header</div></div>`;
    const devSw = document.createElement("button");
    devSw.type = "button";
    devSw.className = "dsh-switch";
    devSw.setAttribute("role", "switch");
    devSw.setAttribute("aria-checked", String(ui.developerTools));
    devSw.onclick = () => store.set({ developerTools: !ui.developerTools });
    devRow.appendChild(devSw);
    chatCard.appendChild(devRow);

    chatGroup.appendChild(chatCard);
    options.appendChild(chatGroup);
  } else if (ui.settingsSection === "models") {
    const card = document.createElement("div");
    card.className = "dsh-settings-card";
    const models = shellState.models || [];
    if (models.length === 0) {
      card.innerHTML = `<div class="dsh-settings-row"><div class="dsh-settings-row-title">Default model</div><span style="color:var(--dsw-alias-label-tertiary)">${escapeHtml(shellState.activeModel || "pig-default")}</span></div>`;
    } else {
      for (const m of models) {
        const row = document.createElement("div");
        row.className = "dsh-settings-row";
        row.innerHTML = `<div><div class="dsh-settings-row-title">${escapeHtml(m.id)}</div><div class="dsh-settings-row-desc">${escapeHtml(m.provider || "PiG")}</div></div>`;
        const pick = document.createElement("button");
        pick.type = "button";
        pick.className = "dsh-outline-btn";
        pick.textContent = shellState.activeModel === m.id ? "Active" : "Select";
        pick.onclick = () => shell.setModel(m.id);
        row.appendChild(pick);
        card.appendChild(row);
      }
    }
    options.appendChild(card);
  } else if (ui.settingsSection === "plugins") {
    const card = document.createElement("div");
    card.className = "dsh-settings-card";
    card.innerHTML = `<div class="dsh-settings-row"><div><div class="dsh-settings-row-title">Loaded Plugins (${(shellState.loadedPlugins || []).length})</div><div class="dsh-settings-row-desc">Manage plugins on the full Plugins page</div></div></div>`;
    options.appendChild(card);
  } else if (ui.settingsSection === "presets") {
    const card = document.createElement("div");
    card.className = "dsh-settings-card";
    for (const preset of ["Standard mode", "Plan mode"]) {
      const row = document.createElement("div");
      row.className = "dsh-settings-row";
      row.innerHTML = `<div class="dsh-settings-row-title">${preset}</div>`;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "dsh-outline-btn";
      btn.textContent = ui.agentPreset === preset ? "Active" : "Use";
      btn.onclick = () => store.set({ agentPreset: preset, planMode: preset === "Plan mode" });
      row.appendChild(btn);
      card.appendChild(row);
    }
    options.appendChild(card);
  } else if (ui.settingsSection === "remote") {
    const card = document.createElement("div");
    card.className = "dsh-settings-card";
    card.innerHTML = `<div class="dsh-settings-row"><div><div class="dsh-settings-row-title">Remote Connection</div><div class="dsh-settings-row-desc">Served via Piggy local HTTP server (QR pairing requires remoteConnection shell API).</div></div></div>`;
    options.appendChild(card);
  } else if (ui.settingsSection === "shortcuts") {
    const card = document.createElement("div");
    card.className = "dsh-settings-card";
    const list: Array<[string, string]> = [
      ["Toggle left sidebar", "⌘⌥B / Ctrl+Alt+B"],
      ["Toggle right sidebar", "⌘⇧B / Ctrl+Shift+B"],
      ["New session", "⌘⌥N / Ctrl+Alt+N"],
      ["Search sessions", "⌘⌥K / Ctrl+Alt+K"],
      ["Open workspace files", "⌘⌥P / Ctrl+Alt+P"],
      ["Toggle Settings", "⌘⌥, / Ctrl+Alt+,"],
      ["Keyboard shortcuts", "⌘/ / Ctrl+/"],
      ["Close modal", "Esc"],
    ];
    for (const [desc, keys] of list) {
      const row = document.createElement("div");
      row.className = "dsh-settings-row";
      row.innerHTML = `<div class="dsh-settings-row-title">${desc}</div><span class="dsh-menu-shortcut">${keys}</span>`;
      card.appendChild(row);
    }
    options.appendChild(card);
  }

  panel.appendChild(options);
  overlay.appendChild(panel);
  parent.appendChild(overlay);
}

export function renderShortcutsModal(parent: HTMLElement, store: DshStore): void {
  const ui = store.get();
  if (!ui.shortcutsOpen) return;

  const overlay = document.createElement("div");
  overlay.className = "dsh-modal-overlay";
  overlay.setAttribute("role", "dialog");
  overlay.setAttribute("aria-modal", "true");
  overlay.setAttribute("aria-label", "Keyboard shortcuts");

  const mask = document.createElement("div");
  mask.className = "dsh-modal-mask";
  mask.onclick = () => store.set({ shortcutsOpen: false });
  overlay.appendChild(mask);

  const panel = document.createElement("div");
  panel.className = "dsh-card";
  panel.setAttribute("data-dsh-rounded", "");
  panel.style.position = "relative";
  panel.style.zIndex = "1";
  panel.style.width = "480px";
  panel.style.maxWidth = "calc(100vw - 32px)";
  panel.style.padding = "20px";
  panel.style.borderRadius = "var(--dsw-radius-panel)";
  panel.style.background = "var(--dsw-alias-bg-layer-2)";
  panel.style.boxShadow = "var(--dsw-elevation-prominent)";

  panel.innerHTML =
    `<div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:12px">` +
      `<strong style="font-size:16px">Keyboard shortcuts</strong>` +
      `<button type="button" class="dsh-icon-btn" data-close-shortcuts aria-label="Close">${svgIcon("close", 16)}</button>` +
    `</div>` +
    `<div class="dsh-settings-card">` +
      `<div class="dsh-settings-row"><span>Toggle left sidebar</span><span class="dsh-menu-shortcut">⌘⌥B</span></div>` +
      `<div class="dsh-settings-row"><span>Toggle right sidebar</span><span class="dsh-menu-shortcut">⌘⇧B</span></div>` +
      `<div class="dsh-settings-row"><span>New session</span><span class="dsh-menu-shortcut">⌘⌥N</span></div>` +
      `<div class="dsh-settings-row"><span>Search sessions</span><span class="dsh-menu-shortcut">⌘⌥K</span></div>` +
      `<div class="dsh-settings-row"><span>Open files</span><span class="dsh-menu-shortcut">⌘⌥P</span></div>` +
      `<div class="dsh-settings-row"><span>Settings</span><span class="dsh-menu-shortcut">⌘⌥,</span></div>` +
      `<div class="dsh-settings-row"><span>Shortcuts help</span><span class="dsh-menu-shortcut">⌘/</span></div>` +
    `</div>`;
  const closeBtn = panel.querySelector("[data-close-shortcuts]") as HTMLButtonElement | null;
  if (closeBtn) closeBtn.onclick = () => store.set({ shortcutsOpen: false });
  overlay.appendChild(panel);
  parent.appendChild(overlay);
}
