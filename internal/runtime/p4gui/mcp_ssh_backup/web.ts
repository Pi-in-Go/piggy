// @piggy/gui-mcp-ssh-backup web facet entrypoint.
// Ports upstream v1.10.0 plugins/{mcp,ssh,backup} web UI into CSP-strict pure DOM components.

import { defineFacet, type FacetHost } from "@piggy/app/v1/web";
import { mountBackupPanel } from "./backup-panel.ts";
import { mountMcpPanel } from "./mcp-panel.ts";
import { backupMessages, mcpMessages, sshMessages } from "./messages.ts";
import { mountSshPanel } from "./ssh-panel.ts";
import { btn, el, ensureStylesheet, replaceAll, type ShellLike } from "./types.ts";

export * from "./types.ts";
export * from "./messages.ts";
export * from "./mcp-transport.ts";
export * from "./mcp-transport-fields.ts";
export * from "./mcp-server-make.ts";
export * from "./mcp-server-settings.ts";
export * from "./mcp-files-settings.ts";
export * from "./mcp-panel.ts";
export * from "./ssh-address-fields.ts";
export * from "./ssh-sign-in-fields.ts";
export * from "./ssh-test-panel.ts";
export * from "./ssh-host-make.ts";
export * from "./ssh-host-settings.ts";
export * from "./ssh-panel.ts";
export * from "./backup-restore-card.ts";
export * from "./backup-panel.ts";

function mountOpsSuite(
  container: HTMLElement,
  shell: ShellLike,
  initialTab: "mcp" | "ssh" | "backup" = "mcp",
): () => void {
  let active: "mcp" | "ssh" | "backup" = initialTab;
  let bodyDispose: (() => void) | null = null;

  const wrap = el("div", "pmsb-workspace");
  wrap.setAttribute("data-ops-suite", "");
  const tabs = el("div", "pmsb-tabs");
  const body = el("div", "pmsb-pane");
  wrap.append(tabs, body);
  replaceAll(container, wrap);

  const paint = () => {
    bodyDispose?.();
    bodyDispose = null;
    replaceAll(
      tabs,
      btn(
        mcpMessages.plugin,
        active === "mcp" ? "pmsb-btn pmsb-tab-active" : "pmsb-btn",
        () => {
          active = "mcp";
          paint();
        },
        { attrs: { "data-ops-tab": "mcp" } },
      ),
      btn(
        sshMessages.plugin,
        active === "ssh" ? "pmsb-btn pmsb-tab-active" : "pmsb-btn",
        () => {
          active = "ssh";
          paint();
        },
        { attrs: { "data-ops-tab": "ssh" } },
      ),
      btn(
        backupMessages.plugin,
        active === "backup" ? "pmsb-btn pmsb-tab-active" : "pmsb-btn",
        () => {
          active = "backup";
          paint();
        },
        { attrs: { "data-ops-tab": "backup" } },
      ),
    );
    if (active === "mcp") bodyDispose = mountMcpPanel(body, shell);
    else if (active === "ssh") bodyDispose = mountSshPanel(body, shell);
    else bodyDispose = mountBackupPanel(body, shell);
  };

  paint();
  return () => {
    bodyDispose?.();
    wrap.remove();
  };
}

export default defineFacet((host: FacetHost) => {
  ensureStylesheet(host.shell as ShellLike);
  const disposers: Array<() => void> = [];

  disposers.push(
    host.registerCodingInspectorTab({
      id: "gui-ops",
      label: "Ops",
      order: 63,
      render: (container, ctx) => mountOpsSuite(container, (ctx?.shell ?? host.shell) as ShellLike, "mcp"),
    }),
  );

  disposers.push(
    host.registerView({
      id: "gui-mcp-files",
      slot: "inspector",
      title: mcpMessages.filesTitle,
      order: 63,
      render: (container, ctx) => mountMcpPanel(container, (ctx?.shell ?? host.shell) as ShellLike, { initialMode: "files" }),
    }),
  );

  disposers.push(
    host.registerView({
      id: "gui-mcp-server",
      slot: "inspector",
      title: mcpMessages.kindTitle,
      order: 64,
      render: (container, ctx) => mountMcpPanel(container, (ctx?.shell ?? host.shell) as ShellLike, { initialMode: "server" }),
    }),
  );

  disposers.push(
    host.registerView({
      id: "gui-ssh-hosts",
      slot: "inspector",
      title: sshMessages.plugin,
      order: 65,
      render: (container, ctx) => mountSshPanel(container, (ctx?.shell ?? host.shell) as ShellLike, { initialMode: "list" }),
    }),
  );

  disposers.push(
    host.registerView({
      id: "gui-ssh-probe",
      slot: "inspector",
      title: sshMessages.test,
      order: 66,
      render: (container, ctx) => mountSshPanel(container, (ctx?.shell ?? host.shell) as ShellLike, { initialMode: "probe" }),
    }),
  );

  disposers.push(
    host.registerView({
      id: "gui-backup-restore",
      slot: "inspector",
      title: backupMessages.restoreTitle,
      order: 67,
      render: (container, ctx) => mountBackupPanel(container, (ctx?.shell ?? host.shell) as ShellLike),
    }),
  );

  disposers.push(
    host.registerPaletteAction({
      id: "gui-ops-mcp",
      label: "Ops: Open MCP servers",
      category: "Ops",
      keywords: "mcp server tools config toggle",
      run: () => {
        host.shell.setState?.({ activeRoute: "coding", activeInspectorTab: "gui-ops" });
      },
    }),
  );

  disposers.push(
    host.registerPaletteAction({
      id: "gui-ops-ssh-hosts",
      label: "Ops: Manage SSH hosts",
      category: "Ops",
      keywords: "ssh host key probe connect",
      run: () => {
        host.shell.setState?.({ activeRoute: "coding", activeInspectorTab: "gui-ops" });
      },
    }),
  );

  disposers.push(
    host.registerPaletteAction({
      id: "gui-ops-backup-export",
      label: "Ops: Export backup JSON",
      category: "Ops",
      keywords: "backup export restore bundle",
      run: () => {
        host.shell.setState?.({ activeRoute: "coding", activeInspectorTab: "gui-ops" });
      },
    }),
  );

  disposers.push(
    host.registerShortcutHelp("Ops", "Cmd+K -> Ops", "Jump to MCP servers, SSH hosts, or Backup & Restore"),
  );

  host.onDispose(() => {
    while (disposers.length) disposers.pop()?.();
  });
});
