// Entrypoint for the Hermes Desktop look-alike skin plugin (`@piggy/skin-hermes`).
// Registers:
//   - Skin `hermes.desktop` bound to harness `pig-hermes`
//   - Default `nous` theme tokens (dark & light) + full layout CSS
//   - `chrome` slot (34px titlebar with PiG brand mark, sidebar toggles, session header, layout & settings controls)
//   - `layout` slot (3-column split workspace: left sessions sidebar | chat + bottom terminal | right files/review/preview rail + 20px statusbar + overlays)
//   - Workspace routes: `hermes-capabilities`, `hermes-messaging`, `hermes-artifacts`
//   - Palette actions and shortcut help entries

import {
  defineFacet,
  escapeHtml,
  registerPaletteAction,
  registerShortcutHelp,
  registerSkin,
  renderBrandMark,
  type PiggyShell,
  type ViewContext,
} from "@piggy/app/v1/web";
import { renderChatPane } from "./chat";
import { ICONS } from "./icons";
import { attachKeybinds, renderOverlays, WEB_KEYBINDS } from "./overlays";
import { renderLeftSidebar, renderRightRail, renderTerminalDeck } from "./panes";
import { createHermesStore, type HermesStore } from "./state";
import { HERMES_SKIN_CSS } from "./styles";
import { HARNESS_ID, NOUS_DARK_TOKENS, NOUS_LIGHT_TOKENS, SKIN_ID, THEME_PRESETS } from "./tokens";
let adoptedHermesSheet: CSSStyleSheet | null = null;

function ensureAdoptedStylesheet() {
  if (typeof CSSStyleSheet === "undefined" || !("adoptedStyleSheets" in document)) return;
  if (!adoptedHermesSheet) {
    const sheet = new CSSStyleSheet();
    sheet.replaceSync(HERMES_SKIN_CSS);
    adoptedHermesSheet = sheet;
  }
  if (!document.adoptedStyleSheets.includes(adoptedHermesSheet)) {
    document.adoptedStyleSheets = [...document.adoptedStyleSheets, adoptedHermesSheet];
  }
}

function removeAdoptedStylesheet() {
  if (!adoptedHermesSheet || !("adoptedStyleSheets" in document)) return;
  document.adoptedStyleSheets = document.adoptedStyleSheets.filter((s) => s !== adoptedHermesSheet);
}

function applyPresetTokens(presetId: string, theme: "dark" | "light") {
  ensureAdoptedStylesheet();
  const preset = THEME_PRESETS.find((p) => p.id === presetId) || THEME_PRESETS[0];
  const map = theme === "light" ? preset.light : preset.dark;
  const rootStyle = document.documentElement.style;
  for (const [k, v] of Object.entries(map)) {
    rootStyle.setProperty(k, v);
  }
}

function renderStatusbar(
  el: HTMLElement,
  shell: PiggyShell,
  store: HermesStore
): void {
  const s = store.get();
  const st = shell.getState();
  el.innerHTML = "";
  el.className = "hd-statusbar";
  el.setAttribute("data-hermes-statusbar", "1");
  el.setAttribute("data-visible", String(s.statusbarVisible));

  const hidden = new Set(s.hiddenStatusbarIds);
  const left = document.createElement("div");
  left.className = "hd-sb-side";

  const right = document.createElement("div");
  right.className = "hd-sb-side";

  // Left statusbar items: Gateway/Harness health, Workspace CWD, Command Center
  if (!hidden.has("gateway")) {
    const gwBtn = document.createElement("button");
    gwBtn.type = "button";
    gwBtn.className = "hd-sb-item";
    const hObj = (st.harnesses || []).find((h) => h.id === st.activeHarness);
    const dotColor = st.missingHarness ? "var(--ui-yellow)" : hObj?.available ? "var(--ui-green)" : "var(--dt-primary)";
    gwBtn.innerHTML = `<span style="width:6px;height:6px;border-radius:50%;background:${dotColor};"></span><span>${escapeHtml(
      st.activeHarness || HARNESS_ID
    )}</span>`;
    gwBtn.title = "Gateway / Harness status (Command Center)";
    gwBtn.onclick = () => store.set({ overlay: "command-center" });
    left.appendChild(gwBtn);
  }

  if (!hidden.has("cwd")) {
    const cwdBtn = document.createElement("button");
    cwdBtn.type = "button";
    cwdBtn.className = "hd-sb-item";
    const base = (st.cwd || ".").split(/[\\/]/).filter(Boolean).pop() || "workspace";
    cwdBtn.innerHTML = `${ICONS.folder(11)}<span>${escapeHtml(base)}</span>`;
    cwdBtn.title = st.cwd || ".";
    cwdBtn.onclick = () => {
      navigator.clipboard?.writeText(st.cwd || "").catch(() => {});
      store.notify(`Copied workspace path: ${st.cwd || "."}`);
    };
    left.appendChild(cwdBtn);
  }

  if (!hidden.has("terminal")) {
    const termBtn = document.createElement("button");
    termBtn.type = "button";
    termBtn.className = "hd-sb-item";
    termBtn.innerHTML = `${ICONS.terminal(11)}<span>Terminal</span>`;
    termBtn.onclick = () => store.set({ terminalOpen: !store.get().terminalOpen });
    left.appendChild(termBtn);
  }

  // Right statusbar items: Running status, Approval mode, Theme, Model
  if (st.streaming) {
    const runItem = document.createElement("span");
    runItem.className = "hd-sb-item";
    runItem.style.color = "var(--dt-primary)";
    runItem.innerHTML = `${ICONS.clock(11)}<span>Streaming…</span>`;
    right.appendChild(runItem);
  }

  if (!hidden.has("approval")) {
    const appBtn = document.createElement("button");
    appBtn.type = "button";
    appBtn.className = "hd-sb-item";
    appBtn.innerHTML = `${ICONS.shield(11)}<span>${escapeHtml(s.approvalMode)}</span>`;
    appBtn.title = "Approval mode";
    appBtn.onclick = () => {
      const order = ["smart", "manual", "off"] as const;
      const next = order[(order.indexOf(s.approvalMode) + 1) % order.length];
      store.set({ approvalMode: next });
    };
    right.appendChild(appBtn);
  }

  if (!hidden.has("model")) {
    const modBtn = document.createElement("button");
    modBtn.type = "button";
    modBtn.className = "hd-sb-item";
    modBtn.textContent = st.activeModel || "default model";
    modBtn.onclick = () => store.set({ overlay: "model-picker" });
    right.appendChild(modBtn);
  }

  const themeBtn = document.createElement("button");
  themeBtn.type = "button";
  themeBtn.className = "hd-sb-item";
  themeBtn.textContent = `${s.presetId} · ${st.theme}`;
  themeBtn.title = "Toggle dark / light mode (Shift+X)";
  themeBtn.onclick = () => shell.toggleTheme();
  right.appendChild(themeBtn);

  el.oncontextmenu = (e) => {
    e.preventDefault();
    const toggleItem = (id: string) => {
      const cur = store.get().hiddenStatusbarIds;
      store.set({
        hiddenStatusbarIds: cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id],
      });
    };
    store.set({
      contextMenu: {
        x: e.clientX,
        y: Math.max(12, e.clientY - 120),
        items: [
          { id: "sb-gw", label: "Show Harness Status", checked: !hidden.has("gateway"), onSelect: () => toggleItem("gateway") },
          { id: "sb-cwd", label: "Show Workspace CWD", checked: !hidden.has("cwd"), onSelect: () => toggleItem("cwd") },
          { id: "sb-term", label: "Show Terminal Button", checked: !hidden.has("terminal"), onSelect: () => toggleItem("terminal") },
          { id: "sb-app", label: "Show Approval Mode", checked: !hidden.has("approval"), onSelect: () => toggleItem("approval") },
          { id: "sb-mod", label: "Show Model", checked: !hidden.has("model"), onSelect: () => toggleItem("model") },
          { id: "sb-sep", label: "", separator: true },
          { id: "sb-hide", label: "Hide Statusbar (⌘⇧S)", onSelect: () => store.set({ statusbarVisible: false }) },
        ],
      },
    });
  };

  el.append(left, right);
}

function attachHorizontalSash(
  sash: HTMLElement,
  side: "left" | "right",
  store: HermesStore
): void {
  sash.onmousedown = (e) => {
    e.preventDefault();
    const startX = e.clientX;
    const startW = side === "left" ? store.get().leftWidth : store.get().rightWidth;
    const flipped = store.get().panesFlipped;
    const onMove = (ev: MouseEvent) => {
      const dx = ev.clientX - startX;
      const delta = (side === "left" ? dx : -dx) * (flipped ? -1 : 1);
      if (side === "left") {
        store.set({ leftWidth: Math.max(237, Math.min(360, startW + delta)) });
      } else {
        store.set({ rightWidth: Math.max(160, Math.min(420, startW + delta)) });
      }
    };
    const onUp = () => {
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    };
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
  };
}

function renderWorkspaceSubpage(
  el: HTMLElement,
  title: string,
  subtitle: string,
  bodyHtml: string,
  shell: PiggyShell
): void {
  el.innerHTML = "";
  const wrap = document.createElement("div");
  wrap.style.cssText =
    "max-width:75rem;margin:0 auto;width:100%;padding:24px clamp(1.25rem,4vw,4rem);box-sizing:border-box;display:flex;flex-direction:column;gap:14px;";
  const top = document.createElement("div");
  top.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:12px;";
  top.innerHTML = `<div><h2 style="margin:0;font-size:1.125rem;">${escapeHtml(title)}</h2><p style="margin:4px 0 0;font-size:0.78rem;color:var(--ui-text-tertiary);">${escapeHtml(
    subtitle
  )}</p></div>`;
  const backBtn = document.createElement("button");
  backBtn.type = "button";
  backBtn.className = "hd-btn";
  backBtn.textContent = "Back to Chat";
  backBtn.onclick = () => shell.setRoute("coding");
  top.appendChild(backBtn);

  const card = document.createElement("div");
  card.style.cssText =
    "padding:14px 16px;border:1px solid var(--dt-border);border-radius:6px;background:var(--dt-card);font-size:0.8rem;";
  card.innerHTML = bodyHtml;

  wrap.append(top, card);
  el.appendChild(wrap);
}

export default defineFacet(() => {
  const store = createHermesStore();
  const disposers: Array<() => void> = [];

  for (const kb of WEB_KEYBINDS) {
    disposers.push(registerShortcutHelp(kb.group, kb.keys, kb.label));
  }

  disposers.push(
    registerPaletteAction({
      id: "hermes.openPalette",
      label: "PiG Skin: Command Palette",
      category: "Skin",
      shortcut: "⌘K",
      run: () => store.set({ overlay: "palette", palettePage: "root", paletteQuery: "" }),
    }),
    registerPaletteAction({
      id: "hermes.openSettings",
      label: "PiG Skin: Open Settings",
      category: "Skin",
      shortcut: "⌘,",
      run: () => store.set({ overlay: "settings" }),
    }),
    registerPaletteAction({
      id: "hermes.resetLayout",
      label: "PiG Skin: Reset Layout to Default",
      category: "Skin",
      run: () => store.applyPreset("default"),
    })
  );

  const disposeSkin = registerSkin({
    id: SKIN_ID,
    label: "Hermes Desktop",
    description: "Unofficial Hermes Desktop look-alike skin bound to pig-hermes (default nous theme, dark & light)",
    harnessId: HARNESS_ID,
    tokens: {
      dark: NOUS_DARK_TOKENS,
      light: NOUS_LIGHT_TOKENS,
    },
    css: HERMES_SKIN_CSS,
    slots: {
      chrome(el: HTMLElement, ctx: ViewContext) {
        const { shell } = ctx;
        const render = () => {
          const s = store.get();
          const st = shell.getState();
          applyPresetTokens(s.presetId, st.theme);

          el.innerHTML = "";
          const bar = document.createElement("header");
          bar.className = "hd-titlebar";
          bar.setAttribute("data-hermes-titlebar", "1");

          // Left cluster: PiG brand mark + left sidebar toggle + flip sides
          const leftCluster = document.createElement("div");
          leftCluster.className = "hd-tb-cluster";

          const brandWrap = document.createElement("div");
          brandWrap.className = "hd-tb-brand";
          renderBrandMark(brandWrap, {
            compact: true,
            onClick: () => shell.setRoute("coding"),
          });
          leftCluster.appendChild(brandWrap);

          const leftBtn = document.createElement("button");
          leftBtn.type = "button";
          leftBtn.className = "hd-tb-btn";
          leftBtn.setAttribute("data-active", String(s.leftOpen));
          leftBtn.setAttribute("data-hermes-toggle-left", "1");
          leftBtn.title = "Toggle Left Sidebar (⌘B)";
          leftBtn.innerHTML = ICONS.sidebarLeft(14);
          leftBtn.onclick = () => store.set({ leftOpen: !store.get().leftOpen });
          leftCluster.appendChild(leftBtn);

          const flipBtn = document.createElement("button");
          flipBtn.type = "button";
          flipBtn.className = "hd-tb-btn";
          flipBtn.title = "Swap Sidebar Sides (⌘\\)";
          flipBtn.innerHTML = ICONS.swapSides(14);
          flipBtn.onclick = () => store.set({ panesFlipped: !store.get().panesFlipped });
          leftCluster.appendChild(flipBtn);

          // Center: Active session title dropdown
          const center = document.createElement("div");
          center.className = "hd-tb-center";
          const activeTitle =
            st.activeSessionTitle ||
            (st.durableConversations || []).find((d) => d.id === st.activeDurableId)?.title ||
            "New session";
          const titleBtn = document.createElement("button");
          titleBtn.type = "button";
          titleBtn.className = "hd-session-title-btn";
          titleBtn.setAttribute("data-hermes-session-header", "1");
          titleBtn.innerHTML = `<span>${escapeHtml(activeTitle)}</span>${ICONS.chevronDown(12)}`;
          titleBtn.onclick = (e) => {
            const rect = titleBtn.getBoundingClientRect();
            store.set({
              contextMenu: {
                x: rect.left,
                y: rect.bottom + 4,
                items: [
                  {
                    id: "hdr-new",
                    label: "New session",
                    shortcut: "⌘N",
                    onSelect: () =>
                      shell.createDurableConversation({ title: "New session", cwd: st.cwd, model: st.activeModel }),
                  },
                  {
                    id: "hdr-palette",
                    label: "Command Palette…",
                    shortcut: "⌘K",
                    onSelect: () => store.set({ overlay: "palette", palettePage: "root", paletteQuery: "" }),
                  },
                  {
                    id: "hdr-default-ui",
                    label: "Restore Default Piggy UI",
                    onSelect: () => shell.setActiveSkin(null),
                  },
                ],
              },
            });
            e.stopPropagation();
          };
          center.appendChild(titleBtn);

          // Right cluster: Right sidebar toggle, Layout preset/reset, Theme toggle, Settings
          const rightCluster = document.createElement("div");
          rightCluster.className = "hd-tb-cluster";

          const rightBtn = document.createElement("button");
          rightBtn.type = "button";
          rightBtn.className = "hd-tb-btn";
          rightBtn.setAttribute("data-active", String(s.rightOpen));
          rightBtn.setAttribute("data-hermes-toggle-right", "1");
          rightBtn.title = "Toggle Right Sidebar (⌘J)";
          rightBtn.innerHTML = ICONS.sidebarRight(14);
          rightBtn.onclick = () => store.set({ rightOpen: !store.get().rightOpen });

          const layoutBtn = document.createElement("button");
          layoutBtn.type = "button";
          layoutBtn.className = "hd-tb-btn";
          layoutBtn.setAttribute("data-active", String(s.layoutEditMode));
          layoutBtn.title = "Layout presets (⌘-Click to reset)";
          layoutBtn.innerHTML = ICONS.layout(14);
          layoutBtn.onclick = (e) => {
            if (e.metaKey || e.ctrlKey) {
              store.applyPreset("default");
              store.notify("Layout reset to default");
              return;
            }
            const rect = layoutBtn.getBoundingClientRect();
            store.set({
              contextMenu: {
                x: Math.max(8, rect.right - 180),
                y: rect.bottom + 4,
                items: [
                  { id: "lay-def", label: "Preset: Default", checked: s.layoutPreset === "default", onSelect: () => store.applyPreset("default") },
                  { id: "lay-foc", label: "Preset: Focus", checked: s.layoutPreset === "focus", onSelect: () => store.applyPreset("focus") },
                  { id: "lay-bas", label: "Preset: Basic", checked: s.layoutPreset === "basic", onSelect: () => store.applyPreset("basic") },
                  { id: "lay-trm", label: "Preset: Terminal", checked: s.layoutPreset === "terminal", onSelect: () => store.applyPreset("terminal") },
                  { id: "lay-qud", label: "Preset: Quad", checked: s.layoutPreset === "quad", onSelect: () => store.applyPreset("quad") },
                ],
              },
            });
            e.stopPropagation();
          };

          const themeBtn = document.createElement("button");
          themeBtn.type = "button";
          themeBtn.className = "hd-tb-btn";
          themeBtn.title = "Toggle dark / light mode (⇧X)";
          themeBtn.innerHTML = st.theme === "dark" ? ICONS.sun(14) : ICONS.moon(14);
          themeBtn.onclick = () => shell.toggleTheme();

          const settingsBtn = document.createElement("button");
          settingsBtn.type = "button";
          settingsBtn.className = "hd-tb-btn";
          settingsBtn.setAttribute("data-hermes-settings-btn", "1");
          settingsBtn.title = "Open Settings (⌘,)";
          settingsBtn.innerHTML = ICONS.settings(14);
          settingsBtn.onclick = () => store.set({ overlay: "settings" });

          rightCluster.append(rightBtn, layoutBtn, themeBtn, settingsBtn);
          bar.append(leftCluster, center, rightCluster);
          el.appendChild(bar);
        };

        render();
        const unsubShell = shell.subscribe(render);
        const unsubStore = store.subscribe(render);
        return () => {
          unsubShell();
          unsubStore();
        };
      },

      layout(el: HTMLElement, ctx: ViewContext) {
        const { shell } = ctx;
        el.innerHTML = "";
        const shellEl = document.createElement("div");
        shellEl.className = "hd-shell";
        shellEl.setAttribute("data-hermes-shell", "1");

        const row = document.createElement("div");
        row.className = "hd-workspace-row";

        const leftAside = document.createElement("aside");
        const leftSash = document.createElement("div");
        leftSash.className = "hd-sash-v";
        attachHorizontalSash(leftSash, "left", store);

        const mainCol = document.createElement("main");
        mainCol.className = "hd-main-col";
        const mainContent = document.createElement("div");
        mainContent.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;overflow:hidden;";
        const termDeck = document.createElement("section");
        mainCol.append(mainContent, termDeck);

        const rightSash = document.createElement("div");
        rightSash.className = "hd-sash-v";
        attachHorizontalSash(rightSash, "right", store);
        const rightAside = document.createElement("aside");

        row.append(leftAside, leftSash, mainCol, rightSash, rightAside);

        const statusbar = document.createElement("footer");
        const overlayHost = document.createElement("div");
        overlayHost.setAttribute("data-hermes-overlay-host", "1");

        shellEl.append(row, statusbar, overlayHost);
        el.appendChild(shellEl);

        const applyPresetTheme = (presetId: string) => {
          store.set({ presetId });
          applyPresetTokens(presetId, shell.getState().theme);
        };

        const render = () => {
          const s = store.get();
          const st = shell.getState();
          row.setAttribute("data-flipped", String(s.panesFlipped));
          leftSash.style.display = s.leftOpen ? "" : "none";
          rightSash.style.display = s.rightOpen ? "" : "none";

          renderLeftSidebar(leftAside, shell, st, store);
          renderRightRail(rightAside, shell, st, store);
          renderTerminalDeck(termDeck, store);
          renderStatusbar(statusbar, shell, store);

          if (st.activeRoute === "hermes-capabilities") {
            renderWorkspaceSubpage(
              mainContent,
              "Capabilities",
              "Loaded Piggy plugins, harnesses, and tools",
              `<div><strong>Loaded plugins (${(st.loadedPlugins || []).length}):</strong> ${(st.loadedPlugins || [])
                .map((p) => `<code>${escapeHtml(p)}</code>`)
                .join(", ") || "none"}</div>
               <div style="margin-top:8px;"><strong>Available harnesses (${(st.harnesses || []).length}):</strong> ${(st.harnesses || [])
                 .map((h) => `<code>${escapeHtml(h.id)}</code>`)
                 .join(", ") || "none"}</div>`,
              shell
            );
          } else if (st.activeRoute === "hermes-messaging") {
            renderWorkspaceSubpage(
              mainContent,
              "Messaging",
              "Platform bridges and pairing status",
              `<div>No messaging bridges configured in this Piggy runtime. See <code>SHELL-REQUESTS.md</code> for gateway bridge APIs.</div>`,
              shell
            );
          } else if (st.activeRoute === "hermes-artifacts") {
            renderWorkspaceSubpage(
              mainContent,
              "Artifacts",
              "Workspace files and generated outputs",
              `<div>Workspace contains <strong>${(st.workspaceFiles || []).length}</strong> indexed files in <code>${escapeHtml(
                st.cwd || "."
              )}</code>.</div>`,
              shell
            );
          } else {
            renderChatPane(mainContent, shell, st, store);
          }

          renderOverlays(overlayHost, shell, st, store, applyPresetTheme);
        };

        render();
        const unsubShell = shell.subscribe(render);
        const unsubStore = store.subscribe(render);
        const unsubKeys = attachKeybinds(shell, store);
        return () => {
          unsubShell();
          unsubStore();
          unsubKeys();
          removeAdoptedStylesheet();
        };
      },
    },
    routes: [
      {
        id: "hermes-capabilities",
        label: "Capabilities",
        render(el, ctx) {
          renderWorkspaceSubpage(el, "Capabilities", "Plugins and harnesses", "", ctx.shell);
        },
      },
      {
        id: "hermes-messaging",
        label: "Messaging",
        render(el, ctx) {
          renderWorkspaceSubpage(el, "Messaging", "Platform bridges", "", ctx.shell);
        },
      },
      {
        id: "hermes-artifacts",
        label: "Artifacts",
        render(el, ctx) {
          renderWorkspaceSubpage(el, "Artifacts", "Workspace artifacts", "", ctx.shell);
        },
      },
    ],
  });

  disposers.push(disposeSkin);
  return () => {
    removeAdoptedStylesheet();
    for (const d of disposers) {
      try {
        d();
      } catch {
        // ignore cleanup errors
      }
    }
  };
});
