import test from "node:test";
import assert from "node:assert/strict";
import { createTestDOM, createMockShell } from "../dom_test_helper.mjs";

const doc = createTestDOM();

import { AppCannotShowView, HostedViewPart, PageViewPart, SettingsUp } from "./boundaries.ts";
import { TitleInPlace, TitleRow } from "./title-row.ts";
import { openThingRowSheet, openLinkSheet, OffersHold } from "./sheets-and-links.ts";
import { openPickSheet } from "./picker-shell.ts";
import { PrivateSwitch, WhyDisclosure } from "./privacy-share.ts";
import { PersonManageRows, AllPeopleRow } from "./people.ts";
import { ensureStylesheet, mountThingsPanel } from "./panel.ts";
import { ChoiceRow } from "./rows.ts";

function resetBody() {
  doc.head.replaceChildren();
  doc.body.replaceChildren();
}

test("page/hosted view denial renders Not available and app-cannot-show offers fallback + tiles", () => {
  resetBody();
  const denied = HostedViewPart({
    target: { kind: "workspace", workspace: "ws-1" },
    view: "secret-view",
    offeredViews: ["public-view"],
    status: "ready",
  });
  assert.ok(denied);
  assert.match(denied.textContent, /Not available/);
  assert.ok(denied.querySelector("[data-things-not-available]"));

  const pageDenied = PageViewPart({ kind: "denied" });
  assert.ok(pageDenied);
  assert.match(pageDenied.textContent, /Not available/);

  let openedDefault = "";
  let openedTile = "";
  const cant = AppCannotShowView({
    app: "code",
    appTitle: "Coding",
    target: { kind: "workspace", workspace: "ws-1" },
    pathRows: [{ workspace: "ws-1", kind: "project", name: "Webshop" }],
    defaultUrl: "/w/ws-1?view=default",
    otherApps: [{ id: "notes", title: "Notes" }],
    onOpenDefault: (u) => {
      openedDefault = u;
    },
    onOpenApp: (id) => {
      openedTile = id;
    },
  });
  assert.ok(cant);
  assert.match(cant.textContent, /Coding can't show Webshop\./);
  cant.querySelector("[data-things-open-default]").click();
  assert.equal(openedDefault, "/w/ws-1?view=default");
  cant.querySelector("[data-things-app-tile]").click();
  assert.equal(openedTile, "notes");

  let wentUp = "";
  const up = SettingsUp({
    to: "ws-parent",
    placeName: "Team",
    present: true,
    onOpenSettings: (ws) => {
      wentUp = ws;
    },
  });
  assert.ok(up);
  up.click();
  assert.equal(wentUp, "ws-parent");
});

test("TitleInPlace commits rename on Enter and cancels on Escape", async () => {
  resetBody();
  const saved = [];
  const node = TitleInPlace({
    name: "Roadmap",
    onRename: async (next) => {
      saved.push(next);
    },
  });
  doc.body.appendChild(node);

  // Enter edit mode and cancel with Escape
  node.querySelector("[data-things-rename-open]").click();
  const inp1 = node.querySelector("[data-things-rename]");
  assert.ok(inp1);
  inp1.value = "ShouldCancel";
  inp1.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
  assert.equal(node.querySelector("[data-things-name]").textContent, "Roadmap");
  assert.equal(saved.length, 0);

  // Enter edit mode and commit with Enter
  node.querySelector("[data-things-rename-open]").click();
  const inp2 = node.querySelector("[data-things-rename]");
  inp2.value = "Q1 Roadmap";
  inp2.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter" }));
  await new Promise((r) => setTimeout(r, 0));
  assert.deepEqual(saved, ["Q1 Roadmap"]);
  assert.equal(node.querySelector("[data-things-name]").textContent, "Q1 Roadmap");
});

test("TitleRow gear toggles Settings aria-pressed state", () => {
  resetBody();
  let toggled = 0;
  const row = TitleRow({
    name: "Webshop",
    gear: { label: "Settings of Webshop", shown: true, onToggle: () => toggled++ },
  });
  assert.match(row.textContent, /Webshop/);
  assert.match(row.textContent, /Settings/);
  const gear = row.querySelector(".pt-gear");
  assert.equal(gear.getAttribute("aria-pressed"), "true");
  gear.click();
  assert.equal(toggled, 1);
});

test("row sheet and thing row sheet open, rename, delete confirm, and close", async () => {
  resetBody();
  let deleted = false;
  let renamedTo = "";
  const handle = openThingRowSheet({
    row: { thing: "t-1", kind: "note", name: "Spec", from: null, letIn: true, fixed: false },
    from: "Webshop",
    canRename: true,
    canMove: true,
    mount: doc.body,
    onRename: async (_, next) => {
      renamedTo = next;
    },
    onDelete: async () => {
      deleted = true;
    },
    onClose: () => {},
  });
  assert.ok(doc.body.querySelector("[data-things-thing-sheet]"));

  // Inline rename inside sheet
  doc.body.querySelector("[data-things-row-rename]").click();
  const ren = doc.body.querySelector("[data-things-row-rename]");
  assert.equal(ren.tagName, "INPUT");
  ren.value = "Spec v2";
  ren.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter" }));
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(renamedTo, "Spec v2");

  // Delete opens confirm sheet
  doc.body.querySelector("[data-things-row-delete]").click();
  const confirmGo = doc.body.querySelector("[data-things-confirm-go]");
  assert.ok(confirmGo);
  confirmGo.click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(deleted, true);
  handle.close();
  assert.equal(doc.body.querySelector("[data-things-thing-sheet]"), null);
});

test("pick-sheet shows search past threshold, filters words, and selects choice", () => {
  resetBody();
  let picked = "";
  const choices = Array.from({ length: 10 }, (_, i) => ({
    key: `k-${i}`,
    label: i === 7 ? "Alpha Release Plan" : `Item ${i}`,
    current: i === 0,
  }));
  openPickSheet({
    title: "Pick destination",
    choices,
    data: "dest",
    mount: doc.body,
    onPick: (k) => {
      picked = k;
    },
    onClose: () => {},
  });
  const search = doc.body.querySelector("[data-things-pick-search]");
  assert.ok(search);
  search.value = "alpha plan";
  search.dispatchEvent(new Event("input"));
  const opts = doc.body.querySelectorAll("[data-things-pick]");
  assert.equal(opts.length, 1);
  opts[0].click();
  assert.equal(picked, "k-7");
  assert.equal(doc.body.querySelector("[data-things-pick-sheet]"), null);
});

test("private-switch confirms leaving parties before enabling and share-why discloses reason", async () => {
  resetBody();
  const calls = [];
  const priv = PrivateSwitch({
    isRoot: false,
    isPrivate: false,
    mount: doc.body,
    rows: [
      {
        partyKey: "u-ann",
        party: { kind: "person", person: "u-ann" },
        name: "Ann",
        role: "participant",
        set: "editor",
        from: "ws-team",
        by: { kind: "person", name: "Bob" },
        inherited: true,
      },
      {
        partyKey: "u-admin",
        party: { kind: "person", person: "u-admin" },
        name: "Cara",
        role: "admin",
        set: "admin",
        from: "ws-team",
        by: { kind: "system", reason: "owner" },
        inherited: true,
      },
    ],
    onSetPrivate: async (next) => {
      calls.push(next);
    },
  });
  doc.body.appendChild(priv);
  const sw = priv.querySelector("[data-things-private]");
  sw.checked = true;
  sw.dispatchEvent(new Event("change"));

  // Confirm sheet lists Ann (leaving) and NOT Cara (inherited Admin)
  const confirm = doc.body.querySelector("[data-things-private-confirm]");
  assert.ok(confirm);
  assert.match(confirm.textContent, /Ann/);
  assert.ok(!confirm.querySelector('[data-things-private-leaving="u-admin"]'));
  confirm.querySelector("[data-things-confirm-go]").click();
  await new Promise((r) => setTimeout(r, 0));
  assert.deepEqual(calls, [true]);

  // Share-why disclosure
  const disc = WhyDisclosure({
    placeName: "Team",
    row: {
      partyKey: "u-ann",
      party: { kind: "person", person: "u-ann" },
      name: "Ann",
      role: "participant",
      set: "editor",
      from: "ws-team",
      by: { kind: "person", name: "Bob" },
      inherited: true,
    },
  });
  doc.body.appendChild(disc);
  const toggle = disc.querySelector("[data-things-why-toggle]");
  const box = disc.querySelector(".pt-why-box");
  assert.equal(box.hidden, true);
  toggle.click();
  assert.equal(box.hidden, false);
  assert.match(box.textContent, /Editor, set at Team by Bob, limited to Participant here/);
});

test("person-manage supports role removal, end sign-ins, remove from Pi, and overviews open", async () => {
  resetBody();
  const actions = [];
  const person = {
    person: "p-leo",
    name: "Leo",
    owner: false,
    roles: [{ workspace: "ws-1", place: "Webshop", role: "editor", thing: null }],
    groups: [{ group: "g-1", name: "Devs", managedBy: { kind: "workspace", workspace: "ws-1" } }],
  };
  const node = PersonManageRows({
    row: person,
    signIns: { person: "p-leo", count: 2, lastUsedAt: Date.now() },
    piWorkspace: "pi",
    canManage: true,
    mount: doc.body,
    onRemoveRole: async (r) => actions.push(`role:${r.workspace}`),
    onEndSignIns: async (id) => actions.push(`end:${id}`),
    onRemovePerson: async (id) => actions.push(`remove:${id}`),
  });
  doc.body.appendChild(node);

  node.querySelector("[data-things-person-end]").click();
  doc.body.querySelector("[data-things-confirm-go]").click();
  await new Promise((r) => setTimeout(r, 0));

  node.querySelector("[data-things-person-remove]").click();
  doc.body.querySelector("[data-things-confirm-go]").click();
  await new Promise((r) => setTimeout(r, 0));

  node.querySelector("[data-things-person-role]").click();
  doc.body.querySelector("[data-things-confirm-go]").click();
  await new Promise((r) => setTimeout(r, 0));

  assert.deepEqual(actions, ["end:p-leo", "remove:p-leo", "role:ws-1"]);

  // Overview rows open sheets
  const allP = AllPeopleRow({ rows: [person], piWorkspace: "pi", mount: doc.body });
  doc.body.appendChild(allP);
  allP.querySelector("[data-things-all-people-open]").click();
  assert.ok(doc.body.querySelector("[data-things-all-people]"));
});

test("offers-hold, link-sheet revoke, private-choice, picker-shell, and web facet stylesheet injection", async () => {
  resetBody();
  let pickedOffer = "";
  const offers = OffersHold({
    offers: [{ kind: "note", title: "Note", overriding: true }],
    onPick: (o) => (pickedOffer = o.kind),
  });
  offers.querySelector("[data-things-offer]").click();
  assert.equal(pickedOffer, "note");

  let revoked = null;
  openLinkSheet({
    link: {
      invite: "inv-1",
      note: "For Leo",
      target: null,
      role: "participant",
      uses: 3,
      used: 1,
      expiresAt: Date.now() + 86400000 * 3,
      by: { kind: "person", name: "Ann" },
      group: null,
      people: [{ person: "p-1", name: "Leo", goes: true }],
    },
    canRevoke: true,
    mount: doc.body,
    onRevoke: async (opts) => {
      revoked = opts;
    },
    onClose: () => {},
  });
  doc.body.querySelector("[data-things-link-revoke]").click();
  doc.body.querySelector("[data-things-confirm-go]").click();
  await new Promise((r) => setTimeout(r, 0));
  assert.deepEqual(revoked, { invite: "inv-1", removePeople: true });

  // Panel mounts and injects stylesheet exactly once, handles parent metadata, unlink POST, fail-closed 403, and unsafe href filtering
  resetBody();
  const requests = [];
  const shell = createMockShell({
    apiFetch: async (path, init) => {
      requests.push({ path, method: init?.method || "GET", body: init?.body });
      if (path.startsWith("/api/things/managed")) {
        return {
          workspace: "ws-child",
          name: "Child Place",
          parent: "ws-root",
          parentName: "Pi",
          canManage: true,
          canHide: true,
          here: [{ thing: "t-1", kind: "note", name: "Welcome", from: null, letIn: true }],
          above: [],
        };
      }
      if (path.startsWith("/api/things/who-may")) return { rows: [] };
      if (path.startsWith("/api/things/people")) return { people: [{ person: "p-1", name: "Ann", owner: true, roles: [], groups: [] }], groups: [] };
      if (path.startsWith("/api/things/groups")) throw new Error("unexpected GET /api/things/groups (server only allows POST)");
      if (path.startsWith("/api/things/invites")) return { invites: [] };
      return { ok: true };
    },
  });
  ensureStylesheet(shell);
  const root = doc.createElement("div");
  doc.body.appendChild(root);
  const dispose = mountThingsPanel(root, shell);
  await new Promise((r) => setTimeout(r, 15));
  const cssLinks = doc.head.querySelectorAll('link[data-piggy-gui-things-css="true"]');
  assert.equal(cssLinks.length, 1);
  assert.equal(cssLinks[0].getAttribute("href"), "/plugins/@piggy/gui-things/assets/styles.css");
  assert.match(root.textContent, /Child Place/);
  assert.match(root.textContent, /Welcome/);
  assert.ok(root.querySelector('[data-things-settings-up="ws-root"]'), "SettingsUp should render when parent is present");

  // Delete uses POST /api/things/workspaces/unlink-thing (not DELETE /thing)
  root.querySelector('[data-things-row="t-1"]').click();
  doc.body.querySelector("[data-things-row-delete]").click();
  doc.body.querySelector("[data-things-confirm-go]").click();
  await new Promise((r) => setTimeout(r, 15));
  const unlinkReq = requests.find((r) => r.path === "/api/things/workspaces/unlink-thing");
  assert.ok(unlinkReq, "expected POST /api/things/workspaces/unlink-thing call");
  assert.equal(unlinkReq.method, "POST");
  assert.equal(requests.some((r) => r.path === "/api/things/workspaces/thing" && r.method === "DELETE"), false);
  dispose();

  // Fail closed on 403 from /api/things/managed
  resetBody();
  const deniedRoot = doc.createElement("div");
  doc.body.appendChild(deniedRoot);
  const deniedShell = createMockShell({
    apiFetch: async (path) => {
      if (path.startsWith("/api/things/managed")) {
        const err = new Error("HTTP 403");
        err.status = 403;
        throw err;
      }
      return {};
    },
  });
  const disposeDenied = mountThingsPanel(deniedRoot, deniedShell);
  await new Promise((r) => setTimeout(r, 15));
  assert.ok(deniedRoot.querySelector("[data-things-not-available]"), "denied hosted view should render Not available on 403");
  assert.ok(deniedRoot.querySelector("[data-things-hosted-view]"), "denied hosted view frame should render on 403");
  disposeDenied();

  // Unsafe href schemes stripped on ChoiceRow/Row
  const unsafeRow = ChoiceRow({ name: "Evil", href: "javascript:alert(1)" });
  assert.equal(unsafeRow.querySelector("a").getAttribute("href"), null);
  const protoRelRow = ChoiceRow({ name: "ProtoRel", href: "//evil.com/x" });
  assert.equal(protoRelRow.querySelector("a").getAttribute("href"), null);
  const okRow = ChoiceRow({ name: "Good", href: "/w/pi/view/things.what" });
  assert.equal(okRow.querySelector("a").getAttribute("href"), "/w/pi/view/things.what");
});
