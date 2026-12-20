import assert from "node:assert/strict";
import { beforeEach, describe, it } from "node:test";
import { createMockShell, createTestDOM } from "../dom_test_helper.mjs";
import { mountCodingApp } from "./coding-app.ts";
import { ensureStylesheet } from "./dom.ts";
import { renderFocusHeader } from "./focus-header.ts";
import { renderMainHeader } from "./main-header.ts";
import { renderPlacePicker } from "./place-picker.ts";
import { createRailStore } from "./rail-data.ts";
import { renderRailDialog } from "./rail-dialogs.ts";
import { renderRailFoot } from "./rail-foot.ts";
import { buildLevel, buildRowMenuItems, groupThingsByKind } from "./rail-model.ts";
import { renderPlacesSection } from "./rail-sections.ts";
import { renderRailView } from "./rail-view.ts";
import { renderSessionArea } from "./session-area.ts";
import { renderSessionHere } from "./session-here.ts";
import { renderSessionMarkIcon, renderSessionTime } from "./session-rows.ts";
import { renderSessionStrip, TRANSCRIPT_PANE_ID } from "./session-strip.ts";
import { renderSessionThings } from "./session-things.ts";
import { CODING_MANAGE, createSettingsRoute, renderSettingsView } from "./settings-route.ts";
import { renderStartComposer } from "./start-composer.ts";

function makeBaseState(overrides = {}) {
  const now = new Date().toISOString();
  return {
    theme: "dark",
    activeRoute: "coding",
    cwd: "/workspace/alpha",
    activeDurableId: null,
    activeSessionId: null,
    activeSessionTitle: null,
    streaming: false,
    messages: [],
    models: [
      { id: "claude-sonnet", name: "Claude Sonnet" },
      { id: "gpt-5", name: "GPT-5" },
    ],
    activeModel: "claude-sonnet",
    workspaceFiles: ["README.md", "src/main.ts"],
    gitDiff: "+hello\n-world",
    mcpServers: [{ id: "fs", name: "Filesystem", transport: "stdio", enabled: true }],
    skills: [{ id: "git-flow", name: "Git Flow", description: "Branch helper" }],
    promptSources: {
      cwd: "/workspace/alpha",
      agentsFiles: [{ name: "AGENTS.md", path: "/workspace/alpha/AGENTS.md", source: "project", bytes: 120 }],
      skills: [],
      templates: [],
    },
    durableConversations: [
      { id: "conv-1", title: "Fix parser", cwd: "/workspace/alpha", entryCount: 4, updatedAt: now },
      { id: "conv-2", title: "Old chat", cwd: "/workspace/alpha", entryCount: 2, updatedAt: now, archived: true },
      { id: "conv-3", title: "Global brainstorm", cwd: "", entryCount: 1, updatedAt: now },
    ],
    sessions: [],
    ...overrides,
  };
}

function makeRichShell(initialState, extra = {}) {
  let state = makeBaseState(initialState);
  const subs = new Set();
  const calls = {
    renamed: [],
    archived: [],
    deleted: [],
    selectedDurable: [],
    createdDurable: [],
    prompts: [],
    invites: [],
    models: [],
    projects: [],
  };
  const emit = () => {
    for (const fn of [...subs]) fn(state);
  };
  const shell = createMockShell({
    state,
    getState() {
      return state;
    },
    setState(patch) {
      state = { ...state, ...(typeof patch === "function" ? patch(state) : patch) };
      emit();
    },
    subscribe(fn) {
      subs.add(fn);
      return () => subs.delete(fn);
    },
    async listProjects() {
      return [
        { path: "/workspace/alpha", name: "Alpha" },
        { path: "/workspace/beta", name: "Beta" },
      ];
    },
    async selectProject(path) {
      calls.projects.push(path);
      state = { ...state, cwd: path };
      emit();
      return path;
    },
    async selectDurableConversation(idOrObj) {
      const id = typeof idOrObj === "string" ? idOrObj : idOrObj.id;
      calls.selectedDurable.push(id);
      const found = state.durableConversations.find((c) => c.id === id);
      state = { ...state, activeDurableId: id, activeSessionTitle: found?.title || id };
      emit();
    },
    async createDurableConversation(opts) {
      calls.createdDurable.push(opts);
      const conv = {
        id: `conv-new-${calls.createdDurable.length}`,
        title: opts.title || "Session",
        cwd: opts.cwd || state.cwd,
        entryCount: 0,
        updatedAt: new Date().toISOString(),
      };
      state = {
        ...state,
        durableConversations: [conv, ...state.durableConversations],
        activeDurableId: conv.id,
        activeSessionTitle: conv.title,
      };
      emit();
      return conv;
    },
    async renameSession(id, title) {
      calls.renamed.push({ id, title });
      state = {
        ...state,
        durableConversations: state.durableConversations.map((c) => (c.id === id ? { ...c, title } : c)),
      };
      emit();
      return state.durableConversations.find((c) => c.id === id);
    },
    async archiveSession(id, archived = true) {
      calls.archived.push({ id, archived });
      state = {
        ...state,
        durableConversations: state.durableConversations.map((c) => (c.id === id ? { ...c, archived } : c)),
      };
      emit();
      return state.durableConversations.find((c) => c.id === id);
    },
    async deleteSession(id) {
      calls.deleted.push(id);
      state = {
        ...state,
        durableConversations: state.durableConversations.filter((c) => c.id !== id),
      };
      emit();
    },
    async sendPrompt(prompt, opts) {
      calls.prompts.push({ prompt, opts });
    },
    setModel(modelId) {
      calls.models.push(modelId);
      state = { ...state, activeModel: modelId };
    },
    async createRemoteInvite(opts) {
      calls.invites.push(opts);
      return { url: "https://piggy.local/invite/abc" };
    },
    async apiFetch(path) {
      if (path === "/api/p4/coding/layout") {
        return { codingPlugin: "pi.coding", layoutPlugin: "pi.layout", panes: ["transcript", "files"] };
      }
      return {};
    },
    ...extra,
  });
  return { shell, calls };
}

describe("@piggy/gui-coding DOM components", () => {
  beforeEach(() => {
    createTestDOM();
  });

  it("loads styles.css once via pluginAssetUrl without duplicates", () => {
    const { shell } = makeRichShell();
    ensureStylesheet(shell, "@piggy/gui-coding");
    ensureStylesheet(shell, "@piggy/gui-coding");
    const links = document.head.querySelectorAll("link");
    assert.equal(links.length, 1);
    assert.equal(links[0].getAttribute("href"), "/plugins/@piggy/gui-coding/assets/styles.css");
  });

  it("supports rail section expansion, selection, things toggle, and older sessions fold", () => {
    const now = Date.now();
    const many = Array.from({ length: 7 }, (_, i) => ({
      id: `s-${i}`,
      title: `Session ${i}`,
      cwd: "/workspace/alpha",
      entryCount: 1,
      updatedAt: new Date(now - i * 60000).toISOString(),
    }));
    const { shell, calls } = makeRichShell({ durableConversations: many });
    let rerenders = 0;
    const dialogs = [];
    const store = createRailStore(shell, {
      onChange: () => {
        rerenders++;
      },
      onSelectTarget: () => {},
      onOpenSettings: () => {},
    });

    // Collapsed project shows no nested level; expanding shows sessions + "2 older"
    store.model.toggle("/workspace/alpha", true);
    const nav = renderRailView({
      model: store.model,
      onDialog: (d) => dialogs.push(d),
    });
    document.body.appendChild(nav);

    const olderBtn = nav.querySelector("[data-coding-older]");
    assert.ok(olderBtn, "expected older button for >5 sessions");
    assert.equal(olderBtn.textContent, "2 older");
    olderBtn.click();
    assert.ok(nav.querySelector('[data-coding-row="s-6"]'), "clicking older reveals remaining sessions");

    // Toggle things switch via rail top menu
    nav.querySelector("[data-coding-rail-menu]").click();
    const sw = nav.querySelector("[data-coding-things-switch]");
    assert.equal(sw.getAttribute("data-coding-things-switch"), "off");
    sw.click();
    assert.equal(store.model.showThings, true);

    // Select a session row
    nav.querySelector('[data-coding-row="s-0"]').click();
    assert.deepEqual(calls.selectedDurable, ["s-0"]);

    // Verify re-render with things on shows inherited and root groups
    const sec = renderPlacesSection({
      root: "pi",
      model: store.model,
      onDialog: (d) => dialogs.push(d),
    });
    assert.ok(sec.querySelector('[data-coding-things-fold="above"]'), "expected inherited things fold");
    assert.ok(rerenders > 0);
  });

  it("opens rename, archive, and delete dialogs and runs mutations", async () => {
    const { shell, calls } = makeRichShell();
    const store = createRailStore(shell, {
      onChange: () => {},
      onSelectTarget: () => {},
      onOpenSettings: () => {},
    });
    const row = {
      kind: "workspace",
      workspace: "conv-1",
      parent: "/workspace/alpha",
      workspaceKind: "session",
      name: "Fix parser",
      durableId: "conv-1",
      presence: { kind: "present" },
    };

    const items = store.model.menu(row).items;
    const renameItem = items.find((i) => i.id === "rename");
    const archiveItem = items.find((i) => i.id === "archive");
    const removeItem = items.find((i) => i.id === "remove");
    assert.ok(renameItem && archiveItem && removeItem);
    assert.equal(removeItem.danger, true);

    // Rename dialog
    let closed = false;
    const renameDlg = renderRailDialog({
      dialog: renameItem.dialog,
      shell,
      onClose: () => {
        closed = true;
      },
    });
    document.body.appendChild(renameDlg);
    const input = renameDlg.querySelector("[data-coding-rename-input]");
    input.value = "Fix AST parser";
    renameDlg.querySelector("[data-coding-rename-save]").click();
    await Promise.resolve();
    await Promise.resolve();
    assert.deepEqual(calls.renamed, [{ id: "conv-1", title: "Fix AST parser" }]);
    assert.equal(closed, true);

    // Archive dialog
    const archDlg = renderRailDialog({
      dialog: archiveItem.dialog,
      shell,
      onClose: () => {},
    });
    document.body.appendChild(archDlg);
    archDlg.querySelector("[data-coding-archive-confirm]").click();
    await Promise.resolve();
    assert.deepEqual(calls.archived, [{ id: "conv-1", archived: true }]);

    // Delete confirmation dialog
    const delDlg = renderRailDialog({
      dialog: removeItem.dialog,
      shell,
      onClose: () => {},
    });
    document.body.appendChild(delDlg);
    assert.ok(delDlg.textContent.includes("This can't be undone."));
    delDlg.querySelector("[data-coding-confirm-delete]").click();
    await Promise.resolve();
    assert.deepEqual(calls.deleted, ["conv-1"]);
  });

  it("filters and selects a place in PlacePicker", () => {
    let chosen = "pi";
    const picker = renderPlacePicker({
      root: "pi",
      value: chosen,
      places: [
        { workspace: "pi", kind: "pi", name: "Global", path: "", text: "Global" },
        { workspace: "/w/alpha", kind: "project", name: "Alpha", path: "/w/alpha", text: "Alpha" },
        { workspace: "/w/beta", kind: "project", name: "Beta", path: "/w/beta", text: "Beta" },
      ],
      onChange: (next) => {
        chosen = next;
      },
    });
    document.body.appendChild(picker);

    picker.querySelector("[data-coding-where]").click();
    const search = picker.querySelector("[data-coding-where-query]");
    assert.ok(search, "search input should appear when open");
    search.value = "bet";
    search.dispatchEvent(new Event("input"));

    const rows = picker.querySelectorAll("[data-coding-where-place]");
    assert.equal(rows.length, 1);
    rows[0].click();
    assert.equal(chosen, "/w/beta");
    assert.equal(picker.querySelector("[data-coding-where]").getAttribute("data-coding-where"), "/w/beta");
  });

  it("submits StartComposer creating a conversation and sending the first prompt", async () => {
    const { shell, calls } = makeRichShell();
    let created = null;
    const node = renderStartComposer({
      root: "pi",
      place: "/workspace/alpha",
      places: [
        { workspace: "pi", kind: "pi", name: "Global", path: "", text: "Global" },
        { workspace: "/workspace/alpha", kind: "project", name: "Alpha", path: "/workspace/alpha", text: "Alpha" },
      ],
      shell,
      onCreated: (id, prompt, place) => {
        created = { id, prompt, place };
      },
    });
    document.body.appendChild(node);

    const ta = node.querySelector("[data-coding-start-input]");
    ta.value = "Write unit tests for auth";
    node.querySelector("[data-coding-start-form]").dispatchEvent(new Event("submit", { cancelable: true }));
    await new Promise((r) => setTimeout(r, 10));

    assert.equal(calls.createdDurable.length, 1);
    assert.equal(calls.createdDurable[0].cwd, "/workspace/alpha");
    assert.equal(calls.prompts.length, 1);
    assert.equal(calls.prompts[0].prompt, "Write unit tests for auth");
    assert.ok(created);
    assert.equal(created.place, "/workspace/alpha");
  });

  it("switches views and keeps transcript mounted in SessionStrip and handles SessionThings", () => {
    const panes = [
      {
        pane: TRANSCRIPT_PANE_ID,
        title: "Chat",
        closable: false,
        render: () => {
          const d = document.createElement("div");
          d.textContent = "transcript-body";
          return d;
        },
      },
      {
        pane: "side:files",
        title: "Files",
        closable: true,
        unseen: true,
        render: () => {
          const d = document.createElement("div");
          d.textContent = "files-body";
          return d;
        },
      },
    ];

    let focused = "side:files";
    let closed = null;
    let openedThing = null;

    const things = renderSessionThings({
      session: "conv-1",
      rows: [
        { thing: "t-fixed", workspace: "conv-1", thingKind: "agent", name: "Fixed", fixed: true },
        { thing: "t-notes", workspace: "conv-1", thingKind: "notes", name: "Notes" },
        { thing: "t-mcp", workspace: "conv-1", thingKind: "mcp", name: "GitHub MCP" },
      ],
      onOpenThing: (tid) => {
        openedThing = tid;
      },
    });
    assert.ok(things);
    assert.equal(things.querySelector("[data-coding-things]").textContent, "Things · 2");

    const strip = renderSessionStrip({
      panes,
      focused,
      end: things,
      onFocus: (p) => {
        focused = p;
      },
      onClose: (p) => {
        closed = p;
      },
    });
    document.body.appendChild(strip);

    // Chat body stays mounted with hidden=true while side pane is shown
    const chatBody = strip.querySelector(`[data-coding-strip-body="${TRANSCRIPT_PANE_ID}"]`);
    assert.equal(chatBody.hidden, true);
    assert.ok(strip.querySelector('[data-coding-unseen="side:files"]'));

    strip.querySelector('[data-coding-chip-close="side:files"]').click();
    assert.equal(closed, "side:files");

    // Clicking Things · 2 opens popover and selecting item invokes onOpenThing
    things.querySelector("[data-coding-things]").click();
    things.querySelector('[data-coding-thing-item="t-notes"]').click();
    assert.equal(openedThing, "t-notes");

    // Desktop split pane layout
    const area = renderSessionArea({ panes, focused: "side:files", narrow: false, onFocus: () => {}, onClose: () => {} });
    assert.equal(area.querySelector("[data-coding-pane-grid]").getAttribute("data-coding-pane-grid"), "split");
  });

  it("supports MainHeader and FocusHeader gear modes (toggle, only, none) and SettingsRoute", () => {
    let shown = false;
    const settings = createSettingsRoute({
      getShown: () => shown,
      onOpen: () => {
        shown = true;
      },
      onClose: () => {
        shown = false;
      },
    });

    const mainHdr = renderMainHeader({
      name: "Fix parser",
      gear: "toggle",
      settings,
    });
    const gear = mainHdr.querySelector("[data-coding-settings-gear]");
    assert.equal(gear.getAttribute("data-coding-settings-gear"), "off");
    gear.click();
    assert.equal(shown, true);

    let renamed = null;
    const focusHdr = renderFocusHeader({
      target: { kind: "thing", id: "t-1", name: "AGENTS.md", targetKind: "instructions", gear: "only" },
      settings,
      onRenameThing: (n) => {
        renamed = n;
      },
    });
    assert.equal(focusHdr.getAttribute("data-coding-focus-header"), "thing");
    const onlyGear = focusHdr.querySelector("[data-coding-settings-gear]");
    assert.equal(onlyGear.disabled, true);
    const titleInput = focusHdr.querySelector("[data-coding-thing-title]");
    assert.ok(titleInput, "inline rename input appears while settings/only is active");
    titleInput.value = "INSTRUCTIONS.md";
    titleInput.dispatchEvent(new Event("blur"));
    assert.equal(renamed, "INSTRUCTIONS.md");

    const noneHdr = renderFocusHeader({
      target: { kind: "person", id: "p-1", name: "Anna", gear: "none" },
      settings,
    });
    assert.equal(noneHdr.querySelector("[data-coding-settings-gear]"), null);

    // Settings view exposes CODING_MANAGE rows
    assert.deepEqual(CODING_MANAGE, ["opensWith", "inheritThings"]);
    const { shell } = makeRichShell();
    let backed = false;
    const sView = renderSettingsView({
      target: { kind: "workspace", id: "conv-1", name: "Fix parser", targetKind: "session", gear: "toggle" },
      shell,
      onBack: () => {
        backed = true;
      },
    });
    assert.ok(sView.querySelector('[data-coding-manage-row="opensWith"]'));
    assert.ok(sView.querySelector('[data-coding-manage-row="inheritThings"]'));
    sView.querySelector("[data-coding-settings-back]").click();
    assert.equal(backed, true);
  });

  it("renders SessionHere presence initials and SessionRows marks/time", () => {
    const here = renderSessionHere({
      session: "conv-1",
      selfPersonId: "me",
      people: [
        { person: "me", name: "Owner" },
        { person: "p1", name: "Anna" },
        { person: "p2", name: "Leo" },
        { person: "p3", name: "Sam" },
        { person: "p4", name: "Mira" },
      ],
    });
    assert.ok(here);
    assert.equal(here.getAttribute("data-coding-here"), "4");
    assert.ok(here.textContent.includes("+1"));

    const markWorking = renderSessionMarkIcon({
      kind: "workspace",
      workspace: "conv-1",
      parent: "pi",
      workspaceKind: "session",
      name: "Run",
      presence: { kind: "present", working: true },
    });
    assert.equal(markWorking.getAttribute("data-session-mark"), "working");

    const tEl = renderSessionTime({
      kind: "workspace",
      workspace: "conv-1",
      parent: "pi",
      workspaceKind: "session",
      name: "Run",
      presence: { kind: "present", touchedAt: new Date(Date.now() - 120000).toISOString() },
    });
    assert.equal(tEl.textContent, "2m");
  });

  it("mounts full CodingApp, opens Settings via rail foot gear, and navigates back", () => {
    const { shell } = makeRichShell();
    const mount = document.createElement("div");
    document.body.appendChild(mount);

    const handle = mountCodingApp(mount, shell);
    assert.ok(mount.querySelector("[data-coding-app]"));
    assert.ok(mount.querySelector("[data-coding-start-composer]"));

    // Open root Settings via RailFoot gear
    mount.querySelector("[data-coding-pi-settings]").click();
    assert.equal(handle.getRoute().kind, "settings");
    assert.ok(mount.querySelector("[data-coding-settings]"));

    // Close Settings via Back button
    mount.querySelector("[data-coding-settings-back]").click();
    assert.equal(handle.getRoute().kind, "main");
    assert.ok(mount.querySelector("[data-coding-start-composer]"));

    // Switch to narrow viewport and open rail drawer
    handle.setNarrow(true);
    mount.querySelector("[data-coding-rail-toggle]").click();
    assert.ok(mount.querySelector(".pgc-drawer"));

    handle.dispose();
  });

  it("exports rail helpers (buildLevel, groupThingsByKind, renderRailFoot, buildRowMenuItems)", () => {
    const lvl = buildLevel({
      workspace: "pi",
      kind: "pi",
      name: "Global",
      present: true,
      showThings: true,
      children: [
        { kind: "workspace", workspace: "c1", parent: "pi", workspaceKind: "session", name: "S1", presence: { kind: "present" } },
      ],
      things: [
        { kind: "thing", thing: "t1", workspace: "pi", thingKind: "mcp", name: "FS", from: null },
        { kind: "thing", thing: "t2", workspace: "pi", thingKind: "mcp", name: "GH", from: "root", hidden: false },
        { kind: "thing", thing: "t3", workspace: "pi", thingKind: "skill", name: "Old", from: null, hidden: true },
      ],
    });
    assert.equal(lvl.sessions.length, 1);
    assert.equal(lvl.things.kind, "ready");
    assert.equal(lvl.things.aboveCount, 1);
    assert.equal(lvl.things.hidden.length, 1);

    const grouped = groupThingsByKind([
      { kind: "thing", thing: "a", workspace: "pi", thingKind: "mcp", name: "A", from: null },
    ]);
    assert.equal(grouped.here.length, 1);

    const foot = renderRailFoot({
      root: "pi",
      rootName: "Global",
      settingsOpen: true,
      onOpenSettings: () => {},
    });
    assert.equal(foot.querySelector("[data-coding-pi-settings]").getAttribute("data-coding-pi-settings"), "on");

    const menuItems = buildRowMenuItems(
      { kind: "workspace", workspace: "c1", parent: "pi", workspaceKind: "session", name: "S1", presence: { kind: "present" } },
      {
        openRow: () => {},
        openSettings: () => {},
        copyLink: async () => {},
        renameRow: async () => {},
        toggleThingHidden: async () => {},
        archiveRow: async () => {},
        removeRow: async () => {},
      }
    );
    assert.ok(menuItems.some((m) => m.id === "rename"));
    assert.ok(menuItems.some((m) => m.id === "archive"));
    assert.ok(menuItems.some((m) => m.id === "remove" && m.danger));
  });
});
