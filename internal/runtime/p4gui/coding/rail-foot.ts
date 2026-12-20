// Port of apps/p4/plugins/coding/rail-foot.tsx.
// Rail footer: active account/user badge at start and root Pi Settings gear at end.

import { el, iconButton, initialsOf } from "./dom.ts";
import { MSG, type WorkspaceId } from "./types.ts";

export interface RailFootOptions {
  root: WorkspaceId;
  rootName: string;
  accountName?: string;
  settingsOpen: boolean;
  compact?: boolean;
  onOpenSettings: () => void;
}

export function renderRailFoot(opts: RailFootOptions): HTMLElement {
  const accountLabel = opts.accountName || "Owner";
  const foot = el("div", {
    className: opts.compact ? "pgc-rail-foot pgc-rail-foot-compact" : "pgc-rail-foot",
    dataset: { codingRailFoot: "" },
  });

  const account = el("div", {
    className: "pgc-account",
    attrs: { title: accountLabel },
    dataset: { codingAccount: "" },
    children: [
      el("span", { className: "pgc-account-initial", text: initialsOf(accountLabel) }),
      opts.compact ? null : el("span", { className: "pgc-account-name", text: accountLabel }),
    ],
  });

  const gear = iconButton({
    icon: "settings",
    label: MSG.settingsOf(opts.rootName || "Global"),
    className: "pgc-gear",
    pressed: opts.settingsOpen,
    attrs: { "data-coding-pi-settings": opts.settingsOpen ? "on" : "off" },
    onClick: () => opts.onOpenSettings(),
  });

  foot.append(account, gear);
  return foot;
}
