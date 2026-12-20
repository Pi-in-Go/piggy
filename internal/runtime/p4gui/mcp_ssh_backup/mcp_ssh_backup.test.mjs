import { describe, expect, test } from "bun:test";
import { createMockShell, createTestDOM } from "../dom_test_helper.mjs";

const doc = createTestDOM();

import {
  checkedTransport,
  draftOf,
  formatCommandLine,
  nameOf,
  parseCommandLine,
  sameTransport,
  transportToConfigSnippet,
} from "./mcp-transport.ts";
import { renderMcpServerMake } from "./mcp-server-make.ts";
import { renderMcpServerSettings } from "./mcp-server-settings.ts";
import { renderMcpFilesMake, renderMcpFilesSettings } from "./mcp-files-settings.ts";
import { mergeMcpEntries, mountMcpPanel } from "./mcp-panel.ts";
import { addressOf, NO_ADDRESS, renderAddressFields } from "./ssh-address-fields.ts";
import { freshSignIn, renderSignInFields, signInComplete } from "./ssh-sign-in-fields.ts";
import { renderTestPanel, testRunFromTcpProbe } from "./ssh-test-panel.ts";
import { renderSshHostMake } from "./ssh-host-make.ts";
import { renderSshHostSettings } from "./ssh-host-settings.ts";
import { mountSshPanel } from "./ssh-panel.ts";
import { parseBackupBundlePreview, renderRestoreCard } from "./backup-restore-card.ts";
import { mountBackupPanel } from "./backup-panel.ts";
import { ensureStylesheet, safeHref, safeHttpUrl } from "./types.ts";

function flush() {
  return new Promise((resolve) => setTimeout(resolve, 10));
}

function resetDOM() {
  doc.head.replaceChildren();
  doc.body.replaceChildren();
}

describe("URL guards and stylesheet dedup", () => {
  test("safeHttpUrl and safeHref reject unsafe schemes and protocol-relative URLs", () => {
    expect(safeHttpUrl("https://example.com/mcp")).toBe("https://example.com/mcp");
    expect(safeHttpUrl("http://localhost:8080/sse")).toBe("http://localhost:8080/sse");
    expect(safeHttpUrl("javascript:alert(1)")).toBeNull();
    expect(safeHttpUrl("data:text/html,hi")).toBeNull();
    expect(safeHttpUrl("vbscript:msgbox(1)")).toBeNull();
    expect(safeHttpUrl("//evil.example/mcp")).toBeNull();
    expect(safeHref("/plugins/@piggy/gui-mcp-ssh-backup/assets/styles.css")).toBe(
      "/plugins/@piggy/gui-mcp-ssh-backup/assets/styles.css",
    );
    expect(safeHref("//evil.example/a.css")).toBeNull();
    expect(safeHref("/\\evil.example/a.css")).toBeNull();
    expect(safeHref("/a\nb.css")).toBeNull();
    expect(safeHref("javascript:void(0)")).toBeNull();
  });

  test("ensureStylesheet injects stylesheet once and deduplicates", () => {
    resetDOM();
    const shell = createMockShell();
    ensureStylesheet(shell);
    ensureStylesheet(shell);
    const links = doc.head.querySelectorAll("link");
    expect(links.length).toBe(1);
    expect(links[0].getAttribute("href")).toBe("/plugins/@piggy/gui-mcp-ssh-backup/assets/styles.css");
  });
});

describe("MCP transport validation and UI", () => {
  test("validates stdio, http, and sse transports and derives names", () => {
    const httpRes = checkedTransport({ kind: "http", url: "https://mcp.acme.dev/v1", command: "", folder: "" });
    expect(httpRes.kind).toBe("ready");
    if (httpRes.kind === "ready") {
      expect(nameOf(httpRes.transport)).toBe("acme");
    }

    const sseRes = checkedTransport({ kind: "sse", url: "https://api.example.org/sse", command: "", folder: "" });
    expect(sseRes.kind).toBe("ready");
    if (sseRes.kind === "ready") {
      expect(sseRes.transport.kind).toBe("sse");
      expect(nameOf(sseRes.transport)).toBe("example");
    }

    expect(checkedTransport({ kind: "http", url: "javascript:alert(1)", command: "", folder: "" })).toEqual({
      kind: "missing",
      key: "missingUrl",
    });
    expect(checkedTransport({ kind: "sse", url: "//evil.example/sse", command: "", folder: "" })).toEqual({
      kind: "missing",
      key: "missingUrl",
    });

    const parsed = parseCommandLine(`npx -y "@acme/files" --flag 'a b'`);
    expect(parsed).toEqual({ command: "npx", args: ["-y", "@acme/files", "--flag", "a b"] });
    expect(parseCommandLine(`npx "unterminated`)).toBeUndefined();

    const stdioBadFolder = checkedTransport({ kind: "stdio", url: "", command: "node srv.js", folder: "relative/dir" });
    expect(stdioBadFolder).toEqual({ kind: "missing", key: "badFolder" });

    const stdioOk = checkedTransport({ kind: "stdio", url: "", command: "npx -y @acme/files", folder: "/tmp/work" });
    expect(stdioOk.kind).toBe("ready");
    if (stdioOk.kind === "ready") {
      expect(nameOf(stdioOk.transport)).toBe("files");
      const formatted = formatCommandLine(stdioOk.transport);
      expect(formatted).toContain("npx");
      expect(sameTransport(stdioOk.transport, checkedTransport(draftOf(stdioOk.transport)).transport)).toBe(true);
      const snippet = JSON.parse(transportToConfigSnippet("files", stdioOk.transport));
      expect(snippet.mcpServers.files.command).toBe("npx");
      expect(snippet.mcpServers.files.cwd).toBe("/tmp/work");
    }
  });

  test("renderMcpServerMake validates transports, switches kinds, and runs onCreate", async () => {
    resetDOM();
    const host = doc.createElement("div");
    doc.body.appendChild(host);
    const created = [];
    const states = [];

    renderMcpServerMake(host, {
      onState: (s) => states.push(s),
      onCreate: async (payload) => {
        created.push(payload);
      },
    });

    const createBtn = host.querySelector("[data-mcp-create]");
    expect(createBtn.disabled).toBe(true);

    const urlInput = host.querySelector("[data-mcp-url]");
    urlInput.value = "https://mcp.demo.io/mcp";
    urlInput.dispatchEvent(new Event("input"));
    expect(createBtn.disabled).toBe(false);
    expect(host.querySelector("[data-mcp-name]").value).toBe("demo");

    // Switch to SSE and validate
    const kindSel = host.querySelector("[data-mcp-kind]");
    kindSel.value = "sse";
    kindSel.dispatchEvent(new Event("change"));
    const sseUrl = host.querySelector("[data-mcp-url]");
    sseUrl.value = "https://stream.demo.io/sse";
    sseUrl.dispatchEvent(new Event("input"));
    expect(createBtn.disabled).toBe(false);
    createBtn.click();
    await flush();
    expect(created.length).toBe(1);
    expect(created[0].transport).toEqual({ kind: "sse", url: "https://stream.demo.io/sse" });

    // Switch to stdio
    const kindSel2 = host.querySelector("[data-mcp-kind]");
    kindSel2.value = "stdio";
    kindSel2.dispatchEvent(new Event("change"));
    expect(createBtn.disabled).toBe(true);
    const cmdIn = host.querySelector("[data-mcp-command]");
    cmdIn.value = "node server.js --stdio";
    cmdIn.dispatchEvent(new Event("input"));
    expect(createBtn.disabled).toBe(false);
    expect(states.at(-1).kind).toBe("ready");
  });

  test("renderMcpServerSettings shows problem details, tools sheet, save dirty check, and toggle", async () => {
    resetDOM();
    const host = doc.createElement("div");
    doc.body.appendChild(host);
    let toggledTo = null;
    let savedTransport = null;

    renderMcpServerSettings(host, {
      name: "docs",
      status: { kind: "failed", message: "Connection refused", details: "ECONNREFUSED 127.0.0.1:9999" },
      tools: [{ name: "search", title: "Search Docs", description: "Search markdown" }],
      transport: { kind: "http", url: "https://docs.example.com/mcp" },
      enabled: true,
      envKeys: ["API_KEY"],
      configuredHeaders: ["Authorization"],
      onToggle: async (next) => {
        toggledTo = next;
      },
      onSaveTransport: async (t) => {
        savedTransport = t;
      },
    });

    expect(host.querySelector("[data-mcp-problem]")).toBeTruthy();
    expect(host.querySelector("[data-mcp-details]").textContent).toContain("ECONNREFUSED");

    const toolsBtn = host.querySelector("[data-mcp-tools-open]");
    toolsBtn.click();
    expect(host.querySelector("[data-mcp-tool]")).toBeTruthy();
    expect(host.textContent).toContain("Search Docs");

    const saveBtn = host.querySelector("[data-mcp-save]");
    expect(saveBtn.disabled).toBe(true);
    const urlInput = host.querySelector("[data-mcp-url]");
    urlInput.value = "https://docs2.example.com/mcp";
    urlInput.dispatchEvent(new Event("input"));
    expect(saveBtn.disabled).toBe(false);
    saveBtn.click();
    await flush();
    expect(savedTransport).toEqual({ kind: "http", url: "https://docs2.example.com/mcp" });

    host.querySelector("[data-mcp-toggle]").click();
    await flush();
    expect(toggledTo).toBe(false);
  });

  test("renderMcpFilesMake, renderMcpFilesSettings, and mountMcpPanel handle API & 403", async () => {
    resetDOM();
    const makeHost = doc.createElement("div");
    let lastSwitches = null;
    renderMcpFilesMake(makeHost, { onState: (s) => (lastSwitches = s) });
    expect(lastSwitches).toEqual({ machineFile: true, projectFile: false });

    const merged = mergeMcpEntries(
      [{ id: "project:fs", name: "fs", scope: "project", transport: "stdio", command: "node", enabled: true, connected: true, source: ".pi/mcp.json" }],
      [{ name: "fs", source: "workspace:.pi/mcp.json", transport: "stdio", commandOrUrl: "node", envKeys: ["TOKEN"], configuredHeaders: [], enabled: true }],
    );
    expect(merged.length).toBe(1);
    expect(merged[0].id).toBe("project:fs");
    expect(merged[0].envKeys).toEqual(["TOKEN"]);

    const filesHost = doc.createElement("div");
    renderMcpFilesSettings(filesHost, {
      switches: { machineFile: true, projectFile: false },
      servers: merged,
      problems: [{ source: "workspace:.mcp.json", reason: "invalid JSON" }],
    });
    expect(filesHost.querySelector("[data-mcp-file-off]")).toBeTruthy();
    expect(filesHost.querySelector("[data-mcp-file-problem]")).toBeTruthy();

    const calls = [];
    const shell = createMockShell({
      async apiFetch(path, opts) {
        calls.push({ path, method: opts?.method || "GET" });
        if (path.startsWith("/api/mcp/servers/") && opts?.method === "POST") {
          return { ok: true, servers: [] };
        }
        if (path.startsWith("/api/mcp/servers")) {
          return {
            servers: [{ id: "global:gh", name: "gh", scope: "global", transport: "http", url: "https://mcp.gh.local/mcp", enabled: true, connected: true, source: "/home/mcp.json" }],
          };
        }
        if (path.startsWith("/api/mcp/config")) {
          return { servers: [], problems: [] };
        }
        return {};
      },
    });
    const panelHost = doc.createElement("div");
    mountMcpPanel(panelHost, shell);
    await flush();
    expect(panelHost.querySelector("[data-mcp-file-server]")).toBeTruthy();
    panelHost.querySelector("[data-mcp-row-toggle]").click();
    await flush();
    expect(calls.some((c) => c.method === "POST" && c.path.includes("toggle"))).toBe(true);

    // Fail-closed 403
    const deniedHost = doc.createElement("div");
    const deniedShell = createMockShell({
      async apiFetch() {
        const e = new Error("Forbidden");
        e.status = 403;
        throw e;
      },
    });
    mountMcpPanel(deniedHost, deniedShell);
    await flush();
    expect(deniedHost.querySelector("[data-mcp-denied]")).toBeTruthy();
  });
});

describe("SSH fields, probe panel, and CRUD panel", () => {
  test("addressOf validates port and alias selection fills host/port/user", () => {
    expect(addressOf(NO_ADDRESS)).toBeUndefined();
    expect(addressOf({ host: "box.local", port: "70000", user: "" })).toBeUndefined();
    expect(addressOf({ host: "box.local", port: "2222", user: "ops" })).toEqual({
      host: "box.local",
      port: 2222,
      user: "ops",
    });

    resetDOM();
    const host = doc.createElement("div");
    let picked = null;
    renderAddressFields(host, {
      value: NO_ADDRESS,
      aliases: [{ alias: "prod", hostname: "prod.internal", port: 2200, user: "deploy" }],
      isOwner: true,
      onChange: (next) => (picked = next),
    });
    const hostIn = host.querySelector("[data-ssh-host]");
    hostIn.value = "prod";
    hostIn.dispatchEvent(new Event("input"));
    expect(picked).toEqual({ host: "prod.internal", port: "2200", user: "deploy" });
  });

  test("sign-in fields gate system method to owners and validate completion", () => {
    const pw = freshSignIn("password");
    expect(signInComplete(pw)).toBe(false);
    expect(signInComplete({ ...pw, password: "secret" })).toBe(true);

    const managed = freshSignIn("managed");
    expect(signInComplete(managed)).toBe(false);
    expect(
      signInComplete({
        ...managed,
        managed: { handle: "h1", publicKey: "ssh-ed25519 AAAA test", type: "ed25519", fingerprint: "SHA256:abc" },
      }),
    ).toBe(true);

    resetDOM();
    const nonOwnerHost = doc.createElement("div");
    renderSignInFields(nonOwnerHost, { value: pw, isOwner: false, onChange: () => {} });
    expect(nonOwnerHost.querySelector('[data-ssh-method="system"]')).toBeNull();

    const ownerHost = doc.createElement("div");
    renderSignInFields(ownerHost, {
      value: {
        ...managed,
        managed: { handle: "h1", publicKey: "ssh-ed25519 AAAA test", type: "ed25519", fingerprint: "SHA256:abc" },
      },
      isOwner: true,
      onChange: () => {},
    });
    expect(ownerHost.querySelector('[data-ssh-method="system"]')).toBeTruthy();
    expect(ownerHost.querySelector("[data-ssh-install-command]").textContent).toContain("authorized_keys");
  });

  test("renderTestPanel renders TCP probe and host-key trust action", () => {
    resetDOM();
    const host = doc.createElement("div");
    const run = testRunFromTcpProbe("r1", { reachable: true, host: "10.0.0.5", port: 22, latencyMs: 12 });
    renderTestPanel(host, { run });
    expect(host.querySelector("[data-ssh-test]").getAttribute("data-ssh-test")).toBe("passed");
    expect(host.textContent).toContain("12 ms");

    let trusted = null;
    renderTestPanel(host, {
      run: {
        run: "r2",
        status: "failed",
        hostKey: {
          match: "changed",
          presented: [{ key: "ssh-ed25519 BBB", type: "ed25519", fingerprint: "SHA256:new" }],
        },
        steps: [
          { step: "hostKey", status: "attention", message: "Host key changed", details: "fingerprint mismatch", facts: [] },
        ],
      },
      onTrust: (keys) => (trusted = keys),
    });
    host.querySelector("[data-ssh-trust]").click();
    expect(trusted).toEqual(["ssh-ed25519 BBB"]);
  });

  test("renderSshHostMake, renderSshHostSettings, and mountSshPanel support create/probe/delete and 403", async () => {
    resetDOM();
    const makeHost = doc.createElement("div");
    let savedPayload = null;
    renderSshHostMake(makeHost, {
      isOwner: true,
      onProbe: async () => testRunFromTcpProbe("p1", { reachable: false, host: "down.local", port: 22, latencyMs: 3000, error: "i/o timeout" }),
      onSave: async (p) => {
        savedPayload = p;
      },
    });
    const hostIn = makeHost.querySelector("[data-ssh-host]");
    hostIn.value = "down.local";
    hostIn.dispatchEvent(new Event("input"));
    makeHost.querySelector("[data-ssh-test-run]").click();
    await flush();
    expect(makeHost.querySelector("[data-ssh-save-anyway]")).toBeTruthy();
    makeHost.querySelector("[data-ssh-save-anyway]").click();
    makeHost.querySelector("[data-ssh-save]").click();
    await flush();
    expect(savedPayload.hostname).toBe("down.local");

    // Settings delete confirmation
    const setHost = doc.createElement("div");
    let deletedId = "";
    renderSshHostSettings(setHost, {
      host: { id: "ssh_1", alias: "dev", hostname: "dev.local", user: "me", port: 22 },
      isOwner: true,
      onProbe: async () => testRunFromTcpProbe("p2", { reachable: true, host: "dev.local", port: 22, latencyMs: 4 }),
      onSaveAddress: async () => {},
      onDelete: async (id) => {
        deletedId = id;
      },
    });
    setHost.querySelector("[data-ssh-delete]").click();
    setHost.querySelector("[data-ssh-delete-confirm]").click();
    await flush();
    expect(deletedId).toBe("ssh_1");

    // Full panel API flow
    const calls = [];
    const shell = createMockShell({
      async apiFetch(path, opts) {
        calls.push({ path, method: opts?.method || "GET" });
        if (path === "/api/ssh/hosts") return { hosts: [{ id: "ssh_2", alias: "box", hostname: "box.local", user: "pi", port: 22 }] };
        if (path === "/api/ssh/config-hosts") return { hosts: [{ alias: "alias1", hostname: "1.2.3.4", user: "root", port: 2222 }] };
        if (path === "/api/ssh/test") return { reachable: true, host: "box.local", port: 22, latencyMs: 9 };
        return {};
      },
    });
    const panelHost = doc.createElement("div");
    mountSshPanel(panelHost, shell, { initialMode: "probe" });
    await flush();
    panelHost.querySelector("[data-ssh-probe-host]").click();
    await flush();
    expect(panelHost.textContent).toContain("9 ms");
    expect(calls.some((c) => c.path === "/api/ssh/test" && c.method === "POST")).toBe(true);

    // Fail-closed 403
    const deniedHost = doc.createElement("div");
    mountSshPanel(
      deniedHost,
      createMockShell({
        async apiFetch() {
          const e = new Error("Forbidden");
          e.status = 403;
          throw e;
        },
      }),
    );
    await flush();
    expect(deniedHost.querySelector("[data-ssh-denied]")).toBeTruthy();
  });
});

describe("Backup restore preview, confirm, and panel", () => {
  const validBundle = JSON.stringify({
    format: "piggy-backup/v1",
    exportedAt: "2026-12-20T10:00:00Z",
    instanceName: "my-piggy",
    chordActive: true,
    durable: { active: true, conversationCount: 4 },
    providers: {},
    chordArchives: [{ kind: "session", key: "s1", archiveBase64: "AA==" }],
  });

  test("parseBackupBundlePreview validates format and rejects bad JSON", () => {
    expect(parseBackupBundlePreview("{bad").ok).toBe(false);
    expect(parseBackupBundlePreview(JSON.stringify({ format: "wrong/v9" })).ok).toBe(false);
    const ok = parseBackupBundlePreview(validBundle);
    expect(ok.ok).toBe(true);
    if (ok.ok) {
      expect(ok.preview.instanceName).toBe("my-piggy");
      expect(ok.preview.conversationCount).toBe(4);
      expect(ok.preview.chordArchiveCount).toBe(1);
      expect(ok.preview.hasProviders).toBe(true);
    }
  });

  test("renderRestoreCard enforces preview before confirm and owner-only access", async () => {
    resetDOM();
    const deniedHost = doc.createElement("div");
    renderRestoreCard(deniedHost, { isOwner: false, onImport: async () => ({ ok: true }) });
    expect(deniedHost.querySelector("[data-backup-denied]")).toBeTruthy();

    const host = doc.createElement("div");
    let imported = null;
    renderRestoreCard(host, {
      isOwner: true,
      onExport: async () => validBundle,
      onImport: async (raw) => {
        imported = raw;
        return { ok: true, importedKeys: ["providers", "chord:session/s1"] };
      },
    });

    const ta = host.querySelector("[data-backup-bundle-input]");
    ta.value = JSON.stringify({ format: "bad" });
    ta.dispatchEvent(new Event("input"));
    host.querySelector("[data-backup-preview-btn]").click();
    expect(host.textContent).toContain("Unsupported backup format");
    expect(imported).toBeNull();

    // Use export then preview then confirm
    host.querySelector("[data-backup-export-btn]").click();
    await flush();
    host.querySelector("[data-backup-preview-btn]").click();
    expect(host.querySelector("[data-backup-preview]")).toBeTruthy();
    expect(host.textContent).toContain("my-piggy");
    expect(imported).toBeNull();

    host.querySelector("[data-backup-confirm-btn]").click();
    await flush();
    expect(imported).toBe(validBundle);
    expect(host.querySelector("[data-backup-restored]")).toBeTruthy();
    expect(host.textContent).toContain("providers");
  });

  test("mountBackupPanel loads settings/sessions/commands and handles 401", async () => {
    resetDOM();
    const calls = [];
    const shell = createMockShell({
      async apiFetch(path, opts) {
        calls.push({ path, method: opts?.method || "GET" });
        if (path.startsWith("/api/backup/settings")) {
          return { ok: true, enabled: false, canManage: true, target: null };
        }
        if (path.startsWith("/api/backup/sessions")) {
          return { ok: true, rows: [{ session: "s-1", name: "Demo", state: "synced", changedAt: 1700000000000 }] };
        }
        if (path === "/api/p4/backup/commands") {
          return { commands: ["backup.start", "backup.pause"] };
        }
        return {};
      },
    });
    const host = doc.createElement("div");
    mountBackupPanel(host, shell);
    await flush();
    expect(host.textContent).toContain("Demo");
    expect(host.textContent).toContain("backup.start");
    expect(calls.some((c) => c.path.startsWith("/api/backup/settings"))).toBe(true);

    const deniedHost = doc.createElement("div");
    mountBackupPanel(
      deniedHost,
      createMockShell({
        async apiFetch() {
          const e = new Error("Unauthorized");
          e.status = 401;
          throw e;
        },
      }),
    );
    await flush();
    expect(deniedHost.textContent).toContain("owner");
    expect(deniedHost.querySelector('[role="alert"]')).not.toBeNull();

    // 403 from /api/backup/sessions fails closed even if settings succeeded
    const sessDeniedHost = doc.createElement("div");
    mountBackupPanel(
      sessDeniedHost,
      createMockShell({
        async apiFetch(path) {
          if (path.startsWith("/api/backup/sessions")) {
            const e = new Error("Forbidden");
            e.status = 403;
            throw e;
          }
          if (path.startsWith("/api/backup/settings")) {
            return { ok: true, enabled: true, canManage: true, target: null };
          }
          return { commands: ["backup.start"] };
        },
      }),
    );
    await flush();
    expect(sessDeniedHost.querySelector('[data-backup-enabled-toggle]')).toBeNull();
    expect(sessDeniedHost.querySelector('[role="alert"]').textContent).toContain("owner");
  });
});
