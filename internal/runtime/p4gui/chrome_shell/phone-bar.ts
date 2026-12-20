// Port of apps/p4/plugins/chrome/phone-bar.tsx
// Responsive <48rem top bar with AppSwitcher, View sheet trigger (when TopBarSlot filled),
// compact Plugins chip, connection badge, and Account sheet trigger.

import { createAppSwitcher } from "./app-switcher.ts";
import { createConnectionBadge, createPluginsChip } from "./chrome-menu.ts";
import { createAccountSheet, createViewSheet, type SheetFrameHandle } from "./page-sheets.ts";
import { createPersonInitial } from "./person-initial.ts";
import type { TopBarSlotController } from "./top-bar-slot.ts";
import {
  type ChipState,
  type ConnectionStatus,
  type MeIdentity,
  type PageShown,
  type SwitcherEntry,
  type Translator,
  el,
  makeTranslator,
} from "./types.ts";

export interface PhoneBarOptions {
  page: PageShown;
  entries: SwitcherEntry[];
  chip: ChipState;
  connection?: ConnectionStatus;
  me?: MeIdentity;
  shownKey?: string;
  slotController: TopBarSlotController;
  sheetHost?: HTMLElement;
  t?: Translator;
  onNavigate?: (path: string, appId?: string) => void;
  onOpenPlugins?: () => void;
  onSignOut?: () => Promise<void> | void;
}

export interface PhoneBarHandle {
  element: HTMLElement;
  setShownKey(nextKey: string | undefined): void;
  dispose(): void;
}

export function createPhoneBar(opts: PhoneBarOptions): PhoneBarHandle {
  const t = opts.t ?? makeTranslator("en");
  let shownKey = opts.shownKey;
  let viewSheet: SheetFrameHandle | null = null;
  let accountSheet: SheetFrameHandle | null = null;
  let askedOnShown: string | undefined = undefined;

  const bar = el("header", {
    className: "pg-cs-phone-bar",
    attrs: { "data-top-bar": "phone" },
  });
  const identity = el("div", { className: "pg-cs-phone-identity" });
  const switcher = createAppSwitcher({
    page: opts.page,
    entries: opts.entries,
    t,
    onNavigate: opts.onNavigate,
  });
  identity.appendChild(switcher.element);

  const actions = el("div", { className: "pg-cs-phone-actions" });

  const viewBtn = el("button", {
    className: "pg-cs-icon-btn pg-cs-touch",
    text: "⊞",
    attrs: {
      type: "button",
      "aria-label": t("view"),
      "data-view-button": "",
    },
  });
  viewBtn.addEventListener("click", () => {
    const host = opts.sheetHost ?? (typeof document !== "undefined" ? document.body : null);
    if (!host || viewSheet) return;
    askedOnShown = shownKey;
    viewSheet = createViewSheet({
      t,
      onSlot: (target) => opts.slotController.setTarget(target),
      onClose: () => {
        viewSheet = null;
        askedOnShown = undefined;
      },
    });
    host.appendChild(viewSheet.element);
  });

  function syncViewButton() {
    const filled = opts.slotController.isFilled();
    viewBtn.classList.toggle("pg-cs-hidden", !filled);
    if (!filled && viewSheet) {
      viewSheet.close();
    }
  }

  actions.appendChild(viewBtn);
  const chipEl = createPluginsChip(opts.chip, { compact: true, t, onClick: opts.onOpenPlugins });
  if (chipEl) actions.appendChild(chipEl);
  const connEl = createConnectionBadge(opts.connection, t);
  if (connEl) actions.appendChild(connEl);

  if (opts.me?.kind === "person") {
    const accountBtn = el("button", {
      className: "pg-cs-icon-btn pg-cs-touch",
      attrs: {
        type: "button",
        "aria-label": t("account"),
        "data-account-menu": "",
      },
    });
    accountBtn.appendChild(createPersonInitial(opts.me.name));
    accountBtn.addEventListener("click", () => {
      const host = opts.sheetHost ?? (typeof document !== "undefined" ? document.body : null);
      if (!host || accountSheet) return;
      accountSheet = createAccountSheet({
        me: opts.me,
        chip: opts.chip,
        connection: opts.connection,
        t,
        onClose: () => {
          accountSheet = null;
        },
        onNavigate: (path, appId) => {
          accountSheet?.close();
          opts.onNavigate?.(path, appId);
        },
        onOpenPlugins: () => {
          accountSheet?.close();
          opts.onOpenPlugins?.();
        },
        onSignOut: opts.onSignOut,
      });
      host.appendChild(accountSheet.element);
    });
    actions.appendChild(accountBtn);
  }

  bar.appendChild(identity);
  bar.appendChild(actions);

  const unsub = opts.slotController.subscribe(() => syncViewButton());
  syncViewButton();

  return {
    element: bar,
    setShownKey(nextKey: string | undefined) {
      shownKey = nextKey;
      if (viewSheet && askedOnShown !== nextKey) {
        viewSheet.close();
      }
    },
    dispose() {
      unsub();
      viewSheet?.close();
      accountSheet?.close();
    },
  };
}
