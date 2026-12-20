// Port of apps/p4/plugins/coding/rail-view.tsx.
// Top row ("+ New" + "⋯" rail menu with Show/Hide things switch) and rendered rail sections.

import { createIcon, el, iconButton } from "./dom.ts";
import { renderPlacesSection } from "./rail-sections.ts";
import { MSG, type RailDialog, type RailModel } from "./types.ts";

export interface RailViewOptions {
  model: RailModel;
  narrow?: boolean;
  onDialog: (dialog: RailDialog) => void;
}

export function renderRailView(opts: RailViewOptions): HTMLElement {
  const { model, narrow, onDialog } = opts;

  const nav = el("nav", {
    className: "pgc-rail",
    attrs: { "aria-label": MSG.rail },
    dataset: { codingRail: model.root },
  });

  const top = el("div", { className: "pgc-rail-top" });
  if (model.offersAny(model.root)) {
    const newBtn = el("button", {
      className: narrow ? "pgc-plain-row pgc-touch" : "pgc-plain-row",
      attrs: { type: "button" },
      dataset: { codingNew: "" },
      children: [createIcon("add"), el("span", { className: "pgc-rail-name", text: MSG.new })],
    });
    newBtn.addEventListener("click", () => {
      onDialog({ kind: "new", workspace: model.root, name: model.rootName });
    });
    top.appendChild(newBtn);
  } else {
    top.appendChild(el("span", { className: "pgc-fill" }));
  }

  let menuPopup: HTMLElement | null = null;
  const closeMenu = () => {
    if (menuPopup) {
      menuPopup.remove();
      menuPopup = null;
    }
  };

  const menuBtn = iconButton({
    icon: "more",
    label: MSG.railMenu,
    className: narrow ? "pgc-touch" : undefined,
    attrs: { "data-coding-rail-menu": "" },
    onClick: () => {
      if (menuPopup) {
        closeMenu();
        return;
      }
      const pop = el("div", {
        className: "pgc-menu pgc-rail-top-menu",
        attrs: { role: "menu" },
        dataset: { codingRailMenuItems: "" },
      });
      const toggleThings = el("button", {
        className: "pgc-menu-item",
        attrs: { type: "button", role: "menuitem" },
        dataset: { codingThingsSwitch: model.showThings ? "on" : "off" },
        text: model.showThings ? MSG.hideThings : MSG.showThings,
      });
      toggleThings.addEventListener("click", () => {
        closeMenu();
        model.setShowThings(!model.showThings);
      });
      pop.appendChild(toggleThings);
      top.appendChild(pop);
      menuPopup = pop;
    },
  });
  top.appendChild(menuBtn);
  nav.appendChild(top);

  for (const sec of model.sections) {
    const sectionEl = el("section", {
      className: "pgc-rail-section",
      dataset: { codingSection: sec.id },
    });
    if (sec.title) {
      sectionEl.appendChild(el("h3", { className: "pgc-rail-section-title", text: sec.title }));
    }
    if (sec.id === "piggy.coding.places") {
      sectionEl.appendChild(renderPlacesSection({ root: model.root, model, narrow, onDialog }));
    }
    nav.appendChild(sectionEl);
  }

  return nav;
}
