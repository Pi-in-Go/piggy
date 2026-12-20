import { describe, expect, test, beforeEach } from "bun:test";
import { createTestDOM, createMockShell } from "../dom_test_helper.mjs";
import { createAppSwitcher } from "./app-switcher.ts";
import { createChromeMenu } from "./chrome-menu.ts";
import { createDesktopCorner, createPhoneCorner } from "./corner-button.ts";
import { createHoldBoundary } from "./hold-boundary.ts";
import { createLanguagePicker } from "./language.ts";
import { createWebPageShell } from "./page.ts";
import { createAccountSheet, createAppsSheet, createViewSheet } from "./page-sheets.ts";
import { createPaneSplits, resizeSplit, quantizePct } from "./pane-splits.ts";
import { createPersonInitial } from "./person-initial.ts";
import { createPhoneBar } from "./phone-bar.ts";
import { createPlaceMakeForm, PLACE_RECOMMENDED_KINDS } from "./places.ts";
import { computeChipState, createPluginsPage, createPluginsSettingRow } from "./plugins-page.ts";
import { createSignedOutView } from "./signed-out.ts";
import { createTargetTitle } from "./target-title.ts";
import { createTextSizeControls, createTextSizeHold, TEXT_SIZE_STEPS } from "./text-size.ts";
import { createThemePicker } from "./theme.ts";
import { createTopBarSlotController } from "./top-bar-slot.ts";
import { ensureChromeShellStyles, PLUGIN_PKG, TEXT_SIZE_KEY, PANE_SPLITS_KEY } from "./types.ts";

function createMemoryStorage() {
  const map = new Map();
  return {
    getItem: (k) => (map.has(k) ? map.get(k) : null),
    setItem: (k, v) => map.set(k, String(v)),
    removeItem: (k) => map.delete(k),
    clear: () => map.clear(),
  };
}

describe("@piggy/gui-chrome-shell", () => {
  beforeEach(() => {
    createTestDOM();
    globalThis.localStorage = createMemoryStorage();
    globalThis.window = {
      addEventListener() {},
      removeEventListener() {},
      matchMedia: () => ({ matches: false }),
    };
  });

  test("ensureChromeShellStyles injects stylesheet once without duplicates", () => {
    const first = ensureChromeShellStyles(`/plugins/${PLUGIN_PKG}/assets/styles.css`);
    const second = ensureChromeShellStyles(`/plugins/${PLUGIN_PKG}/assets/styles.css`);
    expect(first).not.toBeNull();
    expect(second).toBe(first);
    expect(document.head.querySelectorAll("link").length).toBe(1);
    expect(first.getAttribute("rel")).toBe("stylesheet");
  });

  test("AppSwitcher navigates between apps, shows current check mark, and toggles compact tooltip", () => {
    const navigated = [];
    const entries = [
      { id: "home", title: "Home", path: "/?app=home" },
      { id: "coding", title: "Coding", path: "/?app=coding", iconText: "⌘" },
    ];
    const switcher = createAppSwitcher({
      page: { kind: "app", app: "coding", title: "Coding", iconText: "⌘" },
      entries,
      onNavigate: (path, id) => navigated.push({ path, id }),
    });
    document.body.appendChild(switcher.element);

    const trigger = switcher.element.querySelector("[data-switcher]");
    const popup = switcher.element.querySelector("[data-switcher-popup]");
    expect(popup.classList.contains("pg-cs-hidden")).toBe(true);

    trigger.click();
    expect(switcher.isOpen()).toBe(true);
    expect(popup.classList.contains("pg-cs-hidden")).toBe(false);

    const codingItem = switcher.element.querySelector('[data-switcher-app="coding"]');
    expect(codingItem.getAttribute("aria-current")).toBe("page");
    expect(codingItem.querySelector("[data-switcher-check]")).not.toBeNull();

    const homeItem = switcher.element.querySelector('[data-switcher-app="home"]');
    homeItem.click();
    expect(navigated).toEqual([{ path: "/?app=home", id: "home" }]);
    expect(switcher.isOpen()).toBe(false);

    switcher.setVariant("compact");
    const tipWrap = switcher.element.querySelector('[data-tip-enabled="true"]');
    expect(tipWrap).not.toBeNull();
  });

  test("ChromeMenu renders only when OwnBar is present and shows compact chip", () => {
    expect(createChromeMenu({})).toBeNull();
    let opened = false;
    const menu = createChromeMenu({
      ownBar: { chip: { kind: "changed", count: 2 }, connection: { kind: "offline" } },
      onOpenPlugins: () => { opened = true; },
    });
    expect(menu).not.toBeNull();
    const conn = menu.querySelector("[data-connection-status]");
    expect(conn.getAttribute("data-connection-status")).toBe("offline");
    const chip = menu.querySelector('[data-plugins-chip="changed"]');
    expect(chip.textContent).toBe("2");
    chip.click();
    expect(opened).toBe(true);
  });

  test("PersonInitial upper-cases first Unicode glyph and hides from AT", () => {
    const badge = createPersonInitial("alice");
    expect(badge.textContent).toBe("A");
    expect(badge.getAttribute("aria-hidden")).toBe("true");
  });

  test("TargetTitle toggles settings face and disables when Settings is only choice", () => {
    const toggles = [];
    const row = createTargetTitle({
      page: {
        kind: "target",
        name: "Inbox",
        path: "/inbox",
        face: "none",
        choices: ["view", "settings"],
      },
      onToggleFace: (f) => toggles.push(f),
    });
    const gear = row.querySelector('[data-target-settings="off"]');
    gear.click();
    expect(toggles).toEqual(["settings"]);

    const inertRow = createTargetTitle({
      page: {
        kind: "target",
        name: "System",
        path: "/sys",
        face: "settings",
        choices: ["settings"],
      },
    });
    expect(inertRow.querySelector("[data-target-settings]").disabled).toBe(true);
  });

  test("CornerButton and PageSheets open/close and handle sign-out errors", async () => {
    const sheetHost = document.createElement("div");
    document.body.appendChild(sheetHost);
    const entries = [{ id: "coding", title: "Coding", path: "/?app=coding" }];

    const desktopCorner = createDesktopCorner({
      page: { kind: "home" },
      entries,
      onSignOut: async () => { throw new Error("Network down"); },
    });
    desktopCorner.querySelector('[data-corner-button="desktop"]').click();
    const popup = desktopCorner.querySelector("[data-corner-popup]");
    expect(popup.classList.contains("pg-cs-hidden")).toBe(false);

    const phoneCorner = createPhoneCorner({
      page: { kind: "home" },
      entries,
      sheetHost,
    });
    phoneCorner.querySelector('[data-corner-button="phone"]').click();
    expect(sheetHost.querySelector("[data-apps-sheet]")).not.toBeNull();
    sheetHost.querySelector("[data-sheet-close]").click();
    expect(sheetHost.querySelector("[data-apps-sheet]")).toBeNull();

    const acct = createAccountSheet({
      me: { kind: "person", name: "Owner" },
      chip: { kind: "failed" },
      onClose: () => {},
      onSignOut: async () => { throw new Error("Denied"); },
    });
    sheetHost.appendChild(acct.element);
    acct.element.querySelector("[data-account-sign-out]").click();
    await Promise.resolve();
    await Promise.resolve();
    expect(acct.element.querySelector("[data-sheet-error]").textContent).toBe("Denied");
    acct.close();
  });

  test("PhoneBar shows View button only when TopBarSlot is filled and auto-closes sheet on view change", () => {
    const slot = createTopBarSlotController();
    const sheetHost = document.createElement("div");
    document.body.appendChild(sheetHost);
    const bar = createPhoneBar({
      page: { kind: "home" },
      entries: [{ id: "coding", title: "Coding", path: "/?app=coding" }],
      chip: { kind: "none" },
      shownKey: "home",
      slotController: slot,
      sheetHost,
    });
    const viewBtn = bar.element.querySelector("[data-view-button]");
    expect(viewBtn.classList.contains("pg-cs-hidden")).toBe(true);

    const unmount = slot.mount(document.createElement("div"));
    expect(viewBtn.classList.contains("pg-cs-hidden")).toBe(false);
    viewBtn.click();
    expect(sheetHost.querySelector("[data-view-sheet]")).not.toBeNull();

    bar.setShownKey("coding");
    expect(sheetHost.querySelector("[data-view-sheet]")).toBeNull();

    viewBtn.click();
    expect(sheetHost.querySelector("[data-view-sheet]")).not.toBeNull();
    unmount();
    expect(sheetHost.querySelector("[data-view-sheet]")).toBeNull();
    expect(viewBtn.classList.contains("pg-cs-hidden")).toBe(true);
    bar.dispose();
  });

  test("HoldBoundary isolates throwing hold and resets on replacement function", () => {
    const reported = [];
    const boundary = createHoldBoundary({
      plugin: "test-hold",
      onError: (p, err) => reported.push({ p, msg: err.message }),
    });
    const bad = () => { throw new Error("boom"); };
    expect(boundary.run(bad)).toBe(false);
    expect(boundary.isFailed()).toBe(true);
    expect(boundary.run(bad)).toBe(false);
    expect(reported.length).toBe(1);

    let disposed = false;
    const good = () => () => { disposed = true; };
    expect(boundary.run(good)).toBe(true);
    expect(boundary.isFailed()).toBe(false);
    boundary.dispose();
    expect(disposed).toBe(true);
  });

  test("ThemePicker, LanguagePicker (en/de), and TextSize controls update state cleanly", async () => {
    const calls = { prefs: [], locales: [], fetches: [] };
    const shell = createMockShell({
      updatePreferences: async (p) => { calls.prefs.push(p); },
      getLocale: () => "en",
      setLocale: async (l) => { calls.locales.push(l); },
      apiFetch: async (path) => {
        calls.fetches.push(path);
        return { messages: { home: "Start" } };
      },
    });

    const themePicker = createThemePicker({ shell, initial: "system" });
    const themeSel = themePicker.element.querySelector('[data-preference-choice="theme"]');
    themeSel.value = "light";
    themeSel.dispatchEvent(new Event("change"));
    await Promise.resolve();
    expect(document.documentElement.dataset.colorScheme).toBe("light");
    expect(calls.prefs).toEqual([{ theme: "light" }]);

    const langPicker = createLanguagePicker({ shell, initial: "en" });
    const langSel = langPicker.element.querySelector('[data-preference-choice="language"]');
    langSel.value = "de";
    langSel.dispatchEvent(new Event("change"));
    await Promise.resolve();
    await Promise.resolve();
    expect(calls.fetches).toContain("/api/i18n/de?namespace=p4.chrome");
    expect(calls.locales).toEqual(["de"]);
    expect(document.documentElement.getAttribute("lang")).toBe("de");

    const tsHold = createTextSizeHold();
    const tsUi = createTextSizeControls(tsHold);
    tsUi.element.querySelector("[data-text-size-inc]").click();
    expect(tsHold.getScale()).toBe(1.1);
    expect(document.documentElement.classList.contains("pg-cs-scale-110")).toBe(true);
    expect(localStorage.getItem(TEXT_SIZE_KEY)).toBe("1.1");
    tsUi.element.querySelector("[data-text-size-reset]").click();
    expect(tsHold.getScale()).toBe(1);
    expect(localStorage.getItem(TEXT_SIZE_KEY)).toBeNull();
    expect(TEXT_SIZE_STEPS[0]).toBe(0.75);
    tsUi.dispose();
    tsHold.dispose();
  });

  test("PluginsPage sorts failed first, applies changes, and opens restart confirmation sheet", async () => {
    const sheetHost = document.createElement("div");
    document.body.appendChild(sheetHost);
    let applied = 0;
    let restarted = 0;
    const snap = {
      owner: true,
      supervised: true,
      plugins: [
        { plugin: "alpha", root: "/p", facets: ["web"] },
        { plugin: "beta", root: "/p", facets: ["server"] },
      ],
      marks: { dirty: ["alpha"], install: [], base: ["internal/server/server.go"] },
      failures: [{ host: { kind: "server" }, failed: [{ plugin: "beta", lines: ["boom:1:1"] }] }],
      problems: [{ path: "broken-plugin", error: "bad manifest" }],
      lastApply: { seq: 7, steps: [{ name: "build", hosts: [{ host: "web", kind: "reloaded" }] }] },
    };
    expect(computeChipState(snap)).toEqual({ kind: "failed" });

    const page = createPluginsPage({
      snapshot: snap,
      sheetHost,
      onApply: async () => { applied += 1; },
      onRestart: async () => { restarted += 1; },
    });
    const rows = page.element.querySelectorAll("[data-chrome-plugin]");
    expect(rows[0].getAttribute("data-chrome-plugin")).toBe("beta");
    expect(rows[1].getAttribute("data-chrome-plugin")).toBe("alpha");
    expect(page.element.querySelector("[data-chrome-plugins-problem]")).not.toBeNull();

    page.element.querySelector("[data-chrome-plugins-apply]").click();
    await Promise.resolve();
    expect(applied).toBe(1);

    page.element.querySelector("[data-chrome-plugins-restart-go]").click();
    const goBtn = sheetHost.querySelector("[data-restart-confirm-go]");
    expect(goBtn).not.toBeNull();
    goBtn.click();
    await Promise.resolve();
    expect(restarted).toBe(1);

    const settingRow = createPluginsSettingRow({ chip: { kind: "restart" }, onOpen: () => {} });
    expect(settingRow.textContent).toContain("Restart");
  });

  test("PaneSplits resizes with keyboard arrows, clamps 10..90%, switches tabs, and persists", () => {
    const initialTree = {
      kind: "split",
      direction: "row",
      sizes: [0.5, 0.5],
      children: [
        { kind: "group", paneGroup: "g1", tabs: ["a", "b"], active: "a" },
        { kind: "group", paneGroup: "g2", tabs: ["c"], active: "c" },
      ],
    };
    const splits = createPaneSplits({
      tree: initialTree,
      persistKey: PANE_SPLITS_KEY,
      panes: [
        { pane: "a", title: "Alpha", render: () => document.createTextNode("Alpha body") },
        { pane: "b", title: "Beta", render: () => document.createTextNode("Beta body") },
        { pane: "c", title: "Gamma", render: () => document.createTextNode("Gamma body") },
      ],
    });
    const divider = splits.element.querySelector("[data-pane-divider]");
    divider.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", cancelable: true }));
    expect(splits.getTree().sizes[0]).toBeCloseTo(0.55, 2);
    expect(localStorage.getItem(PANE_SPLITS_KEY)).not.toBeNull();

    const clamped = resizeSplit(initialTree, [], 0, 10);
    expect(clamped.sizes[0]).toBe(0.9);
    expect(clamped.sizes[1]).toBe(0.1);
    expect(quantizePct(0.92)).toBe("90");
    expect(quantizePct(0.05)).toBe("10");

    splits.element.querySelector('[data-pane-tab="b"]').click();
    expect(splits.getTree().children[0].active).toBe("b");
  });

  test("Places make form toggles Private and lists recommended kinds", () => {
    const states = [];
    const form = createPlaceMakeForm({ onState: (s) => states.push(s) });
    const checkbox = form.element.querySelector("[data-place-private]");
    checkbox.checked = true;
    checkbox.dispatchEvent(new Event("change"));
    expect(form.isPrivate()).toBe(true);
    expect(states[states.length - 1]).toEqual({ kind: "ready", input: { private: true } });
    const kinds = form.element.querySelectorAll("[data-place-kind]").map((n) => n.getAttribute("data-place-kind"));
    expect(kinds).toEqual(Array.from(PLACE_RECOMMENDED_KINDS));
  });

  test("SignedOut view and WebPageShell modes render cleanly", () => {
    const so = createSignedOutView();
    expect(so.getAttribute("data-signed-out")).toBe("");
    expect(so.textContent).toContain("Signed out");

    const shell = createWebPageShell({ signedOut: true });
    expect(shell.getMode()).toBe("signed-out");
    expect(shell.element.querySelector("[data-signed-out]")).not.toBeNull();

    shell.setSignedOut(false);
    expect(shell.getMode()).toBe("signed-in");

    const old = createWebPageShell({ browserSupported: false });
    expect(old.getMode()).toBe("too-old");
    expect(old.element.querySelector("[data-too-old]")).not.toBeNull();
  });
});
