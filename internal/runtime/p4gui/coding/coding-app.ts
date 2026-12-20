// Port of apps/p4/plugins/coding/coding-app.tsx.
// Full Coding App frame: collapsible left rail + drawer (narrow), RailFoot, MainHeader / FocusHeader,
// StartComposer, SessionArea (with SessionStrip, SessionHere, SessionThings), and SettingsRoute view.

import { clearEl, createIcon, el, iconButton } from "./dom.ts";
import { renderFocusHeader } from "./focus-header.ts";
import { renderMainHeader } from "./main-header.ts";
import { createRailStore, ROOT_ID } from "./rail-data.ts";
import { renderRailDialog } from "./rail-dialogs.ts";
import { renderRailFoot } from "./rail-foot.ts";
import { renderRailView } from "./rail-view.ts";
import { renderSessionArea } from "./session-area.ts";
import { renderSessionHere } from "./session-here.ts";
import { TRANSCRIPT_PANE_ID } from "./session-strip.ts";
import { renderSessionThings } from "./session-things.ts";
import { createSettingsRoute, renderSettingsView } from "./settings-route.ts";
import { renderStartComposer } from "./start-composer.ts";
import {
  type CodingFocusTarget,
  type CodingRoute,
  type CodingShellLike,
  MSG,
  type PresentPerson,
  type RailDialog,
  type RailRow,
  type SessionPane,
} from "./types.ts";

export interface CodingAppOptions {
  narrow?: boolean;
  initialRoute?: CodingRoute;
  presentPeople?: readonly PresentPerson[];
}

export interface CodingAppHandle {
  readonly element: HTMLElement;
  setRoute(route: CodingRoute): void;
  setNarrow(narrow: boolean): void;
  getRoute(): CodingRoute;
  dispose(): void;
}

export function mountCodingApp(
  container: HTMLElement,
  shell: CodingShellLike,
  opts: CodingAppOptions = {}
): CodingAppHandle {
  let narrow = Boolean(opts.narrow);
  let collapsed = false;
  let drawerOpen = false;
  let route: CodingRoute = opts.initialRoute || { kind: "main" };
  let activeFocus: CodingFocusTarget | null = null;
  let focusBeforeSettings: CodingFocusTarget | null | undefined = undefined;
  let focusedPane = TRANSCRIPT_PANE_ID;
  const openSidePanes: string[] = [];
  const unseenPanes = new Set<string>();
  let activeDialog: RailDialog | null = null;

  const rootEl = el("div", {
    className: "pgc-app",
    dataset: { codingApp: "" },
  });

  const setDialog = (dlg: RailDialog | null) => {
    activeDialog = dlg;
    render();
  };

  const openPane = (paneId: string) => {
    if (!openSidePanes.includes(paneId)) {
      openSidePanes.push(paneId);
    }
    focusedPane = paneId;
    unseenPanes.delete(paneId);
    render();
  };

  const closePane = (paneId: string) => {
    const idx = openSidePanes.indexOf(paneId);
    if (idx >= 0) openSidePanes.splice(idx, 1);
    if (focusedPane === paneId) {
      focusedPane = openSidePanes[openSidePanes.length - 1] || TRANSCRIPT_PANE_ID;
    }
    unseenPanes.delete(paneId);
    render();
  };

  const store = createRailStore(shell, {
    onChange: () => render(),
    onSelectTarget: (row: RailRow) => {
      drawerOpen = false;
      if (row.kind === "workspace") {
        activeFocus = {
          kind: "workspace",
          id: row.workspace,
          workspace: row.workspace,
          name: row.name,
          targetKind: row.workspaceKind,
          gear: "toggle",
        };
      } else {
        activeFocus = {
          kind: "thing",
          id: row.thing,
          workspace: row.workspace,
          name: row.name,
          targetKind: row.thingKind,
          gear: "toggle",
        };
      }
      route = { kind: "main" };
      render();
    },
    onOpenSettings: (row: RailRow) => {
      drawerOpen = false;
      if (row.kind === "workspace") {
        activeFocus = {
          kind: "workspace",
          id: row.workspace,
          workspace: row.workspace,
          name: row.name,
          targetKind: row.workspaceKind,
          gear: "toggle",
        };
      } else {
        activeFocus = {
          kind: "thing",
          id: row.thing,
          workspace: row.workspace,
          name: row.name,
          targetKind: row.thingKind,
          gear: "toggle",
        };
      }
      route = { kind: "settings" };
      render();
    },
  });

  const settings = createSettingsRoute({
    getShown: () => route.kind === "settings",
    onOpen: () => {
      if (route.kind !== "settings") {
        focusBeforeSettings = activeFocus;
      }
      route = { kind: "settings" };
      render();
    },
    onClose: () => {
      if (focusBeforeSettings !== undefined) {
        activeFocus = focusBeforeSettings;
        focusBeforeSettings = undefined;
      }
      route = { kind: "main" };
      render();
    },
  });

  const buildTranscriptPane = (sessionName: string): HTMLElement => {
    const st = shell.getState?.() || {};
    const messages = Array.isArray(st.messages) ? st.messages : [];
    const wrap = el("div", { className: "pgc-transcript-pane", dataset: { codingTranscript: "" } });

    if (messages.length === 0) {
      wrap.appendChild(
        el("div", {
          className: "pgc-empty-transcript",
          children: [
            el("p", { className: "pgc-muted", text: `Session “${sessionName}” is ready.` }),
            el("div", {
              className: "pgc-quick-tabs",
              children: [
                makeQuickBtn("Files", "files", () => openPane("side:files")),
                makeQuickBtn("Diff", "diff", () => openPane("side:diff")),
                makeQuickBtn("Terminal", "terminal", () => openPane("side:terminal")),
              ],
            }),
          ],
        })
      );
    } else {
      const list = el("div", { className: "pgc-msg-list" });
      for (const msg of messages) {
        list.appendChild(
          el("article", {
            className: `pgc-msg pgc-msg-${msg.role || "assistant"}`,
            children: [
              el("div", { className: "pgc-msg-role", text: msg.role || "assistant" }),
              el("div", { className: "pgc-msg-body", text: String(msg.content || "") }),
            ],
          })
        );
      }
      wrap.appendChild(list);
    }
    return wrap;
  };

  const makeQuickBtn = (label: string, icon: "files" | "diff" | "terminal", onClick: () => void) => {
    const b = el("button", {
      className: "pgc-btn pgc-btn-ghost",
      attrs: { type: "button" },
      children: [createIcon(icon), el("span", { text: label })],
    });
    b.addEventListener("click", onClick);
    return b;
  };

  const buildSidePaneNode = (paneId: string): HTMLElement => {
    const st = shell.getState?.() || {};
    const wrap = el("div", { className: "pgc-side-content", dataset: { codingSideContent: paneId } });
    if (paneId === "side:files") {
      const files: string[] = Array.isArray(st.workspaceFiles) ? st.workspaceFiles : [];
      wrap.appendChild(el("h4", { className: "pgc-side-heading", text: "Workspace Files" }));
      if (files.length === 0) {
        wrap.appendChild(el("div", { className: "pgc-muted", text: "No files indexed." }));
      } else {
        const ul = el("ul", { className: "pgc-side-list" });
        for (const f of files.slice(0, 60)) {
          ul.appendChild(el("li", { text: f }));
        }
        wrap.appendChild(ul);
      }
      return wrap;
    }
    if (paneId === "side:diff") {
      wrap.appendChild(el("h4", { className: "pgc-side-heading", text: "Git Diff" }));
      wrap.appendChild(
        el("pre", {
          className: "pgc-side-pre",
          text: st.gitDiff ? String(st.gitDiff) : "Working tree clean.",
        })
      );
      return wrap;
    }
    wrap.appendChild(el("h4", { className: "pgc-side-heading", text: paneId.replace(/^[^:]+:/, "") }));
    wrap.appendChild(el("div", { className: "pgc-muted", text: `Opened view: ${paneId}` }));
    return wrap;
  };

  const renderMain = (): HTMLElement => {
    const main = el("main", {
      className: "pgc-main",
      dataset: { codingMain: "", ...(narrow ? { narrow: "" } : {}) },
    });

    const st = shell.getState?.() || {};
    const places = store.placesList();
    const target: CodingFocusTarget | null =
      activeFocus ||
      (st.activeDurableId
        ? {
            kind: "workspace",
            id: st.activeDurableId,
            workspace: st.activeDurableId,
            name: st.activeSessionTitle || st.activeDurableId,
            targetKind: "session",
            gear: "toggle",
          }
        : st.activeSessionId
          ? {
              kind: "workspace",
              id: st.activeSessionId,
              workspace: st.activeSessionId,
              name: st.activeSessionTitle || st.activeSessionId,
              targetKind: "session",
              gear: "toggle",
            }
          : null);

    const openRailDrawer = narrow ? () => { drawerOpen = true; render(); } : undefined;

    // 1. Settings route
    if (route.kind === "settings") {
      const settingsTarget: CodingFocusTarget = target || {
        kind: "workspace",
        id: ROOT_ID,
        workspace: ROOT_ID,
        name: "Global",
        targetKind: "pi",
        gear: "toggle",
      };
      const hdr =
        settingsTarget.kind === "workspace"
          ? renderMainHeader({
              mark: settingsTarget.targetKind === "session" ? "chat" : "folder",
              name: settingsTarget.name,
              gear: "toggle",
              settings,
              narrow,
              onOpenRail: openRailDrawer,
            })
          : renderFocusHeader({
              target: settingsTarget,
              settings,
              narrow,
              onOpenRail: openRailDrawer,
              onRenameThing: (next) => store.renameTarget(settingsTarget.id, next),
            });
      main.appendChild(hdr);
      main.appendChild(
        el("div", {
          className: "pgc-inset",
          children: [
            renderSettingsView({
              target: settingsTarget,
              shell,
              opensWith: store.getOpensWith(settingsTarget.id),
              inheritThings: store.getInheritThings(settingsTarget.id),
              onBack: () => settings.close(),
              onChangeOpensWith: (next) => store.setOpensWith(settingsTarget.id, next),
              onChangeInheritThings: (next) => store.setInheritThings(settingsTarget.id, next),
              onRename: (next) => store.renameTarget(settingsTarget.id, next),
            }),
          ],
        })
      );
      return main;
    }

    // 2. Start route or no focus
    if (route.kind === "start" || !target) {
      const startPlace = route.kind === "start" ? route.place : st.cwd || ROOT_ID;
      main.appendChild(
        renderMainHeader({
          mark: "code",
          name: MSG.app,
          gear: "toggle",
          settings,
          narrow,
          onOpenRail: openRailDrawer,
        })
      );
      main.appendChild(
        el("div", {
          className: "pgc-inset",
          children: [
            renderStartComposer({
              root: ROOT_ID,
              place: startPlace,
              places,
              shell,
              narrow,
              onCreated: (sessionId, prompt) => {
                activeFocus = {
                  kind: "workspace",
                  id: sessionId,
                  workspace: sessionId,
                  name: prompt.slice(0, 60) || MSG.sessionName,
                  targetKind: "session",
                  gear: "toggle",
                };
                route = { kind: "main" };
                render();
              },
            }),
          ],
        })
      );
      return main;
    }

    // 3. Session focus
    if (target.kind === "workspace" && target.targetKind === "session") {
      const thingsList = store.sessionThings(target.id);
      const hereNode = opts.presentPeople
        ? renderSessionHere({
            session: target.id,
            people: opts.presentPeople,
            narrow,
            shell,
          })
        : null;
      const thingsBtn = renderSessionThings({
        session: target.id,
        rows: thingsList,
        narrow,
        onOpenThing: (tid) => openPane(tid),
      });

      const actions: HTMLElement[] = [];
      if (hereNode) actions.push(hereNode);
      if (!narrow && thingsBtn) actions.push(thingsBtn);

      main.appendChild(
        renderMainHeader({
          mark: "chat",
          name: target.name,
          line: st.cwd || undefined,
          actions,
          gear: "toggle",
          settings,
          narrow,
          onOpenRail: openRailDrawer,
        })
      );

      const panes: SessionPane[] = [
        {
          pane: TRANSCRIPT_PANE_ID,
          title: MSG.chat,
          icon: "chat",
          closable: false,
          render: () => buildTranscriptPane(target.name),
        },
        ...openSidePanes.map((paneId): SessionPane => {
          const item = thingsList.find((t) => t.thing === paneId);
          return {
            pane: paneId,
            title: item?.name || paneId.replace(/^side:/, ""),
            icon: paneId === "side:diff" ? "diff" : paneId === "side:files" ? "files" : "thing",
            closable: true,
            unseen: unseenPanes.has(paneId),
            render: () => buildSidePaneNode(paneId),
          };
        }),
      ];

      main.appendChild(
        renderSessionArea({
          panes,
          focused: focusedPane,
          narrow,
          onFocus: (paneId) => {
            focusedPane = paneId;
            unseenPanes.delete(paneId);
            render();
          },
          onClose: (paneId) => closePane(paneId),
          onSeen: (paneId) => unseenPanes.delete(paneId),
          stripEnd: narrow ? thingsBtn : null,
        })
      );
      return main;
    }

    // 4. Hosted place or thing/person/group focus
    if (target.kind === "workspace") {
      main.appendChild(
        renderMainHeader({
          mark: "folder",
          name: target.name,
          line: target.workspace,
          gear: "toggle",
          settings,
          narrow,
          onOpenRail: openRailDrawer,
        })
      );
    } else {
      main.appendChild(
        renderFocusHeader({
          target,
          settings,
          narrow,
          onOpenRail: openRailDrawer,
          onRenameThing: (next) => store.renameTarget(target.id, next),
        })
      );
    }

    const startHereBtn = el("button", {
      className: "pgc-btn pgc-btn-primary",
      attrs: { type: "button" },
      text: "New session here",
    });
    startHereBtn.addEventListener("click", () => {
      route = { kind: "start", place: target.workspace || ROOT_ID };
      render();
    });

    main.appendChild(
      el("div", {
        className: "pgc-inset",
        children: [
          el("div", {
            className: "pgc-hosted-card",
            dataset: { codingHosted: target.id },
            children: [
              el("h3", { className: "pgc-hosted-title", text: target.name }),
              el("p", {
                className: "pgc-muted",
                text: `${target.targetKind || target.kind} · ${target.id}`,
              }),
              startHereBtn,
            ],
          }),
        ],
      })
    );
    return main;
  };

  const renderSidebar = (): HTMLElement => {
    const aside = el("aside", {
      className: narrow ? "pgc-drawer" : "pgc-sidebar",
      dataset: { codingSidebar: "", ...(collapsed && !narrow ? { collapsed: "" } : {}) },
    });

    const head = el("div", { className: "pgc-rail-head" });
    head.appendChild(el("span", { className: "pgc-app-brand", text: "π Coding" }));
    if (narrow) {
      head.appendChild(
        iconButton({
          icon: "close",
          label: MSG.close,
          onClick: () => {
            drawerOpen = false;
            render();
          },
        })
      );
    } else {
      head.appendChild(
        iconButton({
          icon: "sidebar",
          label: collapsed ? MSG.expandRail : MSG.collapseRail,
          expanded: !collapsed,
          attrs: { "data-coding-collapse": "" },
          onClick: () => {
            collapsed = !collapsed;
            render();
          },
        })
      );
    }
    aside.appendChild(head);

    if (!collapsed || narrow) {
      const scroll = el("div", {
        className: "pgc-rail-scroll",
        children: [renderRailView({ model: store.model, narrow, onDialog: setDialog })],
      });
      aside.appendChild(scroll);
    }

    aside.appendChild(
      renderRailFoot({
        root: ROOT_ID,
        rootName: "Global",
        settingsOpen: route.kind === "settings" && (!activeFocus || activeFocus.id === ROOT_ID),
        compact: collapsed && !narrow,
        onOpenSettings: () => {
          if (route.kind !== "settings") {
            focusBeforeSettings = activeFocus;
          }
          activeFocus = {
            kind: "workspace",
            id: ROOT_ID,
            workspace: ROOT_ID,
            name: "Global",
            targetKind: "pi",
            gear: "toggle",
          };
          route = { kind: "settings" };
          drawerOpen = false;
          render();
        },
      })
    );
    return aside;
  };

  const render = () => {
    const children: HTMLElement[] = [];
    if (narrow) {
      if (drawerOpen) {
        const backdrop = el("div", {
          className: "pgc-drawer-backdrop",
          children: [renderSidebar()],
        });
        backdrop.addEventListener("click", (ev) => {
          if (ev.target === backdrop) {
            drawerOpen = false;
            render();
          }
        });
        children.push(backdrop);
      }
      children.push(renderMain());
    } else {
      children.push(renderSidebar(), renderMain());
    }

    if (activeDialog) {
      children.push(
        renderRailDialog({
          dialog: activeDialog,
          shell,
          places: store.placesList(),
          onClose: () => setDialog(null),
          onCreate: (ws, kind, name) => store.model.createIn(ws, kind, name),
          onMoveWorkspace: (ws, targetParent) => store.model.moveWorkspace(ws, targetParent),
        })
      );
    }

    rootEl.replaceChildren(...children);
  };

  clearEl(container);
  container.appendChild(rootEl);
  render();
  void store.loadAsync();

  return {
    element: rootEl,
    setRoute(next: CodingRoute) {
      route = next;
      render();
    },
    setNarrow(next: boolean) {
      narrow = next;
      if (!next) drawerOpen = false;
      render();
    },
    getRoute() {
      return route;
    },
    dispose() {
      store.dispose();
      rootEl.remove();
    },
  };
}
