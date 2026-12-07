// Entrypoint for the OpenCode look-alike skin plugin (`@piggy/skin-opencode`).
// Registers:
//   - Skin `opencode.app` bound to harness `pig-opencode`
//   - Exact v2 light and dark tokens + scoped CSS (adoptedStyleSheets for CSP safety)
//   - `chrome` slot: 36px horizontal titlebar with PiG brand mark, Home/Search/Settings buttons,
//     tab strip with 1-9 badges & close/reopen, and + new session button (hidden in vertical/inbox modes)
//   - `layout` slot: deep-canvas outer shell, resizable vertical sidebar with hover-peek (vertical/inbox),
//     inset 10px rounded raised panel hosting Home, New-Session Draft, Session, or Settings,
//     plus Command Palette overlay and Toast region.

import {
  defineFacet,
  escapeHtml,
  registerPaletteAction,
  registerShortcutHelp,
  registerSkin,
  type PiggyShell,
  type SessionInfo,
  type ViewContext,
} from "@piggy/app/v1/web";
import { renderDraftScreen, renderHomeScreen } from "./home";
import { iconSvg } from "./icons";
import { attachKeybinds, renderCommandPalette, renderSettingsScreen, renderToasts } from "./overlays";
import { renderComposer, renderSessionScreen } from "./session";
import { createOpenCodeStore, type OpenCodeStore, type OpenTab } from "./state";
import { OPENCODE_SKIN_CSS } from "./styles";
import { HARNESS_ID, OPENCODE_DARK_TOKENS, OPENCODE_LIGHT_TOKENS, SKIN_ID } from "./tokens";

let adoptedSheet: CSSStyleSheet | null = null;

function ensureAdoptedStylesheet(): void {
  if (typeof CSSStyleSheet === "undefined" || !("adoptedStyleSheets" in document)) return;
  if (!adoptedSheet) {
    const sheet = new CSSStyleSheet();
    sheet.replaceSync(OPENCODE_SKIN_CSS);
    adoptedSheet = sheet;
  }
  if (!document.adoptedStyleSheets.includes(adoptedSheet)) {
    document.adoptedStyleSheets = [...document.adoptedStyleSheets, adoptedSheet];
  }
}

function removeAdoptedStylesheet(): void {
  if (!adoptedSheet || !("adoptedStyleSheets" in document)) return;
  document.adoptedStyleSheets = document.adoptedStyleSheets.filter((s) => s !== adoptedSheet);
}

function syncColorSchemeAttr(theme: "dark" | "light"): void {
  document.documentElement.dataset.colorScheme = theme;
}

function openSession(shell: PiggyShell, store: OpenCodeStore, session: SessionInfo): void {
  const ui = store.get();
  const exists = ui.tabs.find((t) => t.sessionId === session.id);
  const tab: OpenTab = exists || {
    id: `tab_${session.id}`,
    kind: "session",
    title: session.title || "Untitled session",
    sessionId: session.id,
    project: session.project || "",
  };
  const nextTabs = exists ? ui.tabs : [...ui.tabs, tab];
  store.set({ tabs: nextTabs, activeTabId: tab.id, view: "session" });
  void shell.selectSession(session);
}

function openNewDraft(store: OpenCodeStore): void {
  const ui = store.get();
  const existingDraft = ui.tabs.find((t) => t.kind === "draft");
  if (existingDraft) {
    store.set({ activeTabId: existingDraft.id, view: "draft" });
    return;
  }
  const tab: OpenTab = { id: `draft_${Date.now()}`, kind: "draft", title: "New session" };
  store.set({ tabs: [...ui.tabs, tab], activeTabId: tab.id, view: "draft" });
}

function closeTab(store: OpenCodeStore, tabId: string): void {
  const ui = store.get();
  const target = ui.tabs.find((t) => t.id === tabId);
  if (!target) return;
  const remaining = ui.tabs.filter((t) => t.id !== tabId);
  const nextActive = ui.activeTabId === tabId ? (remaining[remaining.length - 1]?.id ?? null) : ui.activeTabId;
  const nextView = nextActive
    ? remaining.find((t) => t.id === nextActive)?.kind === "draft"
      ? "draft"
      : "session"
    : "home";
  store.set({
    tabs: remaining,
    closedTabs: [target, ...ui.closedTabs].slice(0, 12),
    activeTabId: nextActive,
    view: ui.activeTabId === tabId ? nextView : ui.view,
  });
}

function renderChrome(el: HTMLElement, shell: PiggyShell, store: OpenCodeStore): void {
  const st = shell.getState();
  const ui = store.get();
  ensureAdoptedStylesheet();
  syncColorSchemeAttr(st.theme);

  const vertical = ui.tabLayout !== "horizontal";
  el.innerHTML = "";
  el.className = "oc-chrome-root";
  el.setAttribute("data-opencode-titlebar", "1");
  el.setAttribute("data-hidden", String(vertical));
  if (vertical) return;

  // Left: PiG brand mark + Home + Search
  const left = document.createElement("div");
  left.className = "oc-tb-group";
  shell.renderBrandMark(left, {
    compact: true,
    onClick: () => store.set({ view: "home" }),
  });

  const homeBtn = document.createElement("button");
  homeBtn.type = "button";
  homeBtn.className = "oc-tb-btn";
  homeBtn.dataset.active = String(ui.view === "home");
  homeBtn.title = "Home (⌘B)";
  homeBtn.innerHTML = iconSvg("sessions-stack", 15);
  homeBtn.onclick = () => store.set({ view: "home" });
  left.appendChild(homeBtn);

  const searchBtn = document.createElement("button");
  searchBtn.type = "button";
  searchBtn.className = "oc-tb-btn";
  searchBtn.title = "Command palette (⌘K)";
  searchBtn.innerHTML = iconSvg("magnifying-glass", 15);
  searchBtn.onclick = () => store.set({ paletteOpen: true, paletteQuery: "" });
  left.appendChild(searchBtn);

  // Center: horizontal tab strip + new tab button
  const strip = document.createElement("div");
  strip.className = "oc-tab-strip";
  strip.setAttribute("data-opencode-tab-strip", "horizontal");

  ui.tabs.forEach((tab, idx) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "oc-tab";
    btn.dataset.active = String(ui.activeTabId === tab.id && (ui.view === "session" || ui.view === "draft"));
    btn.setAttribute("data-opencode-tab", tab.id);

    if (ui.modHeld && idx < 9) {
      const num = document.createElement("span");
      num.className = "oc-tab-num";
      num.textContent = String(idx + 1);
      btn.appendChild(num);
    } else {
      const av = document.createElement("span");
      av.className = "oc-avatar";
      av.style.width = "16px";
      av.style.height = "16px";
      av.textContent = (tab.project || tab.title || "P").slice(0, 1);
      btn.appendChild(av);
    }

    const ttl = document.createElement("span");
    ttl.className = "oc-tab-title";
    ttl.textContent = tab.title;
    btn.appendChild(ttl);

    const cls = document.createElement("span");
    cls.className = "oc-tab-close";
    cls.innerHTML = iconSvg("close", 12);
    cls.onclick = (e) => {
      e.stopPropagation();
      closeTab(store, tab.id);
    };
    btn.appendChild(cls);

    btn.onclick = () => {
      store.set({ activeTabId: tab.id, view: tab.kind === "draft" ? "draft" : "session" });
      if (tab.sessionId) {
        const s = (st.sessions || []).find((x) => x.id === tab.sessionId);
        if (s) void shell.selectSession(s);
      }
    };
    strip.appendChild(btn);
  });

  const addBtn = document.createElement("button");
  addBtn.type = "button";
  addBtn.className = "oc-tb-btn";
  addBtn.title = "New session (⌘T)";
  addBtn.innerHTML = iconSvg("plus", 15);
  addBtn.onclick = () => openNewDraft(store);
  strip.appendChild(addBtn);

  // Right: Settings & Theme toggle
  const right = document.createElement("div");
  right.className = "oc-tb-group";

  const themeBtn = document.createElement("button");
  themeBtn.type = "button";
  themeBtn.className = "oc-tb-btn";
  themeBtn.title = "Toggle color scheme";
  themeBtn.innerHTML = iconSvg("appearance", 15);
  themeBtn.onclick = () => shell.toggleTheme();
  right.appendChild(themeBtn);

  const setBtn = document.createElement("button");
  setBtn.type = "button";
  setBtn.className = "oc-tb-btn";
  setBtn.dataset.active = String(ui.view === "settings");
  setBtn.title = "Settings (⌘,)";
  setBtn.innerHTML = iconSvg("settings-gear", 15);
  setBtn.onclick = () => store.set((p) => ({ view: p.view === "settings" ? "home" : "settings" }));
  right.appendChild(setBtn);

  el.append(left, strip, right);
}

function renderVerticalSidebar(
  parent: HTMLElement,
  shell: PiggyShell,
  store: OpenCodeStore
): void {
  const st = shell.getState();
  const ui = store.get();

  // Hover-peek edge trigger when sidebar is collapsed
  if (!ui.sidebarOpen) {
    const edge = document.createElement("div");
    edge.className = "oc-sidebar-edge";
    edge.onmouseenter = () => store.set({ sidebarPeek: true });
    parent.appendChild(edge);
  }

  const aside = document.createElement("aside");
  aside.className = "oc-sidebar";
  aside.setAttribute("data-opencode-sidebar", ui.tabLayout);
  aside.dataset.state = ui.sidebarOpen ? "open" : "closed";
  aside.dataset.peek = String(!ui.sidebarOpen && ui.sidebarPeek);
  aside.style.width = `${ui.sidebarWidth}px`;
  aside.onmouseleave = () => {
    if (store.get().sidebarPeek) store.set({ sidebarPeek: false });
  };

  // Sidebar header: PiG brand mark + collapse button
  const hdr = document.createElement("div");
  hdr.className = "oc-sidebar-header";
  shell.renderBrandMark(hdr, {
    compact: true,
    onClick: () => store.set({ view: "home" }),
  });
  const toggleBtn = document.createElement("button");
  toggleBtn.type = "button";
  toggleBtn.className = "oc-tb-btn";
  toggleBtn.title = "Toggle sidebar (⌘⇧B)";
  toggleBtn.innerHTML = iconSvg("sidebar", 15);
  toggleBtn.onclick = () => store.set((p) => ({ sidebarOpen: !p.sidebarOpen, sidebarPeek: false }));
  hdr.appendChild(toggleBtn);
  aside.appendChild(hdr);

  // Primary nav actions
  const navItems: Array<{ label: string; icon: string; active: boolean; run: () => void }> = [
    { label: "New session", icon: "plus", active: ui.view === "draft", run: () => openNewDraft(store) },
    { label: "Home", icon: "sessions-stack", active: ui.view === "home", run: () => store.set({ view: "home" }) },
    { label: "Search", icon: "magnifying-glass", active: false, run: () => store.set({ paletteOpen: true, paletteQuery: "" }) },
  ];
  for (const n of navItems) {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "oc-sidebar-action";
    b.dataset.active = String(n.active);
    b.innerHTML = `${iconSvg(n.icon, 15)}<span>${escapeHtml(n.label)}</span>`;
    b.onclick = n.run;
    aside.appendChild(b);
  }

  // Tabs or Inbox list
  const list = document.createElement("div");
  list.className = "oc-sidebar-list";
  const lbl = document.createElement("div");
  lbl.className = "oc-sidebar-section-label";
  lbl.textContent = ui.tabLayout === "inbox" ? "Inbox" : "Tabs";
  list.appendChild(lbl);

  if (ui.tabLayout === "inbox") {
    for (const s of (st.sessions || []).slice(0, 24)) {
      const row = document.createElement("button");
      row.type = "button";
      row.className = "oc-sidebar-action";
      row.dataset.active = String(st.activeSessionId === s.id && ui.view === "session");
      row.innerHTML = `<span class="oc-avatar" style="width:16px;height:16px;">${escapeHtml((s.project || "P").slice(0, 1))}</span><span style="flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(s.title || "Untitled session")}</span>`;
      row.onclick = () => openSession(shell, store, s);
      list.appendChild(row);
    }
  } else {
    for (const tab of ui.tabs) {
      const row = document.createElement("button");
      row.type = "button";
      row.className = "oc-sidebar-action";
      row.dataset.active = String(ui.activeTabId === tab.id && (ui.view === "session" || ui.view === "draft"));
      row.innerHTML = `<span class="oc-avatar" style="width:16px;height:16px;">${escapeHtml((tab.project || tab.title).slice(0, 1))}</span><span style="flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(tab.title)}</span>`;
      row.onclick = () => {
        store.set({ activeTabId: tab.id, view: tab.kind === "draft" ? "draft" : "session" });
        if (tab.sessionId) {
          const s = (st.sessions || []).find((x) => x.id === tab.sessionId);
          if (s) void shell.selectSession(s);
        }
      };
      list.appendChild(row);
    }
  }
  aside.appendChild(list);

  // Footer: Settings
  const footer = document.createElement("div");
  footer.className = "oc-sidebar-footer";
  const setBtn = document.createElement("button");
  setBtn.type = "button";
  setBtn.className = "oc-sidebar-action";
  setBtn.dataset.active = String(ui.view === "settings");
  setBtn.innerHTML = `${iconSvg("settings-gear", 15)}<span>Settings</span>`;
  setBtn.onclick = () => store.set({ view: "settings" });
  footer.appendChild(setBtn);
  aside.appendChild(footer);

  // Drag resize handle (136px - 640px, matching upstream shell.tsx:303-304)
  if (ui.sidebarOpen) {
    const handle = document.createElement("div");
    handle.className = "oc-sidebar-resize";
    handle.onmousedown = (ev) => {
      ev.preventDefault();
      const startX = ev.clientX;
      const startW = store.get().sidebarWidth;
      const onMove = (m: MouseEvent) => {
        const nextW = Math.max(136, Math.min(640, startW + (m.clientX - startX)));
        aside.style.width = `${nextW}px`;
      };
      const onUp = (u: MouseEvent) => {
        window.removeEventListener("mousemove", onMove);
        window.removeEventListener("mouseup", onUp);
        const finalW = Math.max(136, Math.min(640, startW + (u.clientX - startX)));
        store.set({ sidebarWidth: finalW });
      };
      window.addEventListener("mousemove", onMove);
      window.addEventListener("mouseup", onUp);
    };
    aside.appendChild(handle);
  }

  parent.appendChild(aside);
}

function renderLayout(el: HTMLElement, shell: PiggyShell, store: OpenCodeStore): void {
  const st = shell.getState();
  const ui = store.get();
  ensureAdoptedStylesheet();
  syncColorSchemeAttr(st.theme);

  const vertical = ui.tabLayout !== "horizontal";
  el.innerHTML = "";
  el.className = "oc-shell";
  el.setAttribute("data-opencode-shell", "1");
  el.dataset.noTopbar = String(vertical);

  if (vertical) {
    renderVerticalSidebar(el, shell, store);
  }

  const mainHost = document.createElement("main");
  mainHost.className = "oc-main-host";

  const panel = document.createElement("div");
  panel.className = "oc-panel";
  panel.setAttribute("data-opencode-panel", ui.view);

  if (ui.view === "home") {
    renderHomeScreen(
      panel,
      shell,
      store,
      (s) => openSession(shell, store, s),
      () => openNewDraft(store)
    );
  } else if (ui.view === "draft") {
    renderDraftScreen(panel, shell, store, (compEl) =>
      renderComposer(compEl, shell, store, () => store.set({ view: "session" }))
    );
  } else if (ui.view === "settings") {
    renderSettingsScreen(panel, shell, store);
  } else {
    renderSessionScreen(panel, shell, store);
  }

  mainHost.appendChild(panel);
  el.appendChild(mainHost);

  renderCommandPalette(
    el,
    shell,
    store,
    (s) => openSession(shell, store, s),
    () => openNewDraft(store)
  );
  renderToasts(el, store);
}

export default defineFacet(() => {
  const store = createOpenCodeStore();
  const disposers: Array<() => void> = [];

  const win = globalThis as unknown as { __opencodeSkinStore?: OpenCodeStore };
  win.__opencodeSkinStore = store;

  disposers.push(
    registerSkin({
      id: SKIN_ID,
      label: "OpenCode",
      description: "Unofficial look-alike skin of the OpenCode GUI layout, bound to pig-opencode",
      harnessId: HARNESS_ID,
      tokens: {
        dark: OPENCODE_DARK_TOKENS,
        light: OPENCODE_LIGHT_TOKENS,
      },
      css: OPENCODE_SKIN_CSS,
      slots: {
        chrome(el: HTMLElement, ctx: ViewContext) {
          renderChrome(el, ctx.shell, store);
          const unsubStore = store.subscribe(() => renderChrome(el, ctx.shell, store));
          const unsubShell = ctx.shell.subscribe(() => renderChrome(el, ctx.shell, store));
          return () => {
            unsubStore();
            unsubShell();
          };
        },
        layout(el: HTMLElement, ctx: ViewContext) {
          renderLayout(el, ctx.shell, store);
          const unsubStore = store.subscribe(() => renderLayout(el, ctx.shell, store));
          const unsubShell = ctx.shell.subscribe(() => renderLayout(el, ctx.shell, store));
          const unbindKeys = attachKeybinds(ctx.shell, store, () => openNewDraft(store));
          return () => {
            unsubStore();
            unsubShell();
            unbindKeys();
            removeAdoptedStylesheet();
          };
        },
      },
    })
  );

  disposers.push(
    registerPaletteAction({
      id: "opencode.new-session",
      label: "OpenCode: New Session",
      category: "Session",
      shortcut: "⌘T",
      run: () => openNewDraft(store),
    })
  );

  disposers.push(
    registerPaletteAction({
      id: "opencode.settings",
      label: "OpenCode: Open Settings",
      category: "Navigation",
      shortcut: "⌘,",
      run: () => store.set({ view: "settings" }),
    })
  );

  disposers.push(registerShortcutHelp("OpenCode", "⌘K / ⌘P", "Open Command Palette"));
  disposers.push(registerShortcutHelp("OpenCode", "⌘T / ⌘N", "New Session"));
  disposers.push(registerShortcutHelp("OpenCode", "⌘B", "Toggle Home"));
  disposers.push(registerShortcutHelp("OpenCode", "⌘⇧B", "Toggle Sidebar"));
  disposers.push(registerShortcutHelp("OpenCode", "⌘⇧R", "Toggle Review Side Panel"));
  disposers.push(registerShortcutHelp("OpenCode", "⌘J", "Toggle Bottom Terminal"));
  disposers.push(registerShortcutHelp("OpenCode", "⌘,", "Open Settings"));

  return () => {
    for (const d of disposers) d();
    removeAdoptedStylesheet();
    delete win.__opencodeSkinStore;
  };
});
