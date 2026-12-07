// Left sidebar column: PiG brand mark + collapse toggle, New Session elevated button,
// Global panel rows (Plugins, Automation tasks, More), grouped Workspaces & Sessions tree
// with search, pin/rename/archive context actions, and footer More menu (Settings, Shortcuts).

import { escapeHtml, type PiggyShell, type SessionInfo, type ShellState } from "@piggy/app/v1/web";
import { svgIcon } from "./icons";
import type { DshStore } from "./state";

function basenameOf(path: string): string {
  const clean = (path || "").replace(/[\\/]+$/, "");
  if (!clean) return "Workspace";
  const parts = clean.split(/[\\/]/);
  return parts[parts.length - 1] || clean;
}

function relativeTimeLabel(iso?: string): string {
  if (!iso) return "now";
  const ms = Date.now() - Date.parse(iso);
  if (!Number.isFinite(ms) || ms < 60_000) return "now";
  const min = Math.floor(ms / 60_000);
  if (min < 60) return `${min}m`;
  const hr = Math.floor(min / 60);
  if (hr < 24) return `${hr}h`;
  return `${Math.floor(hr / 24)}d`;
}

export function renderSidebar(
  el: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: DshStore,
  isDrawer: boolean
): void {
  const ui = store.get();
  const collapsed = !isDrawer && ui.sidebarCollapsed;
  el.className = "dsh-sidebar-col";
  el.dataset.collapsed = collapsed ? "true" : "false";
  el.setAttribute("aria-label", "Navigation sidebar");
  el.innerHTML = "";

  // 1. Top Logo Row (PiG brand mark + collapse toggle)
  const logoRow = document.createElement("div");
  logoRow.className = "dsh-logo-row";

  if (!collapsed) {
    const brandBtn = document.createElement("button");
    brandBtn.type = "button";
    brandBtn.className = "dsh-brand-btn";
    brandBtn.setAttribute("aria-label", "New session");
    brandBtn.onclick = () => {
      store.set({ activeMainPanel: "conversation", forceBlankHero: true, sidebarDrawerOpen: false });
    };
    const markHost = document.createElement("span");
    markHost.style.display = "inline-flex";
    markHost.style.alignItems = "center";
    shell.renderBrandMark(markHost, { compact: true });
    brandBtn.appendChild(markHost);
    const pill = document.createElement("span");
    pill.className = "dsh-brand-pill";
    pill.textContent = "DSH";
    brandBtn.appendChild(pill);
    logoRow.appendChild(brandBtn);
  }

  const toggleBtn = document.createElement("button");
  toggleBtn.type = "button";
  toggleBtn.className = "dsh-icon-btn";
  toggleBtn.setAttribute("aria-label", collapsed ? "Open sidebar" : "Collapse sidebar");
  toggleBtn.innerHTML = svgIcon("panel-left", collapsed ? 18 : 16);
  toggleBtn.onclick = () => {
    if (isDrawer) {
      store.set({ sidebarDrawerOpen: false });
    } else {
      store.set({ sidebarCollapsed: !ui.sidebarCollapsed });
    }
  };
  logoRow.appendChild(toggleBtn);
  el.appendChild(logoRow);

  // 2. New Session button
  const newWrap = document.createElement("div");
  newWrap.className = "dsh-new-session-wrap";
  const newBtn = document.createElement("button");
  newBtn.type = "button";
  newBtn.className = "dsh-new-session-btn";
  newBtn.setAttribute("data-dsh-rounded", "");
  newBtn.setAttribute("aria-label", "New Session");
  newBtn.innerHTML = collapsed
    ? svgIcon("new-chat", 18)
    : `${svgIcon("new-chat", 16)}<span>New Session</span><span class="dsh-kbd-hint">⌥⌘N</span>`;
  newBtn.onclick = () => {
    store.set({
      activeMainPanel: "conversation",
      forceBlankHero: true,
      sidebarDrawerOpen: false,
    });
  };
  newWrap.appendChild(newBtn);
  el.appendChild(newWrap);

  // 3. Global Panel Navigation Rows (Plugins, Automation tasks, More)
  const nav = document.createElement("nav");
  nav.className = "dsh-panel-nav";
  nav.setAttribute("aria-label", "Global panels");

  const navItems: Array<{ id: "plugins" | "schedules" | "more"; label: string; icon: "plugins" | "clock" | "apps-add" }> = [
    { id: "plugins", label: "Plugins", icon: "plugins" },
    { id: "schedules", label: "Automation tasks", icon: "clock" },
    { id: "more", label: "More", icon: "apps-add" },
  ];

  for (const item of navItems) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "dsh-panel-row";
    btn.setAttribute("aria-label", item.label);
    if (item.id !== "more" && ui.activeMainPanel === item.id) {
      btn.setAttribute("aria-current", "page");
    }
    btn.innerHTML = collapsed
      ? svgIcon(item.icon, 18)
      : `${svgIcon(item.icon, 16)}<span>${escapeHtml(item.label)}</span>`;
    btn.onclick = () => {
      if (item.id === "more") {
        store.set({ sidebarMoreOpen: !ui.sidebarMoreOpen });
        return;
      }
      store.set({
        activeMainPanel: ui.activeMainPanel === item.id ? "conversation" : item.id,
        sidebarDrawerOpen: false,
      });
    };
    nav.appendChild(btn);
  }
  el.appendChild(nav);

  // 4. Workspaces & Sessions Tree (hidden when collapsed to 56px rail)
  if (!collapsed) {
    const wsSec = document.createElement("div");
    wsSec.className = "dsh-workspaces-section";

    const wsHead = document.createElement("div");
    wsHead.className = "dsh-ws-header";

    if (ui.searchOpen) {
      const inp = document.createElement("input");
      inp.type = "search";
      inp.className = "dsh-ws-search-input";
      inp.placeholder = "Search sessions...";
      inp.value = ui.searchQuery;
      inp.setAttribute("aria-label", "Search sessions");
      inp.oninput = () => store.set({ searchQuery: inp.value });
      inp.onkeydown = (ev) => {
        if (ev.key === "Escape") store.set({ searchOpen: false, searchQuery: "" });
      };
      wsHead.appendChild(inp);
      queueMicrotask(() => inp.focus());
    } else {
      const label = document.createElement("span");
      label.textContent = "Workspaces";
      wsHead.appendChild(label);

      const actions = document.createElement("div");
      actions.className = "dsh-ws-actions";

      const searchBtn = document.createElement("button");
      searchBtn.type = "button";
      searchBtn.className = "dsh-icon-btn";
      searchBtn.setAttribute("aria-label", "Search sessions");
      searchBtn.innerHTML = svgIcon("search", 15);
      searchBtn.onclick = () => store.set({ searchOpen: true });
      actions.appendChild(searchBtn);

      const filterBtn = document.createElement("button");
      filterBtn.type = "button";
      filterBtn.className = "dsh-icon-btn";
      filterBtn.setAttribute("aria-label", "Workspace options");
      filterBtn.innerHTML = svgIcon("filter", 15);
      filterBtn.onclick = () => store.showToast("Workspaces sorted by recency");
      actions.appendChild(filterBtn);

      const addWsBtn = document.createElement("button");
      addWsBtn.type = "button";
      addWsBtn.className = "dsh-icon-btn";
      addWsBtn.setAttribute("aria-label", "Add workspace");
      addWsBtn.innerHTML = svgIcon("folder-add", 15);
      addWsBtn.onclick = () => {
        const cwd = window.prompt("Workspace directory path:", shellState.cwd || "");
        if (cwd && cwd.trim()) {
          shell.setState({ cwd: cwd.trim() });
          store.showToast(`Switched workspace to ${basenameOf(cwd.trim())}`);
        }
      };
      actions.appendChild(addWsBtn);
      wsHead.appendChild(actions);
    }
    wsSec.appendChild(wsHead);

    // Group sessions by workspace cwd
    const list = document.createElement("div");
    list.className = "dsh-ws-list";
    list.setAttribute("role", "tree");
    list.setAttribute("aria-label", "Workspaces and sessions");

    const q = ui.searchQuery.trim().toLowerCase();
    const groups = new Map<string, SessionInfo[]>();
    const activeCwd = shellState.cwd || "";
    if (activeCwd) groups.set(activeCwd, []);
    for (const s of shellState.sessions || []) {
      if (ui.archivedSessions[s.id]) continue;
      const title = ui.sessionTitleOverrides[s.id] || s.title || s.id;
      if (q && !title.toLowerCase().includes(q) && !(s.cwd || "").toLowerCase().includes(q)) continue;
      const key = s.cwd || activeCwd;
      if (!groups.has(key)) groups.set(key, []);
      groups.get(key)!.push(s);
    }

    // Also reflect durable conversations if no legacy sessions exist
    if ((shellState.sessions || []).length === 0 && (shellState.durableConversations || []).length > 0) {
      for (const d of shellState.durableConversations) {
        if (ui.archivedSessions[d.id]) continue;
        const title = ui.sessionTitleOverrides[d.id] || d.title || "New Session";
        if (q && !title.toLowerCase().includes(q)) continue;
        groups.get(activeCwd)!.push({
          id: d.id,
          harness: shellState.activeHarness,
          cwd: activeCwd,
          title,
          updatedAt: d.updatedAt,
          messageCount: d.entryCount,
        });
      }
    }

    let totalRendered = 0;
    for (const [cwd, sessions] of groups.entries()) {
      const wsName = basenameOf(cwd);
      const isCollapsed = Boolean(ui.collapsedWorkspaces[cwd]);

      const wsRow = document.createElement("button");
      wsRow.type = "button";
      wsRow.className = "dsh-ws-group-row";
      wsRow.setAttribute("aria-expanded", String(!isCollapsed));
      wsRow.innerHTML = `<span class="dsh-ws-group-icon">${svgIcon(isCollapsed ? "folder-close" : "folder-open", 15)}</span><span class="dsh-session-title">${escapeHtml(wsName)}</span>`;
      wsRow.onclick = () => {
        store.set({
          collapsedWorkspaces: { ...ui.collapsedWorkspaces, [cwd]: !isCollapsed },
        });
      };
      list.appendChild(wsRow);

      if (!isCollapsed) {
        // Sort pinned first
        const sorted = [...sessions].sort((a, b) => {
          const ap = ui.pinnedSessions[a.id] ? 1 : 0;
          const bp = ui.pinnedSessions[b.id] ? 1 : 0;
          return bp - ap;
        });

        for (const sess of sorted) {
          totalRendered++;
          const isActive =
            !ui.forceBlankHero &&
            ui.activeMainPanel === "conversation" &&
            (shellState.activeSessionId === sess.id || shellState.activeDurableId === sess.id);
          const title = ui.sessionTitleOverrides[sess.id] || sess.title || "Untitled session";

          const row = document.createElement("button");
          row.type = "button";
          row.className = "dsh-session-row";
          row.setAttribute("role", "treeitem");
          row.dataset.active = isActive ? "true" : "false";
          row.title = title;

          const pinMark = ui.pinnedSessions[sess.id] ? `<span style="opacity:0.65">${svgIcon("pin", 12)}</span>` : "";
          const unreadDot = ui.unreadSessions[sess.id] ? `<span class="dsh-status-dot"></span>` : "";
          row.innerHTML = `${unreadDot}${pinMark}<span class="dsh-session-title">${escapeHtml(title)}</span><span class="dsh-session-time">${escapeHtml(relativeTimeLabel(sess.updatedAt))}</span>`;

          row.onclick = () => {
            store.set({
              activeMainPanel: "conversation",
              forceBlankHero: false,
              sidebarDrawerOpen: false,
              unreadSessions: { ...ui.unreadSessions, [sess.id]: false },
            });
            const isDurable = (shellState.durableConversations || []).some((d) => d.id === sess.id);
            if (isDurable) {
              void shell.selectDurableConversation(sess.id);
            } else {
              void shell.selectSession(sess);
            }
          };

          row.oncontextmenu = (ev) => {
            ev.preventDefault();
            const action = window.prompt(
              `Session "${title}" — type: rename, pin, or archive`,
              "pin"
            );
            if (action === "pin") {
              store.set({
                pinnedSessions: { ...ui.pinnedSessions, [sess.id]: !ui.pinnedSessions[sess.id] },
              });
            } else if (action === "archive") {
              store.set({
                archivedSessions: { ...ui.archivedSessions, [sess.id]: true },
              });
              store.showToast(`Archived "${title}"`);
            } else if (action === "rename") {
              const next = window.prompt("New session title:", title);
              if (next && next.trim()) {
                store.set({
                  sessionTitleOverrides: { ...ui.sessionTitleOverrides, [sess.id]: next.trim() },
                });
              }
            }
          };

          list.appendChild(row);
        }
      }
    }

    if (totalRendered === 0) {
      const empty = document.createElement("div");
      empty.className = "dsh-empty-sessions";
      empty.textContent = q ? "No matching sessions" : "No sessions yet";
      list.appendChild(empty);
    }

    wsSec.appendChild(list);
    el.appendChild(wsSec);
  }

  // 5. Sidebar Footer ("More" button opening Settings / Keyboard Shortcuts / Theme)
  const footer = document.createElement("div");
  footer.className = "dsh-sidebar-footer";

  if (ui.footerMoreOpen) {
    const menu = document.createElement("div");
    menu.className = "dsh-menu";
    menu.setAttribute("role", "menu");
    menu.style.left = "4px";
    menu.style.bottom = "48px";

    const addMenuItem = (label: string, icon: "settings" | "keyboard" | "sun" | "moon", shortcut: string, onClick: () => void) => {
      const mi = document.createElement("button");
      mi.type = "button";
      mi.className = "dsh-menu-item";
      mi.setAttribute("role", "menuitem");
      mi.innerHTML = `<span class="dsh-menu-item-left">${svgIcon(icon, 15)}<span>${escapeHtml(label)}</span></span>${shortcut ? `<span class="dsh-menu-shortcut">${escapeHtml(shortcut)}</span>` : ""}`;
      mi.onclick = () => {
        store.set({ footerMoreOpen: false });
        onClick();
      };
      menu.appendChild(mi);
    };

    addMenuItem("Settings", "settings", "⌥⌘,", () => store.set({ settingsOpen: true, settingsSection: "general" }));
    addMenuItem("Keyboard shortcuts", "keyboard", "⌘/", () => store.set({ shortcutsOpen: true }));
    addMenuItem(
      shellState.theme === "dark" ? "Light theme" : "Dark theme",
      shellState.theme === "dark" ? "sun" : "moon",
      "",
      () => shell.toggleTheme()
    );
    footer.appendChild(menu);
  }

  const moreBtn = document.createElement("button");
  moreBtn.type = "button";
  moreBtn.className = "dsh-footer-more-btn";
  moreBtn.setAttribute("aria-label", "More");
  moreBtn.setAttribute("aria-haspopup", "menu");
  moreBtn.setAttribute("aria-expanded", String(ui.footerMoreOpen));
  moreBtn.innerHTML = collapsed
    ? svgIcon("ellipsis", 18)
    : `${svgIcon("ellipsis", 16)}<span>More</span>`;
  moreBtn.onclick = () => store.set({ footerMoreOpen: !ui.footerMoreOpen });
  footer.appendChild(moreBtn);
  el.appendChild(footer);
}
