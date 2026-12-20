// Port of apps/p4/plugins/coding/session-area.tsx.
// Desktop pane/tab layout and narrow SessionStrip switcher for a session's transcript, side views, and things.

import { createIcon, el } from "./dom.ts";
import { renderSessionStrip, TRANSCRIPT_PANE_ID } from "./session-strip.ts";
import { MSG, type SessionPane } from "./types.ts";

export interface SessionAreaOptions {
  panes: readonly SessionPane[];
  focused: string;
  narrow?: boolean;
  onFocus: (paneId: string) => void;
  onClose: (paneId: string) => void;
  onSeen?: (paneId: string) => void;
  stripEnd?: HTMLElement | null;
}

export function renderSessionArea(opts: SessionAreaOptions): HTMLElement {
  const area = el("div", {
    className: "pgc-area",
    dataset: { codingArea: opts.focused },
  });

  if (opts.onSeen && opts.focused !== TRANSCRIPT_PANE_ID) {
    opts.onSeen(opts.focused);
  }

  if (opts.narrow) {
    area.appendChild(
      renderSessionStrip({
        panes: opts.panes,
        focused: opts.focused,
        onFocus: opts.onFocus,
        onClose: opts.onClose,
        end: opts.stripEnd,
      })
    );
    return area;
  }

  const byId = new Map(opts.panes.map((p) => [p.pane, p]));
  const chat = byId.get(TRANSCRIPT_PANE_ID) || opts.panes[0];
  const sidePanes = opts.panes.filter((p) => p !== chat);
  const activeSide = sidePanes.find((p) => p.pane === opts.focused) || sidePanes[0] || null;

  const grid = el("div", {
    className: activeSide ? "pgc-pane-grid pgc-pane-grid-split" : "pgc-pane-grid",
    dataset: { codingPaneGrid: activeSide ? "split" : "single" },
  });

  if (chat) {
    const mainPane = el("div", {
      className: "pgc-pane",
      dataset: { codingPane: chat.pane, ...(opts.focused === chat.pane ? { focused: "" } : {}) },
      children: [
        el("div", {
          className: "pgc-pane-tabs",
          children: [
            el("button", {
              className: opts.focused === chat.pane ? "pgc-pane-tab pgc-pane-tab-active" : "pgc-pane-tab",
              attrs: { type: "button", role: "tab", "aria-selected": String(opts.focused === chat.pane) },
              dataset: { codingPaneTab: chat.pane },
              children: [chat.icon ? createIcon(chat.icon) : null, el("span", { text: chat.title || MSG.chat })],
            }),
          ],
        }),
        el("div", { className: "pgc-pane-body", children: [chat.render()] }),
      ],
    });
    mainPane.querySelector(`[data-coding-pane-tab="${chat.pane}"]`)?.addEventListener("click", () => {
      opts.onFocus(chat.pane);
    });
    grid.appendChild(mainPane);
  }

  if (activeSide) {
    const tabBar = el("div", {
      className: "pgc-pane-tabs",
      attrs: { role: "tablist", "aria-label": MSG.views },
    });
    for (const p of sidePanes) {
      const isActive = p === activeSide;
      const tab = el("div", {
        className: isActive ? "pgc-pane-tab pgc-pane-tab-active" : "pgc-pane-tab",
        dataset: { codingPaneTabWrap: p.pane },
      });
      const tabBtn = el("button", {
        className: "pgc-pane-tab-btn",
        attrs: { type: "button", role: "tab", "aria-selected": String(isActive), title: p.title },
        dataset: { codingPaneTab: p.pane },
        children: [p.icon ? createIcon(p.icon) : null, el("span", { text: p.title })],
      });
      tabBtn.addEventListener("click", () => opts.onFocus(p.pane));
      tab.appendChild(tabBtn);
      if (p.unseen) {
        tab.appendChild(
          el("span", {
            className: "pgc-unseen-dot",
            attrs: { role: "img", "aria-label": MSG.unseen },
            dataset: { codingUnseen: p.pane },
          })
        );
      }
      if (p.closable) {
        const closeBtn = el("button", {
          className: "pgc-pane-tab-close",
          attrs: { type: "button", "aria-label": MSG.closeView(p.title) },
          dataset: { codingPaneClose: p.pane },
          children: [createIcon("close")],
        });
        closeBtn.addEventListener("click", (ev) => {
          ev.stopPropagation();
          opts.onClose(p.pane);
        });
        tab.appendChild(closeBtn);
      }
      tabBar.appendChild(tab);
    }

    const sidePaneEl = el("div", {
      className: "pgc-pane pgc-pane-side",
      dataset: { codingPane: activeSide.pane, ...(opts.focused === activeSide.pane ? { focused: "" } : {}) },
      children: [
        tabBar,
        el("div", { className: "pgc-pane-body", dataset: { codingView: activeSide.pane }, children: [activeSide.render()] }),
      ],
    });
    grid.appendChild(sidePaneEl);
  }

  area.appendChild(grid);
  return area;
}
