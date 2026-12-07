// Left sidebar (nav items, search, filter, pinned sessions, recent sessions, projects)
// and Right workspace panes (Files, Review, Preview) + Bottom Terminal deck.

import { escapeHtml, type PiggyShell, type SessionInfo, type ShellState } from "@piggy/app/v1/web";
import { ICONS } from "./icons";
import type { HermesStore, RightPaneTab } from "./state";

export function renderLeftSidebar(
  el: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: HermesStore
): void {
  const s = store.get();
  el.innerHTML = "";
  el.className = "hd-sidebar";
  el.setAttribute("data-hermes-sidebar", "1");
  el.setAttribute("data-open", String(s.leftOpen));
  el.style.setProperty("--hd-left-width", `${s.leftWidth}px`);

  // Top nav items: New session, Capabilities, Messaging, Artifacts
  const nav = document.createElement("nav");
  nav.className = "hd-nav-list";
  nav.setAttribute("aria-label", "Workspace navigation");

  const navItems = [
    {
      id: "new-session",
      label: "New session",
      icon: ICONS.plus(14),
      kbd: "⌘N",
      active: false,
      onClick: () => {
        shell.createDurableConversation({ title: "New session", cwd: shellState.cwd, model: shellState.activeModel });
        shell.setRoute("coding");
      },
    },
    {
      id: "capabilities",
      label: "Capabilities",
      icon: ICONS.layers(14),
      kbd: "",
      active: shellState.activeRoute === "hermes-capabilities",
      onClick: () => shell.setRoute("hermes-capabilities"),
    },
    {
      id: "messaging",
      label: "Messaging",
      icon: ICONS.message(14),
      kbd: "",
      active: shellState.activeRoute === "hermes-messaging",
      onClick: () => shell.setRoute("hermes-messaging"),
    },
    {
      id: "artifacts",
      label: "Artifacts",
      icon: ICONS.sparkles(14),
      kbd: "",
      active: shellState.activeRoute === "hermes-artifacts",
      onClick: () => shell.setRoute("hermes-artifacts"),
    },
  ];

  for (const item of navItems) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "hd-nav-btn";
    btn.setAttribute("data-active", String(item.active));
    btn.setAttribute("data-nav-id", item.id);
    btn.innerHTML = `${item.icon}<span style="min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(
      item.label
    )}</span>${item.kbd ? `<span class="hd-kbd">${item.kbd}</span>` : ""}`;
    btn.onclick = item.onClick;
    nav.appendChild(btn);
  }
  el.appendChild(nav);

  // Search field (Cmd+Shift+F) + Filter menu button
  const searchRow = document.createElement("div");
  searchRow.className = "hd-search-row";
  const searchBox = document.createElement("div");
  searchBox.className = "hd-search-box";
  searchBox.innerHTML = ICONS.search(12);
  const searchInput = document.createElement("input");
  searchInput.type = "search";
  searchInput.className = "hd-search-input";
  searchInput.setAttribute("data-hermes-sidebar-search", "1");
  searchInput.placeholder = "Search sessions…";
  searchInput.value = s.sidebarSearch;
  searchInput.oninput = () => store.set({ sidebarSearch: searchInput.value });
  searchBox.appendChild(searchInput);

  const filterBtn = document.createElement("button");
  filterBtn.type = "button";
  filterBtn.className = "hd-tb-btn";
  filterBtn.title = "Group & sort sessions";
  filterBtn.innerHTML = ICONS.filter(13);
  filterBtn.onclick = (e) => {
    const rect = filterBtn.getBoundingClientRect();
    store.set({
      contextMenu: {
        x: rect.left,
        y: rect.bottom + 4,
        items: [
          {
            id: "grp-flat",
            label: "Group: Flat",
            checked: s.sidebarGrouping === "flat",
            onSelect: () => store.set({ sidebarGrouping: "flat" }),
          },
          {
            id: "grp-project",
            label: "Group: By project",
            checked: s.sidebarGrouping === "project",
            onSelect: () => store.set({ sidebarGrouping: "project" }),
          },
          {
            id: "sort-recent",
            label: "Sort: Recent",
            checked: s.sidebarSort === "recent",
            onSelect: () => store.set({ sidebarSort: "recent" }),
          },
          {
            id: "sort-title",
            label: "Sort: Title",
            checked: s.sidebarSort === "title",
            onSelect: () => store.set({ sidebarSort: "title" }),
          },
        ],
      },
    });
    e.stopPropagation();
  };
  searchRow.append(searchBox, filterBtn);
  el.appendChild(searchRow);

  // Build unified session list from Piggy's durableConversations + sessions
  const allRows: Array<{
    id: string;
    kind: "durable" | "session";
    title: string;
    project: string;
    updatedAt: string;
    rawSession?: SessionInfo;
  }> = [];

  for (const d of shellState.durableConversations || []) {
    allRows.push({
      id: `durable:${d.id}`,
      kind: "durable",
      title: d.title || `Conversation ${d.id.slice(0, 8)}`,
      project: (shellState.cwd || ".").split(/[\\/]/).filter(Boolean).pop() || "workspace",
      updatedAt: d.updatedAt || d.createdAt || "",
    });
  }
  for (const sess of shellState.sessions || []) {
    allRows.push({
      id: sess.id,
      kind: "session",
      title: sess.title || sess.id.slice(0, 12),
      project: sess.project || (sess.cwd || ".").split(/[\\/]/).filter(Boolean).pop() || "workspace",
      updatedAt: sess.updatedAt || "",
      rawSession: sess,
    });
  }

  const q = s.sidebarSearch.trim().toLowerCase();
  const filtered = allRows
    .filter((r) => {
      if (s.activeProjectFilter && r.project !== s.activeProjectFilter) return false;
      if (!q) return true;
      return r.title.toLowerCase().includes(q) || r.project.toLowerCase().includes(q);
    })
    .sort((a, b) => {
      if (s.sidebarSort === "title") return a.title.localeCompare(b.title);
      return (b.updatedAt || "").localeCompare(a.updatedAt || "");
    });

  const pinnedSet = new Set(s.pinnedIds);
  const pinnedRows = filtered.filter((r) => pinnedSet.has(r.id));
  const recentRows = filtered.filter((r) => !pinnedSet.has(r.id));

  const scroll = document.createElement("div");
  scroll.className = "hd-sidebar-scroll";

  // Helper to render a session row
  const renderRow = (r: (typeof allRows)[number]) => {
    const isActive =
      (r.kind === "durable" && `durable:${shellState.activeDurableId}` === r.id) ||
      (r.kind === "session" && shellState.activeSessionId === r.id);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "hd-session-row";
    btn.setAttribute("data-active", String(isActive));
    btn.setAttribute("data-session-id", r.id);
    const dotStatus = isActive && shellState.streaming ? "running" : isActive ? "active" : "idle";
    btn.innerHTML = `
      <span class="hd-session-dot" data-status="${dotStatus}"></span>
      <span class="hd-session-title">${escapeHtml(r.title)}</span>
      ${pinnedSet.has(r.id) ? `<span style="color:var(--ui-text-quaternary);">${ICONS.pin(11)}</span>` : ""}
    `;
    btn.onclick = () => {
      shell.setRoute("coding");
      if (r.kind === "durable") {
        shell.selectDurableConversation(r.id.replace(/^durable:/, ""));
      } else if (r.rawSession) {
        shell.selectSession(r.rawSession);
      }
    };
    btn.oncontextmenu = (e) => {
      e.preventDefault();
      const isPinned = pinnedSet.has(r.id);
      store.set({
        contextMenu: {
          x: e.clientX,
          y: e.clientY,
          items: [
            {
              id: "pin",
              label: isPinned ? "Unpin session" : "Pin session",
              onSelect: () => {
                const next = isPinned
                  ? store.get().pinnedIds.filter((id) => id !== r.id)
                  : [...store.get().pinnedIds, r.id];
                store.set({ pinnedIds: next });
              },
            },
            {
              id: "copy-id",
              label: "Copy session ID",
              onSelect: () => {
                navigator.clipboard?.writeText(r.id).catch(() => {});
                store.notify("Copied session ID");
              },
            },
          ],
        },
      });
    };
    return btn;
  };

  // Pinned section
  if (pinnedRows.length > 0) {
    scroll.appendChild(renderCollapsibleSection("pinned", `Pinned (${pinnedRows.length})`, pinnedRows.map(renderRow), store));
  }

  // Projects section
  const projectNames = Array.from(new Set(allRows.map((r) => r.project).filter(Boolean)));
  if (projectNames.length > 0) {
    const projectEls = projectNames.map((proj) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "hd-session-row";
      btn.setAttribute("data-active", String(s.activeProjectFilter === proj));
      btn.innerHTML = `${ICONS.folder(13)}<span class="hd-session-title">${escapeHtml(proj)}</span>`;
      btn.onclick = () =>
        store.set({ activeProjectFilter: store.get().activeProjectFilter === proj ? null : proj });
      return btn;
    });
    scroll.appendChild(renderCollapsibleSection("projects", "Projects", projectEls, store));
  }

  // Recents section
  if (recentRows.length === 0 && pinnedRows.length === 0) {
    const empty = document.createElement("div");
    empty.style.cssText = "padding:18px 8px;text-align:center;font-size:0.75rem;color:var(--ui-text-tertiary);";
    empty.textContent = q ? `No sessions matching "${s.sidebarSearch}"` : "No sessions yet";
    scroll.appendChild(empty);
  } else {
    scroll.appendChild(renderCollapsibleSection("recents", "Sessions", recentRows.map(renderRow), store));
  }

  el.appendChild(scroll);
}

function renderCollapsibleSection(
  key: string,
  title: string,
  children: HTMLElement[],
  store: HermesStore
): HTMLElement {
  const collapsed = Boolean(store.get().collapsedSections[key]);
  const section = document.createElement("div");
  section.style.cssText = "display:flex;flex-direction:column;gap:1px;";
  const head = document.createElement("button");
  head.type = "button";
  head.className = "hd-section-head";
  head.innerHTML = `<span>${escapeHtml(title)}</span><span>${collapsed ? ICONS.chevronRight(11) : ICONS.chevronDown(11)}</span>`;
  head.onclick = () =>
    store.set({ collapsedSections: { ...store.get().collapsedSections, [key]: !collapsed } });
  section.appendChild(head);
  if (!collapsed) {
    for (const c of children) section.appendChild(c);
  }
  return section;
}

export function renderRightRail(
  el: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: HermesStore
): void {
  const s = store.get();
  el.innerHTML = "";
  el.className = "hd-right-rail";
  el.setAttribute("data-hermes-right-rail", "1");
  el.setAttribute("data-open", String(s.rightOpen));
  el.style.setProperty("--hd-right-width", `${s.rightWidth}px`);

  const strip = document.createElement("div");
  strip.className = "hd-tab-strip";
  const tabs: Array<{ id: RightPaneTab; label: string }> = [
    { id: "files", label: "Files" },
    { id: "review", label: "Review" },
    { id: "preview", label: "Preview" },
  ];
  for (const t of tabs) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "hd-tab-btn";
    btn.setAttribute("data-active", String(s.rightTab === t.id));
    btn.textContent = t.label;
    btn.onclick = () => store.set({ rightTab: t.id });
    strip.appendChild(btn);
  }
  el.appendChild(strip);

  const body = document.createElement("div");
  body.className = "hd-right-body";

  if (s.rightTab === "files") {
    const files = shellState.workspaceFiles || [];
    if (files.length === 0) {
      body.innerHTML = `<div style="padding:16px 8px;color:var(--ui-text-tertiary);">No workspace files indexed in ${escapeHtml(
        shellState.cwd || "."
      )}</div>`;
    } else {
      for (const f of files.slice(0, 250)) {
        const row = document.createElement("button");
        row.type = "button";
        row.className = "hd-file-row";
        row.setAttribute("data-active", String(shellState.selectedFile === f));
        row.innerHTML = `${ICONS.file(12)}<span style="overflow:hidden;text-overflow:ellipsis;">${escapeHtml(f)}</span>`;
        row.onclick = () => {
          shell.selectFile(f);
          store.set({ rightTab: "preview" });
        };
        row.oncontextmenu = (e) => {
          e.preventDefault();
          store.set({
            contextMenu: {
              x: e.clientX,
              y: e.clientY,
              items: [
                {
                  id: "open-preview",
                  label: "Open in Preview",
                  onSelect: () => {
                    shell.selectFile(f);
                    store.set({ rightTab: "preview" });
                  },
                },
                {
                  id: "attach-file",
                  label: "Attach to composer",
                  onSelect: () => {
                    store.set({
                      attachments: [
                        ...store.get().attachments,
                        { id: String(Date.now()), kind: "file", label: `@${f}`, value: f },
                      ],
                    });
                  },
                },
                {
                  id: "copy-path",
                  label: "Copy relative path",
                  onSelect: () => {
                    navigator.clipboard?.writeText(f).catch(() => {});
                    store.notify("Copied path");
                  },
                },
              ],
            },
          });
        };
        body.appendChild(row);
      }
    }
  } else if (s.rightTab === "review") {
    const diff = shellState.gitDiff || "";
    if (!diff.trim()) {
      body.innerHTML = `<div style="padding:16px 8px;color:var(--ui-text-tertiary);">Working tree is clean.</div>`;
    } else {
      const pre = document.createElement("div");
      pre.style.cssText = "font-family:var(--dt-font-mono);font-size:0.6875rem;line-height:1.45;white-space:pre-wrap;";
      pre.innerHTML = diff
        .split("\n")
        .slice(0, 300)
        .map((line) => {
          if (line.startsWith("+") && !line.startsWith("+++")) {
            return `<span class="hd-diff-add">${escapeHtml(line)}</span>`;
          }
          if (line.startsWith("-") && !line.startsWith("---")) {
            return `<span class="hd-diff-del">${escapeHtml(line)}</span>`;
          }
          return `<span>${escapeHtml(line)}\n</span>`;
        })
        .join("");
      body.appendChild(pre);
    }
  } else {
    // Preview pane: file preview or URL iframe
    const bar = document.createElement("div");
    bar.style.cssText = "display:flex;gap:4px;margin-bottom:6px;";
    const urlInput = document.createElement("input");
    urlInput.type = "text";
    urlInput.className = "hd-search-input";
    urlInput.style.cssText = "border:1px solid var(--dt-border);border-radius:4px;padding:3px 6px;background:var(--dt-input);";
    urlInput.placeholder = shellState.selectedFile || "https://localhost:3000";
    urlInput.value = s.previewUrl;
    urlInput.onkeydown = (e) => {
      if (e.key === "Enter") store.set({ previewUrl: urlInput.value.trim() });
    };
    bar.appendChild(urlInput);
    body.appendChild(bar);

    if (s.previewUrl && /^https?:\/\//i.test(s.previewUrl)) {
      const frame = document.createElement("iframe");
      frame.src = s.previewUrl;
      frame.style.cssText = "width:100%;height:calc(100% - 34px);border:1px solid var(--dt-border);border-radius:4px;background:#fff;";
      body.appendChild(frame);
    } else if (shellState.selectedFile) {
      const head = document.createElement("div");
      head.style.cssText = "font-size:0.6875rem;color:var(--ui-text-tertiary);margin-bottom:4px;font-family:var(--dt-font-mono);";
      head.textContent = shellState.selectedFile;
      const code = document.createElement("pre");
      code.style.cssText =
        "margin:0;padding:8px;border:1px solid var(--dt-border);border-radius:4px;background:var(--dt-card);font-family:var(--dt-font-mono);font-size:0.6875rem;overflow:auto;white-space:pre;";
      code.textContent = shellState.selectedFileContent || "(loading file content…)";
      body.append(head, code);
    } else {
      const empty = document.createElement("div");
      empty.style.cssText = "padding:16px 8px;color:var(--ui-text-tertiary);";
      empty.textContent = "Select a file from Files or enter a localhost URL to preview.";
      body.appendChild(empty);
    }
  }

  el.appendChild(body);
}

export function renderTerminalDeck(el: HTMLElement, store: HermesStore): void {
  const s = store.get();
  el.innerHTML = "";
  el.className = "hd-terminal-deck";
  el.setAttribute("data-hermes-terminal", "1");
  el.setAttribute("data-open", String(s.terminalOpen));
  el.style.setProperty("--hd-terminal-height", `${s.terminalHeight}px`);

  const head = document.createElement("div");
  head.className = "hd-pane-header";
  head.innerHTML = `<span style="display:inline-flex;align-items:center;gap:6px;">${ICONS.terminal(12)}<span>Terminal</span></span>`;
  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.className = "hd-icon-btn";
  closeBtn.innerHTML = ICONS.close(12);
  closeBtn.onclick = () => store.set({ terminalOpen: false });
  head.appendChild(closeBtn);

  const body = document.createElement("div");
  body.className = "hd-terminal-body";
  body.innerHTML = s.terminalLines.map((l) => `<div>${escapeHtml(l)}</div>`).join("");

  el.append(head, body);
}
